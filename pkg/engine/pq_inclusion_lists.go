package engine

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// This method is an explicitly private extension, not an assigned Engine version.
// Its fifth argument is the authenticated driving CL's deduplicated IL view.
// V2 requires the sixth complete-material argument and is negotiated separately.
// Proof, BAL, slot and all execution-request lists retain the native V7 binding.
type nativePQInclusionListsBackend interface{ IsNativePQInclusionLists(uint64) bool }
type nativePQMaterialExecutionBackend interface {
	ProcessBlockPqIl(*ExecutionPayloadV5, types.Hash, [][]byte, [][]byte, [][]byte) (PayloadStatusV1, bool, error)
}

func (api *EngineAPI) isNativePQInclusionLists(timestamp uint64) bool {
	b, ok := api.backend.(nativePQInclusionListsBackend)
	return ok && b.IsNativePQInclusionLists(timestamp)
}

func (api *EngineAPI) handleNewPayloadPqIlV1(params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 5 && len(params) != 6 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "private engine_newPayloadPqIlV1 requires five parameters and optional complete IL materials"}
	}
	if err := validateNewPayloadWire(params[:4], true); err != nil {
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
	var root types.Hash
	for i, target := range []any{&p, &hashes, &root} {
		if err := json.Unmarshal(params[i], target); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: fmt.Sprintf("invalid parameter %d: %v", i, err)}
		}
	}
	requests, err := parseExecutionRequests(params[3])
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
	}
	// The IL view is a non-null array of arbitrary EIP2718 candidate bytes,
	// including empty/malformed candidates. Request-tag validation applies only
	// to executionRequests when the shared payload validator runs below.
	items, err := wireArray(params[4])
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "inclusionListTransactions must be an array of DATA"}
	}
	if len(items) > 16*dependency8288.MaxInclusionTransactionBytes {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "native inclusion-list item budget"}
	}
	transactions := make([][]byte, len(items))
	total := 0
	for i, item := range items {
		if err := wireData(item, -1); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid inclusion-list transaction DATA"}
		}
		var value string
		_ = json.Unmarshal(item, &value)
		if len(value) > 2+2*(16*dependency8288.MaxInclusionTransactionBytes-total) {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "native inclusion-list byte budget"}
		}
		transactions[i], _ = hex.DecodeString(value[2:])
		total += len(transactions[i])
		if total > 16*dependency8288.MaxInclusionTransactionBytes {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "native inclusion-list view exceeds sixteen committees' byte budget"}
		}
	}
	var materials [][]byte
	if len(params) == 6 {
		materials, err = parseNativeInclusionMaterialWire(params[5])
		if err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: err.Error()}
		}
	}
	if !api.isNativePQInclusionLists(p.Timestamp) || !api.isPQ8288(p.Timestamp) || !api.backend.IsAmsterdam(p.Timestamp) {
		return nil, engineErrorToRPC(ErrUnsupportedFork)
	}
	if p.DependencyProof == nil {
		return nil, engineErrorToRPC(ErrInvalidParams)
	}
	if len(p.DependencyProof) > types.PQ8288MaxProofBytes {
		message := "dependency proof exceeds 1 MiB"
		return payloadStatusV2(PayloadStatusV1{Status: StatusInvalid, ValidationError: &message}, false), nil
	}
	// Require the retaining backend. A stateless fallback would discard the view
	// before an ACCEPTED payload or a restart is completed by fork choice.
	backend, ok := api.backend.(bogotaExecutionBackend)
	if !ok {
		return nil, engineErrorToRPC(ErrUnsupportedFork)
	}
	var satisfied bool
	status, err := api.processAmsterdamPayloadWith(p, hashes, root, requests,
		func(payload *ExecutionPayloadV5, _ []types.Hash, root types.Hash, requests [][]byte) (PayloadStatusV1, error) {
			var result PayloadStatusV1
			var verdict bool
			var err error
			if len(params) == 6 {
				native, ok := api.backend.(nativePQMaterialExecutionBackend)
				if !ok {
					return PayloadStatusV1{}, ErrUnsupportedFork
				}
				result, verdict, err = native.ProcessBlockPqIl(payload, root, requests, transactions, materials)
			} else {
				result, verdict, err = backend.ProcessBlockV6(payload, root, requests, transactions)
			}
			satisfied = verdict
			return result, err
		})
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return payloadStatusV2(status, satisfied), nil
}

// Material packages are strict DATA, never Base64 or raw JSON numeric arrays.
func parseNativeInclusionMaterialWire(raw json.RawMessage) ([][]byte, error) {
	items, err := wireArray(raw)
	if err != nil || len(items) > dependency8288.MaxInclusionMaterials {
		return nil, fmt.Errorf("invalid native IL material collection")
	}
	out := make([][]byte, len(items))
	for i, item := range items {
		if err := wireData(item, -1); err != nil {
			return nil, fmt.Errorf("invalid native IL material DATA")
		}
		var value string
		_ = json.Unmarshal(item, &value)
		if len(value) > 2+2*dependency8288.MaxInclusionMaterialBytes {
			return nil, fmt.Errorf("native IL material byte budget")
		}
		out[i], _ = hex.DecodeString(value[2:])
	}
	return out, nil
}
