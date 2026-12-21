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
