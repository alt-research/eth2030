package dependency8288

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"log/slog"
	"maps"
	"slices"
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
	single    [2]leafSample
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

// A receipt-gated sender cannot supply a second leaf while the first is
// waiting. Learn only from two distinct, independently verified, loss-making
// builds for the same 16 keys. This bounded hint never promotes a young or
// partial leaf. Multiple FCUs for one statement are one observation.
type leafSample struct {
	keys      [16][36]byte
	statement [32]byte
	at        time.Time
}

func singleLeaf(claims []byte, at time.Time) (leafSample, bool) {
	if len(claims) != 16*72 {
		return leafSample{}, false
	}
	var sample leafSample
	for i := range sample.keys {
		sample.keys[i] = [36]byte(claims[i*72:])
		if i > 0 && bytes.Compare(sample.keys[i-1][:], sample.keys[i][:]) >= 0 {
			return leafSample{}, false
		}
	}
	sample.statement = sha256.Sum256(claims)
	sample.at = at
	return sample, true
}

func (s *economicState) recordLeaf(claims []byte, now time.Time) {
	x, ok := singleLeaf(claims, now)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !ok {
		s.single = [2]leafSample{}
		return
	}
	prev := s.single[1]
	if prev.statement == x.statement || s.single[0].statement == x.statement {
		return
	}
	s.single = [2]leafSample{prev, x}
}

func (s *economicState) serialLeaf(claims []byte, now time.Time) bool {
	x, ok := singleLeaf(claims, now)
	if !ok {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	statement := x.statement
	for i := 1; i >= 0; i-- {
		prev := s.single[i]
		// Allow a different proposer on intervening slots, but forget
		// idle cohorts. A burst can still benefit from a merged proof.
		gap := x.at.Sub(prev.at)
		if prev.at.IsZero() || prev.keys != x.keys || prev.statement == statement ||
			gap < publicWaitTarget-pairedTransitReserve || gap > 4*publicWaitTarget {
			return false
		}
		x = prev
	}
	return true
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
	if r.PairedPublic() && !r.StreamingPublic() {
		var claims []byte
		if len(txs) == 16 && count == 16 && len(proof) > count*rawSignatureBytes {
			claims, _ = v6.Project(entries)
		}
		r.tree.economy.recordLeaf(claims, time.Now())
	}
	slog.Info("P2 verified economics", "proof_sha256", fmtHash(proof), "claims", count, "proof_bytes", len(proof), "saved_bytes", count*rawSignatureBytes-len(proof))
}

type economicChoice struct {
	origins, claims, covered, work, proofBytes, due int
	earlyOrigins                                    int
	gasSplit                                        bool
	earlyAge                                        time.Duration
	exact                                           bool
	cost                                            time.Duration
}

func (c economicChoice) saved() int { return c.claims*rawSignatureBytes - c.proofBytes }
func (c economicChoice) fits(remaining time.Duration) bool {
	return c.origins > 0 && c.work > 0 && c.work <= streamWidth && c.cost > 0 && c.cost <= remaining
}

// Keep the largest saving on the fee-ordered frontier. Prefer less work
// when additional origins do not add unique claims. An aged tail can run
// at a loss, but it never overrides the time budget.
func chooseEconomic(options []economicChoice, remaining time.Duration, aged bool) economicChoice {
	var best economicChoice
	for _, c := range options {
		if !c.fits(remaining) || (!aged && !c.gasSplit && c.earlyOrigins < reducedUnits && c.saved() <= 0) {
			continue
		}
		if c.due != best.due {
			if c.due > best.due {
				best = c
			}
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

// The estimator only needs record identifiers. Keep views over immutable
// seals instead of copying the signatures for every alternative prefix.
type economicRecords struct {
	seen   map[[72]byte]bool
	leaves []v6.Artifact
}

func (r *economicRecords) add(raw []byte) {
	if len(raw) == 0 {
		return
	}
	if r.seen == nil {
		r.seen = make(map[[72]byte]bool)
	}
	for d := raw; len(d) > 0; d = d[5718:] {
		k := [72]byte(d)
		if !r.seen[k] {
			r.seen[k] = true
			r.leaves = append(r.leaves, v6.Artifact{Claims: d[:72:72]})
		}
	}
}

func (t *publicTree) estimate(children, direct []v6.Artifact, selected map[types.PublicDependency]bool, sizes [6]int, n int) economicChoice {
	// Mirror compact and reuseRecords without materializing their raw output.
	var work, raw []v6.Artifact
	switch {
	case len(direct) == 0:
		work = t.compact(children, true)
	case len(children) == 0:
		for _, a := range t.compact(direct, true) {
			if len(a.Proof) == 0 {
				raw = append(raw, a)
			} else {
				work = append(work, a)
			}
		}
	default:
		work, raw = children, direct
	}
	units := len(work) + (len(raw)+15)/16
	count := len(selected)
	c := economicChoice{origins: n, claims: count, work: units}
	stream := t.pair != nil && t.pair.stream != nil && len(direct) == 0
	if units == 0 || units > streamWidth || units > maxColdChildren && !stream {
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
			c.exact = true
			c.cost = 250 * time.Millisecond
			return c
		}
	}
	c.covered = count
	for _, a := range raw {
		var row types.PublicDependency
		row[18], row[19], row[20], row[21] = 0x81, 0xa3, 36, 32
		copy(row[22:], a.Claims[:68])
		if selected[row] {
			c.covered--
		}
	}
	if stream {
		// A recursive input may cover 128 transactions. Reserve execution,
		// not just fan-in. 496 transactions consumed 526 ms before the
		// prover in a live burst. Keep the residual budget for validation,
		// remote execution, attachment and independent block verification.
		c.cost = time.Duration(900+max(2, units)*165)*time.Millisecond +
			time.Duration(count)*1300*time.Microsecond
	} else {
		c.cost = [...]time.Duration{0, 1250 * time.Millisecond, pairWorkEstimate, 2080 * time.Millisecond, 2650 * time.Millisecond, 3200 * time.Millisecond}[units]
	}
	c.proofBytes = projectedBytes(sizes, count)
	return c
}

func projectedBytes(sizes [6]int, count int) int {
	bucket := sizeBucket(count)
	if sizes[bucket] > 0 {
		return sizes[bucket]
	}
	return [...]int{170000, 183000, 193000, 210000, 217000, 224000}[bucket]
}

func (s *economicState) price(count int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return projectedBytes(s.sizes, count)
}

// PlanPublic never takes IDs from a cached node. The original seals may
// include mined transactions, so intersect them with the live IDs first.
func (r *Runner) PlanPublic(wrappers []*VerifiedWrapper, txs []*types.Transaction, stamp, gasLimit uint64, deadline time.Time) map[types.Hash]bool {
	return r.PlanPublicTimed(wrappers, txs, stamp, gasLimit, deadline, nil)
}

// P3 targets a maximum 8 s of voluntary waiting. Reserve the next
// opportunity for the oldest eligible origins, then use P2 economics.
// No timing hint authorizes a transaction or overrides a proposal deadline.
const (
	publicWaitTarget = 8 * time.Second
	// One proposal earlier on the four-second P0 stream. Do not
	// spend a scarce pair slot on a speculative singleton at a loss.
	pairedLeadAge        = 4 * time.Second
	reducedUnits         = 2
	pairWorkEstimate     = 1700 * time.Millisecond
	pairedTransitReserve = 2 * time.Second
	// PublicPairMinAge is the earliest due time on a live four-second
	// proposal. Never start speculative work on a potentially due tail.
	PublicPairMinAge = 3 * time.Second
)

// Local pool age starts after submission and is sampled before the
// target payload timestamp. On the four-second experimental stream,
// waiting one more proposal costs both the current lookahead and another
// four seconds. A slow parent import can block admission past the first
// proposal. Budget two seconds for ingress and peer import together and
// keep a three-second floor so a fresh pair can still attract another leaf.
// Stale/replayed and out-of-window timestamps cannot grant an exception.
func pairedWaitTarget(start time.Time, stamp uint64) time.Duration {
	if stamp <= uint64(start.Unix()) || stamp > uint64(start.Unix())+4 {
		return publicWaitTarget
	}
	lead := time.Unix(int64(stamp), 0).Sub(start)
	return max(PublicPairMinAge, publicWaitTarget-lead-pairedTransitReserve)
}

// Leave a full second for transit beyond the next four-second proposal.
// Only complete recursive leaves on a healthy route can borrow that slot.
// Reprice the entire live set: an unrelated old origin must never wait for
// a cheaper subset. A fresh proposal can still drain a loss at the bound.
const publicMergeMargin = time.Second

func deferSmallLoss(c economicChoice, live, limit int, cooling bool, oldest time.Duration, start time.Time, stamp uint64) bool {
	if cooling || limit != maxColdChildren || c.saved() > 0 || c.due != live || c.claims != live ||
		c.covered != live || oldest <= 0 || stamp <= uint64(start.Unix()) || stamp > uint64(start.Unix())+4 {
		return false
	}
	if !(live == 16 && c.origins == 1 && c.exact && c.work == 1 ||
		live == 32 && c.origins == 2 && (c.exact && c.work == 1 || c.work == 2)) {
		return false
	}
	lead := time.Unix(int64(stamp), 0).Sub(start)
	return oldest < publicWaitTarget-lead-publicMergeMargin
}

func (r *Runner) PlanPublicTimed(wrappers []*VerifiedWrapper, txs []*types.Transaction, stamp, gasLimit uint64, deadline time.Time, ages map[types.Hash]time.Duration) map[types.Hash]bool {
	keep := make(map[types.Hash]bool)
	if !r.EconomicPublic() {
		return keep
	}
	start := time.Now()
	live := make(map[types.Hash][]types.PublicDependency)
	gas := make(map[types.Hash]types.FrameGasBudget)
	priority := make(map[types.Hash]int)
	for pos, tx := range txs {
		if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() {
			rows, err := f.PublicDependencies()
			if err != nil {
				return keep
			}
			b, err := f.GasBudget()
			if err != nil {
				return keep
			}
			live[tx.Hash()] = rows
			gas[tx.Hash()] = b
			priority[tx.Hash()] = pos
		}
	}
	if len(live) > MaxScheduledTransactions {
		return keep
	}
	sizes, aged := r.tree.economy.snapshot(live, stamp)
	var oldest time.Duration
	limit := maxColdChildren
	if r.PairedPublic() {
		limit = r.tree.pair.limit(start)
	}
	timed := r.PairedPublic() && ages != nil
	target := publicWaitTarget
	if timed {
		target = pairedWaitTarget(start, stamp)
	}
	promote := target
	if timed && limit == reducedUnits {
		promote = min(target, pairedLeadAge)
	}
	if timed {
		wait := make(map[*VerifiedWrapper]time.Duration, len(wrappers))
		for _, w := range wrappers {
			o := w.Origin()
			if o == nil {
				return keep
			}
			for _, id := range o.ids {
				if _, ok := live[id]; ok && (ages[id] >= promote || r.StreamingPublic()) {
					wait[w] = max(wait[w], ages[id])
					oldest = max(oldest, ages[id])
				}
			}
		}
		aged = oldest >= target
		if !aged {
			oldest = 0
		}
		if len(wait) > 0 {
			wrappers = slices.Clone(wrappers)
			slices.SortStableFunc(wrappers, func(a, b *VerifiedWrapper) int { return cmp.Compare(wait[b], wait[a]) })
		}
	}
	due, early := 0, 0
	var youngest time.Duration
	selected := map[types.PublicDependency]bool{}
	// An exact root cannot be priced as a cache hit when the block must
	// trim its statement. Reserve each transaction's maximum first, then
	// refund to the minimum execution charge as in frame processing. This
	// is an optimistic frontier. Actual gas and non-dependency transactions
	// are still accounted for by the normal Builder and final proof check.
	gasLimitInitial := gasLimit
	var admitted []types.Hash
	var cuts []int
	var options []economicChoice
	var children []v6.Artifact
	var direct economicRecords
	// Count a forced split only on a complete inventory of distinct,
	// disjoint proof origins. Validate the tail against its own fresh
	// gas pool, including the final reservation, before advancing work.
	var split gasPartition
	if timed && !aged && target < publicWaitTarget {
		split = pairSplit(wrappers, live, gas, gasLimitInitial)
	}
	var originalGas map[types.Hash]types.FrameGasBudget
	if timed && (limit == 0 || limit == reducedUnits) && len(wrappers) >= 3 && target < publicWaitTarget {
		originalGas = gas
		gas = maps.Clone(gas)
	}
	for _, w := range wrappers[:min(64, len(wrappers))] {
		o := w.Origin()
		if o == nil || o.public == nil {
			return keep
		}
		before := len(admitted)
		var earlyAge time.Duration
		// An origin is sealed in hash order. Respect the Builder's ordering
		// inside a gas-limited origin without mutating the seal.
		ids := slices.Clone(o.ids)
		slices.SortFunc(ids, func(a, b types.Hash) int {
			if timed && ages[a] != ages[b] && max(ages[a], ages[b]) >= promote {
				return cmp.Compare(ages[b], ages[a])
			}
			return priority[a] - priority[b]
		})
		for _, id := range ids {
			b, ok := gas[id]
			if !ok || b.ExecutionReservation > gasLimit || b.StateReservation > gasLimitInitial {
				continue
			}
			gasLimit -= max(b.Intrinsic, b.CalldataFloor)
			if timed && ages[id] >= target {
				due++
			} else if timed && limit == reducedUnits && ages[id] >= pairedLeadAge && len(o.public.child.Proof) > 0 {
				earlyAge = max(earlyAge, ages[id])
			}
			admitted = append(admitted, id)
			delete(gas, id)
			for _, row := range live[id] {
				selected[row] = true
			}
		}
		if len(admitted) == before {
			continue
		}
		if earlyAge > 0 {
			early++
			if youngest == 0 || earlyAge < youngest {
				youngest = earlyAge
			}
		}
		cuts = append(cuts, len(admitted))
		if time.Until(deadline) < 250*time.Millisecond || len(selected) > maxPreparedClaims {
			break
		}
		if a := o.public.child; len(a.Proof) > 0 {
			children = append(children, a)
		}
		direct.add(o.public.records)
		if len(selected) == 0 {
			continue
		}
		c := r.tree.estimate(children, direct.leaves, selected, sizes, len(cuts))
		if timed {
			c.due = due
			// Spend at most one signature's worth of extra bytes to
			// start a necessary second payload one proposal earlier.
			if split.required > 0 && c.claims == split.first && c.origins == reducedUnits &&
				limit == reducedUnits && c.work == reducedUnits && c.saved() >= -rawSignatureBytes && early == 0 {
				c.gasSplit = true
			}
			// Count only distinct origins that actually supplied a live,
			// gas-feasible ID. No displaced or raw record can grant a loss.
			if due == 0 && early >= reducedUnits && c.work == reducedUnits && len(direct.leaves) == 0 {
				c.earlyOrigins, c.earlyAge = early, youngest
			}
			// A different, unfittable old origin cannot grant an exception
			// to an unrelated unprofitable prefix.
			if due == 0 && !c.gasSplit && c.earlyOrigins == 0 && c.saved() <= 0 {
				continue
			}
		}
		options = append(options, c)
		if gasLimit < types.DependencyProofGas8288 {
			break
		}
	}
	remaining := time.Until(deadline)
	cooling := r.tree.economy.cooling(time.Now())
	budget := remaining
	if cooling {
		budget = min(remaining, 300*time.Millisecond)
	}
	if r.PairedPublic() {
		// The route can shrink during planning. Never grow the frontier
		// after computing age exceptions under a smaller limit.
		limit = min(limit, r.tree.pair.limit(time.Now()))
		options = slices.DeleteFunc(options, func(c economicChoice) bool {
			if limit == 0 {
				return !c.exact
			}
			return c.work > limit
		})
	}
	best := chooseEconomic(options, budget, aged)
	if split.required > 0 && best.claims > split.prefix {
		// Both alternatives need a second payload. A cut through the last
		// leaf forces two prunes. Leaving it intact needs no second GPU job.
		for _, c := range options {
			if c.claims == split.prefix && c.fits(budget) && c.due == best.due &&
				c.proofBytes+split.lastProof <= best.proofBytes+projectedBytes(sizes, len(live)-best.claims) {
				best = c
			}
		}
	}
	if timed && !r.StreamingPublic() && len(wrappers) == best.origins && len(children) == best.origins &&
		len(direct.leaves) == 0 && deferSmallLoss(best, len(live), limit, cooling, oldest, start, stamp) &&
		!slices.ContainsFunc(children, func(a v6.Artifact) bool { return len(a.Claims) != 16*72 }) {
		if best.claims == 16 && r.tree.economy.serialLeaf(children[0].Claims, start) {
			slog.Info("P0 due serial leaf", "timestamp", stamp, "age_ms", oldest.Milliseconds(), "estimated_saved", best.saved())
		} else {
			slog.Info("P0 deferred small loss", "timestamp", stamp, "claims", best.claims, "margin_ms", publicMergeMargin.Milliseconds(), "age_ms", oldest.Milliseconds(), "estimated_saved", best.saved())
			best = economicChoice{}
		}
	}
	if best.origins > 0 {
		for _, id := range admitted[:cuts[best.origins-1]] {
			keep[id] = true
		}
	}
	if originalGas != nil {
		before := best
		cutoff := deadline
		if cooling && time.Until(deadline) > budget {
			cutoff = time.Now().Add(budget)
		}
		best, keep = r.tree.pairedAlternative(wrappers, live, ages, target, gasLimitInitial, originalGas, sizes, best, keep, limit, cutoff)
		// Reprice the time budget after the bounded alternative search.
		// A probe or tighter deadline may now leave only local hits.
		remaining = time.Until(deadline)
		budget = min(budget, remaining)
		limit = min(limit, r.tree.pair.limit(time.Now()))
		if best.origins > 0 && (!best.fits(budget) || !best.exact && best.work > limit) {
			options = slices.DeleteFunc(options, func(c economicChoice) bool { return !c.exact && c.work > limit })
			best = chooseEconomic(options, budget, aged)
			clear(keep)
			if best.origins > 0 {
				for _, id := range admitted[:cuts[best.origins-1]] {
					keep[id] = true
				}
			}
		} else if best != before {
			slog.Info("P7 verified alternative", "timestamp", stamp, "before", before.claims, "claims", best.claims, "due", best.due, "exact", best.exact)
		}
	}
	if timed {
		slog.Info("P3 wait policy", "timestamp", stamp, "reserve_ms", pairedTransitReserve.Milliseconds(), "wait_target_ms", target.Milliseconds(), "gas_limit", gasLimitInitial, "gas_required", split.required, "gas_split", best.gasSplit, "unit_limit", limit, "exact", best.exact, "early_origins", best.earlyOrigins, "youngest_early_ms", best.earlyAge.Milliseconds(), "due_selected", best.due, "oldest_due_ms", oldest.Milliseconds(), "kept", len(keep))
	}
	slog.Info("P2 economic selection", "timestamp", stamp, "gas_split", best.gasSplit, "early_origins", best.earlyOrigins, "pool", len(live), "origins", best.origins, "claims", best.claims, "covered", best.covered, "units", best.work, "estimated_saved", best.saved(), "aged", aged, "cooling", cooling, "remaining_us", max(0, remaining.Microseconds()), "budget_us", best.cost.Microseconds(), "planning_us", time.Since(start).Microseconds())
	return keep
}

type gasPartition struct {
	first, prefix, lastProof int
	required                 uint64
}

// Require a full inventory of independent Mode 1 leaves. Sum floors
// plus the smallest final reservation gap to prove a single block is
// impossible in any order. For each side of the split, use the largest
// gap instead. Actual execution and the block gas pool remain authoritative.
func pairSplit(ws []*VerifiedWrapper, live map[types.Hash][]types.PublicDependency, gas map[types.Hash]types.FrameGasBudget, limit uint64) gasPartition {
	var none, split gasPartition
	if len(ws) <= reducedUnits || len(ws) > 2*reducedUnits || len(live) > 16*len(ws) {
		return none
	}
	seen := make(map[types.Hash]bool)
	claims := make(map[types.PublicDependency]bool)
	var all, total, excess uint64
	minExtra := ^uint64(0)
	for i, w := range ws {
		o := w.Origin()
		if o == nil || o.public == nil || len(o.public.records) != 0 || len(o.public.child.Proof) == 0 ||
			len(o.ids) == 0 || len(o.ids) > 16 || len(o.public.child.Claims) != len(o.ids)*72 {
			return none
		}
		if i == reducedUnits {
			split.first = len(seen)
			total, excess = 0, 0
		}
		split.prefix, split.lastProof = len(seen), len(o.public.child.Proof)
		var rows []types.PublicDependency
		for _, id := range o.ids {
			b, ok := gas[id]
			if !ok || seen[id] || len(live[id]) != 1 || claims[live[id][0]] || b.StateReservation != 0 {
				return none
			}
			seen[id], claims[live[id][0]] = true, true
			rows = append(rows, live[id][0])
			floor := max(b.Intrinsic, b.CalldataFloor)
			all += floor
			total += floor
			minExtra = min(minExtra, b.ExecutionReservation-floor)
			excess = max(excess, b.ExecutionReservation-floor)
		}
		want, err := v6.Project(types.PublicUnion(rows))
		if err != nil || !bytes.Equal(want, o.public.child.Claims) || total+excess > limit {
			return none
		}
	}
	if len(seen) != len(live) || all+minExtra <= limit {
		return none
	}
	split.required = all + minExtra
	return split
}
