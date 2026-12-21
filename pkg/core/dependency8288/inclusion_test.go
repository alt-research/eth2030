package dependency8288

import (
	"errors"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestInclusionCompleteStatementIsNotSubjectToWrapperPolicy(t *testing.T) {
	var wires [][]byte
	var deps []types.FrameDependency8288
	for i := byte(1); i <= 17; i++ {
		wire, _, d := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{i}}, uint64(i), 1)
		wires = append(wires, wire)
		deps = append(deps, d...)
	}
	deps = types.SortDependencies8504(deps)
	digest, err := DependenciesHash(deps)
	if err != nil {
		t.Fatal(err)
	}
	backend := new(faultBackend)
	v, err := VerifyInclusionProof(t.Context(), backend, wires, digest, []byte{1}, extensions())
	if err != nil || backend.calls != 2 {
		t.Fatal("IL incorrectly inherited wrapper16 policy", err)
	}
	inputs, err := v.ProvingInputs()
	if err != nil || len(inputs) != 1 || len(inputs[0].Claims) != 17 {
		t.Fatal("IL proof scope lost", err)
	}
	txs, err := v.Transactions()
	if err != nil || !v.Coverage().AuthorizesFrame(txs[0].Inner().(*types.FrameTx8141)) {
		t.Fatal("IL exact-wire authority missing", err)
	}
	clear(wires[0])
	inputs[0].Proof[0] ^= 1
	fresh, err := v.Transactions()
	if err != nil || fresh[0].Hash() != txs[0].Hash() {
		t.Fatal("IL borrowed input bytes", err)
	}
	if _, err = EncodeWrapper(Wrapper{Mode: 1, Transactions: wires, Dependencies: deps, Proof: []byte{1}}); err == nil {
		t.Fatal("IL allowance weakened mempool policy")
	}
	bad := digest
	bad[0] ^= 1
	if _, err = VerifyInclusionProof(t.Context(), backend, wires[1:], bad, []byte{1}, extensions()); !errors.Is(err, ErrRejected) {
		t.Fatal("wrong IL statement accepted", err)
	}
}

func TestInclusionUnavailableAndMalformedDoNotGrantAuthority(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	digest, _ := DependenciesHash(deps)
	if _, err := VerifyInclusionProof(t.Context(), new(faultBackend), [][]byte{wire}, digest, nil, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing transport proof became invalid", err)
	}
	if _, err := VerifyInclusionProof(t.Context(), new(faultBackend), [][]byte{wire}, digest, []byte{}, extensions()); !errors.Is(err, ErrRejected) {
		t.Fatal("available empty proof accepted for nonempty dependencies", err)
	}
	if _, err := VerifyInclusionProof(t.Context(), nil, [][]byte{wire}, digest, []byte{1}, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	for _, raw := range [][][]byte{nil, {{}}, {{1}}, {make([]byte, MaxInclusionTransactionBytes+1)}} {
		if _, err := VerifyInclusionProof(t.Context(), new(faultBackend), raw, digest, []byte{1}, extensions()); !errors.Is(err, ErrRejected) {
			t.Fatal("malformed IL acquired authority", err)
		}
	}
	if new(VerifiedInclusion).Coverage() != nil {
		t.Fatal("zero-value IL acquired authority")
	}
}
