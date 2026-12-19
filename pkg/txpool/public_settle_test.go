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
