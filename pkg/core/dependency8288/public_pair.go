package dependency8288

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/gofrs/flock"
)

// The two clients have separate transport gates and worker lifetimes. Only
// immutable, locally verified Mode 1 artifacts may cross the second route.
type publicPair struct {
	stream      *publicStream
	lowCapacity bool
	client      *v6.Client
	secondary   publicProve
	verify      func(context.Context, v6.Artifact) error
	lease       string

	health       sync.Mutex
	limitedUntil time.Time
	healthyPairs int
	nextProbe    time.Time
	probing      bool
	// Protected by the tree's single preparer reservation.
	unavailable [2]time.Time
}

func (r *Runner) PairedPublic() bool { return r.EconomicPublic() && r.tree.pair != nil }

func CheckPublicPair(backend, primary, secondary, dir string) error {
	if backend != "cuda" || !filepath.IsAbs(primary) || !filepath.IsAbs(secondary) || filepath.Clean(primary) == filepath.Clean(secondary) || !filepath.IsAbs(dir) {
		return errors.New("public8288 pair requires two distinct absolute CUDA socket paths and a shared absolute directory")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return errors.New("public8288 pair admission directory unavailable")
	}
	a, e1 := os.Stat(primary)
	b, e2 := os.Stat(secondary)
	// Either sidecar may be restarting. Never require a live provider to import.
	if e1 == nil && a.Mode()&os.ModeSocket == 0 || e2 == nil && b.Mode()&os.ModeSocket == 0 || e1 == nil && e2 == nil && os.SameFile(a, b) {
		return errors.New("invalid or aliased public8288 pair sockets")
	}
	return nil
}

func NewPairedPublicRunner(cfg v6.Config, secondary, dir string) (*Runner, error) {
	return NewPairedPublicRunnerWithCapacity(cfg, secondary, dir, false)
}

// NewPairedPublicRunnerWithCapacity optionally applies the reduced planning
// ceiling to this tenant for the lifetime of the runner.
func NewPairedPublicRunnerWithCapacity(cfg v6.Config, secondary, dir string, lowCapacity bool) (*Runner, error) {
	if cfg.Session == "" {
		return nil, errors.New("paired preparation requires a v6 session")
	}
	if err := CheckPublicPair(cfg.Backend, cfg.Socket, secondary, dir); err != nil {
		return nil, err
	}
	cfg.SingleAttemptAGG3 = true
	r, err := NewEconomicPublicRunner(cfg)
	if err != nil {
		return nil, err
	}
	cfg.Socket = secondary
	// The secondary does not own or evict the primary's persistent cache.
	cfg.CacheDir = ""
	client, err := v6.New(cfg)
	if err != nil {
		r.Close()
		return nil, err
	}
	r.tree.pair = &publicPair{lowCapacity: lowCapacity, client: client, secondary: client.Prove, verify: r.public.VerifyPrepared, lease: filepath.Join(dir, "public8288-preparation.lock")}
	if base := os.Getenv("ETH2030_PUBLIC8288_STREAM_DIR"); base != "" {
		info, e := os.Stat(base)
		if e != nil || !filepath.IsAbs(base) || !info.IsDir() || info.Mode().Perm()&0077 != 0 || lowCapacity {
			r.Close()
			return nil, errors.New("streaming requires a private absolute directory and full capacity")
		}
		sub := filepath.Join(base, fmt.Sprintf("%x", cfg.Scope))
		if e = os.MkdirAll(sub, 0700); e != nil {
			r.Close()
			return nil, e
		}
		r.tree.pair.stream = &publicStream{dir: sub}
	}
	return r, nil
}

// A pending worker restart gets the next free lease ahead of another
// speculative inventory. Announce it with a shared kernel lock. Ordinary
// preparers check the exclusive gate only for one nonblocking attempt and
// release it before sleeping. Neither file contains tenant or chain data.
func (p *publicPair) admit(ctx context.Context, lease *flock.Flock, recovery bool) (bool, error) {
	const poll = 50 * time.Millisecond
	gate := flock.New(p.lease + ".priority")
	defer gate.Close()
	if recovery {
		ok, err := gate.TryRLockContext(ctx, poll)
		if !ok || err != nil {
			return false, err
		}
		return lease.TryLockContext(ctx, poll)
	}
	for {
		ok, err := gate.TryLockContext(ctx, poll)
		if !ok || err != nil {
			return false, err
		}
		ok, err = lease.TryLock()
		if ok || err != nil {
			return ok, err
		}
		if err := gate.Unlock(); err != nil {
			return false, err
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(2 * poll):
		}
	}
}

// Bound speculative work by both distinct claims and real proof inputs.
// A fresh snapshot may have grown after a partial success. Keep a completed
// pair and combine only the two outstanding leaves on the next wake.
func (t *publicTree) warmPairs(parts []v6.Artifact, now time.Time) bool {
	if t.pair == nil || t.economy == nil || len(parts) < reducedUnits || len(parts) > 2*reducedUnits ||
		t.pair.limit(now) == 0 || t.economy.cooling(now) {
		return false
	}
	total := 0
	for _, a := range parts {
		if len(a.Proof) == 0 || len(a.Claims) == 0 || len(a.Claims)%72 != 0 || len(a.Claims) > 16*72 {
			return false
		}
		total += len(a.Claims)
	}
	claims := len(publicUnion(parts)) / 72
	if claims*72 != total {
		return false
	}
	price := t.economy.price(claims)
	if len(parts) == reducedUnits {
		// An extra leaf may arrive before the next foreground selection.
		// Precompute a complete, near-break-even pair once. This is useful
		// even if no third leaf arrives: the due payload can reuse it.
		// Do not grant the pair an early or unprofitable inclusion.
		return claims == 32 && price <= (claims+1)*rawSignatureBytes
	}
	return claims*rawSignatureBytes > price
}

// Leave 200 ms of the four-second interval unallocated. A 1.9 s
// first pair still has room for the complete second-pair estimate.
// Earlier caller deadlines and foreground cancellation always win.
const pairWaveBudget = pairedLeadAge - 200*time.Millisecond

func canStartPair(remaining time.Duration) bool {
	return remaining >= pairWorkEstimate
}

// Share the inventory lease only for one-lane work. Two tenants may
// each use their assigned primary, without acquiring the other tenant's
// GPU or starting a cold partner verifier on the critical path. Ordinary
// cold inventories and recovery retain exclusive access. No queue here:
// an unavailable slot is cheaper to skip than a nearly expired RPC.
func (p *publicPair) waveSlot(lease *flock.Flock) (*flock.Flock, error) {
	gate := flock.New(p.lease + ".priority")
	defer gate.Close()
	if ok, err := gate.TryLock(); !ok || err != nil {
		return nil, err
	}
	if ok, err := lease.TryRLock(); !ok || err != nil {
		return nil, err
	}
	for _, suffix := range []string{".wave0", ".wave1"} {
		slot := flock.New(p.lease + suffix)
		ok, err := slot.TryLock()
		if ok && err == nil {
			return slot, nil
		}
		slot.Close()
		if err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// A host-local lease limits cooperating ELs to a single cold inventory.
// It never guards admission, import, or a foreground selection. Process exit
// releases the kernel lock. No data or authorizations live in the lock file.
func (t *publicTree) preparePaired(parent context.Context, work []v6.Artifact, primary publicProve, original int) (stats v6.Stats, err error) {
	small := original <= maxColdChildren
	timeout := 75 * time.Second
	if small {
		// Includes host lease contention. Never retry on another lane or
		// join in the background on this four-second proposal cadence.
		timeout = pairWaveBudget
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	lease := flock.New(t.pair.lease)
	defer lease.Close()
	waiting := time.Now()
	if small {
		slot, err := t.pair.waveSlot(lease)
		if err != nil || slot == nil {
			return stats, publicError(err)
		}
		defer slot.Close()
	} else if ok, err := t.pair.admit(ctx, lease, false); err != nil || !ok {
		if err == nil {
			err = ErrUnavailable
		}
		return stats, publicError(err)
	}
	start := time.Now()
	var calls int
	defer func() {
		slog.Info("P3 preparation", "children", original, "compacted", len(work), "wait_us", start.Sub(waiting).Microseconds(), "elapsed_us", time.Since(start).Microseconds(), "calls", calls, "trees", stats.Trees, "success", err == nil)
	}()
	lanes := [2]publicProve{primary, t.pair.secondary}
	var mu sync.Mutex
	// Max fan-in is 16. Keep each verified child as soon as its call
	// completes. A later cancellation only discards unfinished work.
	merge := func(lane, index int, part []v6.Artifact) (v6.Artifact, error) {
		if len(part) == 1 {
			return part[0], nil
		}
		if err := ctx.Err(); err != nil {
			return v6.Artifact{}, err
		}
		claims := publicUnion(part)
		mark := time.Now()
		attempt, end := context.WithTimeout(ctx, 15*time.Second)
		if small {
			attempt = v6.WithPairPreparation(attempt)
		}
		proof, s, e := lanes[lane](attempt, claims, nil, part)
		node := v6.Artifact{Claims: claims, Proof: bytes.Clone(proof)}
		if e == nil && (len(proof) == 0 || len(proof) > MaxProofBytes) {
			e = v6.ErrRejected
		}
		// Prove verifies the proof on its own client. Check partner results
		// against the collector's independently derived statement as well.
		if e == nil && lane == 1 {
			e = t.pair.verify(attempt, node)
		}
		if e == nil {
			e = attempt.Err()
		}
		end()
		mu.Lock()
		defer mu.Unlock()
		calls++
		stats.Trees += s.Trees
		if e != nil {
			slog.Warn("P3 subtree failed", "job", v6.PairJob(attempt), "lane", lane, "index", index, "error", e)
			return v6.Artifact{}, e
		}
		t.mu.Lock()
		defer t.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return v6.Artifact{}, err
		}
		t.nodes = append([]v6.Artifact{node}, t.nodes[:min(len(t.nodes), maxPreparedNodes-1)]...)
		slog.Info("P3 verified subtree", "job", v6.PairJob(attempt), "lane", lane, "index", index, "inputs", len(part), "claims", len(claims)/72, "trees", s.Trees, "cached", s.LocalHit, "proof_sha256", fmtHash(proof), "elapsed_us", time.Since(mark).Microseconds())
		return node, nil
	}
	// Each lane runs serially. On transport loss drain both, then repair
	// only unfinished groups on the surviving lane. Never retry a rejection.
	// Each merge removes up to 15 inputs. Pass a short tail directly
	// into the root whenever it fits. Put larger, already-merged nodes
	// last so recovery of two missing groups needs two calls plus a join.
	slices.SortStableFunc(work, func(a, b v6.Artifact) int { return cmp.Compare(len(a.Claims), len(b.Claims)) })
	if small {
		// Primary verification was exercised at startup. Submit at most
		// two serial pairs. Keep the first even if the second no longer fits.
		deadline, _ := ctx.Deadline()
		for i := 0; i+1 < len(work); i += 2 {
			now := time.Now()
			if t.pair.limit(now) == 0 || now.Before(t.pair.unavailable[0]) ||
				t.economy.cooling(now) || !canStartPair(deadline.Sub(now)) {
				slog.Info("P5 pair deferred", "completed", calls, "remaining_us", deadline.Sub(now).Microseconds())
				return stats, nil
			}
			if _, err := merge(0, i/2, work[i:i+2]); err != nil {
				return stats, publicError(err)
			}
		}
		return stats, nil
	}
	count := (len(work) - 2) / 15
	parts := make([]v6.Artifact, count)
	var failures [2]error
	var group sync.WaitGroup
	now := time.Now()
	for lane := 0; lane < 2; lane++ {
		if now.Before(t.pair.unavailable[lane]) {
			failures[lane] = v6.ErrUnavailable
			continue
		}
		group.Add(1)
		go func() {
			defer group.Done()
			for i := lane; i < count; i += 2 {
				parts[i], failures[lane] = merge(lane, i, work[i*16:min((i+1)*16, len(work))])
				if failures[lane] != nil {
					break
				}
			}
		}()
	}
	group.Wait()
	if err := ctx.Err(); err != nil {
		return stats, err
	}
	collector := 0
	for lane, e := range failures {
		if e == nil {
			continue
		}
		if !RetryPublicPair(e) {
			return stats, publicError(e)
		}
		if !now.Before(t.pair.unavailable[lane]) {
			t.pair.unavailable[lane] = time.Now().Add(30 * time.Second)
		}
		collector = 1 - lane
	}
	if failures[collector] != nil {
		return stats, ErrUnavailable
	}
	join := work
	if count > 0 {
		for i, a := range parts {
			if len(a.Proof) != 0 {
				continue
			}
			parts[i], err = merge(collector, i, work[i*16:min((i+1)*16, len(work))])
			if err != nil {
				return stats, publicError(err)
			}
		}
		join = append(parts, work[min(count*16, len(work)):]...)
	}
	root, err := merge(collector, -1, join)
	if err != nil && ctx.Err() == nil && RetryPublicPair(err) && failures[1-collector] == nil {
		t.pair.unavailable[collector] = time.Now().Add(30 * time.Second)
		root, err = merge(1-collector, -1, join)
	}
	if err != nil {
		return stats, publicError(err)
	}
	if !bytes.Equal(root.Claims, publicUnion(work)) {
		return stats, fmt.Errorf("%w: paired statement mismatch", ErrRejected)
	}
	slog.Info("P1 prepared recursive selection", "children", original, "calls", calls, "trees", stats.Trees, "elapsed_us", time.Since(start).Microseconds(), "proof_sha256", fmtHash(root.Proof))
	return stats, nil
}

// RetryPublicPair classifies recoverable preparation failures. A provider
// returning an invalid result is unavailable to its caller, but that request
// must never be redirected to a second lane or retried in the background.
func RetryPublicPair(err error) bool {
	if errors.Is(err, v6.ErrInvalidOutput) || errors.Is(err, v6.ErrAggregateUnconfirmed) {
		return false
	}
	return !errors.Is(err, context.Canceled) && !errors.Is(err, v6.ErrRejected) && !errors.Is(err, ErrRejected) &&
		(errors.Is(err, v6.ErrUnavailable) || errors.Is(err, v6.ErrBounds) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrUnavailable))
}

// A retired prover needs more than one proposal budget to start. Size
// down after a near miss and allow a single background CUDA call on an
// independent deadline after a timeout. Never replay the expired selection
// into the Builder, hold an Engine request open, or touch the signer.
const pairCooldown = 90 * time.Second

// A cache hit, a handoff or a pre-pressure request cannot establish primary
// capacity. Let three consecutive on-time primary GPU pairs shorten the
// cooldown after at least three proposal intervals. Sparse tenants still
// recover by expiry. The explicit legacy cap always wins.
func (p *publicPair) observeFinal(now time.Time, elapsed, budget time.Duration, pressure, primaryPair bool) {
	if p.lowCapacity {
		return
	}
	p.health.Lock()
	defer p.health.Unlock()
	if pressure || budget > 0 && elapsed >= pairWorkEstimate && elapsed >= budget-budget/6 {
		until := now.Add(pairCooldown)
		if until.After(p.limitedUntil) {
			p.limitedUntil = until
			p.healthyPairs = 0
			slog.Info("P0 paired capacity reduced", "pressure", pressure, "elapsed_us", elapsed.Microseconds(), "budget_us", budget.Microseconds())
		}
		return
	}
	if !primaryPair || p.probing || !now.Before(p.limitedUntil) {
		return
	}
	since := p.limitedUntil.Add(-pairCooldown)
	if now.Add(-elapsed).Before(since) {
		return
	}
	if elapsed <= 0 || elapsed >= pairWorkEstimate || elapsed > budget-budget/3 {
		p.healthyPairs = 0
		return
	}
	p.healthyPairs++
	if p.healthyPairs >= 3 && now.Sub(since) >= 12*time.Second {
		p.limitedUntil = time.Time{}
		p.healthyPairs = 0
		slog.Info("P0 paired capacity recovered", "elapsed_us", elapsed.Microseconds())
	}
}

func (p *publicPair) limit(now time.Time) int {
	p.health.Lock()
	defer p.health.Unlock()
	if p.probing {
		return 0
	}
	if p.lowCapacity || now.Before(p.limitedUntil) {
		return reducedUnits
	}
	if p.stream != nil {
		return streamWidth
	}
	return maxColdChildren
}

type pairProbe func(context.Context, []byte, []v6.Artifact) (v6.Stats, error)

func (r *Runner) recoverPublicPair(children []v6.Artifact, probe pairProbe) {
	if len(children) < 2 {
		return
	}
	p := r.tree.pair
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.ctx.Err() != nil {
		return
	}
	p.health.Lock()
	defer p.health.Unlock()
	if p.probing || time.Now().Before(p.nextProbe) {
		return
	}
	// Admission artifacts are immutable. Copy only the two descriptors.
	part := slices.Clone(children[:2])
	p.probing = true
	r.jobs.Add(1)
	go func() {
		defer r.jobs.Done()
		// No worker was touched if admission expired. Do not penalize
		// that tenant with the full probe cooldown.
		cooldown := time.Second
		defer func() {
			p.health.Lock()
			p.probing = false
			p.nextProbe = time.Now().Add(cooldown)
			p.health.Unlock()
		}()
		lease := flock.New(p.lease)
		defer lease.Close()
		waiting := time.Now()
		// Queue only within the first half of the timeout cooldown.
		queue, stop := context.WithTimeout(r.ctx, 4*time.Second)
		ok, err := p.admit(queue, lease, true)
		stop()
		waited := time.Since(waiting)
		if !ok || err != nil || r.ctx.Err() != nil {
			slog.Info("P3 recovery skipped", "wait_us", waited.Microseconds(), "error", err)
			return
		}
		cooldown = 30 * time.Second
		ctx, cancel := context.WithTimeout(r.ctx, 15*time.Second)
		defer cancel()
		start := time.Now()
		s, err := probe(ctx, publicUnion(part), part)
		slog.Info("P3 worker recovery", "wait_us", waited.Microseconds(), "elapsed_us", time.Since(start).Microseconds(), "trees", s.Trees, "success", err == nil && ctx.Err() == nil && s.Trees > 0 && !s.LocalHit && !s.SmallCPU, "error", err)
	}()
}

// Permit one proof-only failover on the original proposal deadline. Never
// redirect ambiguous disconnects, bad proofs, raw records or expired work.
// Admission is nonblocking and exclusive across cooperating local tenants.
func (p *publicPair) handoff(ctx context.Context, output []byte, children []v6.Artifact, stats v6.Stats, cause error) ([]byte, v6.Stats, error) {
	deadline, timed := ctx.Deadline()
	reason := "dial"
	if errors.Is(cause, v6.ErrAggregateUnavailable) {
		reason = "unavailable"
	} else if !errors.Is(cause, v6.ErrRouteNotStarted) {
		return nil, stats, cause
	}
	const minimum = pairWorkEstimate + 250*time.Millisecond
	if !timed || ctx.Err() != nil || time.Until(deadline) < minimum || !RetryPublicPair(cause) ||
		stats != (v6.Stats{}) || p.secondary == nil || p.verify == nil {
		return nil, stats, cause
	}
	gate := flock.New(p.lease + ".priority")
	defer gate.Close()
	if ok, err := gate.TryLock(); !ok || err != nil {
		return nil, stats, cause
	}
	lease := flock.New(p.lease)
	defer lease.Close()
	if ok, err := lease.TryLock(); !ok || err != nil {
		return nil, stats, cause
	}
	start := time.Now()
	if ctx.Err() != nil || deadline.Sub(start) < minimum || p.limit(start) < reducedUnits {
		return nil, stats, cause
	}
	proof, alt, err := p.secondary(ctx, output, nil, children)
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		if len(proof) == 0 || len(proof) > MaxProofBytes || alt.SmallCPU || alt.Uploaded != 0 || alt.Restored != 0 || alt.LocalHit || alt.RemoteHit || alt.Trees <= 0 {
			err = v6.ErrInvalidOutput
		} else if err = p.verify(ctx, v6.Artifact{Claims: output, Proof: proof}); errors.Is(err, v6.ErrRejected) {
			err = v6.ErrInvalidOutput
		}
	}
	digest := ""
	if err == nil {
		digest = fmtHash(proof)
	}
	finished := time.Now()
	if ctx.Err() != nil {
		err = ctx.Err()
	} else if !finished.Before(deadline) {
		err = context.DeadlineExceeded
	}
	if err != nil {
		digest = ""
	}
	slog.Info("P8 paired handoff", "reason", reason, "success", err == nil, "proof_sha256", digest, "trees", alt.Trees, "remaining_us", deadline.Sub(start).Microseconds(), "elapsed_us", finished.Sub(start).Microseconds(), "error", err)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, alt, err
		}
		if RetryPublicPair(err) {
			return nil, alt, cause
		}
		return nil, alt, err
	}
	return proof, alt, nil
}
