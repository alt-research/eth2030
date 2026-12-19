package block

import (
	"context"
	"errors"
	"testing"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/types"
)

func TestScheduledAttempt(t *testing.T) {
	for _, tc := range []struct {
		left     time.Duration
		fail     error
		attempts int
		lastSkip bool
	}{
		{0, nil, 1, true}, {time.Second, nil, 1, true}, {3 * time.Second, nil, 1, false}, {3 * time.Second, dep.ErrUnavailable, 2, true}, {3 * time.Second, context.DeadlineExceeded, 2, true}, {3 * time.Second, dep.ErrRejected, 1, false},
	} {
		calls := 0
		skip := false
		slot := time.Now().Add(tc.left)
		_, _, err := scheduledBuild(context.Background(), slot, func(ctx context.Context, fallback bool) (*types.Block, *execution.ProcessResult, error) {
			calls++
			skip = fallback
			if fallback {
				return nil, nil, nil
			}
			if d, ok := ctx.Deadline(); !ok || !d.Equal(slot.Add(-200*time.Millisecond)) {
				t.Fatal("missing reserve")
			}
			return nil, nil, tc.fail
		})
		if calls != tc.attempts || skip != tc.lastSkip || errors.Is(err, dep.ErrRejected) != (tc.fail == dep.ErrRejected) {
			t.Fatal(tc, calls, skip, err)
		}
	}
}

func TestScheduledCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	build := func(c context.Context, skip bool) (*types.Block, *execution.ProcessResult, error) {
		calls++
		cancel()
		return nil, nil, c.Err()
	}
	for range 2 {
		if _, _, err := scheduledBuild(ctx, time.Now().Add(time.Minute), build); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatal("retried stale FCU")
	}
}
