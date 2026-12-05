package pq8288

import (
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// AttachPayloadProof reconstructs the two header commitments only after static
// frame validation. It does not verify cryptography or authorize execution;
// VerifyBlock must still succeed before a payload may be published as valid.
func AttachPayloadProof(block *types.Block, proof []byte, active bool) (*types.Block, error) {
	if !active {
		if proof != nil {
			return nil, fmt.Errorf("%w: dependencyProof on another profile", ErrRejected)
		}
		return block, nil
	}
	if proof == nil {
		return nil, fmt.Errorf("%w: payload dependencyProof missing", ErrUnavailable)
	}
	if len(proof) > types.PQ8288MaxProofBytes {
		return nil, fmt.Errorf("%w: dependencyProof exceeds bound", ErrRejected)
	}
	deps, err := BlockDependencies(block.Transactions())
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	header := block.Header()
	if header.DependencyWitnessesHash != nil {
		return nil, fmt.Errorf("%w: mixed 8504/8288 payload", ErrRejected)
	}
	depsHash, err := types.DependenciesHash8288(deps)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	proofHash := types.Hash(gethcrypto.Keccak256Hash(proof))
	header.DependencyProofHash, header.BlockDepsHash = &proofHash, &depsHash
	return block.WithHeader(header).WithDependencyProof8288(proof)
}
