package config

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func gateTestTx(t *testing.T, txType byte) *types.Transaction {
	t.Helper()
	to := types.BytesToAddress([]byte{0x01})
	switch txType {
	case types.LegacyTxType:
		return types.NewTransaction(&types.LegacyTx{Gas: 21000, GasPrice: big.NewInt(1), To: &to, Value: new(big.Int)})
	case types.AATxType:
		return types.NewTransaction(&types.AATx{Sender: to, MaxFeePerGas: big.NewInt(1), MaxPriorityFeePerGas: big.NewInt(1), SenderValidationGas: 1, SenderExecutionGas: 1})
	case types.LocalTxType:
		return types.NewLocalTx(big.NewInt(1), 0, &to, new(big.Int), 21000, big.NewInt(1), big.NewInt(1), nil, nil)
	case types.MultiDimFeeTxType:
		return types.NewTransaction(&types.MultiDimFeeTx{GasLimit: 21000, To: &to, Value: new(big.Int),
			MaxFeesPerGas:      [3]*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)},
			PriorityFeesPerGas: [3]*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)}})
	case types.PQTransactionType:
		return types.NewTransaction(&types.PQTransaction{})
	default:
		t.Fatalf("unsupported test type 0x%02x", txType)
	}
	return nil
}

// TestValidateBlockTransactionType covers the EIP-2718 block allowlist.
func TestValidateBlockTransactionType(t *testing.T) {
	number := big.NewInt(1)

	t.Run("standard types always structurally permitted", func(t *testing.T) {
		c := &ChainConfig{}
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.LegacyTxType), number, 0); err != nil {
			t.Fatalf("legacy: %v", err)
		}
	})

	t.Run("AA gated by ExperimentalAATx", func(t *testing.T) {
		c := &ChainConfig{}
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.AATxType), number, 0); !errors.Is(err, ErrTxTypeNotPermitted) {
			t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
		}
		c.ExperimentalAATx = true
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.AATxType), number, 0); err != nil {
			t.Fatalf("opted-in AA rejected: %v", err)
		}
	})

	t.Run("LocalTx gated by ExperimentalLocalTx", func(t *testing.T) {
		c := &ChainConfig{}
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.LocalTxType), number, 0); !errors.Is(err, ErrTxTypeNotPermitted) {
			t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
		}
		c.ExperimentalLocalTx = true
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.LocalTxType), number, 0); err != nil {
			t.Fatalf("opted-in LocalTx rejected: %v", err)
		}
	})

	t.Run("MultiDimFeeTx gated by Glamsterdan", func(t *testing.T) {
		c := &ChainConfig{}
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.MultiDimFeeTxType), number, 0); !errors.Is(err, ErrTxTypeNotPermitted) {
			t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
		}
		zero := uint64(0)
		c.GlamsterdanTime = &zero
		c.TerminalTotalDifficulty = big.NewInt(0)
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.MultiDimFeeTxType), number, 0); err != nil {
			t.Fatalf("Glamsterdan MultiDimFeeTx rejected: %v", err)
		}
	})

	t.Run("PQ gated by I+", func(t *testing.T) {
		c := &ChainConfig{}
		if err := c.ValidateBlockTransactionType(gateTestTx(t, types.PQTransactionType), number, 0); !errors.Is(err, ErrTxTypeNotPermitted) {
			t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
		}
	})
}
