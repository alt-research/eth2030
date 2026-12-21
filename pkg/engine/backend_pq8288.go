package engine

import (
	"github.com/eth2030/eth2030/core/types"
	enginepayload "github.com/eth2030/eth2030/engine/payload"
)

func (b *EngineBackend) IsPQ8288(timestamp uint64) bool { return b.config.IsPQ8288(timestamp) }
func (b *EngineBackend) IsDependency8288(timestamp uint64) bool {
	return b.config.IsDependency8288(timestamp)
}

func (b *EngineBackend) GetPayloadBodiesByHashV3(hashes []types.Hash) ([]*enginepayload.ExecutionPayloadBodyV3, error) {
	headHash := b.getHeadHash()
	b.blocksMu.RLock()
	defer b.blocksMu.RUnlock()
	head := b.blocks[headHash]
	result := make([]*enginepayload.ExecutionPayloadBodyV3, len(hashes))
	for i, hash := range hashes {
		if block := b.blocks[hash]; block != nil {
			body := enginepayload.BlockToPayloadBodyV3(block)
			body.BlockAccessList = historicalBALBytes(head, block, b.bals[hash])
			result[i] = body
		}
	}
	return result, nil
}
func (b *EngineBackend) GetPayloadBodiesByRangeV3(start, count uint64) ([]*enginepayload.ExecutionPayloadBodyV3, error) {
	if start == 0 || count == 0 {
		return nil, ErrInvalidParams
	}
	if count > 1024 {
		return nil, ErrTooLargeRequest
	}
	headHash := b.getHeadHash()
	b.blocksMu.RLock()
	defer b.blocksMu.RUnlock()
	head := b.blocks[headHash]
	if head == nil || start > head.NumberU64() {
		return []*enginepayload.ExecutionPayloadBodyV3{}, nil
	}
	if remaining := head.NumberU64() - start; count > remaining && count-remaining > 1 {
		count = remaining + 1
	}
	result := make([]*enginepayload.ExecutionPayloadBodyV3, count)
	for current := head; current != nil && current.NumberU64() >= start; {
		number := current.NumberU64()
		if number-start < count {
			body := enginepayload.BlockToPayloadBodyV3(current)
			body.BlockAccessList = historicalBALBytes(head, current, b.bals[current.Hash()])
			result[number-start] = body
		}
		if number == start || number == 0 {
			break
		}
		current = b.blocks[current.ParentHash()]
	}
	return result, nil
}
