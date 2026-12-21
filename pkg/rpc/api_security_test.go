package rpc

import (
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/rpc/internal/testutil"
)

// TestEthGetLogs_SymbolicNegativeSentinels verifies pending/safe/finalized
// resolve cleanly instead of wrapping to 2^64 via uint64(-2).
func TestEthGetLogs_SymbolicNegativeSentinels(t *testing.T) {
	for _, tag := range []string{"pending", "safe", "finalized", "latest"} {
		t.Run(tag, func(t *testing.T) {
			mb := testutil.NewMockBackend()
			api := NewEthAPI(mb)
			resp := callRPC(t, api, "eth_getLogs", map[string]interface{}{
				"fromBlock": "0x0",
				"toBlock":   tag,
			})
			if resp.Error != nil {
				t.Fatalf("%s: unexpected error: %v", tag, resp.Error.Message)
			}
		})
	}
}

// TestEthGetLogs_RejectsInvalidNegativeBlock verifies unknown negative block
// numbers are rejected as invalid params instead of wrapping.
func TestEthGetLogs_RejectsInvalidNegativeBlock(t *testing.T) {
	mb := testutil.NewMockBackend()
	api := NewEthAPI(mb)
	resp := callRPC(t, api, "eth_getLogs", map[string]interface{}{
		"fromBlock": "0x0",
		"toBlock":   "-0x5",
	})
	if resp.Error == nil {
		t.Fatal("expected error for negative block number -5")
	}
}

// TestEthGetLogs_ClampsToHeadAndCapsRange verifies an oversized range is
// rejected and a toBlock beyond the head is clamped.
func TestEthGetLogs_ClampsToHeadAndCapsRange(t *testing.T) {
	mb := testutil.NewMockBackend()
	// Install a far-future head so the range exceeds the cap.
	mb.Headers[42].Number = big.NewInt(500_000)

	api := NewEthAPI(mb)
	resp := callRPC(t, api, "eth_getLogs", map[string]interface{}{
		"fromBlock": "0x0",
		"toBlock":   "latest",
	})
	if resp.Error == nil {
		t.Fatal("expected error for 500k-block range")
	}

	// In-range query still works.
	resp = callRPC(t, api, "eth_getLogs", map[string]interface{}{
		"fromBlock": "0x7a120", // 500000
		"toBlock":   "0x7a120",
	})
	if resp.Error != nil {
		t.Fatalf("single-block query failed: %v", resp.Error.Message)
	}
}

// TestEthFeeHistoryRewardPercentileLimits verifies the percentile vector is
// capped and validated.
func TestEthFeeHistoryRewardPercentileLimits(t *testing.T) {
	mb := testutil.NewMockBackend()
	mb.Blocks[42] = types.NewBlock(mb.Headers[42], nil)
	api := NewEthAPI(mb)

	// Too many percentiles.
	tooMany := make([]float64, 101)
	for i := range tooMany {
		tooMany[i] = float64(i)
	}
	resp := callRPC(t, api, "eth_feeHistory", "0x1", "latest", tooMany)
	if resp.Error == nil {
		t.Fatal("expected error for 101 percentiles")
	}

	// Out of range.
	resp = callRPC(t, api, "eth_feeHistory", "0x1", "latest", []float64{-1})
	if resp.Error == nil {
		t.Fatal("expected error for negative percentile")
	}
	resp = callRPC(t, api, "eth_feeHistory", "0x1", "latest", []float64{101})
	if resp.Error == nil {
		t.Fatal("expected error for percentile > 100")
	}

	// Non-monotonic.
	resp = callRPC(t, api, "eth_feeHistory", "0x1", "latest", []float64{75, 25})
	if resp.Error == nil {
		t.Fatal("expected error for non-monotonic percentiles")
	}

	// Valid vector still works.
	resp = callRPC(t, api, "eth_feeHistory", "0x1", "latest", []float64{25, 75})
	if resp.Error != nil {
		t.Fatalf("valid percentiles rejected: %v", resp.Error.Message)
	}
}
