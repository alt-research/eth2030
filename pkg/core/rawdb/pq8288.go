package rawdb

import (
	"errors"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

var ErrDependencyProofCorrupt = errors.New("retained PQ8288 dependency proof is corrupt")

func dependencyProofKey8288(hash types.Hash) []byte {
	return append([]byte("pq8288-proof/"), hash[:]...)
}

// WriteDependencyProof8288 uses an explicit version byte so an available empty
// proof differs from an absent key. Its caller may supply a publication batch.
func WriteDependencyProof8288(db KeyValueWriter, hash types.Hash, proof []byte) error {
	if len(proof) > types.PQ8288MaxProofBytes {
		return errors.New("dependency proof exceeds 1 MiB")
	}
	record := make([]byte, 1, len(proof)+1)
	record[0] = 1
	record = append(record, proof...)
	return db.Put(dependencyProofKey8288(hash), record)
}
func ReadDependencyProof8288(db KeyValueReader, hash, expected types.Hash) ([]byte, bool, error) {
	record, err := db.Get(dependencyProofKey8288(hash))
	if errors.Is(err, ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if len(record) < 1 || record[0] != 1 || len(record)-1 > types.PQ8288MaxProofBytes {
		return nil, false, ErrDependencyProofCorrupt
	}
	proof := record[1:]
	if types.Hash(gethcrypto.Keccak256Hash(proof)) != expected {
		return nil, false, ErrDependencyProofCorrupt
	}
	return append([]byte{}, proof...), true, nil
}

// WriteBlockDependencyProof8288 stores no proof inside body RLP. Validated
// publication requires available matching bytes, in the very same DB batch.
func WriteBlockDependencyProof8288(db KeyValueWriter, block *types.Block, required bool) error {
	header := block.Header()
	proof, available := block.DependencyProof8288()
	if header.DependencyProofHash == nil {
		if available {
			return errors.New("proof record without active header commitments")
		}
		return nil
	}
	if header.BlockDepsHash == nil || header.DependencyWitnessesHash != nil {
		return errors.New("incomplete or mixed dependency proof header")
	}
	if !available {
		if required {
			return errors.New("cannot publish validated block without dependency proof")
		}
		return nil
	}
	if types.Hash(gethcrypto.Keccak256Hash(proof)) != *header.DependencyProofHash {
		return errors.New("retained dependency proof does not match header")
	}
	return WriteDependencyProof8288(db, block.Hash(), proof)
}
func AttachBlockDependencyProof8288(db KeyValueReader, block *types.Block) (*types.Block, error) {
	if block == nil {
		return nil, nil
	}
	header := block.Header()
	if header.DependencyProofHash == nil {
		return block, nil
	}
	proof, available, err := ReadDependencyProof8288(db, block.Hash(), *header.DependencyProofHash)
	if err != nil {
		return block, fmt.Errorf("read dependency proof: %w", err)
	}
	if !available {
		return block, nil
	}
	return block.WithDependencyProof8288(proof)
}
