package txpool

import (
	"context"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

func TestSettlePublic(t *testing.T) {
	wake := make(chan struct{}, 1)
	wake <- struct{}{}
	if !settlePublic(context.Background(), wake, time.Millisecond, time.Second) || len(wake) != 0 {
		t.Fatal("burst not drained")
	}
	if !settlePublic(context.Background(), wake, time.Hour, time.Millisecond) {
		t.Fatal("missing hard cap")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if settlePublic(ctx, wake, time.Hour, time.Hour) {
		t.Fatal("shutdown ignored")
	}
}

func TestEconomicIdleDelay(t *testing.T) {
	now := time.Unix(100, 0)
	for _, tc := range []struct {
		height, stamp uint64
		seconds       int
	}{{0, 100, 0}, {1, 98, 4}, {2, 100, 6}, {3, 103, 6}, {1, 94, 0}} {
		if got := idlePreparationDelay(tc.height, tc.stamp, now); got != time.Duration(tc.seconds)*time.Second {
			t.Fatal(tc, got)
		}
	}
}

func TestPublicWaitLifetime(t *testing.T) {
	id := types.Hash{1}
	p := &TxPool{lookup: newTxLookup()}
	start := time.Now()
	p.lookup.markPublicAdmission([]types.Hash{id}, start)
	next := p.stageMode5Locked()
	next.lookup.markPublicAdmission([]types.Hash{id}, start.Add(time.Minute))
	if !next.lookup.publicSince[id].Equal(start) {
		t.Fatal("duplicate erased age")
	}
	next.lookup.Remove(id)
	if len(next.lookup.publicSince) != 0 || !p.lookup.publicSince[id].Equal(start) {
		t.Fatal("staged cleanup leaked")
	}
	next.lookup.markPublicAdmission([]types.Hash{id}, start.Add(time.Hour))
	if !next.lookup.publicSince[id].Equal(start.Add(time.Hour)) {
		t.Fatal("stale reinsert")
	}
}

func TestPublicPairRecoveryWake(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	wake := make(chan struct{}, 1)
	if fresh, ok := waitPublicPreparation(ctx, wake, time.Millisecond); !ok || fresh {
		t.Fatal("timer must not grant another retry")
	}
	for _, delay := range []time.Duration{0, time.Hour} {
		wake <- struct{}{}
		if fresh, ok := waitPublicPreparation(ctx, wake, delay); !ok || !fresh {
			t.Fatal("lost inventory change")
		}
	}
	cancel()
	if _, ok := waitPublicPreparation(ctx, wake, time.Hour); ok {
		t.Fatal("recovery blocked shutdown")
	}
}

func TestPublicWaitKeepsEarliestArrivalAfterReverseCompletion(t *testing.T) {
	l := newTxLookup()
	ids := []types.Hash{{3}, {4}}
	start := time.Now()
	l.markPublicAdmission(ids, start.Add(2*time.Second))
	l.markPublicAdmission(ids[:1], start)
	l.markPublicAdmission(ids, start.Add(5*time.Second))
	if !l.publicSince[ids[0]].Equal(start) || !l.publicSince[ids[1]].Equal(start.Add(2*time.Second)) {
		t.Fatal("arrival time lost")
	}
}
