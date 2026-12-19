package txpool

import (
	"context"
	"testing"
	"time"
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
