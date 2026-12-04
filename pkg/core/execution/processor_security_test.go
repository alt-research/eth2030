package execution

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func newAATxForGateTest(sender types.Address) *types.Transaction {
	return types.NewTransaction(&types.AATx{
		ChainID:              big.NewInt(1),
		Nonce:                0,
		Sender:               sender,
		SenderValidationGas:  50_000,
		SenderExecutionGas:   21_000,
		MaxPriorityFeePerGas: big.NewInt(1),
		MaxFeePerGas:         big.NewInt(2),
		SenderValidationData: []byte{},
		SenderExecutionData:  []byte{},
	})
}

// TestApplyTransactionRejectsAATxWithoutOptIn verifies the EIP-2718 allowlist:
// an AA envelope in an untrusted block must not execute (and drain fees from
// an unauthenticated sender) unless the chain config opts in.
func TestApplyTransactionRejectsAATxWithoutOptIn(t *testing.T) {
	cfg := *config.TestConfig
	cfg.ExperimentalAATx = false

	sender := types.HexToAddress("0x1111")
	statedb := state.NewMemoryStateDB()
	statedb.AddBalance(sender, new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)))

	tx := newAATxForGateTest(sender)
	header := newTestHeader()
	gp := new(gaspool.GasPool).AddGas(header.GasLimit)

	_, _, err := applyTransactionInternal(&cfg, nil, statedb, header, tx, gp, nil, nil)
	if !errors.Is(err, config.ErrTxTypeNotPermitted) {
		t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
	}
}

// TestApplyTransactionRejectsUnsignedLocalTx verifies a wire-decoded LocalTx
// (no cached sender) cannot execute as address(0): the signer error is no
// longer swallowed.
func TestApplyTransactionRejectsUnsignedLocalTx(t *testing.T) {
	cfg := *config.TestConfig
	cfg.ExperimentalLocalTx = true // even with the gate open, no sender => reject

	to := types.HexToAddress("0x2222")
	tx := types.NewLocalTx(big.NewInt(1337), 0, &to, big.NewInt(1), 21000, big.NewInt(1), big.NewInt(100), nil, nil)
	if tx.Sender() != nil {
		t.Fatal("test requires no cached sender")
	}

	statedb := state.NewMemoryStateDB()
	header := newTestHeader()
	gp := new(gaspool.GasPool).AddGas(header.GasLimit)

	_, _, err := applyTransactionInternal(&cfg, nil, statedb, header, tx, gp, nil, nil)
	if err == nil {
		t.Fatal("unsigned LocalTx executed; sender cache swallowed the signer error")
	}
}

// TestApplyTransactionRejectsLocalTxWithoutOptIn verifies the chain-level
// gate for type 0x08.
func TestApplyTransactionRejectsLocalTxWithoutOptIn(t *testing.T) {
	cfg := *config.TestConfig
	cfg.ExperimentalLocalTx = false

	sender := types.HexToAddress("0x3333")
	to := types.HexToAddress("0x4444")
	tx := types.NewLocalTx(big.NewInt(1337), 0, &to, big.NewInt(1), 21000, big.NewInt(1), big.NewInt(100), nil, nil)
	tx.SetSender(sender)

	statedb := state.NewMemoryStateDB()
	statedb.AddBalance(sender, new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)))
	header := newTestHeader()
	gp := new(gaspool.GasPool).AddGas(header.GasLimit)

	_, _, err := applyTransactionInternal(&cfg, nil, statedb, header, tx, gp, nil, nil)
	if !errors.Is(err, config.ErrTxTypeNotPermitted) {
		t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
	}
}

// TestApplyTransactionRejectsMultiDimFeeTxBeforeGlamsterdan verifies the
// EIP-7706 envelope is fork-gated.
func TestApplyTransactionRejectsMultiDimFeeTxBeforeGlamsterdan(t *testing.T) {
	sender := types.HexToAddress("0x5555")
	to := types.HexToAddress("0x6666")
	tx := types.NewTransaction(&types.MultiDimFeeTx{
		ChainID:            config.TestConfig.ChainID,
		Nonce:              0,
		GasLimit:           21000,
		To:                 &to,
		Value:              new(big.Int),
		MaxFeesPerGas:      [3]*big.Int{big.NewInt(2), big.NewInt(1), big.NewInt(1)},
		PriorityFeesPerGas: [3]*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)},
	})
	tx.SetSender(sender)

	statedb := state.NewMemoryStateDB()
	statedb.AddBalance(sender, new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18)))
	header := newTestHeader() // TestConfig: GlamsterdanTime = nil
	gp := new(gaspool.GasPool).AddGas(header.GasLimit)

	_, _, err := applyTransactionInternal(config.TestConfig, nil, statedb, header, tx, gp, nil, nil)
	if !errors.Is(err, config.ErrTxTypeNotPermitted) {
		t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
	}
}
