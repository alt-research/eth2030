package dependency8288

import (
	"context"
	"fmt"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// Verified authorizes only the exact owned transaction bytes verified at a
// wrapper or block boundary. Zero values, unrelated transactions, and wrappers
// substituted for block commitments cannot authorize mode5 execution.
type Verified struct {
	public     bool
	valid      bool
	block      bool
	headerHash types.Hash
	wires      map[string]struct{}
}

func (v *Verified) AuthorizesFrame(frame *types.FrameTx8141) bool {
	if v == nil || !v.valid || frame == nil || v.public != frame.IsPublic8288() {
		return false
	}
	wire, err := types.EncodeFrameTx8141(frame)
	if err != nil {
		return false
	}
	_, ok := v.wires[string(wire)]
	return ok
}
func (v *Verified) MatchesCommitments(header *types.Header) bool {
	return v != nil && v.valid && v.block && header != nil && header.Hash() == v.headerHash
}
func (v *VerifiedWrapper) Coverage() *Verified {
	if v == nil || !v.valid {
		return nil
	}
	coverage := &Verified{public: v.public != nil, valid: true, wires: make(map[string]struct{}, len(v.wires))}
	for _, wire := range v.wires {
		coverage.wires[string(wire)] = struct{}{}
	}
	return coverage
}

func blockDigest(block *types.Block, ext types.FrameExtensions) (types.Hash, []byte, int, error) {
	if ext.ProofClaimsRevision == types.Public8288Revision {
		entries, err := publicEntries(block.Transactions(), ext)
		return types.Hash(gethcrypto.Keccak256Hash(entries)), entries, len(entries) / 90, err
	}
	deps, err := types.BlockDependenciesDraft8288(block.Transactions(), ext)
	if err != nil {
		return types.Hash{}, nil, 0, err
	}
	digest, err := DependenciesHash(deps)
	return digest, nil, len(deps), err
}
func VerifyBlock(ctx context.Context, native NativeBackend, block *types.Block, ext types.FrameExtensions) (*Verified, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if block == nil || !ext.Dependency8288 {
		return nil, fmt.Errorf("%w: wrong dependency block profile", ErrRejected)
	}
	header := block.Header()
	if header.DependencyProofHash == nil || header.BlockDepsHash == nil || header.DependencyWitnessesHash != nil {
		return nil, fmt.Errorf("%w: incomplete/mixed header commitments", ErrRejected)
	}
	digest, entries, count, err := blockDigest(block, ext)
	if err != nil || digest != *header.BlockDepsHash {
		return nil, fmt.Errorf("%w: block dependency digest", ErrRejected)
	}
	proof, available := block.DependencyProof8288()
	if !available {
		return nil, fmt.Errorf("%w: dependency proof missing", ErrUnavailable)
	}
	if len(proof) > MaxProofBytes || types.Hash(gethcrypto.Keccak256Hash(proof)) != *header.DependencyProofHash {
		return nil, fmt.Errorf("%w: proof hash/size", ErrRejected)
	}
	if count == 0 {
		if len(proof) != 0 {
			return nil, fmt.Errorf("%w: nonempty proof for empty dependencies", ErrRejected)
		}
	} else {
		if len(proof) == 0 {
			return nil, fmt.Errorf("%w: empty proof for nonempty dependencies", ErrRejected)
		}
		if native == nil {
			return nil, ErrUnavailable
		}
		if ext.ProofClaimsRevision == types.Public8288Revision {
			claims, e := v6.Project(entries)
			if e != nil {
				return nil, ErrRejected
			}
			err = LocalXMSSRunner(native).verifyPublicProof(ctx, v6.Artifact{Claims: claims, Proof: proof})
		} else {
			err = native.VerifyHeader(ctx, proof, digest)
		}
		if err != nil {
			return nil, err
		}
	}
	verified := &Verified{public: ext.ProofClaimsRevision == types.Public8288Revision, valid: true, block: true, headerHash: header.Hash(), wires: make(map[string]struct{})}
	for _, tx := range block.Transactions() {
		if frame, ok := tx.Inner().(*types.FrameTx8141); ok {
			wire, err := types.EncodeFrameTx8141(frame)
			if err != nil {
				return nil, fmt.Errorf("%w: %v", ErrRejected, err)
			}
			verified.wires[string(wire)] = struct{}{}
		}
	}
	return verified, nil
}

// AttachPayloadProof reconstructs commitments, not verification authority.
// A missing record remains unavailable, distinct from an available empty proof.
func AttachPayloadProof(block *types.Block, proof []byte, ext types.FrameExtensions) (*types.Block, error) {
	if block == nil || !ext.Dependency8288 {
		return nil, fmt.Errorf("%w: wrong dependency payload profile", ErrRejected)
	}
	if proof == nil {
		return nil, ErrUnavailable
	}
	if len(proof) > MaxProofBytes {
		return nil, ErrRejected
	}
	digest, _, _, err := blockDigest(block, ext)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	header := block.Header()
	if header.DependencyWitnessesHash != nil {
		return nil, ErrRejected
	}
	proofHash := types.Hash(gethcrypto.Keccak256Hash(proof))
	header.DependencyProofHash, header.BlockDepsHash = &proofHash, &digest
	return block.WithHeader(header).WithDependencyProof8288(proof)
}
