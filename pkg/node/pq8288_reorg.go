package node

import (
	"log/slog"

	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/types"
)

// Stripped blocks cannot supply their original public-pool witnesses. Recover
// locally admitted complete inputs from the existing journal after an actual
// canonical reorg, then re-run the new head's complete public-pool admission.
// This is local transaction availability, never an execution-validity rule.
func (n *Node) restorePrivatePQReorgWitnesses(oldHead, newHead *types.Block) {
	bc := n.blockchain
	if n.txJournal == nil || !bc.Config().IsPQ8288(newHead.Time()) || oldHead.Hash() == newHead.Hash() || newHead.ParentHash() == oldHead.Hash() {
		return
	}
	ancestor := chain.FindCommonAncestor(bc, oldHead, newHead)
	if ancestor == nil || ancestor.Hash() == oldHead.Hash() {
		return
	}
	wanted := make(map[types.Hash]struct{})
	for block, depth := oldHead, 0; block != nil && block.Hash() != ancestor.Hash() && depth < 128; block, depth = bc.GetBlock(block.ParentHash()), depth+1 {
		for _, tx := range block.Transactions() {
			if tx.UsesPQ8288() && n.txPool.Get(tx.Hash()) == nil && len(wanted) < 8192 {
				wanted[tx.Hash()] = struct{}{}
			}
		}
	}
	if len(wanted) == 0 {
		return
	}
	witnesses, err := n.txJournal.LookupFrameWitnesses(wanted)
	if err != nil {
		slog.Warn("private PQ reorg witness lookup incomplete", "error", err)
	}
	restored := 0
	for id, tx := range witnesses {
		bc.Config().BindProofTransaction(tx, newHead.Time())
		if !tx.UsesPQ8288() || tx.Hash() != id {
			continue
		}
		frame, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			continue
		}
		profile := frame.ProofProfile12714()
		complete := profile != nil
		if profile != nil {
			for i := range profile.Frames {
				if profile.IsStripped8288(i) {
					complete = false
					break
				}
			}
		}
		if !complete {
			continue
		}
		if err := n.txPool.AddLocal(tx); err != nil {
			slog.Debug("private PQ reorg witness not currently admissible", "hash", id, "error", err)
			continue
		}
		restored++
	}
	if restored > 0 {
		slog.Info("restored complete private PQ witnesses after reorg", "transactions", restored, "old_head", oldHead.Hash(), "new_head", newHead.Hash())
	}
}
