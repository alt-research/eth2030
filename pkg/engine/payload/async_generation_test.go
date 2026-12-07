package payload

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestAsyncTerminalStatesCannotRepublishOrCloseTwice(t *testing.T) {
	failed := NewPendingPayload(PayloadID{1}, types.Hash{}, 1, types.Address{}, types.Hash{}, nil)
	failure := errors.New("obsolete generation")
	failed.SetFailed(failure)
	failed.SetBuilding()
	failed.SetFailed(errors.New("second failure"))
	failed.SetCompleted(nil, nil, nil, nil)
	result, err := failed.GetResult()
	if err != nil || result.Status != BuildStatusFailed || !errors.Is(result.Error, failure) {
		t.Fatal("obsolete result resurrected", err)
	}
	complete := NewPendingPayload(PayloadID{2}, types.Hash{}, 1, types.Address{}, types.Hash{}, nil)
	complete.SetCompleted(nil, nil, nil, nil)
	complete.SetFailed(failure)
	complete.SetCompleted(nil, nil, nil, nil)
	if complete.Status() != BuildStatusCompleted {
		t.Fatal("completed payload replaced by a late cancel")
	}
}

func TestAsyncQueuedReplacementOwnsILAndCannotUseOldGeneration(t *testing.T) {
	builder := NewAsyncBuilder(config.MainnetConfig, nil, AsyncBuilderConfig{Workers: 1})
	defer builder.Stop()
	slot := uint64(7)
	source := new(dependency8288.VerifiedInclusion) // ownership only, no crypto authority
	attrs := &BuildAttributes{Timestamp: 1, SlotNumber: &slot, InclusionListTxs: [][]byte{{1, 2, 3}}, DependencyInclusions: []*dependency8288.VerifiedInclusion{source}}
	old, err := builder.QueueBuild(PayloadID{1}, types.Hash{}, nil, nil, attrs)
	if err != nil {
		t.Fatal(err)
	}
	oldRequest := <-builder.queue
	attrs.InclusionListTxs[0][0] = 99
	attrs.DependencyInclusions[0] = nil
	slot = 99
	if oldRequest.Attrs.InclusionListTxs[0][0] != 1 || oldRequest.Attrs.DependencyInclusions[0] != source || *oldRequest.Attrs.SlotNumber != 7 {
		t.Fatal("queued request borrowed mutable caller data")
	}
	current, err := builder.QueueBuild(PayloadID{1}, types.Hash{}, nil, nil, &BuildAttributes{Timestamp: 2})
	if err != nil {
		t.Fatal(err)
	}
	if old.Status() != BuildStatusFailed || oldRequest.ctx.Err() == nil {
		t.Fatal("replacement did not cancel old work")
	}
	// Nil parent/state would fail execution if the old request could escape
	// its generation guard. It must not target the new pending object.
	builder.processRequest(oldRequest, 0)
	if current.Status() != BuildStatusPending {
		t.Fatal("old queued work touched replacement")
	}
	builder.Stop()
	if current.Status() != BuildStatusFailed {
		t.Fatal("stop left queued work live")
	}
	if _, err := builder.QueueBuild(PayloadID{3}, types.Hash{}, nil, nil, &BuildAttributes{}); err == nil {
		t.Fatal("stopped builder accepted work")
	}
}

func TestAsyncDeadlineFailsQueuedWorkWithoutAWorker(t *testing.T) {
	builder := NewAsyncBuilder(config.MainnetConfig, nil, AsyncBuilderConfig{Workers: 1, Timeout: 20 * time.Millisecond})
	defer builder.Stop()
	pending, err := builder.QueueBuild(PayloadID{1}, types.Hash{}, nil, nil, &BuildAttributes{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := pending.Wait(time.Second)
	if err != nil || result.Status != BuildStatusFailed || !errors.Is(result.Error, context.DeadlineExceeded) {
		t.Fatal("configured build deadline was not enforced", err)
	}
	request := <-builder.queue
	builder.processRequest(request, 0)
	if pending.Status() != BuildStatusFailed {
		t.Fatal("expired queued job resurrected")
	}
}

func TestAsyncRepeatedIDsKeepBoundedOrderAndCancelEvictedGeneration(t *testing.T) {
	builder := NewAsyncBuilder(config.MainnetConfig, nil, AsyncBuilderConfig{Workers: 1, MaxPending: 2})
	defer builder.Stop()
	queue := func(id byte) *PendingPayload {
		t.Helper()
		p, err := builder.QueueBuild(PayloadID{id}, types.Hash{}, nil, nil, &BuildAttributes{})
		if err != nil {
			t.Fatal(err)
		}
		<-builder.queue
		return p
	}
	for i := 0; i < 100; i++ {
		queue(1)
	}
	if len(builder.pendingOrder) != 1 || len(builder.pending) != 1 {
		t.Fatal("duplicate payload IDs grew unbounded history")
	}
	second := queue(2)
	current := queue(1)
	queue(3)
	if _, ok := builder.GetPayload(PayloadID{2}); ok || second.Status() != BuildStatusFailed || second.ctx.Err() == nil {
		t.Fatal("evicted build stayed active")
	}
	if p, ok := builder.GetPayload(PayloadID{1}); !ok || p != current || current.Status() != BuildStatusPending {
		t.Fatal("replacement was evicted using its stale order entry")
	}
}
