package node

import (
	"context"
	"log/slog"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
)

// prepareMode5 starts public-witness work before builder selection. Speculative
// artifacts remain private; normal selection and header checks authorize use.
func (m *mode5Network) prepareMode5(ctx context.Context, runner *dependency8288.Runner) {
	defer m.node.background.Done()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	inflight := make(map[*dependency8288.VerifiedWrapper]bool)
	done := make(chan []*dependency8288.VerifiedWrapper, 2)
	active, cursor, dispatched, peerCursor := 0, 0, 0, 0
	var firstPending time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case origins := <-done:
			active--
			for _, origin := range origins {
				delete(inflight, origin)
			}
		case <-ticker.C:
			if active >= 2 {
				continue
			}
			views := m.node.txPool.Dependency8288PreparationViews()
			if len(views) == 0 {
				continue
			}
			var raw []dependency8288.Signature
			var selected []*dependency8288.VerifiedWrapper
			// Reserve a parent opportunity under continuous raw arrivals.
			parentTurn := dispatched%4 == 3
			for count := 0; !parentTurn && count < len(views); count++ {
				view := views[cursor%len(views)]
				cursor = (cursor + 1) % len(views)
				if inflight[view] {
					continue
				}
				_, signatures := view.ProvingInputs()
				missing := runner.NeedsPreparation(signatures)
				if len(raw)+len(missing) > 16 {
					break
				}
				if len(missing) != 0 {
					raw = append(raw, missing...)
					selected = append(selected, view)
				}
			}
			for _, origin := range selected {
				inflight[origin] = true
			}
			stageOnly := false
			if len(raw) > 0 {
				if firstPending.IsZero() {
					firstPending = time.Now()
				}
				stageOnly = len(raw) < 16 && time.Since(firstPending) < 400*time.Millisecond
				if !stageOnly {
					firstPending = time.Time{}
				}
			} else if !parentTurn {
				firstPending = time.Time{}
			}
			active++
			dispatched++
			peerStart := peerCursor
			peerCursor = (peerCursor + min(4, len(views))) % len(views)
			m.node.background.Add(1)
			go func() {
				defer m.node.background.Done()
				job, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()
				var err error
				if stageOnly {
					err = runner.StagePreparation(job, raw)
				} else if len(raw) > 0 {
					err = runner.Prepare(job, raw)
				} else {
					var worked bool
					worked, err = runner.PrepareParent(job)
					for i := 0; !worked && err == nil && i < min(4, len(views)); i++ {
						view := views[(peerStart+i)%len(views)]
						children, _ := view.ProvingInputs()
						for _, a := range children {
							if err = runner.PrepareArtifact(job, a); err != nil {
								break
							}
						}
						if err != nil {
							break
						}
					}
					if !worked && err == nil {
						_, err = runner.PrepareParent(job)
					}
				}
				if err != nil && ctx.Err() == nil {
					slog.Debug("mode5 early proof unavailable", "err", err)
				}
				select {
				case done <- selected:
				case <-ctx.Done():
				}
			}()
		}
	}
}
