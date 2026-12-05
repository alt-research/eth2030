package eth

import (
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/p2p"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

const ETH73 = 73
const ETH74 = 74

type indexedGetCells struct {
	RequestID uint64
	Hashes    []types.Hash
	Masks     []types.CellMask
	MaskIDs   []byte
}
type indexedCells struct {
	RequestID uint64
	Hashes    []types.Hash
	Cells     [][][]byte
	Masks     []types.CellMask
	MaskIDs   []byte
}

// canonicalMaskTable validates EIP-8408's counts and first-reference ordering
// before any cell-response storage or expensive transaction/blob lookup.
func canonicalMaskTable(hashes []types.Hash, masks []types.CellMask, ids []byte, emptyResponse bool) error {
	if emptyResponse && len(hashes) == 0 && len(masks) == 0 && len(ids) == 0 {
		return nil
	}
	if len(hashes) == 0 || len(hashes) > 64 || len(masks) == 0 || len(masks) > 64 || len(ids) != len(hashes) {
		return fmt.Errorf("indexed cell table dimensions")
	}
	seenHashes := make(map[types.Hash]struct{}, len(hashes))
	seenMasks := make(map[types.CellMask]struct{}, len(masks))
	for _, hash := range hashes {
		if _, ok := seenHashes[hash]; ok {
			return fmt.Errorf("duplicate indexed hash")
		}
		seenHashes[hash] = struct{}{}
	}
	for _, mask := range masks {
		if _, ok := seenMasks[mask]; ok {
			return fmt.Errorf("duplicate indexed mask")
		}
		seenMasks[mask] = struct{}{}
	}
	next := byte(0)
	referenced := make([]bool, len(masks))
	for _, id := range ids {
		if int(id) >= len(masks) {
			return fmt.Errorf("indexed mask ID outside table")
		}
		if !referenced[id] {
			if id != next {
				return fmt.Errorf("indexed masks not in first-reference order")
			}
			referenced[id] = true
			next++
		}
	}
	if int(next) != len(masks) {
		return fmt.Errorf("unused indexed mask")
	}
	return nil
}

// boundedRLPList checks arity before a typed decoder can allocate an attacker-
// supplied collection. The returned items borrow the already bounded message.
func boundedRLPList(raw []byte, maximum int) ([]gethrlp.RawValue, error) {
	content, rest, err := gethrlp.SplitList(raw)
	if err != nil || len(rest) != 0 {
		return nil, fmt.Errorf("noncanonical RLP list")
	}
	items := make([]gethrlp.RawValue, 0)
	for len(content) != 0 {
		if len(items) == maximum {
			return nil, fmt.Errorf("RLP collection bound exceeded")
		}
		_, _, tail, err := gethrlp.Split(content)
		if err != nil {
			return nil, err
		}
		items = append(items, content[:len(content)-len(tail)])
		content = tail
	}
	return items, nil
}

func (h *Handler) handleGetIndexedCells(ep *EthPeer, msg p2p.Msg) (bool, error) {
	fields, err := boundedRLPList(msg.Payload, 4)
	if err != nil {
		return true, err
	}
	if len(fields) != 4 {
		return false, nil
	}
	if ep.Peer().Version() < ETH73 {
		return true, fmt.Errorf("indexed cells require eth/73")
	}
	hashes, err := boundedRLPList(fields[1], 64)
	if err != nil {
		return true, err
	}
	masks, err := boundedRLPList(fields[2], 64)
	if err != nil {
		return true, err
	}
	if len(hashes) == 0 || len(masks) == 0 {
		return true, fmt.Errorf("empty indexed request")
	}
	for _, group := range []struct {
		items []gethrlp.RawValue
		width int
	}{{hashes, 32}, {masks, 16}} {
		for _, item := range group.items {
			value, rest, err := gethrlp.SplitString(item)
			if err != nil || len(rest) != 0 || len(value) != group.width {
				return true, fmt.Errorf("indexed cell hash/mask width")
			}
		}
	}
	ids, tail, err := gethrlp.SplitString(fields[3])
	if err != nil || len(tail) != 0 || len(ids) != len(hashes) {
		return true, fmt.Errorf("indexed cell ID dimensions")
	}

	var request indexedGetCells
	if err := gethrlp.DecodeBytes(msg.Payload, &request); err != nil {
		return true, err
	}
	if err := canonicalMaskTable(request.Hashes, request.Masks, request.MaskIDs, false); err != nil {
		return true, err
	}
	reply := indexedCells{RequestID: request.RequestID, Hashes: []types.Hash{}, Cells: [][][]byte{}, Masks: []types.CellMask{}, MaskIDs: []byte{}}
	for i, hash := range request.Hashes {
		shared, err := h.serveCells(request.RequestID, []types.Hash{hash}, request.Masks[request.MaskIDs[i]])
		if err != nil {
			return true, err
		}
		if len(shared.Hashes) == 0 {
			continue
		}
		reply.Hashes, reply.Cells, reply.Masks, reply.MaskIDs = shared.Hashes, shared.Cells, []types.CellMask{shared.Mask}, []byte{0}
		break // existing bounded serving capacity: one transaction per response
	}
	return true, ep.sendMessage(CellsMsg, &reply)
}
