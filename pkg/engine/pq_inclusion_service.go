package engine

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"strconv"

	"github.com/eth2030/eth2030/core/types"
)

// Private crypto material service. A successful verify is not CL committee,
// branch/timing authentication or an IL satisfaction verdict.
type nativeILMaterialServiceBackend interface {
	GetInclusionListPq(context.Context, types.Hash, uint64) ([]byte, error)
	VerifyInclusionListPq(context.Context, []byte, uint64) (bool, error)
}

func (api *EngineAPI) handleNativeILMaterialService(ctx context.Context, method string, params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 2 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "private native IL service requires two parameters"}
	}
	if err := wireQuantity(params[1], 64); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	var encodedTime string
	_ = json.Unmarshal(params[1], &encodedTime)
	timestamp, err := strconv.ParseUint(encodedTime[2:], 16, 64)
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	service, ok := api.backend.(nativeILMaterialServiceBackend)
	if !ok || !api.isNativePQInclusionLists(timestamp) {
		return nil, engineErrorToRPC(ErrUnsupportedFork)
	}
	if err := ctx.Err(); err != nil {
		return nil, engineErrorToRPC(err)
	}
	if method == "engine_getInclusionListPqV1" {
		if err := wireData(params[0], 32); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
		}
		var parent types.Hash
		if err := json.Unmarshal(params[0], &parent); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
		}
		raw, err := service.GetInclusionListPq(ctx, parent, timestamp)
		if err != nil {
			return nil, engineErrorToRPC(err)
		}
		if raw == nil {
			return nil, engineErrorToRPC(ErrInvalidParams)
		}
		return "0x" + hex.EncodeToString(raw), nil
	}
	// Reuse the strict one-material decoder and check bounds before decoding DATA.
	if err := wireData(params[0], -1); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	raw, err := parseNativeInclusionMaterialWire(append(append([]byte{'['}, params[0]...), ']'))
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	valid, err := service.VerifyInclusionListPq(ctx, raw[0], timestamp)
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return valid, nil
}
