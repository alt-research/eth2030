package backend

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	rpctypes "github.com/eth2030/eth2030/rpc/types"
)

// TestParseSimulationMessageGasPolicy documents the intentional uncapped
// caller-supplied gas policy (merged Geth call policy): resource exhaustion is
// bounded by the MaxMemorySize gas-accounting cap and context cancellation.
func TestParseSimulationMessageGasPolicy(t *testing.T) {
	header := &types.Header{
		Number:   big.NewInt(1),
		GasLimit: 30_000_000,
		Time:     1000,
		BaseFee:  big.NewInt(1),
	}
	base := state.NewMemoryStateDB()

	huge := "0xffffffffffffffff"
	msg, err := parseSimulationMessage(rpctypes.CallArgs{Gas: &huge}, header, base, config.TestConfig)
	if err != nil {
		t.Fatalf("parseSimulationMessage: %v", err)
	}
	if msg.GasLimit != 0xffffffffffffffff {
		t.Fatalf("gas limit = %d, want caller-supplied value", msg.GasLimit)
	}

	// A modest explicit gas value passes through unchanged.
	small := "0x5208"
	msg, err = parseSimulationMessage(rpctypes.CallArgs{Gas: &small}, header, base, config.TestConfig)
	if err != nil {
		t.Fatalf("parseSimulationMessage: %v", err)
	}
	if msg.GasLimit != 21000 {
		t.Fatalf("gas limit = %d, want 21000", msg.GasLimit)
	}
}

// TestParseSimulationMessageAuthorizationListRequiresRecipient verifies a
// set-code simulation with authorizationList but no recipient is rejected
// instead of dereferencing a nil To downstream.
func TestParseSimulationMessageAuthorizationListRequiresRecipient(t *testing.T) {
	header := &types.Header{
		Number:   big.NewInt(1),
		GasLimit: 30_000_000,
		Time:     1000,
		BaseFee:  big.NewInt(1),
	}
	base := state.NewMemoryStateDB()

	_, err := parseSimulationMessage(rpctypes.CallArgs{
		AuthorizationList: []rpctypes.RPCAuthorization{},
	}, header, base, config.TestConfig)
	if err == nil {
		t.Fatal("expected error for authorizationList without recipient")
	}
}
