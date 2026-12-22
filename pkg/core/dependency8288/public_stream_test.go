package dependency8288

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/gofrs/flock"
)

func streamFixture(t *testing.T) (*publicTree, *publicTree, []v6.Artifact) {
	a, b := testPairTree(t), testPairTree(t)
	dir := t.TempDir()
	b.pair.lease = a.pair.lease
	for _, tree := range []*publicTree{a, b} {
		tree.pair.stream = &publicStream{dir: dir}
	}
	var leaves []v6.Artifact
	for i := 0; i < 16; i++ {
		claims := make([]byte, 16*72)
		for j := 0; j < 16; j++ {
			claims[j*72] = byte(i)
			claims[j*72+1] = byte(j)
		}
		leaves = append(leaves, v6.Artifact{Claims: claims, Proof: []byte{42}})
	}
	return a, b, leaves
}

func TestStreamDisjointAndRestart(t *testing.T) {
	a, b, l := streamFixture(t)
	ctx := context.Background()
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := a.streamPart(ctx, l, func(c context.Context, o, r []byte, p []v6.Artifact) ([]byte, v6.Stats, error) {
			close(entered)
			<-release
			return pairProof(c, o, r, p)
		})
		done <- e
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("not scheduled")
	}
	_, err := b.streamPart(ctx, l, pairProof)
	close(release)
	if e := <-done; err != nil || e != nil {
		t.Fatal(err, e)
	}
	if len(a.nodes) != 1 || len(b.nodes) != 1 || len(publicUnion([]v6.Artifact{a.nodes[0], b.nodes[0]})) != 2*streamBytes {
		t.Fatal("duplicated lane work")
	}
	b.pair.stream = &publicStream{dir: b.pair.stream.dir}
	b.nodes = nil
	calls := 0
	b.pair.verify = func(context.Context, v6.Artifact) error { calls++; return nil }
	for range 2 {
		more, e := b.streamPart(ctx, l, nil)
		if e != nil || more || len(b.compact(l, true)) != 2 || calls != 2 {
			t.Fatal("restart", e, calls, more)
		}
	}
}
func TestStreamRejectCancelExpire(t *testing.T) {
	a, b, l := streamFixture(t)
	ctx := context.Background()
	s := a.pair.stream
	claims := publicUnion(l[:8])
	if e := s.publish(0, claims, []byte{99}); e != nil {
		t.Fatal(e)
	}
	if _, e := b.streamPart(ctx, l, pairProof); !errors.Is(e, v6.ErrRejected) || len(b.nodes) != 0 {
		t.Fatal("unchecked peer result", e)
	}
	if e := s.publish(0, claims, nil); e != nil {
		t.Fatal(e)
	}
	past := time.Now().Add(-time.Minute)
	if e := os.Chtimes(s.path(0), past, past); e != nil {
		t.Fatal(e)
	}
	_, e := a.streamPart(ctx, l[:8], func(c context.Context, o, r []byte, p []v6.Artifact) ([]byte, v6.Stats, error) {
		a.foreground()()
		return []byte{42}, v6.Stats{}, nil
	})
	if !errors.Is(e, context.Canceled) || len(a.nodes) != 0 {
		t.Fatal("late response", e)
	}
	if _, e = a.streamPart(ctx, l[:8], pairProof); e != nil || len(a.nodes) != 1 {
		t.Fatal("failed retry", e)
	}
}

func TestStreamDeadlineAndDegradation(t *testing.T) {
	a, _, l := streamFixture(t)
	healthy := a.estimate(l[:8], nil, nil, [6]int{}, 8)
	if !healthy.fits(2400*time.Millisecond) || healthy.fits(1800*time.Millisecond) {
		t.Fatal("unbounded window", healthy)
	}
	if a.estimate(l[:9], nil, nil, [6]int{}, 9).fits(3 * time.Second) {
		t.Fatal("over limit")
	}
	a.pair.limitedUntil = time.Now().Add(time.Minute)
	if a.pair.limit(time.Now()) != reducedUnits {
		t.Fatal("lost backpressure")
	}
	if more, err := a.streamPart(context.Background(), l, nil); err != nil || more {
		t.Fatal("prepared under pressure")
	}
	a.pair.stream = nil
	if a.estimate(l[:8], nil, nil, [6]int{}, 8).fits(3 * time.Second) {
		t.Fatal("changed legacy ceiling")
	}
}

func TestStreamPartialPruneAndBoundedDrain(t *testing.T) {
	tree, _, leaves := streamFixture(t)
	runner := &Runner{tree: tree, ctx: context.Background()}
	stream := tree.pair.stream
	var wrappers []*VerifiedWrapper
	for _, leaf := range leaves {
		wrappers = append(wrappers, &VerifiedWrapper{valid: true, public: &publicMaterial{child: leaf}})
	}
	stream.mu.Lock()
	short, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	if runner.DrainStream(short, wrappers) {
		t.Fatal("no room to drain an active worker")
	}
	stream.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if !runner.DrainStream(ctx, wrappers) {
		t.Fatal("idle worker blocked")
	}
	if more, err := tree.streamPart(ctx, leaves, nil); err != nil || !more {
		t.Fatal("missed reservation", more, err)
	}
	tree.foreground()()
	if _, err := tree.streamPart(ctx, leaves, pairProof); err != nil {
		t.Fatal(err)
	}
	live := leaves[3:10]
	if len(tree.compact(live, false)) != len(live) {
		t.Fatal("prepared a displaced claim")
	}
	if len(tree.compact(live, true)) != 3 {
		t.Fatal("did not reuse verified partial")
	}
	output := publicUnion(live)
	calls := 0
	_, err := aggregateWithTree(ctx, output, nil, live, func(_ context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		if len(in) != 3 || string(out) != string(output) || len(raw) > 0 || len(publicUnion(in)) <= len(out) {
			t.Fatal("did not require exact prune")
		}
		return []byte{52}, v6.Stats{}, nil
	}, tree)
	if err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
	tree.pair.stream = nil
	if len(tree.compact(live, true)) != len(live) {
		t.Fatal("rolling policy escaped opt-in")
	}
}

func TestStreamPausedOwnerCannotLoseSlot(t *testing.T) {
	tree, _, leaves := streamFixture(t)
	s := tree.pair.stream
	lock := flock.New(s.path(maxPreparedNodes-1) + ".lock")
	defer lock.Close()
	if err := lock.Lock(); err != nil {
		t.Fatal(err)
	}
	if more, err := tree.streamPart(context.Background(), leaves, nil); err != nil || !more || len(tree.nodes) != 0 {
		t.Fatal("owner bypassed", err)
	}
}

func TestStreamReservesExecutionBeforeGPU(t *testing.T) {
	tree, _, leaves := streamFixture(t)
	selected := make(map[types.PublicDependency]bool)
	for i := 0; i < 496; i++ {
		selected[types.PublicDependency{22: byte(i >> 8), 23: byte(i)}] = true
	}
	// The prior five-input price fit the 1.787 s window. The producer
	// spent 526 ms before reaching the prover and exhausted the slot.
	large := tree.estimate(leaves[:5], nil, selected, [6]int{}, 31)
	if large.fits(1787*time.Millisecond) || !large.fits(2500*time.Millisecond) {
		t.Fatal("execution headroom", large)
	}
	for i := 272; i < 496; i++ {
		delete(selected, types.PublicDependency{22: byte(i >> 8), 23: byte(i)})
	}
	smaller := tree.estimate(leaves[:3], nil, selected, [6]int{}, 17)
	if !smaller.fits(1787*time.Millisecond) || smaller.fits(smaller.cost-time.Nanosecond) {
		t.Fatal("lost feasible alternative", smaller)
	}
}
