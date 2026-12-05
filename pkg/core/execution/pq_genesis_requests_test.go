package execution

import (
	"bytes"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	bridge "github.com/eth2030/eth2030/geth"
	"github.com/ethereum/go-ethereum/common"
	gethcore "github.com/ethereum/go-ethereum/core"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethvm "github.com/ethereum/go-ethereum/core/vm"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

func pqGenesisRequestsFixture(t *testing.T) (*config.ChainConfig, *state.MemoryStateDB, *types.Header) {
	t.Helper()
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.ChainID = big.NewInt(1337)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.PQ8288 = &config.PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &zero, Requests: config.PQRequestsGenesisProfile}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	db := newBuilderRequestTestState()
	pqrequests.ApplyPQGenesisRequests(db)
	return &cfg, db, builderRequestHeader()
}

// Queue state is seeded only to test drainage independently of crypto admission.
// Genuine signed admission is exercised by the native SDK integration suite.
func TestPrivatePQQueueCapsOrderingAndIndependentDrainState(t *testing.T) {
	for role, address := range types.PQGenesisRequestAddresses() {
		cfg, db, h := pqGenesisRequestsFixture(t)
		sizes, limits := [3]int{96, 64, 32}, [3]int{64, 4, 16}
		size, limit := sizes[role], limits[role]
		count := limit + 1
		records := make([]byte, count*size)
		for i := range records {
			records[i] = byte(i%251 + 1)
		}
		for i := 0; i < len(records)/32; i++ {
			db.SetState(address, types.BytesToHash(big.NewInt(int64(4+i)).Bytes()), types.BytesToHash(records[i*32:(i+1)*32]))
		}
		db.SetState(address, types.BytesToHash([]byte{3}), types.BytesToHash(big.NewInt(int64(count)).Bytes()))
		db.SetState(address, types.BytesToHash([]byte{1}), types.BytesToHash(big.NewInt(int64(count)).Bytes()))
		pre := map[string]bridge.PreAccount{address.Hex(): {Balance: new(big.Int), Nonce: db.GetNonce(address), Code: db.GetCode(address), Storage: db.StorageSnapshot(address)}}
		reference, err := bridge.MakePreState(pre)
		if err != nil {
			t.Fatal(err)
		}
		gc := bridge.AmsterdamFixtureConfig()
		gc.ChainID = cfg.ChainID
		random := common.Hash{}
		gevm := gethvm.NewEVM(gethvm.BlockContext{CanTransfer: gethcore.CanTransfer, Transfer: gethcore.Transfer, BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee, Difficulty: new(big.Int), Random: &random, CostPerStateByte: 1530}, reference.StateDB, gc, gethvm.Config{})
		for step := 0; step < 2; step++ {
			reference.StateDB.Prepare(gevm.GetRules(), common.Address(types.SystemAddress), common.Address{}, nil, gethvm.ActivePrecompiles(gevm.GetRules()), nil)
			gevm.SetTxContext(gethvm.TxContext{Origin: common.Address(types.SystemAddress), GasPrice: new(uint256.Int)})
			expected, _, err := gevm.Call(common.Address(types.SystemAddress), common.Address(address), nil, gethvm.NewGasBudget(30000000, systemStateGas), new(uint256.Int))
			if err != nil {
				t.Fatal(err)
			}
			actual, err := callRequestQueue(cfg, nil, db, h, address, nil)
			if err != nil || !bytes.Equal(actual, expected) {
				t.Fatalf("role %d step %d drain differs: %v", role, step, err)
			}
			want := records[:limit*size]
			if step == 1 {
				want = records[limit*size:]
			}
			if !bytes.Equal(actual, want) {
				t.Fatal("queue order or cap differs")
			}
			reference.StateDB.Finalise(gevm.GetRules())
			// Compare queue account, excluding unrelated genesis predeploys.
			actualPre := map[string]bridge.PreAccount{address.Hex(): {Balance: db.GetBalance(address), Nonce: db.GetNonce(address), Code: db.GetCode(address), Storage: db.StorageSnapshot(address)}}
			actualState, err := bridge.MakePreState(actualPre)
			if err != nil {
				t.Fatal(err)
			}
			if actualState.StateDB.IntermediateRoot(gevm.GetRules()) != reference.StateDB.IntermediateRoot(gevm.GetRules()) {
				t.Fatal("independent queue state differs")
			}
			actualState.Close()
		}
		reference.Close()
	}
}

func TestPrivatePQRequestsRequiredCodeAndAtomicWithdrawalRollback(t *testing.T) {
	for _, address := range types.PQGenesisRequestAddresses() {
		for _, badCode := range [][]byte{nil, {0x5f, 0x5f, 0xfd}} {
			cfg, db, h := pqGenesisRequestsFixture(t)
			db.SetCode(address, badCode)
			before := db.GetRoot()
			recipient := types.Address{19: 0xee}
			_, err := FinalizeBlockExecution(cfg, nil, db, h, []*types.Withdrawal{{Address: recipient, Amount: 42}}, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "request type") {
				t.Fatal("missing/failing queue accepted", err)
			}
			if db.GetRoot() != before || db.GetBalance(recipient).Sign() != 0 {
				t.Fatal("failed finalization retained withdrawals or earlier queues")
			}
		}
	}
}

func TestPrivatePQOwnershipUnavailableRestoresOrdinaryTransactionAndGas(t *testing.T) {
	cfg, db, h := pqGenesisRequestsFixture(t)
	key, err := gethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
	address := types.PQGenesisRequestAddresses()[0]
	input := make([]byte, 96+2404)
	input[0] = 1
	db.AddBalance(from, big.NewInt(1000000000))
	unsigned := gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Gas: 2000000, GasFeeCap: big.NewInt(2), GasTipCap: big.NewInt(1), To: (*common.Address)(&address), Value: big.NewInt(1), Data: input})
	signed, err := gethtypes.SignTx(unsigned, gethtypes.LatestSignerForChainID(cfg.ChainID), key)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := types.DecodeBlockTransaction(wire)
	if err != nil {
		t.Fatal(err)
	}
	gp := new(gaspool.GasPool).AddGas(h.GasLimit)
	before, budget := db.GetRoot(), *gp
	receipt, _, err := ApplyTransaction(cfg, db, h, tx, gp)
	if !errors.Is(err, pq8288.ErrUnavailable) || receipt != nil {
		t.Fatal("local verifier failure became a receipt/validity result", err)
	}
	if db.GetRoot() != before || *gp != budget {
		t.Fatal("local failure retained fee/nonce/state/gas")
	}
}

func TestPrivatePQQueueFeesInhibitorAndOutstandingCapacity(t *testing.T) {
	for role, address := range types.PQGenesisRequestAddresses() {
		cfg, db, h := pqGenesisRequestsFixture(t)
		caller := types.Address{19: 0x31}
		db.AddBalance(caller, big.NewInt(1000))
		for _, excess := range []struct{ value, fee int64 }{{0, 1}, {17, 2}, {34, 7}} {
			db.SetState(address, types.Hash{}, types.BytesToHash(big.NewInt(excess.value).Bytes()))
			output, err := callBuilderContract(t, db, cfg, h, caller, address, nil, new(big.Int))
			if err != nil || new(big.Int).SetBytes(output).Int64() != excess.fee {
				t.Fatal("incorrect persisted-excess fee", role, excess, err)
			}
		}
		db.SetState(address, types.Hash{}, types.Hash{})
		if _, err := callBuilderContract(t, db, cfg, h, types.SystemAddress, address, []byte{1}, new(big.Int)); err != nil {
			t.Fatal(err)
		}
		if _, err := callBuilderContract(t, db, cfg, h, caller, address, nil, new(big.Int)); err == nil {
			t.Fatal("inhibitor allowed getter")
		}
		if _, err := callBuilderContract(t, db, cfg, h, types.SystemAddress, address, nil, new(big.Int)); err != nil {
			t.Fatal(err)
		}
		output, err := callBuilderContract(t, db, cfg, h, caller, address, nil, new(big.Int))
		if err != nil || new(big.Int).SetBytes(output).Int64() != 1 {
			t.Fatal("queue not re-enabled", err)
		}
		db.SetState(address, types.BytesToHash([]byte{3}), types.BytesToHash(big.NewInt(4096).Bytes()))
		input := make([]byte, [3]int{96, 64, 32}[role]+2404)
		input[0] = 1
		before := db.GetRoot()
		_, err = callBuilderContract(t, db, cfg, h, caller, address, input, big.NewInt(1))
		if err == nil || errors.Is(err, pq8288.ErrUnavailable) || db.GetRoot() != before {
			t.Fatal("full queue started verifier or retained state", err)
		}
	}
}
