package rpcbatch

import (
	"testing"

	rpctypes "github.com/eth2030/eth2030/rpc/types"
)

// panicHandler panics on a specific method to simulate a handler bug.
type panicHandler struct{}

func (panicHandler) HandleRequest(req *rpctypes.Request) *rpctypes.Response {
	if req.Method == "eth_simulateV1" {
		panic("runtime error: nil pointer dereference")
	}
	return rpctypes.NewSuccessResponse(req.ID, "0x539")
}

// TestBatchPanicIsolation verifies a panicking handler fails only that batch
// item instead of crashing the process from an unrecovered goroutine panic.
func TestBatchPanicIsolation(t *testing.T) {
	bh := NewBatchHandler(panicHandler{})
	body := `[
		{"jsonrpc":"2.0","method":"eth_chainId","params":[],"id":1},
		{"jsonrpc":"2.0","method":"eth_simulateV1","params":[],"id":2}
	]`
	responses, err := bh.HandleBatch([]byte(body))
	if err != nil {
		t.Fatalf("HandleBatch: %v", err)
	}
	if len(responses) != 2 {
		t.Fatalf("responses = %d, want 2", len(responses))
	}
	if responses[0].Error != nil {
		t.Fatalf("healthy item failed: %v", responses[0].Error.Message)
	}
	if responses[1].Error == nil {
		t.Fatal("panicking item should return an internal error")
	}
}
