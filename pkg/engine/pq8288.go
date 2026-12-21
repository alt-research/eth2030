package engine

import (
	"encoding/json"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	enginepayload "github.com/eth2030/eth2030/engine/payload"
)

type pq8288Backend interface{ IsPQ8288(uint64) bool }
type dependency8288Backend interface{ IsDependency8288(uint64) bool }
type pq8288BodiesBackend interface {
	GetPayloadBodiesByHashV3([]types.Hash) ([]*enginepayload.ExecutionPayloadBodyV3, error)
	GetPayloadBodiesByRangeV3(uint64, uint64) ([]*enginepayload.ExecutionPayloadBodyV3, error)
}

func (api *EngineAPI) isPQ8288(timestamp uint64) bool {
	backend, ok := api.backend.(pq8288Backend)
	dependency, selected := api.backend.(dependency8288Backend)
	return ok && backend.IsPQ8288(timestamp) || selected && dependency.IsDependency8288(timestamp)
}

// NewPayloadPQ8288V7 is the four-parameter d2a7534c provisional interface.
// The older one-object EIP-7807 V7 surface remains independently dispatched.
func (api *EngineAPI) NewPayloadPQ8288V7(p ExecutionPayloadV5, hashes []types.Hash, parent types.Hash, requests [][]byte) (PayloadStatusV1, error) {
	if !api.isPQ8288(p.Timestamp) || api.isNativePQInclusionLists(p.Timestamp) {
		return PayloadStatusV1{}, ErrUnsupportedFork
	}
	if p.DependencyProof == nil {
		return PayloadStatusV1{}, ErrInvalidParams
	}
	if len(p.DependencyProof) > types.PQ8288MaxProofBytes {
		message := "dependency proof exceeds 1 MiB"
		return PayloadStatusV1{Status: StatusInvalid, ValidationError: &message}, nil
	}
	return api.processAmsterdamPayload(p, hashes, parent, requests)
}
func (api *EngineAPI) GetPayloadV8(id PayloadID) (*GetPayloadV6Response, error) {
	response, err := api.backend.GetPayloadV6ByID(id)
	if err != nil {
		return nil, err
	}
	if response == nil || response.ExecutionPayload == nil {
		return nil, ErrUnknownPayload
	}
	if !api.isPQ8288(response.ExecutionPayload.Timestamp) {
		return nil, ErrUnsupportedFork
	}
	if response.ExecutionPayload.DependencyProof == nil {
		return nil, fmt.Errorf("built PQ8288 payload has unavailable dependency proof")
	}
	return response, nil
}
func (api *EngineAPI) handleNewPayloadPQ8288V7(params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 4 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "PQ8288 newPayloadV7 requires four parameters"}
	}
	if err := validateNewPayloadWire(params, true); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	object, err := wireObject(params[0], "dependencyProof")
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	if err := wireData(object["dependencyProof"], -1); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	var p ExecutionPayloadV5
	var hashes []types.Hash
	var parent types.Hash
	for i, target := range []any{&p, &hashes, &parent} {
		if err := json.Unmarshal(params[i], target); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: fmt.Sprintf("invalid parameter %d: %v", i, err)}
		}
	}
	requests, err := parseExecutionRequests(params[3])
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	status, err := api.NewPayloadPQ8288V7(p, hashes, parent, requests)
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return status, nil
}
func (api *EngineAPI) handleGetPayloadV8(params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 1 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "expected one payload ID"}
	}
	if err := wireData(params[0], 8); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid payload ID"}
	}
	var id PayloadID
	if err := json.Unmarshal(params[0], &id); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid payload ID"}
	}
	response, err := api.GetPayloadV8(id)
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return response, nil
}
func (api *EngineAPI) GetPayloadBodiesByHashV3(hashes []types.Hash) ([]*enginepayload.ExecutionPayloadBodyV3, error) {
	if len(hashes) > 1024 {
		return nil, ErrTooLargeRequest
	}
	backend, ok := api.backend.(pq8288BodiesBackend)
	if !ok {
		return nil, ErrUnsupportedFork
	}
	return backend.GetPayloadBodiesByHashV3(hashes)
}
func (api *EngineAPI) GetPayloadBodiesByRangeV3(start, count uint64) ([]*enginepayload.ExecutionPayloadBodyV3, error) {
	if start == 0 || count == 0 {
		return nil, ErrInvalidParams
	}
	if count > 1024 {
		return nil, ErrTooLargeRequest
	}
	backend, ok := api.backend.(pq8288BodiesBackend)
	if !ok {
		return nil, ErrUnsupportedFork
	}
	return backend.GetPayloadBodiesByRangeV3(start, count)
}
func (api *EngineAPI) handleGetPayloadBodiesByHashV3(params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 1 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "expected one hashes array"}
	}
	items, wireErr := wireArray(params[0])
	if wireErr != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid hashes array"}
	}
	for _, item := range items {
		if err := wireData(item, 32); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid block hash"}
		}
	}
	var hashes []types.Hash
	if err := json.Unmarshal(params[0], &hashes); err != nil || hashes == nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid hashes array"}
	}
	result, err := api.GetPayloadBodiesByHashV3(hashes)
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return result, nil
}
func (api *EngineAPI) handleGetPayloadBodiesByRangeV3(params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 2 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "expected start and count"}
	}
	for _, parameter := range params {
		if err := wireQuantity(parameter, 64); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid range quantity"}
		}
	}
	var start, count flexibleUint64
	if err := json.Unmarshal(params[0], &start); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid start"}
	}
	if err := json.Unmarshal(params[1], &count); err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid count"}
	}
	result, err := api.GetPayloadBodiesByRangeV3(uint64(start), uint64(count))
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return result, nil
}
