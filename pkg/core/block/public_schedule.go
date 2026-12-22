package block

import (
	"context"
	"errors"
	"log/slog"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/types"
)

type publicInputPool interface {
	Public8288Inputs([]types.Hash) ([]*dep.VerifiedWrapper, error)
}

type publicTimedInputPool interface {
	Public8288TimedInputs([]types.Hash) ([]*dep.VerifiedWrapper, map[types.Hash]time.Duration, error)
}

type buildAttempt func(context.Context, bool) (*types.Block, *execution.ProcessResult, error)

// Reserve the end of the lookahead for staging, CL retrieval and publication.
// On a late request, skip optional proofs instead of extending the slot.
// The first attempt rolls back its state snapshot before any fallback.
func scheduledBuild(parent context.Context, slot time.Time, minimum time.Duration, build buildAttempt) (*types.Block, *execution.ProcessResult, error) {
	if err := parent.Err(); err != nil {
		return nil, nil, err
	}
	if d, ok := parent.Deadline(); ok && d.Before(slot) {
		slot = d
	}
	deadline := slot.Add(-200 * time.Millisecond)
	if time.Until(deadline) < minimum {
		return build(parent, true)
	}
	ctx, cancel := context.WithDeadline(parent, deadline)
	defer cancel()
	block, result, err := build(ctx, false)
	if err == nil || parent.Err() != nil || (!errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, dep.ErrUnavailable)) {
		return block, result, err
	}
	slog.Warn("P1 optional proof unavailable, rebuilding from parent", "err", err)
	return build(parent, true)
}

func limitPublicCandidates(ctx context.Context, runner *dep.Runner, pool TxPoolReader, txs []*types.Transaction, stamp, gasLimit uint64, skip bool) []*types.Transaction {
	var ids []types.Hash
	for _, tx := range txs {
		if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() {
			ids = append(ids, tx.Hash())
		}
	}
	if len(ids) == 0 {
		if runner.EconomicPublic() {
			runner.PlanPublic(nil, nil, stamp, gasLimit, time.Now())
		}
		return txs
	}
	var keep map[types.Hash]bool
	if !skip {
		if p, ok := pool.(publicTimedInputPool); ok && runner.PairedPublic() {
			if w, ages, err := p.Public8288TimedInputs(ids); err == nil {
				deadline, _ := ctx.Deadline()
				if runner.DrainStream(ctx, w) {
					keep = runner.PlanPublicTimed(w, txs, stamp, gasLimit, deadline, ages)
				}
			}
		} else if p, ok := pool.(publicInputPool); ok {
			if w, err := p.Public8288Inputs(ids); err == nil {
				deadline, _ := ctx.Deadline()
				if runner.EconomicPublic() {
					keep = runner.PlanPublic(w, txs, stamp, gasLimit, deadline)
				} else {
					keep = runner.BudgetPublic(w, time.Until(deadline))
				}
			}
		}
	}
	out := make([]*types.Transaction, 0, len(txs))
	for _, tx := range txs {
		if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() && !keep[tx.Hash()] {
			continue
		}
		out = append(out, tx)
	}
	slog.Info("P1 candidate schedule", "pool", len(txs), "kept", len(out), "fallback", skip)
	return out
}
