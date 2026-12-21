package node

import (
	"context"
	"log/slog"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// A discarded P0 block retains the proof of its entire union, even after
// individual Mode 0 signatures have been evicted from the pool. Reverify
// that union locally before selecting any transactions for the new head.
// This is best effort pool maintenance. Never ask a prover or roll back FCU.
func (n *Node) restorePublic8288(old, head *types.Block) {
	bc := n.blockchain
	if !n.dependency8288Runner.IsPublic() || !bc.Config().IsPublic8288() || old == nil || head == nil ||
		old.Hash() == head.Hash() || head.ParentHash() == old.Hash() {
		return
	}
	// Bound the work on the forkchoice path, including deep sync jumps.
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	var orphaned []*types.Block
	for b := old; b != nil && len(orphaned) < 8 && ctx.Err() == nil; b = bc.GetBlock(b.ParentHash()) {
		if canonical := bc.GetBlockByNumber(b.NumberU64()); canonical != nil && canonical.Hash() == b.Hash() {
			break
		}
		orphaned = append(orphaned, b)
	}
	// Older blocks and earlier transactions may supply nonce predecessors.
	remaining := 64
	for i := len(orphaned) - 1; i >= 0 && remaining > 0 && ctx.Err() == nil; i-- {
		b := orphaned[i]
		var txs []*types.Transaction
		for _, tx := range b.Transactions() {
			if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.IsPublic8288() && f.HasDependencyFrames8288() {
				txs = append(txs, tx)
			}
		}
		if len(txs) == 0 || len(txs) > dep.MaxWrapperTransactions {
			continue
		}
		proof, ok, err := bc.DependencyProof8288(b.Hash())
		if err != nil || !ok || len(proof) == 0 {
			continue
		}
		raw, err := dep.EncodePublicWrapper(txs, nil, proof)
		if err != nil {
			continue
		}
		original, err := dep.VerifyWrapper(ctx, raw, bc.Config().FrameExtensions(head.Time()), nil, n.dependency8288Runner)
		if err != nil {
			slog.Debug("orphaned P0 proof unavailable", "block", b.Hash(), "error", err)
			continue
		}
		for _, tx := range txs {
			if ctx.Err() != nil || remaining == 0 || bc.CurrentBlock().Hash() != head.Hash() {
				return
			}
			id := tx.Hash()
			if n.txPool.Get(id) != nil {
				continue
			}
			remaining--
			view, err := original.Select([]types.Hash{id})
			if err == nil {
				err = n.txPool.AdmitVerifiedDependency8288(ctx, view)
			}
			if err == nil {
				slog.Info("restored public P0 transaction", "hash", id, "origin", b.Hash())
			}
		}
	}
}
