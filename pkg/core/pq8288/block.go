package pq8288

import (
	"context"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// Verified is immutable evidence over exactly the transaction-derived claims.
// Only successful VerifyBlock populates it. An empty externally constructed
// value cannot authorize any claim or match a block's commitments.
type Verified struct {
	proofHash types.Hash
	depsHash  types.Hash
	claims    map[types.Dependency8288]struct{}
	valid     bool
}

func (v *Verified) MatchesCommitments(header *types.Header) bool {
	return v != nil && v.valid && header != nil && header.DependencyProofHash != nil && header.BlockDepsHash != nil && *header.DependencyProofHash == v.proofHash && *header.BlockDepsHash == v.depsHash
}
func (v *Verified) Authorizes(verifier types.Address, key, message types.Hash) bool {
	if v == nil || !v.valid || verifier != types.ProofClaimsVerifierAddresses()[2] {
		return false
	}
	_, ok := v.claims[types.Dependency8288{Key: key, Message: message}]
	return ok
}

// BlockDependencies checks frame validity before computing commitments, as the
// selected 8288 draft requires. Deduplication precedes the distinct-claim bound.
func BlockDependencies(transactions []*types.Transaction) ([]types.Dependency8288, error) {
	set := make(map[types.Dependency8288]struct{})
	extensions := types.FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: types.LatestProofClaimsRevision, PQ8288: true}
	for index, tx := range transactions {
		if tx == nil {
			return nil, fmt.Errorf("transaction %d is nil", index)
		}
		frame, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			continue
		}
		if err := frame.ValidateWithExtensions(extensions); err != nil {
			return nil, fmt.Errorf("transaction %d frame validity: %w", index, err)
		}
		profile := frame.ProofProfile12714()
		if profile == nil {
			return nil, fmt.Errorf("transaction %d is not the selected PROOF profile", index)
		}
		deps, err := profile.StrippedDependencies8288()
		if err != nil {
			return nil, fmt.Errorf("transaction %d stripped frame: %w", index, err)
		}
		for _, dep := range deps {
			set[dep] = struct{}{}
			if len(set) > types.PQ8288MaxDependencies {
				return nil, fmt.Errorf("distinct dependency bound exceeded")
			}
		}
	}
	deps := make([]types.Dependency8288, 0, len(set))
	for dep := range set {
		deps = append(deps, dep)
	}
	return types.CanonicalDependencies8288(deps)
}

// VerifyBlock never trusts claims carried beside a peer's proof. Missing proof
// availability and local worker failures are unavailable, not invalid consensus.
func VerifyBlock(ctx context.Context, runner *Runner, block *types.Block, active bool) (*Verified, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if block == nil {
		return nil, fmt.Errorf("%w: missing block", ErrRejected)
	}
	header := block.Header()
	if !active {
		if header.DependencyProofHash != nil || header.BlockDepsHash != nil {
			return nil, fmt.Errorf("%w: private commitments on another profile", ErrRejected)
		}
		if _, ok := block.DependencyProof8288(); ok {
			return nil, fmt.Errorf("%w: private proof record on another profile", ErrRejected)
		}
		for _, tx := range block.Transactions() {
			if tx == nil {
				return nil, fmt.Errorf("%w: nil transaction", ErrRejected)
			}
			if frame, ok := tx.Inner().(*types.FrameTx8141); ok {
				if profile := frame.ProofProfile12714(); profile != nil {
					for i := range profile.Frames {
						if profile.IsStripped8288(i) {
							return nil, fmt.Errorf("%w: stripped frame before activation", ErrRejected)
						}
					}
				}
			}
		}
		return nil, nil
	}
	deps, err := BlockDependencies(block.Transactions())
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	if header.DependencyProofHash == nil || header.BlockDepsHash == nil || header.DependencyWitnessesHash != nil {
		return nil, fmt.Errorf("%w: incomplete or mixed dependency commitments", ErrRejected)
	}
	proof, available := block.DependencyProof8288()
	if !available {
		return nil, fmt.Errorf("%w: dependency proof must be fetched", ErrUnavailable)
	}
	if len(proof) > types.PQ8288MaxProofBytes {
		return nil, fmt.Errorf("%w: dependency proof exceeds bound", ErrRejected)
	}
	depsHash, err := types.DependenciesHash8288(deps)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	proofHash := types.Hash(gethcrypto.Keccak256Hash(proof))
	if depsHash != *header.BlockDepsHash || proofHash != *header.DependencyProofHash {
		return nil, fmt.Errorf("%w: dependency commitment mismatch", ErrRejected)
	}
	if len(deps) == 0 {
		if len(proof) != 0 {
			return nil, fmt.Errorf("%w: proof present without stripped dependencies", ErrRejected)
		}
	} else {
		if len(proof) == 0 {
			return nil, fmt.Errorf("%w: empty proof cannot establish stripped dependencies", ErrRejected)
		}
		if runner == nil {
			return nil, ErrUnavailable
		}
		claims := make([]Claim, len(deps))
		for i, d := range deps {
			claims[i] = Claim{Key: [32]byte(d.Key), Message: [32]byte(d.Message)}
		}
		if err := runner.Verify(ctx, proof, claims); err != nil {
			return nil, err
		}
	}
	verified := &Verified{proofHash: proofHash, depsHash: depsHash, claims: make(map[types.Dependency8288]struct{}, len(deps)), valid: true}
	for _, dep := range deps {
		verified.claims[dep] = struct{}{}
	}
	return verified, nil
}
