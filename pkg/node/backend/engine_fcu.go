package backend

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/gas"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/focil/heze"
)

func (b *EngineBackend) requestForkchoiceSync(fcState payload.ForkchoiceStateV1) payload.ForkchoiceUpdatedResult {
	if syncer, ok := b.node.(interface {
		RequestExecutionSync(payload.ForkchoiceStateV1)
	}); ok {
		syncer.RequestExecutionSync(fcState)
	}
	return payload.ForkchoiceUpdatedResult{
		PayloadStatus: payload.PayloadStatusV1{Status: engine.StatusSyncing},
	}
}

// ForkchoiceUpdated processes a forkchoice state update from the consensus layer.
func (b *EngineBackend) ForkchoiceUpdated(
	fcState payload.ForkchoiceStateV1,
	attrs *payload.PayloadAttributesV3,
) (payload.ForkchoiceUpdatedResult, error) {
	return b.forkchoiceUpdated(fcState, attrs, nil, nil, 0)
}

func (b *EngineBackend) forkchoiceUpdated(
	fcState payload.ForkchoiceStateV1,
	attrs *payload.PayloadAttributesV3,
	inclusionListTxs [][]byte,
	slotNumber *uint64,
	targetGasLimit uint64,
	materialGroups ...[][]byte,
) (payload.ForkchoiceUpdatedResult, error) {
	// Accepted attributes own their exact view before background work starts.
	if attrs != nil {
		owned := *attrs
		if attrs.Withdrawals != nil {
			owned.Withdrawals = make([]*payload.Withdrawal, len(attrs.Withdrawals))
			for i, withdrawal := range attrs.Withdrawals {
				if withdrawal != nil {
					value := *withdrawal
					owned.Withdrawals[i] = &value
				}
			}
		}
		attrs = &owned
	}
	var rawMaterials [][]byte
	if len(materialGroups) > 0 {
		rawMaterials = materialGroups[0]
	}
	var materialBoundsErr error
	if len(rawMaterials) > dependency8288.MaxInclusionMaterials {
		materialBoundsErr = engine.ErrInvalidPayloadAttributes
	}
	for _, raw := range rawMaterials {
		if len(raw) > dependency8288.MaxInclusionMaterialBytes {
			materialBoundsErr = engine.ErrInvalidPayloadAttributes
			break
		}
	}
	if materialBoundsErr == nil {
		rawMaterials = heze.CloneTransactions(rawMaterials)
	}
	inclusionListTxs = heze.CloneTransactions(inclusionListTxs)
	if slotNumber != nil {
		value := *slotNumber
		slotNumber = &value
	}
	bc := b.node.Blockchain()

	slog.Debug("engine_forkchoiceUpdated",
		"headBlockHash", fcState.HeadBlockHash,
		"safeBlockHash", fcState.SafeBlockHash,
		"finalizedBlockHash", fcState.FinalizedBlockHash,
		"hasPayloadAttrs", attrs != nil,
		"genesisHash", bc.Genesis().Hash(),
	)

	if err := b.beginWork(); err != nil {
		return payload.ForkchoiceUpdatedResult{}, err
	}
	defer b.workers.Done()
	b.fcuMu.Lock()
	defer b.fcuMu.Unlock()
	if err := bc.CheckStorage(); err != nil {
		return payload.ForkchoiceUpdatedResult{}, err
	}
	headBlock := bc.GetBlock(fcState.HeadBlockHash)
	if headBlock == nil || !bc.HasValidatedBlock(fcState.HeadBlockHash) {
		return b.requestForkchoiceSync(fcState), nil
	}
	if attrs == nil {
		ignore, err := bc.CanIgnoreStaleForkchoice(fcState.HeadBlockHash, fcState.SafeBlockHash, fcState.FinalizedBlockHash)
		if err != nil {
			return payload.ForkchoiceUpdatedResult{}, fmt.Errorf("%w: %v", engine.ErrInvalidForkchoiceState, err)
		}
		if ignore {
			hash := headBlock.Hash()
			return payload.ForkchoiceUpdatedResult{PayloadStatus: payload.PayloadStatusV1{Status: engine.StatusValid, LatestValidHash: &hash}}, nil
		}
	}
	var applyErr error
	if coordinator, ok := b.node.(interface {
		ApplyExecutionForkchoice(payload.ForkchoiceStateV1) error
	}); ok {
		applyErr = coordinator.ApplyExecutionForkchoice(fcState)
	} else {
		applyErr = bc.ApplyForkchoice(fcState.HeadBlockHash, fcState.SafeBlockHash, fcState.FinalizedBlockHash)
	}
	if errors.Is(applyErr, chain.ErrStateNotFound) {
		return b.requestForkchoiceSync(fcState), nil
	}
	if errors.Is(applyErr, chain.ErrStorageFailure) {
		return payload.ForkchoiceUpdatedResult{}, applyErr
	}
	if applyErr != nil {
		return payload.ForkchoiceUpdatedResult{}, fmt.Errorf("%w: %v", engine.ErrInvalidForkchoiceState, applyErr)
	}
	b.fcMu.Lock()
	b.safeHash = fcState.SafeBlockHash
	b.finalizedHash = fcState.FinalizedBlockHash
	b.fcMu.Unlock()
	if ranges, ok := b.node.EthHandler().(interface{ NotifyBlockRange() }); ok {
		ranges.NotifyBlockRange()
	}
	b.node.TxPool().SetForkRules(bc.Config(), bc.CurrentBlock().Time())
	b.node.TxPool().Reset(bc.State(), headBlock.Header())
	b.node.TxPool().RecordBlock(headBlock.Header(), headBlock.Transactions())
	if oracle := b.node.GasOracle(); oracle != nil {
		oracle.RecordBlock(headBlock.NumberU64(), headBlock.BaseFee(), ExtractBlockTips(headBlock.Transactions(), headBlock.BaseFee()))
	}
	headHash := headBlock.Hash()
	payloadStatus := payload.PayloadStatusV1{Status: engine.StatusValid, LatestValidHash: &headHash}
	if attrs == nil {
		return payload.ForkchoiceUpdatedResult{PayloadStatus: payloadStatus}, nil
	}
	if materialBoundsErr != nil {
		return payload.ForkchoiceUpdatedResult{}, materialBoundsErr
	}
	if attrs.Timestamp <= headBlock.Time() {
		return payload.ForkchoiceUpdatedResult{}, engine.ErrInvalidPayloadAttributes
	}

	if relay, ok := b.node.EthHandler().(interface{ PrepareBlobBuilding() }); ok {
		relay.PrepareBlobBuilding()
	}
	// Step 7b: payload attributes provided — start async block build.
	slog.Debug("engine_forkchoiceUpdated: building payload",
		"parentNum", headBlock.NumberU64(),
		"parentHash", headBlock.Hash(),
		"timestamp", attrs.Timestamp,
		"feeRecipient", attrs.SuggestedFeeRecipient,
	)
	parentHeader := headBlock.Header()

	// Convert engine withdrawals to core types.
	var withdrawals []*types.Withdrawal
	for _, w := range attrs.Withdrawals {
		if w == nil {
			return payload.ForkchoiceUpdatedResult{}, engine.ErrInvalidPayloadAttributes
		}
		withdrawals = append(withdrawals, &types.Withdrawal{
			Index:          w.Index,
			ValidatorIndex: w.ValidatorIndex,
			Address:        w.Address,
			Amount:         w.Amount,
		})
	}

	beaconRoot := attrs.ParentBeaconBlockRoot
	gasLimit := parentHeader.GasLimit
	if targetGasLimit != 0 {
		gasLimit = gas.CalcGasLimit(parentHeader.GasLimit, targetGasLimit)
		// The bound is exclusive (EIP-1559), including at the clamp edge.
		delta := parentHeader.GasLimit / gas.GasLimitBoundDivisor
		if delta > 0 && gasLimit > parentHeader.GasLimit && gasLimit-parentHeader.GasLimit >= delta {
			gasLimit = parentHeader.GasLimit + delta - 1
		}
		if delta > 0 && gasLimit < parentHeader.GasLimit && parentHeader.GasLimit-gasLimit >= delta {
			gasLimit = parentHeader.GasLimit - delta + 1
		}
	}
	buildAttrs := &block.BuildBlockAttributes{
		Timestamp:        attrs.Timestamp,
		FeeRecipient:     attrs.SuggestedFeeRecipient,
		Random:           attrs.PrevRandao,
		Withdrawals:      withdrawals,
		BeaconRoot:       &beaconRoot,
		GasLimit:         gasLimit,
		InclusionListTxs: inclusionListTxs,
	}

	if bc.Config().IsNativePQInclusionLists(attrs.Timestamp) {
		var err error
		buildAttrs.DependencyInclusions, err = b.verifyNativeInclusionMaterials(attrs.Timestamp, inclusionListTxs, rawMaterials)
		if err != nil {
			if errors.Is(err, dependency8288.ErrUnavailable) {
				return payload.ForkchoiceUpdatedResult{}, err
			}
			return payload.ForkchoiceUpdatedResult{}, fmt.Errorf("%w: %v", engine.ErrInvalidPayloadAttributes, err)
		}
	} else if len(rawMaterials) > 0 {
		return payload.ForkchoiceUpdatedResult{}, engine.ErrInvalidPayloadAttributes
	}

	buildAttrs.SlotNumber = slotNumber
	var slot uint64
	if slotNumber != nil {
		slot = *slotNumber
	}

	// Generate payload ID.
	payloadID, err := generatePayloadID(parentHeader.Hash(), buildAttrs, slot)
	if err != nil {
		return payload.ForkchoiceUpdatedResult{}, fmt.Errorf("derive payload ID: %w", err)
	}

	// Idempotency check.
	b.mu.Lock()
	if existing, ok := b.payloads[payloadID]; ok && existing != nil {
		retry := false
		select {
		case <-existing.done:
			retry = existing.err != nil
		default:
		}
		if retry {
			delete(b.payloads, payloadID)
			order := b.payloadOrder[:0]
			for _, id := range b.payloadOrder {
				if id != payloadID {
					order = append(order, id)
				}
			}
			b.payloadOrder = order
		} else {
			b.mu.Unlock()
			slog.Debug("engine_forkchoiceUpdated: payload already building, reusing slot",
				"payloadID", payloadID,
			)
			return payload.ForkchoiceUpdatedResult{
				PayloadStatus: payloadStatus,
				PayloadID:     &payloadID,
			}, nil
		}
	}

	// Register in-progress slot.
	parentContext := b.buildContext
	if parentContext == nil {
		parentContext = context.Background()
	}
	timeout := b.buildTimeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	buildContext, cancel := context.WithTimeout(parentContext, timeout)
	// A new immutable attribute view supersedes unfinished earlier builds.
	// Completed payload IDs retain their result until ordinary cache eviction.
	for _, old := range b.payloads {
		select {
		case <-old.done:
		default:
			if old.cancel != nil {
				old.cancel()
			}
		}
	}
	pp := &pendingPayload{done: make(chan struct{}), slot: slot, cancel: cancel}
	b.payloads[payloadID] = pp
	b.payloadOrder = append(b.payloadOrder, payloadID)
	for len(b.payloads) > b.maxPayloads && len(b.payloadOrder) > 0 {
		oldest := b.payloadOrder[0]
		b.payloadOrder = b.payloadOrder[1:]
		if old := b.payloads[oldest]; old != nil && old.cancel != nil {
			old.cancel()
		}
		delete(b.payloads, oldest)
	}
	b.mu.Unlock()

	// Build the block in the background.
	if !b.launch(func() {
		defer close(pp.done)
		defer cancel()
		parentBlock := b.node.Blockchain().GetBlock(parentHeader.Hash())
		var statedb state.StateDB
		if parentBlock != nil {
			var err error
			statedb, err = b.node.Blockchain().StateAtBlock(parentBlock)
			if err != nil {
				slog.Warn("engine_forkchoiceUpdated: state fetch failed",
					"parentNum", parentHeader.Number,
					"parentHash", parentHeader.Hash(),
					"err", err,
				)
				pp.err = fmt.Errorf("state fetch: %w", err)
				return
			}
		}
		slog.Debug("engine_forkchoiceUpdated: state ready",
			"parentNum", parentHeader.Number,
			"parentHash", parentHeader.Hash(),
		)

		b.buildMu.Lock()
		defer b.buildMu.Unlock()

		b.builder.SetState(statedb)
		defer b.builder.SetState(nil)

		slog.Debug("engine_forkchoiceUpdated: calling BuildBlock",
			"parentNum", parentHeader.Number,
			"parentHash", parentHeader.Hash(),
		)
		builtBlock, builtResult, err := b.builder.BuildBlockWithResultContext(buildContext, parentHeader, buildAttrs)
		if err != nil {
			slog.Warn("engine_forkchoiceUpdated: build block failed",
				"parentNum", parentHeader.Number,
				"err", err,
			)
			pp.err = fmt.Errorf("build block: %w", err)
			return
		}
		receipts := builtResult.Receipts

		// Replace VERIFY frame calldata with STARK proof when enabled.
		if prover := b.node.StarkFrameProver(); prover != nil {
			if sealed, _, err := vm.ReplaceValidationFrames(builtBlock, prover); err == nil {
				builtBlock = sealed
			}
		}

		slog.Debug("engine_forkchoiceUpdated: BuildBlock done",
			"blockNum", builtBlock.NumberU64(),
			"blockHash", builtBlock.Hash(),
			"txCount", len(builtBlock.Transactions()),
		)

		b.cacheBlobsFromBlock(builtBlock)

		result, insertErr := b.node.Blockchain().InsertSyncedBlockWithResult(builtBlock)
		if insertErr != nil {
			slog.Warn("engine_forkchoiceUpdated: pre-insert built block failed",
				"blockNum", builtBlock.NumberU64(),
				"blockHash", builtBlock.Hash(),
				"err", insertErr,
			)
			pp.err = fmt.Errorf("validate built block: %w", insertErr)
			return
		}
		// Bogota requires a built payload to satisfy its own immutable IL view.
		// A candidate's runtime failure cannot excuse a pre-execution-valid
		// omission. Keep the execution-valid block, but do not publish it as
		// the result of an unsatisfied build; failed IDs remain retryable.
		if b.IsHogota(builtBlock.Time()) && len(inclusionListTxs) != 0 {
			satisfied, err := b.checkPayloadInclusionListWithSources(builtBlock.Hash(), inclusionListTxs, buildAttrs.DependencyInclusions)
			if err != nil {
				pp.err = fmt.Errorf("check built inclusion list: %w", err)
				return
			}
			if !satisfied {
				pp.err = fmt.Errorf("built payload does not satisfy inclusion list")
				return
			}
		}
		if err := buildContext.Err(); err != nil {
			pp.err = err
			return
		}
		pp.block, pp.receipts, pp.result = builtBlock, receipts, result

		slog.Info("engine_forkchoiceUpdated: built payload",
			"payloadID", payloadID,
			"blockNumber", builtBlock.NumberU64(),
			"blockHash", builtBlock.Hash(),
			"txCount", len(builtBlock.Transactions()),
		)
	}) {
		cancel()
		pp.err = fmt.Errorf("engine backend closed")
		close(pp.done)
		return payload.ForkchoiceUpdatedResult{}, pp.err
	}

	return payload.ForkchoiceUpdatedResult{
		PayloadStatus: payloadStatus,
		PayloadID:     &payloadID,
	}, nil
}

// ForkchoiceUpdatedV4 processes a forkchoice update with V4 payload attributes.
func (b *EngineBackend) ForkchoiceUpdatedV4(
	fcState payload.ForkchoiceStateV1,
	attrs *payload.PayloadAttributesV4,
) (payload.ForkchoiceUpdatedResult, error) {
	var v3Attrs *payload.PayloadAttributesV3
	if attrs != nil {
		v3Attrs = &attrs.PayloadAttributesV3
	}
	if attrs == nil {
		return b.ForkchoiceUpdated(fcState, nil)
	}
	return b.forkchoiceUpdated(fcState, v3Attrs, attrs.InclusionListTransactions, &attrs.SlotNumber, attrs.TargetGasLimit, attrs.DependencyInclusionMaterials)
}
