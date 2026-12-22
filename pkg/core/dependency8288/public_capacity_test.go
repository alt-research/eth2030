package dependency8288

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/gofrs/flock"
)

func TestPublicPairEarlyFrontier(t *testing.T) {
	w, txs, _, _, reservation := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	ages := map[types.Hash]time.Duration{}
	pick := func(in []*VerifiedWrapper, gas uint64, ms int) map[types.Hash]bool {
		return r.PlanPublicTimed(in, txs, 700, gas, time.Now().Add(time.Duration(ms)*time.Millisecond), ages)
	}
	// An eligible group at the back must be selected before fresh groups.
	setAge := func(g int, d time.Duration) {
		for _, id := range w[g].ids {
			ages[id] = d
		}
	}
	setAge(3, 5*time.Second)
	setAge(2, pairedLeadAge-time.Nanosecond)
	r.tree.pair.limitedUntil = time.Now().Add(time.Minute)
	if got := pick(w, 3000000, 2400); len(got) != 0 {
		t.Fatal("one early group authorized loss", len(got))
	}
	setAge(2, pairedLeadAge)
	for _, tc := range []struct {
		in  []*VerifiedWrapper
		gas uint64
		ms  int
	}{
		{w, 3000000, 1650}, {w, reservation, 2400}, {[]*VerifiedWrapper{w[3], w[3]}, 3000000, 2400},
	} {
		if got := pick(tc.in, tc.gas, tc.ms); len(got) != 0 {
			t.Fatal("unfunded early exception", len(got))
		}
	}
	got := pick(w, 3000000, 2400)
	if len(got) != 32 {
		t.Fatal("did not use both reduced units", len(got))
	}
	for i, tx := range txs {
		if got[tx.Hash()] != (i >= 32) {
			t.Fatal("wrong cohort", i)
		}
	}
	// A tenured origin wins even when a second early group has higher fees.
	setAge(1, publicWaitTarget)
	got = pick(w, 3000000, 2400)
	if len(got) != 32 || !got[txs[16].Hash()] || !got[txs[48].Hash()] {
		t.Fatal("displaced due group")
	}
	r.tree.pair.limitedUntil = time.Time{}
	setAge(1, 0)
	if got := pick(w[2:], 3000000, 2400); len(got) != 0 {
		t.Fatal("healthy policy changed")
	}
	if got := pick(w, 3000000, 2400); len(got) != 48 {
		t.Fatal("healthy capacity", len(got))
	}
}

// Both P3 misses began with three eligible 16-user groups, then another
// wave two slots later. Replay every permutation of the first three origins.
func TestPublicPairReducedTail(t *testing.T) {
	w, txs, _, _, _ := economicGasFixture(t)
	for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		r := &Runner{tree: testPairTree(t)}
		r.tree.pair.limitedUntil = time.Now().Add(time.Minute)
		in := []*VerifiedWrapper{w[order[0]], w[order[1]], w[order[2]]}
		pool := slices.Clone(txs[:48])
		ages := map[types.Hash]time.Duration{}
		for step := 0; step < 3; step++ {
			if step == 2 {
				pool = append(pool, txs[48:]...)
				in = append(in, w[3])
			}
			for _, tx := range pool {
				if _, ok := ages[tx.Hash()]; ok {
					ages[tx.Hash()] += 4 * time.Second
				} else {
					ages[tx.Hash()] = time.Second
				}
			}
			got := r.PlanPublicTimed(in, pool, uint64(300+step*4), 3000000, time.Now().Add(2400*time.Millisecond), ages)
			if len(got) != []int{0, 32, 32}[step] {
				t.Fatal(order, step, len(got))
			}
			pool = slices.DeleteFunc(pool, func(tx *types.Transaction) bool { return got[tx.Hash()] })
		}
		if len(pool) > 0 {
			t.Fatal("waited a fourth slot")
		}
	}
}

func TestPublicPairProbeOnlyAllowsExact(t *testing.T) {
	w, txs, children, _, reservation := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	r.tree.pair.probing = true
	ages := map[types.Hash]time.Duration{}
	for _, tx := range txs {
		ages[tx.Hash()] = 9 * time.Second
	}
	for _, tc := range []struct {
		gas  uint64
		want int
	}{{reservation, 0}, {3000000, 16}} {
		got := r.PlanPublicTimed(w, txs, 300, tc.gas, time.Now().Add(2400*time.Millisecond), ages)
		if len(got) != tc.want {
			t.Fatal("non-local probe candidate", len(got))
		}
	}
	calls := 0
	prove := r.tree.pair.foregroundProof(func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		return []byte{3}, v6.Stats{}, nil
	})
	ctx := context.Background()
	if _, _, err := prove(ctx, children[0].Claims, nil, children[:1]); err != nil || calls != 1 {
		t.Fatal("skipped exact check", err)
	}
	for _, input := range []struct {
		output, raw []byte
		parts       []v6.Artifact
	}{
		{children[0].Claims[:72], nil, children[:1]},
		{children[0].Claims, []byte{1}, children[:1]},
		{publicUnion(children[:2]), nil, children[:2]},
	} {
		if _, _, err := prove(ctx, input.output, input.raw, input.parts); !errors.Is(err, ErrUnavailable) || calls != 1 {
			t.Fatal("cold GPU reached", err)
		}
	}
}

func TestPublicPairRecoveryAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	r := &Runner{ctx: ctx, tree: testPairTree(t)}
	p := r.tree.pair
	owner := flock.New(p.lease)
	defer owner.Close()
	if ok, err := owner.TryLock(); !ok || err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var attempts atomic.Int32
	probe := func(ctx context.Context, _ []byte, _ []v6.Artifact) (v6.Stats, error) {
		if attempts.Add(1) == 1 {
			close(started)
		}
		select {
		case <-ctx.Done():
			return v6.Stats{}, ctx.Err()
		case <-release:
			return v6.Stats{Trees: 1}, nil
		}
	}
	r.recoverPublicPair(treeFixture(4), probe)
	// Observe the shared wait marker before racing a second inventory.
	gate := flock.New(p.lease + ".priority")
	defer gate.Close()
	for {
		if ctx.Err() != nil {
			t.Fatal("probe never queued")
		}
		ok, err := gate.TryLock()
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		if err = gate.Unlock(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	r.recoverPublicPair(treeFixture(4), probe)
	tenant := flock.New(p.lease)
	defer tenant.Close()
	admitted := make(chan error, 1)
	go func() {
		ok, err := p.admit(ctx, tenant, false)
		if !ok && err == nil {
			err = ErrUnavailable
		}
		admitted <- err
	}()
	if err := owner.Unlock(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case err := <-admitted:
		t.Fatal("speculation overtook recovery", err)
	case <-ctx.Done():
		t.Fatal("recovery never acquired lease")
	}
	select {
	case err := <-admitted:
		t.Fatal("overlapping leases", err)
	default:
	}
	close(release)
	r.jobs.Wait()
	if err := <-admitted; err != nil || attempts.Load() != 1 {
		t.Fatal(err, attempts.Load())
	}
}

// Shutting down a tenant waiting on another process must remove the
// priority marker even though that other process keeps its inventory.
func TestPublicPairCancelQueuedRecovery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := &Runner{ctx: ctx, tree: testPairTree(t)}
	p := r.tree.pair
	owner := flock.New(p.lease)
	defer owner.Close()
	if ok, err := owner.TryLock(); err != nil || !ok {
		t.Fatal("owner", err)
	}
	gate := flock.New(p.lease + ".priority")
	defer gate.Close()
	var attempted atomic.Bool
	r.recoverPublicPair(treeFixture(3), func(context.Context, []byte, []v6.Artifact) (v6.Stats, error) {
		attempted.Store(true)
		return v6.Stats{}, v6.ErrUnavailable
	})
	end := time.Now().Add(2 * time.Second)
	for {
		ok, err := gate.TryLock()
		if err != nil || time.Now().After(end) {
			t.Fatal("never queued", err)
		}
		if !ok {
			break
		}
		if err := gate.Unlock(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	r.jobs.Wait()
	if attempted.Load() || p.probing || p.limit(time.Now()) != maxColdChildren {
		t.Fatal("canceled recovery reached worker or left tenant blocked")
	}
	if ok, err := gate.TryLock(); err != nil || !ok {
		t.Fatal("stale priority gate", err)
	}
	if err := gate.Unlock(); err != nil {
		t.Fatal(err)
	}
	if err := owner.Unlock(); err != nil {
		t.Fatal(err)
	}
	tenant := flock.New(p.lease)
	defer tenant.Close()
	next, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if ok, err := p.admit(next, tenant, false); err != nil || !ok {
		t.Fatal("unrelated tenant blocked", err)
	}
}

// At the P0 four-second cadence the first FCU arrives well before
// publication. Slot 281 imported at +253 ms with an ID sent at +251 ms
// three proposals earlier. It must be selectable one proposal earlier.
func TestPublicPairProjectedWait(t *testing.T) {
	start := time.Unix(101, 350*int64(time.Millisecond))
	for stamp, want := range map[uint64]time.Duration{
		0: publicWaitTarget, 101: publicWaitTarget, 104: 3350 * time.Millisecond,
		105: PublicPairMinAge, 106: publicWaitTarget, ^uint64(0): publicWaitTarget,
	} {
		if got := pairedWaitTarget(start, stamp); got != want {
			t.Fatal(stamp, got, want)
		}
	}
	w, txs, _, _, _ := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	ages := map[types.Hash]time.Duration{}
	for _, id := range w[0].ids {
		ages[id] = 5 * time.Second
	}
	pick := func(d time.Duration, stamp uint64) int {
		return len(r.PlanPublicTimed(w[:1], txs[:16], stamp, 3000000, time.Now().Add(d), ages))
	}
	now := time.Now()
	// Choose a timestamp 3..4 seconds ahead even across a second rollover.
	stamp := uint64(now.Unix() + 4)
	if pick(249*time.Millisecond, stamp) != 0 || pick(2400*time.Millisecond, uint64(now.Unix()-1)) != 0 {
		t.Fatal("missed budget or stale branch granted exception")
	}
	if pick(2400*time.Millisecond, stamp) != 16 {
		t.Fatal("avoidable extra slot")
	}
	for _, id := range w[0].ids {
		ages[id] = PublicPairMinAge - time.Nanosecond
	}
	if pick(2400*time.Millisecond, stamp) != 0 {
		t.Fatal("fresh loss")
	}
}

func TestAdaptivePairPressureAndRecovery(t *testing.T) {
	w, txs, _, _, _ := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	other := testPairTree(t).pair
	p := r.tree.pair
	ages := map[types.Hash]time.Duration{}
	for _, tx := range txs {
		ages[tx.Hash()] = 10 * time.Second
	}
	pick := func() int {
		return len(r.PlanPublicTimed(w, txs, uint64(time.Now().Unix()+3), 3444747, time.Now().Add(2789*time.Millisecond), ages))
	}
	if got := pick(); got != 64 {
		t.Fatal("full candidate", got)
	}
	now := time.Now()
	p.observeFinal(now, 2200*time.Millisecond, 2500*time.Millisecond, false, false)
	if got := pick(); got != 32 || other.limit(now) != maxColdChildren {
		t.Fatal("tenant-local pressure", got)
	}
	// A late completion started before the pressure event, then cache hits.
	p.observeFinal(now.Add(time.Millisecond), time.Second, 2500*time.Millisecond, false, true)
	for i := 1; i <= 4; i++ {
		p.observeFinal(now.Add(time.Duration(i)*4*time.Second), time.Millisecond, 2500*time.Millisecond, false, false)
	}
	if p.healthyPairs != 0 || p.limit(now.Add(16*time.Second)) != reducedUnits {
		t.Fatal("false recovery")
	}
	sample := func(offset int, elapsed time.Duration) {
		p.observeFinal(now.Add(time.Duration(offset)*time.Second), elapsed, 2400*time.Millisecond, false, true)
	}
	sample(20, time.Second)
	sample(24, time.Second)
	sample(28, 1650*time.Millisecond)
	sample(32, time.Second)
	sample(36, time.Second)
	if p.limit(now.Add(36*time.Second)) != reducedUnits {
		t.Fatal("failed to reset streak")
	}
	sample(40, time.Second)
	if got := pick(); got != 64 {
		t.Fatal("recovery", got)
	}
	p.observeFinal(now.Add(time.Minute), time.Second, time.Second, true, false)
	for i := 61; i <= 64; i++ {
		sample(i, time.Second)
	}
	if p.limit(now.Add(64*time.Second)) != reducedUnits {
		t.Fatal("recovered too early")
	}
	if p.limit(now.Add(time.Minute+pairCooldown)) != maxColdChildren {
		t.Fatal("sparse timeout expiry")
	}
	p.lowCapacity = true
	for i := 160; i <= 180; i += 4 {
		sample(i, time.Second)
	}
	if p.limit(now.Add(time.Hour)) != reducedUnits {
		t.Fatal("legacy override lost")
	}
}

func TestPublicExactLeafWaitBudget(t *testing.T) {
	start := time.Unix(100, 0)
	c := economicChoice{claims: 16, covered: 16, origins: 1, work: 1, due: 16, proofBytes: 170000, exact: true}
	for _, tc := range []struct {
		age        time.Duration
		stamp      uint64
		limit      int
		cool, want bool
	}{
		{3999 * time.Millisecond, 103, 5, false, true},
		{4000 * time.Millisecond, 103, 5, false, false},
		{4 * time.Second, 103, 2, false, false},
		{4 * time.Second, 103, 5, true, false},
		{4 * time.Second, 100, 5, false, false},
		{4 * time.Second, 105, 5, false, false},
		{8 * time.Second, 103, 5, false, false},
	} {
		if got := deferSmallLoss(c, 16, tc.limit, tc.cool, tc.age, start, tc.stamp); got != tc.want {
			t.Fatalf("%+v got %t", tc, got)
		}
	}
	for _, field := range []string{"profit", "prune", "partial", "tail"} {
		other := c
		switch field {
		case "profit":
			other.proofBytes = 100
		case "prune":
			other.exact = false
		case "partial":
			other.due--
		case "tail":
			other.origins++
		}
		if deferSmallLoss(other, 16, 5, false, 3500*time.Millisecond, start, 103) {
			t.Fatal(field)
		}
	}
}

func TestPublicDeferredLeafJoinsWaveOrDrains(t *testing.T) {
	w, txs, _, _, _ := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	ages := map[types.Hash]time.Duration{}
	pick := func(groups int, d time.Duration) map[types.Hash]bool {
		for _, id := range w[0].ids {
			ages[id] = d
		}
		return r.PlanPublicTimed(w[:groups], txs[:16*groups], uint64(time.Now().Unix()+3), 3000000, time.Now().Add(2750*time.Millisecond), ages)
	}
	if got := pick(1, 3800*time.Millisecond); len(got) != 0 {
		t.Fatal("premature singleton", len(got))
	}
	if got := pick(1, 8100*time.Millisecond); len(got) != 16 {
		t.Fatal("stranded singleton", len(got))
	}
	got := pick(3, 8100*time.Millisecond)
	if len(got) != 48 {
		t.Fatal("missed profitable wave", len(got))
	}
	for _, id := range w[0].ids {
		if !got[id] {
			t.Fatal("lost due leaf")
		}
	}
}

func TestSmallLossPairRejectsTightTransitAndIncompleteCoverage(t *testing.T) {
	c := economicChoice{claims: 32, covered: 32, origins: 2, work: 2, due: 32, proofBytes: 183000}
	start := time.Unix(100, 0)
	if !deferSmallLoss(c, 32, 5, false, 3900*time.Millisecond, start, 103) {
		t.Fatal("pair should attract a third leaf")
	}
	for _, d := range []time.Duration{4 * time.Second, 4362 * time.Millisecond, 4465 * time.Millisecond, 8 * time.Second} {
		if deferSmallLoss(c, 32, 5, false, d, start, 103) {
			t.Fatal("insufficient transit budget", d)
		}
	}
	for _, field := range []string{"raw", "profit", "overlap", "prune", "fresh", "origin"} {
		other := c
		switch field {
		case "raw":
			other.covered = 0
		case "profit":
			other.proofBytes = 170000
		case "overlap":
			other.claims--
		case "prune":
			other.work = 1
		case "fresh":
			other.due--
		case "origin":
			other.origins++
		}
		if deferSmallLoss(other, 32, 5, false, 3900*time.Millisecond, start, 103) {
			t.Fatal(field)
		}
	}
}

func TestPublicDeferredPairWaitsForProfitOnlyWithTransitMargin(t *testing.T) {
	w, txs, _, _, _ := economicGasFixture(t)
	for _, tc := range []struct {
		name          string
		bytes, groups int
		projected     time.Duration
		want          int
	}{
		{"wait", 183000, 2, 6500 * time.Millisecond, 0},
		{"drain", 183000, 2, 7300 * time.Millisecond, 32},
		{"join", 183000, 3, 6500 * time.Millisecond, 48},
		{"profitable", 175000, 2, 6500 * time.Millisecond, 32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &Runner{tree: testPairTree(t)}
			r.tree.economy.observe(32, tc.bytes)
			now := time.Now()
			proposal := now.Truncate(time.Second).Add(3 * time.Second)
			ages := map[types.Hash]time.Duration{}
			for _, origin := range w[:2] {
				for _, id := range origin.ids {
					ages[id] = tc.projected - proposal.Sub(now)
				}
			}
			picked := r.PlanPublicTimed(w[:tc.groups], txs[:16*tc.groups], uint64(proposal.Unix()), 3300000, now.Add(2750*time.Millisecond), ages)
			if len(picked) != tc.want {
				t.Fatalf("picked %d, want %d", len(picked), tc.want)
			}
		})
	}
}

func TestPublicSerialLeafEconomics(t *testing.T) {
	ws, txs, children, _, _ := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	s := r.tree.economy
	now := time.Now()
	current := children[0].Claims
	prev := slices.Clone(current)
	prev[36]++
	first := slices.Clone(prev)
	first[36]++
	s.recordLeaf(first, now.Add(-16*time.Second))
	s.recordLeaf(first, now.Add(-8*time.Second))
	if s.serialLeaf(current, now) {
		t.Fatal("duplicate build counted twice")
	}
	s.recordLeaf(prev, now.Add(-8*time.Second))
	if !s.serialLeaf(current, now) {
		t.Fatal("serial cohort not recognized")
	}
	for _, bad := range [][]byte{first, prev, children[1].Claims, current[:15*72], nil} {
		if s.serialLeaf(bad, now) {
			t.Fatal("stale statement, other keys or subset")
		}
	}
	if s.serialLeaf(current, now.Add(-4*time.Second)) || s.serialLeaf(current, now.Add(25*time.Second)) {
		t.Fatal("burst or expired history")
	}
	pick := func(groups int, age, budget time.Duration, gas uint64) int {
		ages := map[types.Hash]time.Duration{}
		for _, id := range ws[0].ids {
			ages[id] = age
		}
		return len(r.PlanPublicTimed(ws[:groups], txs[:16*groups], uint64(time.Now().Unix()+3), gas, time.Now().Add(budget), ages))
	}
	if got := pick(1, 4*time.Second, 2*time.Second, 3000000); got != 16 {
		t.Fatal("extra slot for a due serial leaf", got)
	}
	if pick(1, time.Second, 2*time.Second, 3000000) != 0 || pick(1, 4*time.Second, time.Millisecond, 3000000) != 0 || pick(1, 4*time.Second, 2*time.Second, 1) != 0 {
		t.Fatal("bypassed age, deadline or gas")
	}
	if got := pick(3, 4*time.Second, 2700*time.Millisecond, 3000000); got != 48 {
		t.Fatal("lost profitable wave", got)
	}
	ext := types.FrameExtensions{Dependency8288: true, ProofClaimsRevision: types.Public8288Revision, ReservedNonceKeys8141: true, Proof12714: true, ProofClaims: true}
	if _, err := publicEntries(txs[:16], ext); err != nil {
		t.Fatal(err)
	}
	r.ObservePublicBuild(txs[:16], children[0].Proof, ext)
	if s.single[1].statement == s.single[0].statement || s.serialLeaf(current, time.Now().Add(8*time.Second)) {
		t.Fatal("did not observe the verified build")
	}
	r.ObservePublicBuild(txs[:16], make([]byte, 80000), ext)
	if s.single != [2]leafSample{} {
		t.Fatal("positive saving did not reset history")
	}
	if pick(1, 4*time.Second, 2*time.Second, 3000000) != 0 {
		t.Fatal("cold leaf failed to wait for a merge")
	}
}
