package execution

import (
	"context"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

// Fault-controlled coverage isolates gas/receipt and transaction-byte binding.
// Native real-signature coverage is exercised by the mandatory native campaign.
type dependencyReceiptBackend struct{}

func (dependencyReceiptBackend) Verify(context.Context, []byte, []dependency8288.Claim) error {
	return nil
}
func (dependencyReceiptBackend) VerifyHeader(context.Context, []byte, types.Hash) error { return nil }
func (dependencyReceiptBackend) VerifyDirect(context.Context, dependency8288.Claim, []byte) error {
	return nil
}
func (dependencyReceiptBackend) Prove(context.Context, []dependency8288.Artifact, []dependency8288.Signature, []dependency8288.Claim) (dependency8288.Artifact, error) {
	return dependency8288.Artifact{}, dependency8288.ErrUnavailable
}

func TestDependency8288ProcessorReceiptAndUnauthenticatedRefusal(t *testing.T) {
	_, db, cfg, h := proofFixture12714(t)
	z := uint64(0)
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.EIP8250Time, cfg.EIP7906Time = &z, &z
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &z, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex)}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	sender := types.Address{18: 0x81, 19: 1}
	db.AddBalance(sender, big.NewInt(100000000))
	db.SetCode(sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
	db.SetNonce(sender, 1)
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash{31: 1}, VerificationKeyHash: types.Hash{31: 2}}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: sender, NonceSeq: 1, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}})
	cfg.BindProofTransaction(tx, h.Time)
	wire, _ := tx.EncodeRLP()
	raw, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Dependencies: []types.FrameDependency8288{dep}, DirectProofs: [][]byte{make([]byte, 7740)}})
	if err != nil {
		t.Fatal(err)
	}
	verified, err := dependency8288.VerifyWrapper(t.Context(), raw, cfg.FrameExtensions(h.Time), nil, dependencyReceiptBackend{})
	if err != nil {
		t.Fatal(err)
	}
	root := db.GetRoot()
	gp := new(gaspool.GasPool).AddGas(h.GasLimit)
	if receipt, _, err := ApplyTransaction(cfg, db, h, tx, gp); err == nil || receipt != nil || db.GetRoot() != root || gp.Gas() != h.GasLimit {
		t.Fatal("unverified mode5 mutated state or reservations", err)
	}
	balance := new(big.Int).Set(db.GetBalance(sender))
	receipt, used, err := applyTransactionInternal(cfg, nil, db, h, tx, gp, nil, nil, vm.Config{Dependency8288Verified: verified.Coverage()})
	if err != nil {
		t.Fatal(err)
	}
	if len(receipt.FrameResults8141) != 2 || receipt.FrameResults8141[0].Status != types.ReceiptStatusSuccessful || receipt.FrameResults8141[0].GasUsed.Execution != 3000 || receipt.FrameResults8141[0].GasUsed.State != 0 || len(receipt.FrameResults8141[0].Logs) != 0 {
		t.Fatal("declaration receipt differs", receipt.FrameResults8141)
	}
	budget, _ := tx.Inner().(*types.FrameTx8141).GasBudget()
	if used < budget.Intrinsic+3000 || used < budget.CalldataFloor || receipt.GasUsed != used || receipt.TxHash != tx.Hash() {
		t.Fatal("gas/identity settlement differs", used, budget)
	}
	if new(big.Int).Sub(balance, db.GetBalance(sender)).Cmp(new(big.Int).Mul(new(big.Int).SetUint64(used), receipt.EffectiveGasPrice)) != 0 || db.GetNonce(sender) != 2 {
		t.Fatal("payer/nonce settlement differs")
	}
	mutated := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: sender, NonceSeq: 2, Frames: tx.Inner().(*types.FrameTx8141).Frames})
	if verified.Coverage().AuthorizesFrame(mutated.Inner().(*types.FrameTx8141)) {
		t.Fatal("unrelated transaction authorized by shared dependencies")
	}
}
