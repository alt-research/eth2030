package dependency8288

import (
	"context"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestP6StageThinPair(t *testing.T) {
	ws, txs, leaves, _, _ := economicGasFixture(t)
	tree := testPairTree(t)
	r := &Runner{tree: tree}
	now := time.Now()
	if !tree.warmPairs(leaves[:2], now) {
		t.Fatal("healthy lane skipped eligible preparation")
	}
	tree.pair.lowCapacity = true
	if tree.warmPairs([]v6.Artifact{leaves[0], leaves[0]}, now) || tree.warmPairs(leaves[:1], now) {
		t.Fatal("invalid pair")
	}
	short := leaves[1]
	short.Claims = short.Claims[:15*72]
	if tree.warmPairs([]v6.Artifact{leaves[0], short}, now) {
		t.Fatal("short leaf")
	}
	tree.economy.observe(32, 33*rawSignatureBytes+1)
	if tree.warmPairs(leaves[:2], now) {
		t.Fatal("unbounded loss")
	}
	tree.economy = new(economicState)
	tree.economy.observe(32, 33*rawSignatureBytes)
	if !tree.warmPairs(leaves[:2], now) {
		t.Fatal("boundary")
	}
	ctx := context.Background()
	stage := func(n int) int {
		s, err := tree.prepare(ctx, nil, leaves[:n], pairProof)
		if err != nil {
			t.Fatal(err)
		}
		return int(s.Trees)
	}
	if stage(2) != 1 || stage(2) != 0 || stage(3) != 0 || len(tree.nodes) != 1 {
		t.Fatal("duplicate preparation")
	}
	tree.nodes[0].Proof = make([]byte, 183000)
	ages := map[types.Hash]time.Duration{}
	pick := func(n int, ms int) int {
		return len(r.PlanPublicTimed(ws[:n], txs[:16*n], uint64(time.Now().Unix()+4), 3300000, time.Now().Add(time.Duration(ms)*time.Millisecond), ages))
	}
	if pick(2, 2500) != 0 {
		t.Fatal("cached loss was promoted")
	}
	for _, tx := range txs[:32] {
		ages[tx.Hash()] = 5 * time.Second
	}
	if pick(3, 2000) != 48 || pick(3, 1000) != 32 || pick(2, 200) != 0 {
		t.Fatal("missed profitable arrival or unsafe deadline")
	}
	if stage(4) != 1 || stage(4) != 0 || len(tree.nodes) != 2 {
		t.Fatal("recomputed first pair")
	}
	// A new branch cannot inherit authorization from a missing leaf.
	if got := tree.compact([]v6.Artifact{leaves[0], leaves[2]}, false); len(got) != 2 {
		t.Fatal("used displaced node")
	}
}

func TestP6ThinRecovery(t *testing.T) {
	_, _, leaves, _, _ := economicGasFixture(t)
	tree := testPairTree(t)
	tree.pair.lowCapacity = true
	ctx, cancel := context.WithCancel(context.Background())
	_, err := tree.prepare(ctx, nil, leaves[:2], func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		cancel()
		return []byte{1}, v6.Stats{}, nil
	})
	if err == nil || len(tree.nodes) != 0 {
		t.Fatal("retained canceled result")
	}
	_, err = tree.prepare(context.Background(), nil, leaves[:2], func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		return nil, v6.Stats{}, v6.ErrRejected
	})
	if err == nil || len(tree.nodes) != 0 {
		t.Fatal("accepted rejected proof")
	}
	s, err := tree.prepare(context.Background(), nil, leaves[:2], pairProof)
	if err != nil || s.Trees != 1 || len(tree.nodes) != 1 {
		t.Fatal("lost retry", s, err)
	}
	tree.economy.backoff(time.Now())
	if tree.warmPairs(leaves[:2], time.Now()) {
		t.Fatal("ignored cooldown")
	}
}

// A busy parent delayed admission past the first FCU. Do not let the
// second FCU defer the same exact proof for another four seconds.
func TestP6SlowAdmission(t *testing.T) {
	ws, txs, _, _, _ := economicGasFixture(t)
	tree := testPairTree(t)
	tree.pair.lowCapacity = true
	r := &Runner{tree: tree}
	start := time.Unix(1001, 6*int64(time.Millisecond))
	if got := pairedWaitTarget(start, 1004); got != 3006*time.Millisecond {
		t.Fatal(got)
	}
	ages := map[types.Hash]time.Duration{}
	for _, id := range ws[3].ids {
		ages[id] = 3800 * time.Millisecond
	}
	stamp := uint64(time.Now().Unix() + 4)
	pick := func(stamp uint64, ms int) map[types.Hash]bool {
		return r.PlanPublicTimed(ws, txs, stamp, 3300000, time.Now().Add(time.Duration(ms)*time.Millisecond), ages)
	}
	// No precomputed pair, so the two-input cap binds. The due leaf must
	// still outrank the fresh prefix even below the early-promotion age.
	got := pick(stamp, 1000)
	if len(got) != 16 || !got[ws[3].ids[0]] {
		t.Fatal("lost due leaf", len(got))
	}
	if len(pick(stamp, 249)) != 0 || len(pick(700, 1000)) != 0 {
		t.Fatal("deadline or stale branch bypass")
	}
}

func TestAdaptivePairForegroundCause(t *testing.T) {
	_, _, leaves, _, _ := economicGasFixture(t)
	for _, foreground := range []bool{true, false} {
		tree := testPairTree(t)
		ctx, cancel := context.WithCancel(context.Background())
		var job uint64
		var why error
		_, err := tree.prepare(ctx, nil, leaves[:3], func(attempt context.Context, _, _ []byte, _ []v6.Artifact) ([]byte, v6.Stats, error) {
			job = v6.PairJob(attempt)
			if foreground {
				release := tree.foreground()
				defer release()
			} else {
				cancel()
			}
			why = context.Cause(attempt)
			return nil, v6.Stats{}, attempt.Err()
		})
		cancel()
		if err == nil || job == 0 || len(tree.nodes) != 0 || (why == v6.ErrPairPreempted) != foreground {
			t.Fatal(foreground, why, err, job)
		}
		stats, err := tree.prepare(context.Background(), nil, leaves[:3], pairProof)
		if err != nil || stats.Trees != 1 || len(tree.compact(leaves[:3], true)) != 2 {
			t.Fatal("retry", err, stats)
		}
	}
}
