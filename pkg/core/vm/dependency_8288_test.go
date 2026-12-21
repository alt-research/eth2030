package vm

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func TestDependency8288ExecutionHasNoAccountOrStateEffects(t *testing.T) {
	dep := types.FrameDependency8288{Scheme: types.LeanSPHINCSScheme8288, VerificationKeyHash: types.Hash{31: 1}}
	p, err := (&types.FrameProof12714{ChainID: big.NewInt(1337), Sender: types.Address{19: 1}, Frames: []types.Frame8141{{Mode: types.ModeDependency8288, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}}}).WithProofClaimsRevision(types.LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	f := types.NewFrameTransactionClaims(p).Inner().(*types.FrameTx8141)
	ext := types.FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: types.LatestProofClaimsRevision, Dependency8288: true}
	if err = f.ValidateWithExtensions(ext); err != nil {
		t.Fatal(err)
	}
	db := state.NewMemoryStateDB()
	tracker := new(mockBALTracker)
	evm := NewEVMWithState(BlockContext{}, TxContext{}, Config{}, db)
	evm.SetBALTracker(tracker, 0)
	evm.SetForkRules(ForkRules{IsDependency8288: true})
	ctx := evm.SetFrameTransaction(f, nil)
	root := db.GetRoot()
	left, err := evm.RunFrame8141(0)
	if err != nil || left != 0 || ctx.Left != 0 || len(tracker.addressTouches) != 0 || db.AddressInAccessList(f.Sender) || db.GetRoot() != root {
		t.Fatal("declaration performed a call, warming or state change", left, err)
	}
	// Introspection retains the zero sentinel and complete triple; dependency
	// declarations do not manufacture the PROOF claims used by HASCLAIM.
	raw, err := f.ProofProfile12714().FrameData(0, 0)
	if err != nil || !bytes.Equal(raw, dep.Bytes()) || f.ProofCount12714() != 0 {
		t.Fatal("dependency visibility/claim separation changed", err)
	}
	evm.SetForkRules(ForkRules{})
	if _, err = evm.RunFrame8141(0); err == nil {
		t.Fatal("executed without independent activation")
	}
}

func TestDependency8288ExplicitXMSSRequestBridge(t *testing.T) {
	evm := NewEVM(BlockContext{}, TxContext{}, Config{})
	if _, err := evm.ConfigurePQRequestXMSS(map[types.Address]PrecompiledContract{}); err == nil {
		t.Fatal("request bridge active on historical profile")
	}
	evm.SetForkRules(ForkRules{IsDependency8288: true})
	contracts, err := evm.ConfigurePQRequestXMSS(map[types.Address]PrecompiledContract{})
	if err != nil || contracts[PQRequestXMSSAddress] == nil {
		t.Fatal("mode5 request profile cannot install XMSS verification", err)
	}
	if _, err = evm.ConfigurePQRequestXMSS(contracts); err == nil {
		t.Fatal("address collision ignored")
	}
}
