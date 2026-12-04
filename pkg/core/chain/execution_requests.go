package chain

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/types"
)

func executionRequestsKey(hash types.Hash) []byte {
	return append([]byte("execution-requests/"), hash[:]...)
}

// BlockExecutionRequests returns execution-validated final request bytes.
// available distinguishes historical missing data from an authenticated empty
// list. Missing data cannot be used as zero bytes in EIP-7805 capacity checks.
func (bc *Blockchain) BlockExecutionRequests(hash types.Hash) (requests [][]byte, available bool, err error) {
	block := bc.GetBlock(hash)
	if block == nil || !bc.HasValidatedBlock(hash) {
		return nil, false, nil
	}
	expected := block.Header().RequestsHash
	if expected == nil || *expected == types.ComputeRequestsHash(nil) {
		return nil, true, nil
	}
	data, err := bc.db.Get(executionRequestsKey(hash))
	if errors.Is(err, rawdb.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, storageFailure(err)
	}
	if err := json.Unmarshal(data, &requests); err != nil {
		return nil, false, err
	}
	if err := types.ValidateExecutionRequestsWire(requests); err != nil {
		return nil, false, err
	}
	if types.ComputeWireRequestsHash(requests) != *expected {
		return nil, false, fmt.Errorf("stored execution requests hash mismatch for %s", hash)
	}
	return requests, true, nil
}
