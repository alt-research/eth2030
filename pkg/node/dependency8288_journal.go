package node

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/state"
)

func (n *Node) initDependency8288Journal() error {
	bc := n.blockchain
	if !bc.Config().IsDependency8288(bc.CurrentBlock().Time()) {
		return nil
	}
	if n.config.DataDir == "" {
		return errors.New("mode5 requires a persistent owned data directory")
	}
	name, newJournal := "dependency8288.json", dependency8288.NewJournal
	if bc.Config().IsPublic8288() {
		name, newJournal = "public8288-v6.json", dependency8288.NewPublicJournal
		if n.dependency8288Runner.ScheduledPublic() {
			newJournal = dependency8288.NewScheduledPublicJournal
		}
	}
	journal, err := newJournal(n.config.ResolvePath(name), bc.Genesis().Hash())
	if err != nil {
		return err
	}
	records, err := journal.Load()
	if err != nil {
		return fmt.Errorf("mode5 journal recovery: %w", err)
	}
	ctx, cancel := context.WithTimeout(n.lifecycleCtx, 2*time.Minute)
	defer cancel()
	for _, record := range records {
		// The file checksum is not crypto authority. Verify the original exact
		// object, then restore its individually still-admissible transactions.
		verified, err := dependency8288.VerifyWrapper(ctx, record.Wrapper, bc.Config().FrameExtensions(bc.CurrentBlock().Time()), nil, n.dependency8288Runner)
		if err != nil {
			return fmt.Errorf("mode5 journal native verification: %w", err)
		}
		if _, err = verified.Select(record.ActiveIDs); err != nil {
			return fmt.Errorf("mode5 journal transaction-ID binding: %w", err)
		}
		for _, id := range record.ActiveIDs {
			if err = n.txPool.RestoreDependency8288(ctx, verified, id); err != nil {
				if ctx.Err() != nil || errors.Is(err, dependency8288.ErrUnavailable) || errors.Is(err, pq8288.ErrUnavailable) {
					return fmt.Errorf("mode5 journal replay unavailable: %w", err)
				}
				if readErr := state.ReadError(bc.State()); readErr != nil {
					return fmt.Errorf("mode5 journal state read: %w", readErr)
				}
				slog.Debug("mode5 journal transaction no longer admissible", "hash", id, "reason", err)
			}
		}
	}
	current, err := n.txPool.Dependency8288Snapshot()
	if err != nil {
		return err
	}
	if err = journal.Commit(current); err != nil {
		return err
	}
	n.txPool.SetDependency8288Persistence(journal.Commit)
	return nil
}
