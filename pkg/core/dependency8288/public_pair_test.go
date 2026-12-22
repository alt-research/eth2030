package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/gofrs/flock"
)

func pairProof(ctx context.Context, want, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
	if len(raw) != 0 || len(in) < 2 || len(in) > 16 || !bytes.Equal(want, publicUnion(in)) {
		return nil, v6.Stats{}, v6.ErrRejected
	}
	return []byte{42}, v6.Stats{Trees: 1}, ctx.Err()
}
func testPairTree(t *testing.T) *publicTree {
	return &publicTree{economy: new(economicState), pair: &publicPair{
		lease: filepath.Join(t.TempDir(), "lease"), secondary: pairProof,
		verify: func(_ context.Context, a v6.Artifact) error {
			if !bytes.Equal(a.Proof, []byte{42}) {
				return v6.ErrRejected
			}
			return nil
		},
	}}
}
func TestPublicPairOverlapAndReuse(t *testing.T) {
	tree := testPairTree(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var n atomic.Int32
	barrier := make(chan struct{})
	prove := func(ctx context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		if n.Add(1) == 2 {
			close(barrier)
		}
		select {
		case <-ctx.Done():
			return nil, v6.Stats{}, ctx.Err()
		case <-barrier:
		}
		return pairProof(ctx, out, raw, in)
	}
	tree.pair.secondary = prove
	leaves := treeFixture(64)
	for i := 0; i < 2; i++ {
		stats, err := tree.prepare(ctx, nil, leaves, prove)
		if err != nil || n.Load() != 5 || len(tree.nodes) != 5 || !bytes.Equal(tree.nodes[0].Claims, publicUnion(leaves)) || stats.Trees != 5*(1-i) {
			t.Fatal(i, stats, err, n.Load())
		}
	}
	// A competing branch contains one unseen leaf. No stale statement is a hit.
	leaves[63] = treeFixture(65)[64]
	if _, err := tree.prepare(ctx, nil, leaves, prove); err != nil || !bytes.Equal(tree.nodes[0].Claims, publicUnion(leaves)) {
		t.Fatal("reorg", err)
	}
}

func TestPublicPairLaneRecovery(t *testing.T) {
	for failed := range 2 {
		tree := testPairTree(t)
		var tries atomic.Int32
		unavailable := func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
			tries.Add(1)
			return nil, v6.Stats{}, v6.ErrUnavailable
		}
		lanes := [2]publicProve{pairProof, pairProof}
		lanes[failed] = unavailable
		tree.pair.secondary = lanes[1]
		for _, n := range []int{64, 32, 47, 62, 63} {
			tree.nodes = nil
			leaves := treeFixture(n)
			s, err := tree.prepare(context.Background(), nil, leaves, lanes[0])
			if err != nil || s.Trees != (n-2)/15+1 || tries.Load() != 1 || !bytes.Equal(tree.nodes[0].Claims, publicUnion(leaves)) {
				t.Fatal(failed, err, s, tries.Load())
			}
		}
		tree.pair.unavailable[failed] = time.Time{}
		tree.nodes = nil
		tree.pair.secondary = pairProof
		if _, err := tree.prepare(context.Background(), nil, treeFixture(64), pairProof); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPublicPairRejectAndResume(t *testing.T) {
	tree := testPairTree(t)
	leaves := treeFixture(64)
	tree.pair.secondary = func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		return []byte{13}, v6.Stats{}, nil
	}
	_, err := tree.prepare(context.Background(), nil, leaves, pairProof)
	if !errors.Is(err, ErrRejected) || len(tree.nodes) != 2 {
		t.Fatal("invalid subtree", err, len(tree.nodes))
	}
	for _, n := range tree.nodes {
		if !bytes.Equal(n.Proof, []byte{42}) || len(n.Claims) != 256*72 {
			t.Fatal("published rejected subtree")
		}
	}
	tree.pair.secondary = pairProof
	s, err := tree.prepare(context.Background(), nil, leaves, pairProof)
	if err != nil || s.Trees != 3 || !bytes.Equal(tree.nodes[0].Claims, publicUnion(leaves)) {
		t.Fatal("failed resume", s, err)
	}
}

func TestPublicPairForegroundAndBudget(t *testing.T) {
	tree := testPairTree(t)
	lease := flock.New(tree.pair.lease)
	if ok, err := lease.TryLock(); err != nil || !ok {
		t.Fatal(err)
	}
	defer lease.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	if _, err := tree.prepare(ctx, nil, treeFixture(64), pairProof); !errors.Is(err, context.DeadlineExceeded) || len(tree.nodes) != 0 {
		t.Fatal(err)
	}
	if err := lease.Unlock(); err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{}, 2)
	block := func(ctx context.Context, _, _ []byte, _ []v6.Artifact) ([]byte, v6.Stats, error) {
		entered <- struct{}{}
		<-ctx.Done()
		return []byte{42}, v6.Stats{}, nil
	}
	tree.pair.secondary = block
	done := make(chan error, 1)
	go func() { _, err := tree.prepare(context.Background(), nil, treeFixture(64), block); done <- err }()
	for range 2 {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("missing lane")
		}
	}
	finish := tree.foreground()
	defer finish()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || len(tree.nodes) != 0 {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("failed to drain")
	}
	if ok, err := lease.TryLock(); err != nil || !ok {
		t.Fatal("leaked lease", err)
	}
}
func TestPublicPairSocketAlias(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	alias := filepath.Join(dir, "b")
	if err := os.Symlink(path, alias); err != nil {
		t.Fatal(err)
	}
	if CheckPublicPair("cuda", path, alias, dir) == nil {
		t.Fatal("alias permitted")
	}
	if err := CheckPublicPair("cuda", path, filepath.Join(dir, "restarting"), dir); err != nil {
		t.Fatal(err)
	}
}

func TestPublicPairAge(t *testing.T) {
	w, txs, _, _, gas := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	id := txs[63].Hash()
	ages := map[types.Hash]time.Duration{id: publicWaitTarget - time.Nanosecond}
	pick := func(ms int) map[types.Hash]bool {
		return r.PlanPublicTimed(w, txs, 900, gas, time.Now().Add(time.Duration(ms)*time.Millisecond), ages)
	}
	if len(pick(1700)) != 0 {
		t.Fatal("early loss")
	}
	ages[id] = publicWaitTarget
	if got := pick(1650); len(got) != 1 || !got[id] {
		t.Fatal("oldest promotion", len(got))
	}
	if len(pick(500)) != 0 {
		t.Fatal("aged strict subset skipped prune cost")
	}
	if w[0].ids[0] != txs[0].Hash() || w[3].ids[15] != id {
		t.Fatal("changed authorization order")
	}
}

func TestPublicPairBothOfflineAndRestart(t *testing.T) {
	tree := testPairTree(t)
	leaves := treeFixture(64)
	var attempts atomic.Int32
	offline := func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		attempts.Add(1)
		return nil, v6.Stats{}, v6.ErrUnavailable
	}
	tree.pair.secondary = offline
	for range 2 {
		if _, err := tree.prepare(context.Background(), nil, leaves, offline); !RetryPublicPair(err) || attempts.Load() != 2 || len(tree.nodes) != 0 {
			t.Fatal("both offline or cooldown", err, attempts.Load())
		}
	}
	// A restarted tenant uses the same lease but no process-local artifacts.
	restarted := testPairTree(t)
	restarted.pair.lease = tree.pair.lease
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if stats, err := restarted.prepare(ctx, nil, leaves, pairProof); err != nil || stats.Trees != 5 {
		t.Fatal("restart", stats, err)
	}
	tree.pair.unavailable = [2]time.Time{}
	tree.pair.secondary = pairProof
	if stats, err := tree.prepare(ctx, nil, leaves, pairProof); err != nil || stats.Trees != 5 {
		t.Fatal("repair or cross-tenant hit", stats, err)
	}
}

func TestPublicPairCollectorFailure(t *testing.T) {
	for _, fault := range []error{v6.ErrInvalidOutput, v6.ErrRejected, context.Canceled, context.DeadlineExceeded, v6.ErrUnavailable} {
		tree := testPairTree(t)
		leaves := treeFixture(64)
		primary := func(ctx context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
			if len(in) == 4 {
				return nil, v6.Stats{}, fault
			}
			return pairProof(ctx, out, raw, in)
		}
		stats, err := tree.prepare(context.Background(), nil, leaves, primary)
		switch fault {
		case context.DeadlineExceeded, v6.ErrUnavailable:
			if err != nil || stats.Trees != 5 || !bytes.Equal(tree.nodes[0].Claims, publicUnion(leaves)) {
				t.Fatal("lost join", err, stats)
			}
		default:
			if !errors.Is(err, fault) || RetryPublicPair(err) || stats.Trees != 4 || len(tree.nodes) != 4 {
				t.Fatal("redirected failed verification or cancellation", fault, err, stats)
			}
		}
	}
}

// An abrupt tenant exit must not strand the next preparer behind a stale
// lease file. Keep the file in place and let the kernel release ownership.
func TestPublicPairCrashLease(t *testing.T) {
	const flag = "ETH2030_TEST_PAIR_LEASE"
	if path := os.Getenv(flag); path != "" {
		lease := flock.New(path)
		if ok, err := lease.TryLock(); err != nil || !ok {
			t.Fatal("child failed to lock", err)
		}
		defer lease.Close()
		if _, err := os.Stdout.Write([]byte{1}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Second)
		t.Fatal("parent never stopped child")
	}
	tree := testPairTree(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPublicPairCrashLease$")
	child.Env = append(os.Environ(), flag+"="+tree.pair.lease)
	stdout, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	var ready [1]byte
	if _, err = io.ReadFull(stdout, ready[:]); err != nil || ready[0] != 1 {
		t.Fatal("tenant readiness", err)
	}
	leaves := treeFixture(64)
	attempt, stop := context.WithTimeout(ctx, 30*time.Millisecond)
	defer stop()
	if _, err = tree.prepare(attempt, nil, leaves, pairProof); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("concurrent tenant entered", err)
	}
	if err = child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = child.Wait(); err == nil {
		t.Fatal("expected interrupted tenant")
	}
	if _, err = os.Stat(tree.pair.lease); err != nil {
		t.Fatal(err)
	}
	if stats, err := tree.prepare(ctx, nil, leaves, pairProof); err != nil || stats.Trees != 5 {
		t.Fatal("stale lease", stats, err)
	}
}

func TestPublicPairSlowRouteLimit(t *testing.T) {
	p := testPairTree(t).pair
	now := time.Now()
	p.observeFinal(now, 1650*time.Millisecond, 1800*time.Millisecond, false, false)
	p.observeFinal(now, 1900*time.Millisecond, 2400*time.Millisecond, false, false)
	if p.limit(now) != maxColdChildren {
		t.Fatal("healthy route capped")
	}
	p.observeFinal(now, 2050*time.Millisecond, 2400*time.Millisecond, false, false)
	if p.limit(now) != 2 || p.limit(now.Add(90*time.Second)) != maxColdChildren {
		t.Fatal("headroom or recovery")
	}
	now = now.Add(time.Hour)
	p.observeFinal(now, 0, 0, true, false)
	if p.limit(now) != 2 {
		t.Fatal("missed timeout")
	}
}

func TestPublicPairProbeLifetime(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := &Runner{ctx: ctx, tree: testPairTree(t)}
	nodes := treeFixture(4)
	var probes atomic.Int32
	ready := make(chan struct{})
	probe := func(job context.Context, out []byte, part []v6.Artifact) (v6.Stats, error) {
		if probes.Add(1) != 1 {
			t.Error("duplicate")
			return v6.Stats{}, v6.ErrUnavailable
		}
		end, ok := job.Deadline()
		if !ok || time.Until(end) > 15*time.Second || time.Until(end) < 10*time.Second || len(part) != 2 || !bytes.Equal(out, publicUnion(nodes[:2])) {
			t.Error("unbounded or wrong recovery selection")
		}
		close(ready)
		<-job.Done()
		return v6.Stats{}, job.Err()
	}
	r.recoverPublicPair(nodes[:1], probe)
	r.recoverPublicPair(nodes, probe)
	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("probe stalled")
	}
	if r.tree.pair.limit(time.Now()) != 0 {
		t.Fatal("cold worker received foreground work")
	}
	r.recoverPublicPair(nodes, probe)
	cancel()
	r.jobs.Wait()
	r.recoverPublicPair(nodes, probe)
	r.jobs.Wait()
	if r.tree.pair.limit(time.Now()) != maxColdChildren || probes.Load() != 1 || len(r.tree.nodes) != 0 {
		t.Fatal("probe escaped shutdown")
	}
}

func TestPublicPairProbeBudget(t *testing.T) {
	r := &Runner{ctx: context.Background(), tree: testPairTree(t)}
	p := r.tree.pair
	lease := flock.New(p.lease)
	if ok, err := lease.TryLock(); !ok || err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	var count atomic.Int32
	probe := func(context.Context, []byte, []v6.Artifact) (v6.Stats, error) {
		count.Add(1)
		return v6.Stats{}, v6.ErrUnavailable
	}
	run := func() { r.recoverPublicPair(treeFixture(3), probe); r.jobs.Wait() }
	run()
	if wait := time.Until(p.nextProbe); count.Load() != 0 || wait <= 0 || wait > time.Second || p.probing {
		t.Fatal("ignored tenant lease or wrong cooldown", wait)
	}
	if err := lease.Unlock(); err != nil {
		t.Fatal(err)
	}
	p.nextProbe = time.Time{}
	run()
	run()
	if count.Load() != 1 || len(r.tree.nodes) != 0 || time.Until(p.nextProbe) < 29*time.Second || p.probing {
		t.Fatal("immediate retry or published failed probe")
	}
	p.nextProbe = time.Time{}
	r.closed = true
	run()
	if count.Load() != 1 {
		t.Fatal("probe after close")
	}
}
