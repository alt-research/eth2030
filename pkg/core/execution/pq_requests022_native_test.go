//go:build dependency8288_native

package execution

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	bridge "github.com/eth2030/eth2030/geth"
	"github.com/ethereum/go-ethereum/common"
	gethcore "github.com/ethereum/go-ethereum/core"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethvm "github.com/ethereum/go-ethereum/core/vm"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

// Real fixed PUBLIC fixture keys only. This executes ordinary transaction
// admission, real disposable SDK verification and protocol request drainage.
// This component test never creates a persistent devnet and never skips.
func TestNativePQ022PreregistrationAndExitThroughFullTransactionAndDrain(t *testing.T) {
	binary, directory := os.Getenv("DEPENDENCY8288_WORKER"), os.Getenv("DEPENDENCY8288_FIXTURES")
	if binary == "" || directory == "" {
		t.Fatal("mandatory native request qualification inputs missing")
	}
	var fixtures []struct {
		Role    uint8
		ChainID uint64
		Address [20]byte
		Record  []byte
		XMSS    struct {
			Key, Message [32]byte
			Signature    []byte
			ExpectedLeaf *uint32
		}
	}
	raw, err := os.ReadFile(filepath.Join(directory, "pq-requests022.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixtures); err != nil || len(fixtures) != 3 {
		t.Fatal("native request fixtures", err)
	}
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(executable)
	runner, err := dependency8288.NewRunner(binary, hex.EncodeToString(digest[:]), [32]byte(types.HexToHash(dependency8288.VerificationKeyHex)), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	for role, fixture := range fixtures {
		t.Run([]string{"validator-preregistration", "builder-preregistration", "voluntary-exit"}[role], func(t *testing.T) {
			cfg, db, h := pqGenesisRequestsFixture(t)
			zero := uint64(0)
			cfg.PQ8288 = nil
			cfg.EIP8250Time, cfg.EIP7906Time = &zero, &zero
			cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &zero, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex), Requests: config.PQRequestsNativeProfile}
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			pqrequests.ApplyNativePQGenesisRequests(db)
			address := types.PQGenesisRequestAddresses()[role]
			if fixture.Role != uint8(role) || fixture.ChainID != cfg.ChainID.Uint64() || fixture.Address != [20]byte(address) || len(fixture.Record) != [3]int{96, 64, 32}[role] || len(fixture.XMSS.Signature) != 1556 || !bytes.Equal(fixture.Record[:32], fixture.XMSS.Key[:]) || fixture.XMSS.ExpectedLeaf == nil || *fixture.XMSS.ExpectedLeaf != uint32(321+role) {
				t.Fatal("native fixture binding differs")
			}
			message, err := pqrequests.NativePQGenesisOwnershipMessage(cfg.ChainID, address, fixture.Record)
			if err != nil || message != types.Hash(fixture.XMSS.Message) {
				t.Fatal("independent Rust/Go domain derivation differs", err)
			}
			if err := runner.VerifyXMSS(t.Context(), fixture.XMSS.Key, fixture.XMSS.Message, fixture.XMSS.Signature); err != nil {
				t.Fatal("real native signature", err)
			}
			key, err := gethcrypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			caller := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
			db.AddBalance(caller, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
			input := append(append([]byte{}, fixture.Record...), fixture.XMSS.Signature...)
			send := func(input []byte, verifier *dependency8288.Runner) (*types.Receipt, error) {
				t.Helper()
				unsigned := gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Nonce: db.GetNonce(caller), Gas: 3_000_000, GasFeeCap: big.NewInt(2), GasTipCap: big.NewInt(1), To: (*common.Address)(&address), Value: big.NewInt(1), Data: input})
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
				// Match the production processor's per-transaction log context.
				db.SetTxContext(tx.Hash(), 0)
				gp := new(gaspool.GasPool).AddGas(h.GasLimit)
				before, budget := db.GetRoot(), *gp
				receipt, _, err := ApplyTransactionWithVMConfig(cfg, nil, db, h, tx, gp, vm.Config{Context: t.Context(), Dependency8288Runner: verifier})
				if errors.Is(err, dependency8288.ErrUnavailable) && (receipt != nil || db.GetRoot() != before || *gp != budget) {
					t.Fatal("native outage retained receipt/state/gas")
				}
				return receipt, err
			}
			// An unavailable verifier is a local failure, not a failed receipt.
			if receipt, err := send(input, nil); !errors.Is(err, dependency8288.ErrUnavailable) || receipt != nil {
				t.Fatal("native outage changed validity", receipt, err)
			}
			mutations := []struct {
				name string
				edit func([]byte) []byte
			}{
				{"key", func(b []byte) []byte { b[0] ^= 1; return b }},
				{"carried-leaf", func(b []byte) []byte { b[len(fixture.Record)] ^= 1; return b }},
				{"signature", func(b []byte) []byte { b[len(b)-1] ^= 1; return b }},
				{"legacy-width", func(b []byte) []byte { return append(b[:len(fixture.Record)], make([]byte, 2404)...) }},
			}
			if role != 2 {
				mutations = append(mutations, struct {
					name string
					edit func([]byte) []byte
				}{"withdrawal-credentials", func(b []byte) []byte { b[32] ^= 1; return b }})
			}
			if role == 0 {
				mutations = append(mutations, struct {
					name string
					edit func([]byte) []byte
				}{"vrf-root", func(b []byte) []byte { b[64] ^= 1; return b }})
			}
			for _, mutation := range mutations {
				before := db.GetState(address, types.BytesToHash([]byte{3}))
				receipt, err := send(mutation.edit(append([]byte{}, input...)), runner)
				if err != nil || receipt == nil || receipt.Status != types.ReceiptStatusFailed || len(receipt.Logs) != 0 || db.GetState(address, types.BytesToHash([]byte{3})) != before {
					t.Fatal("invalid native ownership admitted or polluted queue", mutation.name, err)
				}
			}
			// Keep the valid record width and key while using another role's signature.
			foreign := append(append([]byte{}, fixture.Record...), fixtures[(role+1)%3].XMSS.Signature...)
			if receipt, err := send(foreign, runner); err != nil || receipt == nil || receipt.Status != types.ReceiptStatusFailed || len(receipt.Logs) != 0 {
				t.Fatal("cross-role native signature admitted", err)
			}
			originalChain := cfg.ChainID
			cfg.ChainID = big.NewInt(1338)
			receipt, err := send(input, runner)
			cfg.ChainID = originalChain
			if err != nil || receipt == nil || receipt.Status != types.ReceiptStatusFailed || len(receipt.Logs) != 0 {
				t.Fatal("cross-chain native signature admitted", err)
			}
			compareReference := independentNativeRequestAdmission(t, db, cfg, h, caller, address, input, runner)
			receipt, err = send(input, runner)
			if err != nil || receipt == nil || receipt.Status != types.ReceiptStatusSuccessful || len(receipt.Logs) != 2 {
				t.Fatal("real native request failed", receipt, err)
			}
			if receipt.Logs[0].Address != vm.SystemAddress || receipt.Logs[1].Address != address {
				t.Fatal("EIP-7708 transfer log must precede contract request log")
			}
			compareReference()
			var requestLog, transferLog bool
			for _, log := range receipt.Logs {
				if log.Address == address && len(log.Topics) == 0 && bytes.Equal(log.Data, fixture.Record) && !requestLog {
					requestLog = true
				} else if log.Address == vm.SystemAddress && len(log.Topics) == 3 && log.Topics[0] == vm.TransferEventTopic && log.Topics[1] == types.BytesToHash(caller[:]) && log.Topics[2] == types.BytesToHash(address[:]) && len(log.Data) == 32 && new(big.Int).SetBytes(log.Data).Cmp(big.NewInt(1)) == 0 && !transferLog {
					transferLog = true
				} else {
					t.Fatal("unexpected native request/ETH transfer log", log)
				}
			}
			if !requestLog || !transferLog {
				t.Fatal("native request or EIP-7708 fee-value transfer log missing")
			}
			requests, err := FinalizeBlockExecution(cfg, nil, db, h, nil, nil, nil, EVMOverrides{Context: t.Context(), Dependency8288Runner: runner})
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, request := range requests {
				if request.Type == byte(7+role) {
					if found || !bytes.Equal(request.Data, fixture.Record) {
						t.Fatal("native request record changed or duplicated")
					}
					found = true
				}
			}
			if !found {
				t.Fatal("native request not drained")
			}
			second, err := FinalizeBlockExecution(cfg, nil, db, h, nil, nil, nil, EVMOverrides{Context: t.Context(), Dependency8288Runner: runner})
			if err != nil {
				t.Fatal(err)
			}
			for _, request := range second {
				if request.Type == byte(7+role) {
					t.Fatal("drained native request replayed")
				}
			}
			// Exercise the latest Frame dispatcher too; a correct EOA path
			// alone would not detect a dropped native runner in Frame plumbing.
			frameCaller := types.Address{18: 0x81, 19: byte(0xd0 + role)}
			db.AddBalance(frameCaller, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
			db.SetNonce(frameCaller, 1)
			db.SetCode(frameCaller, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
			frame := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: frameCaller, NonceSeq: 1, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{
				{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}},
				{Mode: types.ModeSender, Target: &address, Value: big.NewInt(1), Data: input, Limits: types.FrameGasLimits{Execution: 300000, State: 1000000}},
			}})
			cfg.BindProofTransaction(frame, h.Time)
			db.SetTxContext(frame.Hash(), 0)
			frameReceipt, _, err := ApplyTransactionWithVMConfig(cfg, nil, db, h, frame, new(gaspool.GasPool).AddGas(h.GasLimit), vm.Config{Context: t.Context(), Dependency8288Runner: runner})
			if err != nil || frameReceipt == nil || frameReceipt.Status != types.ReceiptStatusSuccessful || frameReceipt.Type != frame.Type() || len(frameReceipt.Logs) != 2 {
				t.Fatal("native Frame request admission failed", err, frameReceipt)
			}
			if !bytes.Equal(frameReceipt.Logs[1].Data, fixture.Record) || frameReceipt.Logs[1].Address != address || frameReceipt.Logs[0].Topics[1] != types.BytesToHash(frameCaller[:]) {
				t.Fatal("native Frame request/log identity changed")
			}
			frameRequests, err := FinalizeBlockExecution(cfg, nil, db, h, nil, nil, nil, EVMOverrides{Context: t.Context(), Dependency8288Runner: runner})
			if err != nil {
				t.Fatal(err)
			}
			found = false
			for _, request := range frameRequests {
				if request.Type == byte(7+role) {
					if found || !bytes.Equal(request.Data, fixture.Record) {
						t.Fatal("Frame request drain changed")
					}
					found = true
				}
			}
			if !found {
				t.Fatal("native Frame request missing from drain")
			}
		})
	}
}

// The interpreter/state oracle is independent Geth. Its custom precompile uses
// the actual pinned disposable SDK verifier, never a signature-success stub.
type independentNativeRequestVerifier struct{ runner *dependency8288.Runner }

func (independentNativeRequestVerifier) Name() string              { return "real-sdk022-request-test-oracle" }
func (independentNativeRequestVerifier) RequiredGas([]byte) uint64 { return vm.PQRequestXMSSGas }
func (v independentNativeRequestVerifier) Run(input []byte) ([]byte, error) {
	output := make([]byte, 32)
	if len(input) != 64+dependency8288.XMSSSignatureBytes {
		return output, nil
	}
	var key, message [32]byte
	copy(key[:], input[:32])
	copy(message[:], input[32:64])
	err := v.runner.VerifyXMSS(context.Background(), key, message, input[64:])
	if errors.Is(err, dependency8288.ErrRejected) {
		return output, nil
	}
	if err != nil {
		return nil, err
	}
	output[31] = 1
	return output, nil
}

func independentNativeRequestAdmission(t *testing.T, db *state.MemoryStateDB, cfg *config.ChainConfig, h *types.Header, caller, address types.Address, input []byte, runner *dependency8288.Runner) func() {
	t.Helper()
	pre := make(map[string]bridge.PreAccount)
	for _, account := range []types.Address{caller, address} {
		pre[account.Hex()] = bridge.PreAccount{Balance: db.GetBalance(account), Nonce: db.GetNonce(account), Code: db.GetCode(account), Storage: db.StorageSnapshot(account)}
	}
	reference, err := bridge.MakePreState(pre)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reference.Close)
	gc := bridge.AmsterdamFixtureConfig()
	gc.ChainID = cfg.ChainID
	random := common.Hash{}
	gevm := gethvm.NewEVM(gethvm.BlockContext{CanTransfer: gethcore.CanTransfer, Transfer: gethcore.Transfer, BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee, Difficulty: new(big.Int), Random: &random, CostPerStateByte: 1530}, reference.StateDB, gc, gethvm.Config{})
	precompiles := gethvm.ActivePrecompiledContracts(gevm.GetRules())
	precompiles[common.Address(types.PQGenesisXMSSVerifierAddress())] = independentNativeRequestVerifier{runner: runner}
	gevm.SetPrecompiles(precompiles)
	reference.StateDB.Prepare(gevm.GetRules(), common.Address(caller), common.Address{}, nil, gethvm.ActivePrecompiles(gevm.GetRules()), nil)
	gevm.SetTxContext(gethvm.TxContext{Origin: common.Address(caller), GasPrice: new(uint256.Int)})
	if _, _, err := gevm.Call(common.Address(caller), common.Address(address), input, gethvm.NewGasBudget(30000000, 16*64*1530), uint256.NewInt(1)); err != nil {
		t.Fatal("independent native SDK admission", err)
	}
	reference.StateDB.Finalise(gevm.GetRules())
	reference.StateDB.IntermediateRoot(gevm.GetRules())
	return func() {
		t.Helper()
		if db.GetBalance(address).Cmp(reference.StateDB.GetBalance(common.Address(address)).ToBig()) != 0 || db.GetNonce(address) != reference.StateDB.GetNonce(common.Address(address)) || !bytes.Equal(db.GetCode(address), reference.StateDB.GetCode(common.Address(address))) {
			t.Fatal("native request account differs from independent interpreter")
		}
		// Isolate the request account: the native path also settles ordinary
		// outer-transaction fees/nonce, whereas the oracle above is a raw call.
		actual, err := bridge.MakePreState(map[string]bridge.PreAccount{address.Hex(): {Balance: db.GetBalance(address), Nonce: db.GetNonce(address), Code: db.GetCode(address), Storage: db.StorageSnapshot(address)}})
		if err != nil {
			t.Fatal(err)
		}
		defer actual.Close()
		actual.StateDB.IntermediateRoot(gevm.GetRules())
		if actual.StateDB.GetStorageRoot(common.Address(address)) != reference.StateDB.GetStorageRoot(common.Address(address)) {
			t.Fatal("native request queue storage root differs from independent Geth")
		}
	}
}
