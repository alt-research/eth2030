package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

func treeFixture(n int) []v6.Artifact {
	var out []v6.Artifact
	for i := 0; i < n; i++ {
		out = append(out, v6.Artifact{Claims: testStatement(i*16, i*16+16), Proof: []byte{byte(i + 1)}})
	}
	return out
}

func TestPublicTreeGrowthAndReorg(t *testing.T) {
	ctx := context.Background()
	tree := new(publicTree)
	leaves := treeFixture(64)
	calls := 0
	prove := func(_ context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		if len(in) > 16 || len(in) == 0 || len(raw) != 0 || !bytes.Equal(publicUnion(in), out) {
			t.Fatal("invalid intermediate")
		}
		return []byte{99}, v6.Stats{Trees: 1}, nil
	}
	for _, step := range []struct{ n, total int }{{5, 0}, {8, 1}, {16, 2}, {32, 4}, {64, 7}, {64, 7}} {
		batch := slices.Clone(leaves[:step.n])
		slices.Reverse(batch)
		if _, e := tree.prepare(ctx, nil, batch, prove); e != nil || calls != step.total {
			t.Fatal(step, e, calls)
		}
	}
	// Removed origins must not grant coverage via the old root.
	if _, e := aggregateWithTree(ctx, testStatement(0, 1024), nil, leaves[1:], prove, tree); !errors.Is(e, ErrUnavailable) || calls != 7 {
		t.Fatal(e, calls)
	}
	pruned := testStatement(16, 900)
	fn := func(_ context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		if !bytes.Equal(out, pruned) || len(in) != 1 || len(in[0].Claims) != 1024*72 {
			t.Fatal("unpruned output or lost root")
		}
		return []byte{88}, v6.Stats{}, nil
	}
	if _, e := aggregateWithTree(ctx, pruned, nil, leaves[1:], fn, tree); e != nil {
		t.Fatal(e)
	}
	// A replacement must supply its own proof even when the old tip is cached.
	branch := slices.Clone(leaves[:8])
	branch[7] = leaves[63]
	if _, e := tree.prepare(ctx, nil, branch, prove); e != nil || calls != 8 || !bytes.Equal(tree.nodes[0].Claims, publicUnion(branch)) {
		t.Fatal(e, calls)
	}
}

func TestPublicTreeFaultAndPreemption(t *testing.T) {
	ctx := context.Background()
	tree := new(publicTree)
	leaves := treeFixture(32)
	calls := 0
	prove := func(_ context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		if calls == 2 {
			return nil, v6.Stats{}, v6.ErrUnavailable
		}
		return []byte{2}, v6.Stats{}, nil
	}
	if _, e := tree.prepare(ctx, nil, leaves, prove); !errors.Is(e, ErrUnavailable) || len(tree.nodes) != 1 {
		t.Fatal(e)
	}
	if _, e := tree.prepare(ctx, nil, leaves, prove); e != nil || calls != 4 {
		t.Fatal(e, calls)
	}
	started := make(chan struct{})
	done := make(chan error, 1)
	tree = new(publicTree)
	go func() {
		_, err := tree.prepare(ctx, nil, leaves, func(c context.Context, _, _ []byte, _ []v6.Artifact) ([]byte, v6.Stats, error) {
			close(started)
			<-c.Done()
			return []byte{1}, v6.Stats{}, nil
		})
		done <- err
	}()
	<-started
	release := tree.foreground()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) || len(tree.nodes) != 0 {
			t.Fatal("late publication", e)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked foreground")
	}
	if _, e := tree.prepare(ctx, nil, leaves, prove); e != nil || calls != 4 {
		t.Fatal("speculation during final")
	}
	release()
}

func TestPublicDirectIncrementAndBudget(t *testing.T) {
	tree := new(publicTree)
	raw := make([]byte, 512*5718)
	for i := 0; i < 512; i++ {
		copy(raw[i*5718:], testStatement(i, i+1))
	}
	uploaded := 0
	for _, n := range []int{128, 256, 512, 512} {
		_, e := tree.prepare(context.Background(), raw[:n*5718], nil, func(_ context.Context, out, batch []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
			uploaded += len(batch) / 5718
			if len(batch) > 256*5718 || len(in) > 16 {
				t.Fatal("request overflow")
			}
			return []byte{2}, v6.Stats{}, nil
		})
		if e != nil || uploaded != n || !bytes.Equal(tree.nodes[0].Claims, testStatement(0, n)) {
			t.Fatal(e, n, uploaded)
		}
	}
	var wrappers []*VerifiedWrapper
	for i, a := range treeFixture(32) {
		wrappers = append(wrappers, &VerifiedWrapper{valid: true, ids: []types.Hash{{byte(i)}}, public: &publicMaterial{child: a}})
	}
	runner := &Runner{tree: new(publicTree)}
	if len(runner.BudgetPublic(wrappers, 2400*time.Millisecond)) != 5 || len(runner.BudgetPublic(wrappers, time.Millisecond)) != 0 {
		t.Fatal("cold budget")
	}
	runner.tree = tree
	if len(runner.BudgetPublic(wrappers, 1500*time.Millisecond)) != 32 {
		t.Fatal("prepared budget")
	}
}
