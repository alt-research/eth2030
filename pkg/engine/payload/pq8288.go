package payload

import "github.com/eth2030/eth2030/core/types"

// retainedProof8288 preserves the distinction between absent and available-empty.
func retainedProof8288(block *types.Block) []byte {
	proof, available := block.DependencyProof8288()
	if !available {
		return nil
	}
	return append([]byte{}, proof...)
}
