package backend

import (
	"fmt"

	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/types"
)

// payloadSize uses final, execution-authenticated bytes. The omission state
// remains the transaction-end state; withdrawals/system calls only affect size.
func (e *inclusionEndState) payloadSize() (uint64, error) {
	encoded, err := e.bc.BlockAccessList(e.block.Hash())
	if err != nil {
		return 0, err
	}
	requests, available, err := e.bc.BlockExecutionRequests(e.block.Hash())
	if err != nil {
		return 0, err
	}
	header := e.block.Header()
	if !available || header.BlockAccessListHash != nil && len(encoded) == 0 {
		// Older databases may lack requests or may have pruned their BAL.
		// Re-execute the accepted block, including its final system phase,
		// without executing any omitted candidate or changing canonical state.
		parent := e.bc.GetBlock(e.block.ParentHash())
		if parent == nil {
			return 0, fmt.Errorf("payload size reconstruction parent unavailable")
		}
		db, err := e.bc.StateAtBlock(parent)
		if err != nil {
			return 0, err
		}
		db, err = execution.PrepareBlockState(e.bc.Config(), e.block.Time(), db)
		if err != nil {
			return 0, err
		}
		processor := execution.NewStateProcessor(e.bc.Config()).WithGetHash(e.getHash)
		result, err := processor.ProcessWithBAL(e.block, db)
		if readErr := e.readError(db); readErr != nil {
			return 0, readErr
		}
		if err != nil {
			return 0, err
		}
		if err := execution.FinalizeOverlayState(db); err != nil {
			return 0, err
		}
		if db.GetRoot() != header.Root {
			return 0, fmt.Errorf("payload size reconstruction state mismatch")
		}
		if header.RequestsHash != nil && types.ComputeRequestsHash(result.Requests) != *header.RequestsHash {
			return 0, fmt.Errorf("payload size reconstruction requests mismatch")
		}
		if header.BlockAccessListHash != nil {
			if result.BlockAccessList == nil || result.BlockAccessList.Hash() != *header.BlockAccessListHash {
				return 0, fmt.Errorf("payload size reconstruction BAL mismatch")
			}
			encoded, err = result.BlockAccessList.EncodeRLP()
			if err != nil {
				return 0, err
			}
		}
		requests = result.Requests.Encode()
	}
	return types.InclusionPayloadSize(e.block.Transactions(), encoded, requests)
}
