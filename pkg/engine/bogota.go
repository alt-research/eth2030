package engine

import (
	"encoding/json"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
)

type bogotaBackend interface {
	IsHogota(timestamp uint64) bool
	CheckPayloadInclusionList(types.Hash, [][]byte) (bool, error)
	PayloadInclusionListSatisfied(types.Hash) bool
}

type bogotaExecutionBackend interface {
	ProcessBlockV6(*ExecutionPayloadV5, types.Hash, [][]byte, [][]byte) (PayloadStatusV1, bool, error)
	ForkchoiceUpdatedBogota(ForkchoiceStateV1, *PayloadAttributesV4) (ForkchoiceUpdatedResult, bool, error)
}

type bogotaPayloadStatus struct {
	Status                 string      `json:"status"`
	LatestValidHash        *types.Hash `json:"latestValidHash"`
	ValidationError        *string     `json:"validationError"`
	InclusionListSatisfied *bool       `json:"inclusionListSatisfied"`
}

func payloadStatusV2(status PayloadStatusV1, satisfied bool) bogotaPayloadStatus {
	result := bogotaPayloadStatus{
		Status: status.Status, LatestValidHash: status.LatestValidHash,
		ValidationError: status.ValidationError,
	}
	if status.Status == StatusValid {
		result.InclusionListSatisfied = &satisfied
	} else if status.Status == StatusInvalidBlockHash {
		result.Status = StatusInvalid
	}
	return result
}

func (api *EngineAPI) isBogota(timestamp uint64) bool {
	// The explicit private PQ8288 composition uses the Amsterdam FCU surface;
	// its Hogota gas/PROOF prerequisites do not jointly activate FOCIL.
	if api.isNativePQInclusionLists(timestamp) {
		return true
	}
	if api.isPQ8288(timestamp) {
		return false
	}
	backend, ok := api.backend.(bogotaBackend)
	return ok && backend.IsHogota(timestamp)
}

func (api *EngineAPI) handleNewPayloadV6(params []json.RawMessage) (any, *jsonrpcError) {
	if len(params) != 5 {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "engine_newPayloadV6 requires five parameters"}
	}
	var p ExecutionPayloadV5
	var hashes []types.Hash
	var parent types.Hash
	for i, target := range []any{&p, &hashes, &parent} {
		if err := json.Unmarshal(params[i], target); err != nil {
			return nil, &jsonrpcError{Code: InvalidParamsCode, Message: fmt.Sprintf("invalid parameter %d: %v", i, err)}
		}
	}
	if hashes == nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "expectedBlobVersionedHashes must be an array"}
	}
	requests, err := parseExecutionRequests(params[3])
	if err != nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "invalid execution requests: " + err.Error()}
	}
	transactions, err := parseExecutionRequests(params[4])
	if err != nil || transactions == nil {
		return nil, &jsonrpcError{Code: InvalidParamsCode, Message: "inclusionListTransactions must be an array of DATA"}
	}
	if api.isPQ8288(p.Timestamp) || !api.isBogota(p.Timestamp) || !api.backend.IsAmsterdam(p.Timestamp) {
		return nil, engineErrorToRPC(ErrUnsupportedFork)
	}
	if backend, ok := api.backend.(bogotaExecutionBackend); ok {
		var satisfied bool
		status, err := api.processAmsterdamPayloadWith(p, hashes, parent, requests,
			func(payload *ExecutionPayloadV5, _ []types.Hash, root types.Hash, requests [][]byte) (PayloadStatusV1, error) {
				status, verdict, err := backend.ProcessBlockV6(payload, root, requests, transactions)
				satisfied = verdict
				return status, err
			})
		if err != nil {
			return nil, engineErrorToRPC(err)
		}
		return payloadStatusV2(status, satisfied), nil
	}
	status, err := api.processAmsterdamPayload(p, hashes, parent, requests)
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	var satisfied bool
	if status.Status == StatusValid {
		satisfied, err = api.backend.(bogotaBackend).CheckPayloadInclusionList(p.BlockHash, transactions)
		if err != nil {
			return nil, engineErrorToRPC(err)
		}
	}
	return payloadStatusV2(status, satisfied), nil
}

func validateBogotaAttributes(raw json.RawMessage) error {
	if err := validateAttributesWire(raw, true); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	name := "inclusionListTransactions"
	if _, snake := fields["prev_randao"]; snake {
		name = "inclusion_list_transactions"
	}
	materialName := "dependencyInclusionMaterials"
	if name == "inclusion_list_transactions" {
		materialName = "dependency_inclusion_materials"
	}
	if materials, present := fields[materialName]; present {
		if _, err := parseNativeInclusionMaterialWire(materials); err != nil {
			return err
		}
	}
	value, ok := fields[name]
	if !ok || isNullWire(value) {
		return fmt.Errorf("missing %s", name)
	}
	if name == "inclusion_list_transactions" && len(value) > 0 && value[0] == '"' {
		if err := wireData(value, -1); err != nil {
			return err
		}
		_, err := parsePayloadAttributes(raw)
		return err
	}
	items, err := wireArray(value)
	if err != nil {
		return err
	}
	for _, item := range items {
		if err := wireData(item, -1); err != nil {
			return err
		}
	}
	return nil
}

func (api *EngineAPI) forkchoiceUpdatedBogota(
	state ForkchoiceStateV1,
	attrs *PayloadAttributesV4,
	attributeErr error,
) (any, *jsonrpcError) {
	if attrs != nil && (!api.isBogota(attrs.Timestamp) || !api.backend.IsAmsterdam(attrs.Timestamp)) {
		attrs, attributeErr = nil, ErrUnsupportedFork
	}
	var result ForkchoiceUpdatedResult
	var satisfied bool
	var err error
	if backend, ok := api.backend.(bogotaExecutionBackend); ok {
		result, satisfied, err = backend.ForkchoiceUpdatedBogota(state, attrs)
	} else {
		result, err = api.backend.ForkchoiceUpdatedV4(state, attrs)
		if err == nil && attributeErr == nil && result.PayloadStatus.Status == StatusValid {
			satisfied = api.backend.(bogotaBackend).PayloadInclusionListSatisfied(state.HeadBlockHash)
		}
	}
	if attributeErr != nil {
		result, err = forkchoiceAttributeError(result, err, attributeErr)
	}
	if err != nil {
		return nil, engineErrorToRPC(err)
	}
	return bogotaForkchoiceResponse(result, satisfied), nil
}

func bogotaForkchoiceResponse(result ForkchoiceUpdatedResult, satisfied bool) any {
	return struct {
		PayloadStatus bogotaPayloadStatus `json:"payloadStatus"`
		PayloadID     *PayloadID          `json:"payloadId"`
	}{payloadStatusV2(result.PayloadStatus, satisfied), result.PayloadID}
}
