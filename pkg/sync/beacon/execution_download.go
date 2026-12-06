package beacon

import (
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

// This disposable, internal cache envelope is never block/network RLP. EIP-8288
// keeps the proof out of block RLP, but forward execution still needs it. A
// zero/one-element list distinguishes unavailable from available empty bytes.
// Encoding both fields in one value counts their full size against the same
// existing byte budget and evicts them together.
type downloadedBlockRecord struct {
	Block  []byte
	Proofs [][]byte
}

func encodeDownloadedBlock(block *types.Block) ([]byte, error) {
	raw, err := block.EncodeRLP()
	if err != nil {
		return nil, err
	}
	record := downloadedBlockRecord{Block: raw}
	if proof, available := block.DependencyProof8288(); available {
		record.Proofs = [][]byte{proof}
	}
	return gethrlp.EncodeToBytes(record)
}

func decodeDownloadedBlock(encoded []byte) (*types.Block, error) {
	var record downloadedBlockRecord
	if err := gethrlp.DecodeBytes(encoded, &record); err != nil {
		return nil, err
	}
	block, err := types.DecodeBlockRLP(record.Block)
	if err != nil {
		return nil, err
	}
	switch len(record.Proofs) {
	case 0:
		return block, nil
	case 1:
		return block.WithDependencyProof8288(record.Proofs[0])
	default:
		return nil, fmt.Errorf("multiple cached dependency proofs")
	}
}
