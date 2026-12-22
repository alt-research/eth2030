package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"slices"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

const (
	rc3Slot     = 4 * time.Second
	cadence     = 2 * rc3Slot
	sendPhase   = 660 * time.Millisecond
	latestPhase = 800 * time.Millisecond
)

// A proposal opens 1s into a slot. Sending at +0.66s makes the wrapper
// ~4.34s old at the next opening. That clears both the 3s paired age
// threshold and the extra small-loss deferral, without racing the cutoff.
func sendAt(now, last, genesis time.Time) time.Time {
	// Anchor to the previous slot, not to the end of fsync or the RPC.
	// Otherwise even 5ms of wake-up jitter adds an extra slot every few
	// minutes. Allow at most 100ms of phase correction.
	earliest := now
	if !last.IsZero() {
		grid := last.Add(cadence - last.Sub(genesis)%rc3Slot + sendPhase)
		earliest = later(now, later(grid, last.Add(cadence-100*time.Millisecond)))
	}
	phase := earliest.Sub(genesis) % rc3Slot
	if phase > latestPhase {
		return earliest.Add(rc3Slot - phase + sendPhase)
	}
	if phase < sendPhase {
		return earliest.Add(sendPhase - phase)
	}
	return earliest
}

func later(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}
	return a
}

func waitUntil(ctx context.Context, t time.Time) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(t)):
		return ctx.Err()
	}
}

// A queue entry is private, not an RPC intent. Only a successful dual-EL
// check of every exact transaction (including fees) can promote it.
func matches(batch *submission, txs []*types.Transaction, nonces []uint64) bool {
	if batch == nil || len(batch.Wire) == 0 || len(txs) == 0 || len(txs) != len(batch.IDs) || len(nonces) != len(txs) || !slices.Equal(batch.Nonces, nonces) {
		return false
	}
	ids := make([]types.Hash, len(txs))
	for i, tx := range txs {
		ids[i] = tx.Hash()
	}
	slices.SortFunc(ids, func(a, b types.Hash) int { return bytes.Compare(a[:], b[:]) })
	return slices.Equal(ids, batch.IDs)
}

// Only these fixed, fee-only P0 transactions are predictable. Never
// speculate across a gap, a different allocation or a second pending batch.
func successor(st *state, fee *big.Int) ([]*types.Transaction, []uint64, error) {
	if st.Pending == nil || st.Staged != nil || len(st.Pending.Nonces) != len(st.Wallets) {
		return nil, nil, errors.New("invalid predecessor")
	}
	nonces := slices.Clone(st.Pending.Nonces)
	txs := make([]*types.Transaction, len(nonces))
	for i, nonce := range nonces {
		if nonce >= ^uint64(0)-1 {
			return nil, nil, errors.New("nonce exhausted")
		}
		nonces[i]++
		tx, err := candidate(st.Wallets[i], nonces[i], fee)
		if err != nil {
			return nil, nil, err
		}
		txs[i] = tx
	}
	return txs, nonces, nil
}

func sendPaced(ctx context.Context, n network, v *vault, st *state, runner *dep.Runner, pkg, digest string, genesis types.Hash, fee *big.Int, timeout time.Duration, batches int, session, path string) error {
	if len(st.Wallets) != 16 || st.Pending != nil || (len(st.Next) != 0 && len(st.Next) != 16) {
		return errors.New("paced mode requires 16 wallets with no unresolved submission")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m struct {
		Beacon struct {
			Time int64 `json:"genesis_time,string"`
		} `json:"beacon"`
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != digest || json.Unmarshal(raw, &m) != nil || m.Beacon.Time <= 0 || m.Beacon.Time > time.Now().Unix() {
		return errors.New("invalid RC3 genesis time")
	}
	base := time.Unix(m.Beacon.Time, 0)
	var last time.Time
	if st.LastAttempt != 0 {
		last = time.Unix(0, st.LastAttempt)
		if last.After(time.Now()) {
			return errors.New("clock predates previous submission")
		}
	}
	var elapsed time.Duration
	stage := func(txs []*types.Transaction, nonces []uint64) error {
		started := time.Now()
		job, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		wire, ids, err := prove(job, runner, pkg, st.Wallets, txs)
		if err != nil {
			return err
		}
		elapsed = time.Since(started)
		st.Manifest = digest
		st.Staged = &submission{IDs: ids, Nonces: nonces, Wire: wire}
		if err = v.save(st); err != nil {
			return err
		}
		event("staged", map[string]any{"nonces": nonces, "sign_and_prove_ms": elapsed.Milliseconds(), "pending": st.Pending != nil})
		return nil
	}
	if st.Staged == nil {
		txs, nonces, err := n.prepare(ctx, st, fee)
		if err != nil {
			return err
		}
		if err = stage(txs, nonces); err != nil {
			return err
		}
	} else {
		// A recovered local stage is never resubmitted as Pending.
		wrapped, err := dep.VerifyWrapper(ctx, st.Staged.Wire, extensions, nil, runner)
		if err != nil || !slices.Equal(wrapped.IDs(), st.Staged.IDs) {
			return errors.New("invalid recovered stage")
		}
	}
	for i := 0; batches == 0 || i < batches; i++ {
		if err = releaseStage(ctx, n, v, st, base, last, genesis, fee); err != nil {
			return err
		}
		event("prepared", map[string]any{"mode": 1, "route": "cuda", "session": session, "tx": idsOf(st.Pending), "nonces": st.Pending.Nonces, "wire_bytes": len(st.Pending.Wire), "sha256": fmt.Sprintf("%x", sha256.Sum256(st.Pending.Wire)), "sign_and_prove_ms": elapsed.Milliseconds()})
		last = time.Now()
		if err = n[0].submit(ctx, st.Pending); err != nil {
			return fmt.Errorf("pending, use resume: %w", err)
		}
		event("accepted", map[string]any{"count": len(st.Pending.IDs), "phase_ms": last.Sub(base).Milliseconds() % 4000})
		// Work during the existing receipt wait. The vault lock stays held.
		// There is never a second network submission in flight.
		var stageErr error
		if batches == 0 || i+1 < batches {
			txs, nonces, e := successor(st, fee)
			if e == nil {
				e = stage(txs, nonces)
			}
			stageErr = e
		}
		if err = confirmEvery(ctx, n, v, st, timeout, 100*time.Millisecond); err != nil {
			return fmt.Errorf("pending, use resume: %w", err)
		}
		if stageErr != nil {
			return fmt.Errorf("successor preparation: %w", stageErr)
		}
	}
	return nil
}

func releaseStage(ctx context.Context, n network, v *vault, st *state, base, last time.Time, genesis types.Hash, fee *big.Int) error {
	if st.Pending != nil || st.Staged == nil {
		return errors.New("expected only a local stage")
	}
	for {
		now := time.Now()
		if now.Before(base) || (!last.IsZero() && now.UnixNano() < last.UnixNano()) {
			return errors.New("clock moved behind submission")
		}
		target := sendAt(now, last, base)
		if err := waitUntil(ctx, target.Add(-150*time.Millisecond)); err != nil {
			return err
		}
		if err := n.check(ctx, genesis); err != nil {
			return err
		}
		txs, nonces, err := n.prepare(ctx, st, fee)
		if err != nil {
			return err
		}
		if !matches(st.Staged, txs, nonces) {
			return errors.New("staged transactions no longer match live wallets, fees or nonces")
		}
		if err = waitUntil(ctx, target); err != nil {
			return err
		}
		wall := time.Now()
		if wall.UnixNano() < target.UnixNano() || wall.UnixNano()-target.UnixNano() > int64(latestPhase-sendPhase) || wall.Sub(base)%rc3Slot > latestPhase {
			event("deferred", map[string]any{"reason": "missed slot phase"})
			continue
		}
		st.LastAttempt = wall.UnixNano()
		st.Pending, st.Staged = st.Staged, nil
		return v.save(st)
	}
}
