package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestInclusionMaterialsCompleteExactWireAuthorityAndOwnedBounds(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	digest, _ := DependenciesHash(deps)
	raw, err := EncodeInclusionMaterial(InclusionMaterial{Transactions: [][]byte{wire}, DependenciesHash: digest, Proof: []byte{1}})
	if err != nil {
		t.Fatal(err)
	}
	backend := new(faultBackend)
	sources, err := VerifyInclusionMaterials(t.Context(), backend, [][]byte{raw}, extensions())
	if err != nil || backend.calls != 2 {
		t.Fatal(err, backend.calls)
	}
	if err = CheckInclusionCoverage([][]byte{wire, wire, {0x03}, {}}, sources); err != nil {
		t.Fatal(err)
	}
	tx, err := decodeInclusionTransaction(wire)
	if err != nil {
		t.Fatal(err)
	}
	coverage := InclusionCoverage(sources, tx.Inner().(*types.FrameTx8141))
	clear(raw)
	if coverage == nil || !coverage.AuthorizesFrame(tx.Inner().(*types.FrameTx8141)) {
		t.Fatal("authority borrowed input")
	}
	other, _, _ := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 1, 1)
	if err = CheckInclusionCoverage([][]byte{other}, sources); !errors.Is(err, ErrUnavailable) {
		t.Fatal("same dependency authorized another transaction", err)
	}
	if err = CheckInclusionCoverage([][]byte{wire}, []*VerifiedInclusion{nil, new(VerifiedInclusion)}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("zero/absent source", err)
	}
	if err = CheckInclusionCoverage([][]byte{wire}, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestInclusionMaterialsPreflightWholeCollectionBeforeNativeWork(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	digest, _ := DependenciesHash(deps)
	raw, _ := EncodeInclusionMaterial(InclusionMaterial{Transactions: [][]byte{wire}, DependenciesHash: digest, Proof: []byte{1}})
	backend := new(faultBackend)
	for _, bad := range [][][]byte{make([][]byte, MaxInclusionMaterials+1), {raw, {0xc0}}, {bytes.Repeat([]byte{0}, MaxInclusionMaterialBytes+1)}} {
		if _, err := VerifyInclusionMaterials(t.Context(), backend, bad, extensions()); !errors.Is(err, ErrRejected) {
			t.Fatal(err)
		}
		if backend.calls != 0 {
			t.Fatal("malformed group started native work")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := VerifyInclusionMaterials(ctx, backend, [][]byte{raw}, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := VerifyInclusionMaterials(t.Context(), backend, [][]byte{raw}, types.FrameExtensions{}); !errors.Is(err, ErrRejected) {
		t.Fatal(err)
	}
	if _, err := VerifyInclusionMaterials(t.Context(), nil, [][]byte{raw}, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}
