package ethapi

import (
	"context"
	"encoding/json"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/common/hexutil"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// This method is an explicitly experimental project RPC, not an assigned
// Ethereum standard method. Raw transaction admission does not bypass it.
func (api *EthAPI) sendDependencyWrapper8288(req *Request) *Response {
	if len(req.Params) != 1 {
		return errorResponse(req.ID, ErrCodeInvalidParams, "expected one wrapper DATA argument")
	}
	limit := dependency8288.MaxWrapperBytes
	if b, ok := api.backend.(interface{ DependencyWrapperLimit8288() int }); ok {
		limit = min(limit, b.DependencyWrapperLimit8288())
	}
	var encoded string
	if err := json.Unmarshal(req.Params[0], &encoded); err != nil || len(encoded) > 2+limit*2 {
		return errorResponse(req.ID, ErrCodeInvalidParams, "invalid wrapper DATA/byte budget")
	}
	raw, err := hexutil.Decode(encoded)
	if err != nil || len(raw) == 0 {
		return errorResponse(req.ID, ErrCodeInvalidParams, "invalid wrapper DATA")
	}
	backend, ok := api.backend.(interface {
		SendDependencyWrapper8288(context.Context, []byte) ([]types.Hash, error)
	})
	if !ok {
		return errorResponse(req.ID, ErrCodeMethodNotFound, "mode5 wrapper admission unavailable")
	}
	ids, err := backend.SendDependencyWrapper8288(req.Context(), raw)
	if err != nil {
		return errorResponse(req.ID, ErrCodeInternal, err.Error())
	}
	result := make([]string, len(ids))
	for i, id := range ids {
		result[i] = encodeHash(id)
	}
	return successResponse(req.ID, result)
}

// blockAggregation8288 reads one immutable hash, including a retained side
// branch. Claim occurrences and the canonical sorted union are distinct.
// This checks commitment bindings only. It never calls a prover or signer.
func (api *EthAPI) blockAggregation8288(req *Request) *Response {
	var id string
	include := new(bool)
	if len(req.Params) < 1 || len(req.Params) > 2 || json.Unmarshal(req.Params[0], &id) != nil ||
		len(req.Params) == 2 && (json.Unmarshal(req.Params[1], &include) != nil || include == nil) {
		return errorResponse(req.ID, ErrCodeInvalidParams, "expected block hash and optional includeProof boolean")
	}
	backend, ok := api.backend.(interface {
		ExplorerProof8288(*types.Block) ([]byte, bool, bool, error)
	})
	if !ok {
		return errorResponse(req.ID, ErrCodeMethodNotFound, "aggregation history unavailable")
	}
	hash := types.HexToHash(id)
	block := api.backend.BlockByHash(hash)
	if block == nil {
		return successResponse(req.ID, nil)
	}
	if block.Hash() != hash {
		return errorResponse(req.ID, ErrCodeInternal, "wrong block identity")
	}
	if api.historyPruned(block.NumberU64()) {
		return errorResponse(req.ID, ErrCodeHistoryPruned, "historical block body pruned (EIP-4444)")
	}
	h := block.Header()
	if h.DependencyProofHash == nil || h.BlockDepsHash == nil {
		return successResponse(req.ID, nil)
	}
	proof, available, active, err := backend.ExplorerProof8288(block)
	if err != nil {
		return errorResponse(req.ID, ErrCodeInternal, "retained proof read failed")
	}
	if !active {
		return successResponse(req.ID, nil)
	}
	var rows []types.PublicDependency
	var inline uint64
	for _, tx := range block.Transactions() {
		f, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			continue
		}
		entries, err := f.PublicDependencies()
		if err != nil {
			return errorResponse(req.ID, ErrCodeInternal, "invalid public frame")
		}
		rows = append(rows, entries...)
		for _, frame := range f.Frames {
			if frame.Mode == types.ModeProofClaims75fa {
				inline++
			}
		}
	}
	union := types.PublicUnion(rows)
	if types.Hash(gethcrypto.Keccak256Hash(union)) != *h.BlockDepsHash {
		return errorResponse(req.ID, ErrCodeInternal, "dependency commitment mismatch")
	}
	out := map[string]any{
		"profile": dependency8288.PublicProfile, "blockHash": encodeHash(hash), "blockNumber": encodeUint64(block.NumberU64()),
		"blockDepsHash": encodeHash(*h.BlockDepsHash), "dependencyProofHash": encodeHash(*h.DependencyProofHash),
		"declarations": encodeUint64(uint64(len(rows))), "inlineProofs": encodeUint64(inline),
		"uniqueClaims": encodeUint64(uint64(len(union) / len(types.PublicDependency{}))),
		"dependencies": hexutil.Encode(union), "proofAvailable": available,
	}
	if available {
		if len(proof) > types.PQ8288MaxProofBytes || (len(proof) == 0) != (len(rows) == 0) || types.Hash(gethcrypto.Keccak256Hash(proof)) != *h.DependencyProofHash {
			return errorResponse(req.ID, ErrCodeInternal, "proof commitment mismatch")
		}
		out["proofBytes"] = encodeUint64(uint64(len(proof)))
		if *include {
			out["dependencyProof"] = hexutil.Encode(proof)
		}
	}
	return successResponse(req.ID, out)
}
