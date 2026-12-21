package dependency8288

import (
	"context"
	"errors"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/gofrs/flock"
)

func TestPublicPairHandoff(t *testing.T) {
	p := testPairTree(t).pair
	in := treeFixture(3)
	out := publicUnion(in[:2])
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cause := v6.ErrRouteNotStarted
	run := p.foregroundProof(func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		return nil, v6.Stats{}, cause
	})
	calls := 0
	p.secondary = func(c context.Context, want, raw []byte, a []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		if c != ctx {
			t.Fatal("changed deadline")
		}
		return pairProof(c, want, raw, a)
	}
	for _, cause = range []error{v6.ErrRouteNotStarted, v6.ErrAggregateUnavailable} {
		proof, s, err := run(ctx, out, nil, in[:2])
		if err != nil || len(proof) != 1 || s.Trees != 1 {
			t.Fatal(err, s)
		}
	}
	if calls != 2 {
		t.Fatal(calls)
	}
	denied := func(c context.Context, b []byte, n int) {
		t.Helper()
		if proof, _, err := run(c, out, b, in[:n]); err == nil || len(proof) != 0 || calls != 2 {
			t.Fatal("unexpected handoff", err, calls)
		}
	}
	for _, cause = range []error{v6.ErrInvalidOutput, v6.ErrRejected, v6.ErrUnavailable, v6.ErrBounds, context.DeadlineExceeded, context.Canceled} {
		denied(ctx, nil, 2)
	}
	cause = v6.ErrAggregateUnavailable
	denied(ctx, []byte{1}, 2)
	denied(ctx, nil, 3)
	denied(ctx, nil, 1)
	denied(context.Background(), nil, 2)
	short, stop := context.WithTimeout(ctx, 1900*time.Millisecond)
	defer stop()
	denied(short, nil, 2)
	for _, path := range []string{p.lease, p.lease + ".priority"} {
		lock := flock.New(path)
		if ok, err := lock.TryRLock(); !ok || err != nil {
			t.Fatal(err)
		}
		denied(ctx, nil, 2)
		lock.Close()
	}
	p.probing = true
	denied(ctx, nil, 2)
	p.probing = false
	p.verify = func(context.Context, v6.Artifact) error { return v6.ErrRejected }
	if proof, _, err := run(ctx, out, nil, in[:2]); !errors.Is(err, v6.ErrInvalidOutput) || len(proof) != 0 || calls != 3 {
		t.Fatal(err, calls)
	}
	p.verify = func(context.Context, v6.Artifact) error { cancel(); return nil }
	if proof, _, err := run(ctx, out, nil, in[:2]); !errors.Is(err, context.Canceled) || len(proof) != 0 || calls != 4 {
		t.Fatal(err, calls)
	}
}

func TestPublicPairHandoffSingleTenantAndCancellation(t *testing.T) {
	p := testPairTree(t).pair
	other := testPairTree(t).pair
	other.lease = p.lease
	in := treeFixture(2)
	out := publicUnion(in)
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	primary := func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		return nil, v6.Stats{}, v6.ErrRouteNotStarted
	}
	entered := make(chan struct{})
	done := make(chan error, 1)
	p.secondary = func(c context.Context, _, _ []byte, _ []v6.Artifact) ([]byte, v6.Stats, error) {
		close(entered)
		<-c.Done()
		return []byte{42}, v6.Stats{Trees: 1}, nil
	}
	p.verify = func(context.Context, v6.Artifact) error { t.Error("late result reached verifier"); return nil }
	attempt, stop := context.WithCancel(ctx)
	defer stop()
	go func() { _, _, err := p.foregroundProof(primary)(attempt, out, nil, in); done <- err }()
	select {
	case <-entered:
	case err := <-done:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if _, _, err := other.foregroundProof(primary)(ctx, out, nil, in); !errors.Is(err, v6.ErrRouteNotStarted) {
		t.Fatal("overlapping standby", err)
	}
	stop()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, _, err := other.foregroundProof(primary)(ctx, out, nil, in); err != nil {
		t.Fatal("lease leaked", err)
	}
}

func TestPublicPairHandoffRejectsAmbiguousWork(t *testing.T) {
	p := testPairTree(t).pair
	in := treeFixture(2)
	out := publicUnion(in)
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	for _, stats := range []v6.Stats{{LocalHit: true}, {RemoteHit: true}, {SmallCPU: true}, {Restored: 1}, {Uploaded: 1}, {Trees: 1}} {
		if proof, _, err := p.handoff(ctx, out, in, stats, v6.ErrRouteNotStarted); err == nil || len(proof) != 0 {
			t.Fatal(stats, err)
		}
	}
	if RetryPublicPair(v6.ErrAggregateUnconfirmed) {
		t.Fatal("uncertain merge would be repaired")
	}
	for _, stats := range []v6.Stats{{}, {LocalHit: true, Trees: 1}, {RemoteHit: true, Trees: 1}, {SmallCPU: true, Trees: 1}, {Restored: 1, Trees: 1}, {Uploaded: 1, Trees: 1}} {
		p.secondary = func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
			return []byte{42}, stats, nil
		}
		if proof, _, err := p.handoff(ctx, out, in, v6.Stats{}, v6.ErrAggregateUnavailable); !errors.Is(err, v6.ErrInvalidOutput) || len(proof) != 0 {
			t.Fatal("unexpected partner success", stats, err)
		}
	}
}

func TestPublicPairCloseCancelsBlockedHandoff(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	r := &Runner{tree: testPairTree(t)}
	r.ctx, r.cancel = context.WithCancel(ctx)
	job, finish, err := r.pairedJob(ctx)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	r.tree.pair.secondary = func(c context.Context, _, _ []byte, _ []v6.Artifact) ([]byte, v6.Stats, error) {
		close(started)
		<-c.Done()
		return nil, v6.Stats{}, c.Err()
	}
	result := make(chan error, 1)
	go func() {
		defer finish()
		in := treeFixture(2)
		_, _, err := r.tree.pair.handoff(job, publicUnion(in), in, v6.Stats{}, v6.ErrRouteNotStarted)
		result <- err
	}()
	select {
	case <-started:
	case err := <-result:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	r.Close()
	if err := <-result; !errors.Is(err, context.Canceled) || ctx.Err() != nil {
		t.Fatal(err, ctx.Err())
	}
	if _, _, err := r.pairedJob(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("accepted after close")
	}
}
