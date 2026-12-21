package execution

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/framewallet"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

func dependencyWalletFixture(t *testing.T, primary, recovery types.Hash) (*state.MemoryStateDB, *config.ChainConfig, *types.Header, types.Address) {
	t.Helper()
	_, db, cfg, header := proofFixture12714(t)
	z := uint64(0)
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.EIP8250Time, cfg.EIP7906Time = &z, &z
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &z, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex)}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	sender := types.Address{18: 0x81, 19: 1}
	db.AddBalance(sender, big.NewInt(1_000_000_000_000))
	db.SetCode(sender, framewallet.DependencyRuntime8288())
	db.SetState(sender, types.Hash{}, primary)
	db.SetState(sender, types.Hash{31: 1}, recovery)
	db.SetNonce(sender, 1)
	return db, cfg, header, sender
}

func dependencyWalletTx(cfg *config.ChainConfig, sender types.Address, frames []types.Frame8141) *types.Transaction {
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{
		ChainID: cfg.ChainID, Sender: sender, NonceSeq: 1,
		Fees:   types.FrameFeeBudget{MaxFee: big.NewInt(1_000_000), MaxPriorityFeePerGas: big.NewInt(1)},
		Frames: frames,
	})
	cfg.BindProofTransaction(tx, 1000)
	return tx
}

func walletDependency(key, message types.Hash) types.Frame8141 {
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: message, VerificationKeyHash: key}
	return types.Frame8141{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}
}

func walletVerify() types.Frame8141 {
	return types.Frame8141{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 150_000}}
}

// Fault-controlled crypto isolates EVM authorization, never native soundness.
// The tagged native companion signs the actual containing transaction instead.
func walletTestCoverage(t *testing.T, cfg *config.ChainConfig, tx *types.Transaction) *dependency8288.Verified {
	t.Helper()
	frame := tx.Inner().(*types.FrameTx8141)
	deps, err := frame.DependenciesDraft8288()
	if err != nil {
		t.Fatal(err)
	}
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	proofs := make([][]byte, len(deps))
	for i := range proofs {
		proofs[i] = make([]byte, 7740)
	}
	raw, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Dependencies: deps, DirectProofs: proofs})
	if err != nil {
		t.Fatal(err)
	}
	verified, err := dependency8288.VerifyWrapper(t.Context(), raw, cfg.FrameExtensions(1000), nil, dependencyReceiptBackend{})
	if err != nil {
		t.Fatal(err)
	}
	return verified.Coverage()
}

func TestDependencyWalletStoredKeyRawZeroMessageAndAllFrameScan(t *testing.T) {
	primary, recovery := types.Hash{0: 0x41, 31: 9}, types.Hash{0: 0x42, 31: 10}
	for _, test := range []struct {
		name   string
		frames []types.Frame8141
		accept bool
	}{
		{"primary", []types.Frame8141{walletDependency(primary, types.Hash{}), walletVerify()}, true},
		{"recovery", []types.Frame8141{walletDependency(recovery, types.Hash{}), walletVerify()}, true},
		{"later-frame", []types.Frame8141{walletVerify(), walletDependency(primary, types.Hash{})}, true},
		{"unrelated-first", []types.Frame8141{walletDependency(types.Hash{31: 1}, types.Hash{}), walletVerify(), walletDependency(primary, types.Hash{})}, true},
		{"explicit-message", []types.Frame8141{walletDependency(primary, types.Hash{31: 2}), walletVerify()}, false},
		{"wrong-full-key", []types.Frame8141{walletDependency(types.Hash{0: 0x41, 31: 11}, types.Hash{}), walletVerify()}, false},
		{"wrong-seed-half", []types.Frame8141{walletDependency(types.Hash{0: 0x40, 31: 9}, types.Hash{}), walletVerify()}, false},
		{"zero-recovery", []types.Frame8141{walletDependency(types.Hash{}, types.Hash{}), walletVerify()}, false},
		{"no-declaration", []types.Frame8141{walletVerify()}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, cfg, header, sender := dependencyWalletFixture(t, primary, recovery)
			if test.name == "zero-recovery" {
				db.SetState(sender, types.Hash{31: 1}, types.Hash{})
			}
			tx := dependencyWalletTx(cfg, sender, test.frames)
			coverage := walletTestCoverage(t, cfg, tx)
			root, balance := db.GetRoot(), new(big.Int).Set(db.GetBalance(sender))
			gp := new(gaspool.GasPool).AddGas(header.GasLimit)
			receipt, _, err := applyTransactionInternal(cfg, nil, db, header, tx, gp, nil, nil, vm.Config{Dependency8288Verified: coverage})
			if test.accept {
				if err != nil || receipt.Status != 1 || db.GetNonce(sender) != 2 || db.GetBalance(sender).Cmp(balance) >= 0 {
					t.Fatal("valid stored-key declaration refused", receipt, err)
				}
			} else if err == nil || receipt != nil || db.GetRoot() != root || db.GetBalance(sender).Cmp(balance) != 0 || db.GetNonce(sender) != 1 || gp.Gas() != header.GasLimit {
				t.Fatal("invalid wallet authority accepted or mutated state", receipt, err)
			}
			if !bytes.Equal(db.GetCode(sender), framewallet.DependencyRuntime8288()) {
				t.Fatal("immutable wallet changed")
			}
		})
	}
}

func TestDependencyWalletAuthenticatedRotationAndUnsignedSelfCallRefusal(t *testing.T) {
	primary, next := types.Hash{31: 21}, types.Hash{31: 22}
	for _, authenticated := range []bool{false, true} {
		db, cfg, header, sender := dependencyWalletFixture(t, primary, types.Hash{})
		data, err := framewallet.RotatePrimary(next)
		if err != nil {
			t.Fatal(err)
		}
		frames := []types.Frame8141{walletVerify(), {Mode: types.ModeSender, Data: data, Limits: types.FrameGasLimits{Execution: 30_000, State: 100_000}}}
		if authenticated {
			frames = append([]types.Frame8141{walletDependency(primary, types.Hash{})}, frames...)
		}
		tx := dependencyWalletTx(cfg, sender, frames)
		root := db.GetRoot()
		receipt, _, err := applyTransactionInternal(cfg, nil, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit), nil, nil, vm.Config{Dependency8288Verified: walletTestCoverage(t, cfg, tx)})
		if authenticated {
			if err != nil || receipt.FrameResults8141[len(frames)-1].Status != 1 || db.GetState(sender, types.Hash{}) != next {
				t.Fatal("authorized rotation failed", receipt, err)
			}
		} else if err == nil || db.GetRoot() != root || db.GetState(sender, types.Hash{}) != primary {
			t.Fatal("unsigned self-call changed authority", err)
		}
	}
}
