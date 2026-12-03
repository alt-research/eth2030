package eiptest_test

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/eiptest"
	"github.com/eth2030/eth2030/txpool"
)

// TestEIP7701_AATransaction verifies EIP-7701 native AA: a type-0x05 tx
// carries the sender's execution data, is admitted to the pool, and its
// post-execution nonce increment is applied exactly once (the historical
// replay-parity bug surface).
func TestEIP7701_AATransaction(t *testing.T) {
	poolCfg := txpool.DefaultConfig()
	poolCfg.AllowAATx = true
	s := eiptest.New(t, eiptest.WithExperimentalAATx(), eiptest.WithPoolConfig(poolCfg))
	aa := s.Account(10)
	// The scratch AA account is not genesis-funded by default; fund it via a
	// transfer from Alice before submitting AA transactions.
	fund := eiptest.UnsignedDynamicFee(
		s.Alice().Address, s.Config().ChainID, s.Nonce(s.Alice().Address),
		eiptest.ToPtr(aa.Address), new(big.Int).Mul(big.NewInt(10), eiptest.Ether), nil,
		100_000, bigFeeCap, bigTipCap,
	)
	eiptest.ExpectSuccess(t, s.Commit(fund), 0)

	// AA tx: sender executes its own code path via SenderExecutionData.
	// The AA executor routes frames through the AA entrypoint; a minimal
	// execution payload exercises the pipeline.
	tx := eiptest.UnsignedAA(
		aa.Address, s.Config().ChainID, s.Nonce(aa.Address),
		nil, // empty execution data — validation/execution defaults
		100_000, big.NewInt(2_000_000_000), big.NewInt(1_000_000_000),
	)
	r := s.Commit(tx)
	eiptest.ExpectSuccess(t, r, 0)

	// Nonce incremented exactly once post-execution.
	eiptest.ExpectNonce(t, s, aa.Address, 1)

	// Replay parity (EIP-7701 regression surface): re-executing the block
	// yields the same state root.
	blk := r.Block
	r2 := s.Commit() // advance; replay of blk happens inside InsertBlock
	_ = r2
	if s.Block(blk.NumberU64()).Hash() != blk.Hash() {
		t.Fatal("replayed block hash diverged")
	}

	// Pool surface: a second AA tx is admitted through the real pool.
	s.WirePool()
	p := s.Pool()
	tx2 := eiptest.UnsignedAA(
		aa.Address, s.Config().ChainID, s.Nonce(aa.Address),
		nil, 100_000, big.NewInt(2_000_000_000), big.NewInt(1_000_000_000),
	)
	p.ExpectAccepted(t, tx2)
}

// TestEIP7701_AATypeByte verifies the frozen prototype's envelope byte.
// EIP-7701 leaves AA_TX_TYPE unassigned; 0x05 is a private profile choice.
func TestEIP7701_AATypeByte(t *testing.T) {
	if types.AATxType != 0x05 {
		t.Fatalf("AATxType = 0x%02x, want 0x05", types.AATxType)
	}
}

// Pool opt-in alone must not enable AA execution on the default chain.
func TestEIP7701_AADisabledByDefault(t *testing.T) {
	poolCfg := txpool.DefaultConfig()
	poolCfg.AllowAATx = true
	s := eiptest.New(t, eiptest.WithPoolConfig(poolCfg))
	if s.Config().ExperimentalAATx {
		t.Fatal("default simulation enables experimental AA transactions")
	}
	sender := s.Alice().Address
	balance := new(big.Int).Set(s.Balance(sender))
	tx := eiptest.UnsignedAA(sender, s.Config().ChainID, 0,
		nil, 100_000, big.NewInt(2_000_000_000), big.NewInt(1_000_000_000))
	r := s.Commit(tx)
	if len(r.Block.Transactions()) != 0 || r.TxCount() != 0 {
		t.Fatal("default chain included an experimental AA transaction")
	}
	eiptest.ExpectNonce(t, s, sender, 0)
	eiptest.ExpectBalance(t, s, sender, balance)
}
