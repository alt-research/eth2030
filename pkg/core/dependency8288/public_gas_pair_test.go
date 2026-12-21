package dependency8288

import (
	"context"
	"errors"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/gofrs/flock"
	"testing"
	"time"
)

func TestP5GasFrontier(t *testing.T) {
	ws, txs, _, floor, res := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	ages := map[types.Hash]time.Duration{}
	stamp := uint64(time.Now().Unix() + 4)
	pick := func(w []*VerifiedWrapper, gas uint64, ms int) int {
		return len(r.PlanPublicTimed(w, txs, stamp, gas, time.Now().Add(time.Duration(ms)*time.Millisecond), ages))
	}
	full := 63*floor + res
	for _, tc := range []struct {
		low   bool
		gas   uint64
		ms, n int
	}{
		{false, full, 2800, 64}, {false, full - 1, 2800, 48}, {true, full, 2800, 0}, {true, full - 1, 2800, 32},
		{true, 31*floor + res - 1, 2800, 0}, {true, full - 1, 1699, 0},
	} {
		r.tree.pair.lowCapacity = tc.low
		if n := pick(ws, tc.gas, tc.ms); n != tc.n {
			t.Fatalf("%+v got %d", tc, n)
		}
	}
	if pick([]*VerifiedWrapper{ws[0], ws[1], ws[2], ws[2]}, full-1, 2800) != 0 {
		t.Fatal("duplicate authorized loss")
	}
	txs = txs[:63]
	if pick(ws, full-1, 2800) != 0 {
		t.Fatal("stale tail authorized loss")
	}
	txs = txs[:64]
	r.tree.economy.observe(32, 32*rawSignatureBytes+rawSignatureBytes+1)
	if pick(ws, full-1, 2800) != 0 {
		t.Fatal("excess loss")
	}
	stamp = 1
	if pick(ws, full-1, 2800) != 0 {
		t.Fatal("past timestamp")
	}
	r.tree.pair.lowCapacity = false
	for _, tx := range txs {
		ages[tx.Hash()] = 9 * time.Second
	}
	if n := pick(ws, full-1, 2800); n != 63 {
		t.Fatal("due work displaced", n)
	}
}

func TestP5WarmPairReuse(t *testing.T) {
	ws, txs, children, _, _ := economicGasFixture(t)
	for _, n := range []int{3, 4} {
		tree := testPairTree(t)
		r := &Runner{tree: tree}
		ctx := context.Background()
		if !tree.warmPairs(children[:n], time.Now()) {
			t.Fatal("healthy lane skipped eligible preparation")
		}
		tree.pair.lowCapacity = true
		if tree.warmPairs([]v6.Artifact{children[0], children[0], children[1]}, time.Now()) {
			t.Fatal("overlap")
		}
		micro := treeFixture(4)
		for i := range micro {
			micro[i].Claims = micro[i].Claims[:72]
		}
		if tree.warmPairs(micro, time.Now()) {
			t.Fatal("uneconomic micro-wave")
		}
		s, err := tree.prepare(ctx, nil, children[:n], pairProof)
		if err != nil || s.Trees != n/2 || len(tree.compact(children[:n], true)) != 2 {
			t.Fatal("pair round", s, err)
		}
		if s, err = tree.prepare(ctx, nil, children[:n], pairProof); err != nil || s.Trees != 0 {
			t.Fatal("recomputed pair")
		}
		// pairProof returns a one-byte sentinel. Price actual-sized v6 pairs.
		for i := range tree.nodes {
			tree.nodes[i].Proof = make([]byte, 183000)
		}
		keep := r.PlanPublicTimed(ws[:n], txs[:16*n], uint64(time.Now().Unix()+4), 3300000, time.Now().Add(1900*time.Millisecond), map[types.Hash]time.Duration{})
		if len(keep) != 16*n {
			t.Fatal("warm coverage", len(keep))
		}
		prove := tree.pair.foregroundProof(pairProof)
		if _, _, err = prove(ctx, publicUnion(children[:n]), nil, children[:n]); !errors.Is(err, ErrUnavailable) {
			t.Fatal("lost cache exceeded cap", err)
		}
		if _, err = aggregateWithTree(ctx, publicUnion(children[:n]), nil, children[:n], prove, tree); err != nil {
			t.Fatal(err)
		}
	}
}

func TestP5WarmPairFailure(t *testing.T) {
	_, _, children, _, _ := economicGasFixture(t)
	tree := testPairTree(t)
	tree.pair.lowCapacity = true
	calls := 0
	fail := func(ctx context.Context, claims, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		if calls == 2 {
			return nil, v6.Stats{}, v6.ErrInvalidOutput
		}
		return pairProof(ctx, claims, raw, in)
	}
	tree.pair.secondary = func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		t.Fatal("short wave touched the partner")
		return nil, v6.Stats{}, v6.ErrUnavailable
	}
	if _, err := tree.prepare(context.Background(), nil, children, fail); err == nil || calls != 2 || len(tree.nodes) != 1 {
		t.Fatal("partial failure", err, calls)
	}
	s, err := tree.prepare(context.Background(), nil, children, pairProof)
	if err != nil || s.Trees != 1 || len(tree.compact(children, true)) != 2 {
		t.Fatal("partial retry", err)
	}
	tree.nodes = nil
	tree.pair.probing = true
	if tree.warmPairs(children, time.Now()) {
		t.Fatal("probe contention")
	}
	tree.pair.probing = false
	tree.economy.backoff(time.Now())
	if tree.warmPairs(children, time.Now()) {
		t.Fatal("cooldown")
	}
}

func TestP5WaveAdmission(t *testing.T) {
	tree := testPairTree(t)
	p := tree.pair
	p.lowCapacity = true
	_, _, leaves, _, _ := economicGasFixture(t)
	short, stop := context.WithTimeout(context.Background(), 1100*time.Millisecond)
	defer stop()
	checkSkip := func(ctx context.Context) {
		t.Helper()
		if _, err := tree.prepare(ctx, nil, leaves, pairProof); err != nil || len(tree.nodes) != 0 {
			t.Fatal("unfunded work", err)
		}
	}
	checkSkip(short)
	ctx := context.Background()
	priority := flock.New(p.lease + ".priority")
	defer priority.Close()
	if ok, err := priority.TryRLock(); !ok || err != nil {
		t.Fatal(err)
	}
	checkSkip(ctx)
	if err := priority.Unlock(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		lease := flock.New(p.lease)
		defer lease.Close()
		slot, err := p.waveSlot(lease)
		if err != nil || slot == nil {
			t.Fatal("two lanes not available", err)
		}
		defer slot.Close()
	}
	checkSkip(ctx)
	cold := flock.New(p.lease)
	defer cold.Close()
	if ok, err := cold.TryLock(); ok || err != nil {
		t.Fatal("cold job overlapped", err)
	}
}

// Replay slot 732. The old 3.5 s budget abandoned the second pair with
// 1594472 us left, pushing 16 transactions into a third proposal.
func TestP5PairWaveBudget(t *testing.T) {
	first := 1905475 * time.Microsecond
	if !canStartPair(pairWaveBudget-first) || pairWaveBudget > 3800*time.Millisecond {
		t.Fatal("lost next-slot margin")
	}
	if canStartPair(1700*time.Millisecond-time.Nanosecond) || !canStartPair(1700*time.Millisecond) {
		t.Fatal("partial RPC budget")
	}
}
