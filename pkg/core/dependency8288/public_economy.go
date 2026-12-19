package dependency8288

import (
	"bytes"
	"log/slog"
	"sync"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

// These are local selection estimates measured on the P0 v6 profile. They
// never change verification, the per-declaration gas charge, or wire limits.
const (
	rawSignatureBytes = 5646
	maxBatchWait      = 12 // payload timestamp seconds, not number of FCUs
)

type economicState struct {
	mu        sync.Mutex
	first     map[types.Hash]uint64
	sizes     [6]int
	slowUntil time.Time
}

func NewEconomicPublicRunner(cfg v6.Config) (*Runner, error) {
	r, err := NewScheduledPublicRunner(cfg)
	if err == nil {
		r.tree.economy = &economicState{}
	}
	return r, err
}
func (r *Runner) EconomicPublic() bool { return r.ScheduledPublic() && r.tree.economy != nil }

func sizeBucket(n int) int {
	for i, width := range [...]int{16, 32, 48, 64, 128} {
		if n <= width {
			return i
		}
	}
	return 5
}

// A canceled remote selection can leave the accelerator busy even after
// the gate is released. Do not immediately resend the same cold batch.
func (s *economicState) backoff(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.slowUntil = now.Add(8 * time.Second)
}
func (s *economicState) cooling(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return now.Before(s.slowUntil)
}

func (s *economicState) observe(count, size int) {
	if count <= 0 || size <= 0 || size > MaxProofBytes {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := sizeBucket(count)
	if s.sizes[i] == 0 {
		s.sizes[i] = size
	} else {
		s.sizes[i] = (3*s.sizes[i] + size + 3) / 4
	}
}

// Only a Builder proof that passed the independent block check is a sample.
// A repeated declaration pays gas again but represents only one signature.
func (r *Runner) ObservePublicBuild(txs []*types.Transaction, proof []byte, ext types.FrameExtensions) {
	if !r.EconomicPublic() || len(proof) == 0 {
		return
	}
	entries, err := publicEntries(txs, ext)
	if err != nil {
		return
	}
	count := len(entries) / 90
	r.tree.economy.observe(count, len(proof))
	slog.Info("P2 verified economics", "proof_sha256", fmtHash(proof), "claims", count, "proof_bytes", len(proof), "saved_bytes", count*rawSignatureBytes-len(proof))
}

type economicChoice struct {
	origins, claims, covered, work, proofBytes int
	cost                                       time.Duration
}

func (c economicChoice) saved() int { return c.claims*rawSignatureBytes - c.proofBytes }
func (c economicChoice) fits(remaining time.Duration) bool {
	return c.origins > 0 && c.work > 0 && c.work <= maxColdChildren && c.cost <= remaining
}

// Keep the largest saving on the fee-ordered frontier. Prefer less work
// when additional origins do not add unique claims. An aged tail can run
// at a loss, but it never overrides the time budget.
func chooseEconomic(options []economicChoice, remaining time.Duration, aged bool) economicChoice {
	var best economicChoice
	for _, c := range options {
		if !c.fits(remaining) || (!aged && c.saved() <= 0) {
			continue
		}
		if best.origins == 0 || c.saved() > best.saved() || (c.saved() == best.saved() && (c.cost < best.cost || c.cost == best.cost && c.origins > best.origins)) {
			best = c
		}
	}
	return best
}

// Age is scoped to the live pool snapshot. A proposal on an earlier branch
// cannot underflow the wait calculation. No state is shared across runners.
func (s *economicState) snapshot(live map[types.Hash][]types.PublicDependency, stamp uint64) ([6]int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make(map[types.Hash]uint64, len(live))
	aged := false
	for id := range live {
		first, ok := s.first[id]
		if !ok || first > stamp {
			first = stamp
		}
		next[id] = first
		if stamp-first >= maxBatchWait {
			aged = true
		}
	}
	s.first = next
	return s.sizes, aged
}

func (t *publicTree) estimate(children []v6.Artifact, raw []byte, selected map[types.PublicDependency]bool, sizes [6]int, n int) economicChoice {
	// Use precisely the compaction paths available to the final prover.
	var work []v6.Artifact
	switch {
	case len(raw) == 0:
		work = t.compact(children, true)
	case len(children) == 0:
		raw, work = t.reuseRecords(raw, true)
	default:
		work = children
	}
	units := len(work) + (len(raw)/5718+15)/16
	count := len(selected)
	c := economicChoice{origins: n, claims: count, work: units}
	if units == 0 || units > maxColdChildren {
		return c
	}
	// A verified exact hit is cheap. A strict subset always needs a prune.
	if len(work) == 1 && len(raw) == 0 && len(work[0].Claims) == count*72 {
		rows := make([]types.PublicDependency, 0, count)
		for row := range selected {
			rows = append(rows, row)
		}
		want, err := v6.Project(types.PublicUnion(rows))
		if err == nil && bytes.Equal(work[0].Claims, want) {
			c.covered = count
			c.proofBytes = len(work[0].Proof)
			c.cost = 250 * time.Millisecond
			return c
		}
	}
	c.covered = count
	for d := raw; len(d) > 0; d = d[5718:] {
		var row types.PublicDependency
		row[18], row[19], row[20], row[21] = 0x81, 0xa3, 36, 32
		copy(row[22:], d[:68])
		if selected[row] {
			c.covered--
		}
	}
	c.cost = time.Duration([...]int{0, 1250, 1700, 2080, 2650, 3200}[units]) * time.Millisecond
	bucket := sizeBucket(count)
	c.proofBytes = sizes[bucket]
	if c.proofBytes == 0 {
		c.proofBytes = [...]int{170000, 183000, 193000, 210000, 217000, 224000}[bucket]
	}
	return c
}

// PlanPublic never takes IDs from a cached node. The original seals may
// include mined transactions, so intersect them with the live IDs first.
func (r *Runner) PlanPublic(wrappers []*VerifiedWrapper, txs []*types.Transaction, stamp uint64, deadline time.Time) map[types.Hash]bool {
	keep := make(map[types.Hash]bool)
	if !r.EconomicPublic() {
		return keep
	}
	start := time.Now()
	live := make(map[types.Hash][]types.PublicDependency)
	for _, tx := range txs {
		if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() {
			rows, err := f.PublicDependencies()
			if err != nil {
				return keep
			}
			live[tx.Hash()] = rows
		}
	}
	if len(live) > MaxScheduledTransactions {
		return keep
	}
	sizes, aged := r.tree.economy.snapshot(live, stamp)
	selected := map[types.PublicDependency]bool{}
	var options []economicChoice
	var children []v6.Artifact
	var raw []byte
	for i, w := range wrappers[:min(64, len(wrappers))] {
		o := w.Origin()
		if o == nil || o.public == nil {
			return keep
		}
		for _, id := range o.ids {
			for _, row := range live[id] {
				selected[row] = true
			}
		}
		if time.Until(deadline) < 250*time.Millisecond || len(selected) > maxPreparedClaims {
			break
		}
		if a := o.public.child; len(a.Proof) > 0 {
			children = append(children, a)
		}
		raw = append(raw, o.public.records...)
		if len(selected) == 0 {
			continue
		}
		c := r.tree.estimate(children, raw, selected, sizes, i+1)
		options = append(options, c)
	}
	remaining := time.Until(deadline)
	cooling := r.tree.economy.cooling(time.Now())
	budget := remaining
	if cooling {
		budget = min(remaining, 300*time.Millisecond)
	}
	best := chooseEconomic(options, budget, aged)
	for _, w := range wrappers[:best.origins] {
		for _, id := range w.Origin().ids {
			if _, ok := live[id]; ok {
				keep[id] = true
			}
		}
	}
	slog.Info("P2 economic selection", "timestamp", stamp, "pool", len(live), "origins", best.origins, "claims", best.claims, "covered", best.covered, "units", best.work, "estimated_saved", best.saved(), "aged", aged, "cooling", cooling, "remaining_us", remaining.Microseconds(), "budget_us", best.cost.Microseconds(), "planning_us", time.Since(start).Microseconds())
	return keep
}
