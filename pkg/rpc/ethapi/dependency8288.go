package ethapi

import (
	"context"
	"encoding/json"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/common/hexutil"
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
