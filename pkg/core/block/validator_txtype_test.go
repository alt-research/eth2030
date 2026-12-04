package block

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
)

// TestValidateBody_RejectsUngatedTxType verifies the block-body EIP-2718
// allowlist: an AA envelope must be rejected at body validation when the
// chain config does not opt in, even if the tx root matches.
func TestValidateBody_RejectsUngatedTxType(t *testing.T) {
	cfg := *config.TestConfig
	cfg.ExperimentalAATx = false
	v := NewBlockValidator(&cfg)

	sender := types.HexToAddress("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	tx := types.NewTransaction(&types.AATx{
		ChainID:              big.NewInt(1337),
		Nonce:                0,
		Sender:               sender,
		SenderValidationGas:  50_000,
		SenderExecutionGas:   21_000,
		MaxPriorityFeePerGas: big.NewInt(1),
		MaxFeePerGas:         big.NewInt(2),
	})
	txs := []*types.Transaction{tx}

	header := makeValidParent()
	header.TxHash = computeTxsRoot(txs)
	withdrawalsRoot := types.EmptyRootHash
	header.WithdrawalsHash = &withdrawalsRoot
	blk := types.NewBlock(header, &types.Body{
		Transactions: txs,
		Withdrawals:  []*types.Withdrawal{},
	})

	err := v.ValidateBody(blk)
	if !errors.Is(err, config.ErrTxTypeNotPermitted) {
		t.Fatalf("err = %v, want ErrTxTypeNotPermitted", err)
	}
}

// TestValidateBody_AcceptsOptedInExperimentalTx verifies the same body passes
// the type gate when the chain config opts in (later checks may still apply).
func TestValidateBody_AcceptsOptedInExperimentalTx(t *testing.T) {
	cfg := *config.TestConfig // ExperimentalAATx = true
	v := NewBlockValidator(&cfg)

	sender := types.HexToAddress("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	tx := types.NewTransaction(&types.AATx{
		ChainID:              big.NewInt(1337),
		Nonce:                0,
		Sender:               sender,
		SenderValidationGas:  50_000,
		SenderExecutionGas:   21_000,
		MaxPriorityFeePerGas: big.NewInt(1),
		MaxFeePerGas:         big.NewInt(2),
	})
	txs := []*types.Transaction{tx}

	header := makeValidParent()
	header.TxHash = computeTxsRoot(txs)
	withdrawalsRoot := types.EmptyRootHash
	header.WithdrawalsHash = &withdrawalsRoot
	blk := types.NewBlock(header, &types.Body{
		Transactions: txs,
		Withdrawals:  []*types.Withdrawal{},
	})

	if err := v.ValidateBody(blk); err != nil {
		t.Fatalf("opted-in AA tx rejected: %v", err)
	}
}
