package dependency8288

import (
	"bytes"
	"context"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
)

const MaxInclusionMaterials = 16

// VerifyInclusionMaterials grants exact wire authority only after every complete
// original IL statement verifies. No wrapper16 limit, claimed-only authority or
// block-superset substitution is used. Inputs are owned before native work.
func VerifyInclusionMaterials(ctx context.Context, native NativeBackend, raws [][]byte, ext types.FrameExtensions) ([]*VerifiedInclusion, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if !ext.Dependency8288 || len(raws) > MaxInclusionMaterials {
		return nil, fmt.Errorf("%w: IL material profile/count", ErrRejected)
	}
	decoded := make([]InclusionMaterial, len(raws))
	for i, raw := range raws {
		if len(raw) > MaxInclusionMaterialBytes {
			return nil, fmt.Errorf("%w: IL material byte budget", ErrRejected)
		}
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		material, err := DecodeInclusionMaterial(bytes.Clone(raw))
		if err != nil {
			return nil, err
		}
		decoded[i] = material
	}
	out := make([]*VerifiedInclusion, len(raws))
	for i, material := range decoded {
		verified, err := VerifyInclusionProof(ctx, native, material.Transactions, material.DependenciesHash, material.Proof, ext)
		if err != nil {
			return nil, err
		}
		out[i] = verified
	}
	return out, nil
}

func InclusionCoverage(sources []*VerifiedInclusion, frame *types.FrameTx8141) *Verified {
	for _, source := range sources {
		if coverage := source.Coverage(); coverage.AuthorizesFrame(frame) {
			return coverage
		}
	}
	return nil
}

// CheckInclusionCoverage never excuses an unproven dependency transaction merely
// because its full wire already appeared in a block or a local mempool.
func CheckInclusionCoverage(wires [][]byte, sources []*VerifiedInclusion) error {
	for _, wire := range wires {
		tx, err := decodeInclusionTransaction(wire)
		if err != nil {
			continue
		} // ordinary7805 malformed candidates remain exempt
		frame, ok := tx.Inner().(*types.FrameTx8141)
		if ok && frame.HasDependencyFrames8288() && len(tx.BlobHashes()) == 0 && InclusionCoverage(sources, frame) == nil {
			return fmt.Errorf("%w: complete IL dependency material absent", ErrUnavailable)
		}
	}
	return nil
}
