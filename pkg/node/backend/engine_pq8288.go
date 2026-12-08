package backend

import (
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/engine/payload"
)

func (b *EngineBackend) IsPQ8288(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsPQ8288(timestamp)
}
func (b *EngineBackend) IsNativePQInclusionLists(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsNativePQInclusionLists(timestamp)
}

func (b *EngineBackend) IsDependency8288(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsDependency8288(timestamp)
}

func (b *EngineBackend) GetPayloadBodiesByHashV3(hashes []types.Hash) ([]*payload.ExecutionPayloadBodyV3, error) {
	base, err := b.GetPayloadBodiesByHash(hashes)
	if err != nil {
		return nil, err
	}
	result := make([]*payload.ExecutionPayloadBodyV3, len(base))
	for i, body := range base {
		if body == nil {
			continue
		}
		result[i] = &payload.ExecutionPayloadBodyV3{ExecutionPayloadBodyV2: *body}
		proof, available, err := b.node.Blockchain().DependencyProof8288(hashes[i])
		if err != nil {
			return nil, err
		}
		if available {
			result[i].DependencyProof = append([]byte{}, proof...)
		}
	}
	return result, nil
}
func (b *EngineBackend) GetPayloadBodiesByRangeV3(start, count uint64) ([]*payload.ExecutionPayloadBodyV3, error) {
	if start == 0 || count == 0 {
		return nil, engine.ErrInvalidParams
	}
	if count > 1024 {
		return nil, engine.ErrTooLargeRequest
	}
	head := b.node.Blockchain().CurrentBlock().NumberU64()
	if start > head {
		return []*payload.ExecutionPayloadBodyV3{}, nil
	}
	if remaining := head - start; count > remaining && count-remaining > 1 {
		count = remaining + 1
	}
	hashes := make([]types.Hash, count)
	for i := uint64(0); i < count; i++ {
		if block := b.node.Blockchain().GetBlockByNumber(start + i); block != nil {
			hashes[i] = block.Hash()
		}
	}
	return b.GetPayloadBodiesByHashV3(hashes)
}

// retainedProof8288 preserves the distinction between absent and available-empty.
func retainedProof8288(block *types.Block) []byte {
	proof, available := block.DependencyProof8288()
	if !available {
		return nil
	}
	return append([]byte{}, proof...)
}
