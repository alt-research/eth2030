//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	bridge "github.com/eth2030/eth2030/geth"
	"github.com/ethereum/go-ethereum/common"
	gethcore "github.com/ethereum/go-ethereum/core"
	gethvm "github.com/ethereum/go-ethereum/core/vm"
	"github.com/holiman/uint256"
	leanpq "leanvm.org/go"
)

// Independent Geth interpreter, using the SDK's own XMSS API as its genuine
// verification oracle. The production interpreter uses the disposable worker.
type independentXMSS struct{}

func (independentXMSS) Name() string { return "private-pq-xmss-test-oracle" }

func (independentXMSS) RequiredGas([]byte) uint64 { return 13300 }
func (independentXMSS) Run(input []byte) ([]byte, error) {
	output := make([]byte, 32)
	if len(input) != 2468 {
		return output, nil
	}
	var key, message [32]byte
	var signature leanpq.XmssSignature
	copy(key[:], input[:32])
	copy(message[:], input[32:64])
	copy(signature[:], input[64:])
	if err := leanpq.XmssVerify(key, message, signature); err != nil {
		return nil, err
	}
	output[31] = 1
	return output, nil
}

func TestPrivatePQGenesisGenuineRequestOwnershipAndIndependentEVM(t *testing.T) {
	runner := realXMSSOwnershipRunner(t)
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
	key, err := leanpq.GenerateXmssSecretKey()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	public, err := key.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	addresses := types.PQGenesisRequestAddresses()
	for role, address := range addresses {
		t.Run([]string{"validator", "builder", "exit"}[role], func(t *testing.T) {
			db := state.NewMemoryStateDB()
			eips.ApplyBuilderRequestGenesis(db)
			pqrequests.ApplyPQGenesisRequests(db)
			sender := types.Address{0: 0x93, 19: 1}
			db.AddBalance(sender, big.NewInt(1000000000))
			size := [3]int{96, 64, 32}[role]
			record := make([]byte, size)
			copy(record, public[:])
			if size >= 64 {
				record[32] = 1
				record[63] = 0x53
			}
			if size >= 96 {
				record[64] = 0x83
				record[95] = 0x61
			}
			message, err := pqrequests.PQGenesisOwnershipMessage(cfg.ChainID, address, record)
			if err != nil {
				t.Fatal(err)
			}
			// Distinct unused leaves sign distinct roles; never reuse a leaf.
			signature, err := key.Sign([32]byte(message), uint32(20+role))
			if err != nil {
				t.Fatal(err)
			}
			input := append(bytes.Clone(record), signature[:]...)
			h := &types.Header{Number: big.NewInt(1), Time: 12, GasLimit: 30000000, BaseFee: big.NewInt(1), Difficulty: new(big.Int)}
			call := func(c *config.ChainConfig, to types.Address, data []byte, value *big.Int) ([]byte, error) {
				db.FinalizePreState()
				evm := vm.NewEVMWithState(vm.BlockContext{BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee}, vm.TxContext{Origin: sender, GasPrice: new(big.Int)}, vm.Config{PQ8288Runner: runner}, db)
				if _, err := execution.ConfigureBlockEVM(c, h, evm); err != nil {
					t.Fatal(err)
				}
				out, _, err := evm.Call(sender, to, data, 30000000, value)
				if evm.LocalFailure() != nil {
					return nil, evm.LocalFailure()
				}
				return out, err
			}
			fee, err := call(&cfg, address, nil, new(big.Int))
			if err != nil || new(big.Int).SetBytes(fee).Cmp(big.NewInt(1)) != 0 {
				t.Fatal("initial fee", err)
			}
			badChain := cfg
			badChain.ChainID = big.NewInt(1338)
			corrupt := bytes.Clone(input)
			corrupt[len(corrupt)-1] ^= 1
			wrongKey := bytes.Clone(input)
			wrongKey[0] ^= 1
			controls := []struct {
				name    string
				cfg     *config.ChainConfig
				address types.Address
				input   []byte
				value   int64
			}{
				{"chain binding", &badChain, address, input, 1},
				{"wrong key", &cfg, address, wrongKey, 1},
				{"signature corruption", &cfg, address, corrupt, 1},
				{"fee", &cfg, address, input, 0},
				{"short input", &cfg, address, input[:len(input)-1], 1},
				{"fee getter value", &cfg, address, nil, 1},
			}
			if size >= 64 {
				bad := bytes.Clone(input)
				bad[63] ^= 1
				controls = append(controls, struct {
					name    string
					cfg     *config.ChainConfig
					address types.Address
					input   []byte
					value   int64
				}{"credentials binding", &cfg, address, bad, 1})
			}
			if size >= 96 {
				bad := bytes.Clone(input)
				bad[95] ^= 1
				controls = append(controls, struct {
					name    string
					cfg     *config.ChainConfig
					address types.Address
					input   []byte
					value   int64
				}{"VRF binding", &cfg, address, bad, 1})
			}
			for _, control := range controls {
				t.Run(control.name, func(t *testing.T) {
					before := db.GetRoot()
					if _, err := call(control.cfg, control.address, control.input, big.NewInt(control.value)); err == nil || errors.Is(err, pq8288.ErrUnavailable) {
						t.Fatal("expected completed ownership/admission rejection", err)
					}
					if db.GetRoot() != before {
						t.Fatal("rejected admission retained queue/balance/state")
					}
				})
			}
			// Put another role's domain into a syntactically valid signature input.
			foreignAddress := addresses[(role+1)%3]
			foreignRecord := make([]byte, [3]int{96, 64, 32}[(role+1)%3])
			copy(foreignRecord, record)
			foreignMessage, err := pqrequests.PQGenesisOwnershipMessage(cfg.ChainID, foreignAddress, foreignRecord)
			if err != nil {
				t.Fatal(err)
			}
			if err := runner.VerifyXMSS(context.Background(), public, [32]byte(foreignMessage), signature[:]); !errors.Is(err, pq8288.ErrRejected) {
				t.Fatal("role binding", err)
			}
			pre := make(map[string]bridge.PreAccount)
			for _, a := range []types.Address{sender, address} {
				pre[a.Hex()] = bridge.PreAccount{Balance: db.GetBalance(a), Nonce: db.GetNonce(a), Code: db.GetCode(a), Storage: db.StorageSnapshot(a)}
			}
			reference, err := bridge.MakePreState(pre)
			if err != nil {
				t.Fatal(err)
			}
			defer reference.Close()
			gc := bridge.AmsterdamFixtureConfig()
			gc.ChainID = cfg.ChainID
			random := common.Hash{}
			gevm := gethvm.NewEVM(gethvm.BlockContext{CanTransfer: gethcore.CanTransfer, Transfer: gethcore.Transfer, BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee, Difficulty: new(big.Int), Random: &random, CostPerStateByte: 1530}, reference.StateDB, gc, gethvm.Config{})
			precompiles := gethvm.ActivePrecompiledContracts(gevm.GetRules())
			precompiles[common.Address(types.PQGenesisXMSSVerifierAddress())] = independentXMSS{}
			gevm.SetPrecompiles(precompiles)
			reference.StateDB.Prepare(gevm.GetRules(), common.Address(sender), common.Address{}, nil, gethvm.ActivePrecompiles(gevm.GetRules()), nil)
			gevm.SetTxContext(gethvm.TxContext{Origin: common.Address(sender), GasPrice: new(uint256.Int)})
			if _, _, err := gevm.Call(common.Address(sender), common.Address(address), input, gethvm.NewGasBudget(30000000, 16*64*1530), uint256.NewInt(1)); err != nil {
				t.Fatal("independent genuine admission", err)
			}
			if _, err := call(&cfg, address, input, big.NewInt(1)); err != nil {
				t.Fatal("production genuine admission", err)
			}
			reference.StateDB.Finalise(gevm.GetRules())
			actual := make(map[string]bridge.PreAccount)
			for _, a := range []types.Address{sender, address} {
				actual[a.Hex()] = bridge.PreAccount{Balance: db.GetBalance(a), Nonce: db.GetNonce(a), Code: db.GetCode(a), Storage: db.StorageSnapshot(a)}
			}
			actualState, err := bridge.MakePreState(actual)
			if err != nil {
				t.Fatal(err)
			}
			defer actualState.Close()
			if actualState.StateDB.IntermediateRoot(gevm.GetRules()) != reference.StateDB.IntermediateRoot(gevm.GetRules()) {
				t.Fatal("production admission state differs from independent EVM")
			}
			requests, err := execution.ProcessRequests(&cfg, db, h)
			if err != nil {
				t.Fatal(err)
			}
			if len(requests) != 1 || requests[0].Type != byte(role+7) || !bytes.Equal(requests[0].Data, record) {
				t.Fatal("incorrect native request type/bytes")
			}
			if db.GetState(address, types.BytesToHash([]byte{2})) != (types.Hash{}) || db.GetState(address, types.BytesToHash([]byte{3})) != (types.Hash{}) {
				t.Fatal("queue pointers not reset")
			}
		})
	}
}
