package public8288

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

// A preparation owns the gate through ticket publication. Only an exact
// signed snapshot may delay a final selection. Never extend its deadline.
type preparation struct {
	id     [32]byte
	cancel context.CancelFunc
	done   chan struct{}
	inPRE3 atomic.Bool
}

const prepTimedOut = "timeout"
const preparationGrace = 400 * time.Millisecond

// An already dispatched exact leaf can be just short of publication. Bound
// the extra join by the same caller reserve as the original soft timeout.
const publicationGrace = 250 * time.Millisecond

func (c *Client) beginFinal(ctx context.Context, records []byte, direct bool) string {
	c.prepMu.Lock()
	c.finals++
	p := c.preparing
	c.prepMu.Unlock()
	if p == nil {
		return "idle"
	}
	if !direct || len(records) < gpuMin*recordSize || len(records) > maxRows*recordSize || sha256.Sum256(records) != p.id {
		p.cancel()
		return "preempt"
	}
	budget := preparationGrace + publicationGrace
	if end, ok := ctx.Deadline(); ok {
		budget = min(budget, time.Until(end)/4)
	}
	until := time.Now().Add(budget)
	timer := time.NewTimer(min(budget, preparationGrace))
	defer timer.Stop()
	select {
	case <-p.done:
		return "joined"
	case <-ctx.Done():
		return "canceled"
	case <-timer.C:
		// CAN3 before the coordinator publishes a completed leaf can
		// turn a cheap selection into another full PRE3. Only wait when
		// this very snapshot has one leaf actually being prepared.
		if len(records) <= 256*recordSize && p.inPRE3.Load() && time.Until(until) > 0 {
			timer.Reset(time.Until(until))
			select {
			case <-p.done:
				return "joined_late"
			case <-ctx.Done():
				return "canceled"
			case <-timer.C:
			}
		}
		if ctx.Err() != nil {
			return "canceled"
		}
		p.cancel()
		return prepTimedOut
	}
}

type traceKey struct{}

// ErrPairPreempted marks speculative pair work displaced by a foreground
// selection. It never changes the result returned to the caller.
var ErrPairPreempted = errors.New("pair preparation displaced by foreground")

type pairKey struct{}

var nextPair atomic.Uint64

func WithPairPreparation(ctx context.Context) context.Context {
	return context.WithValue(ctx, pairKey{}, nextPair.Add(1))
}

func PairJob(ctx context.Context) uint64 {
	id, _ := ctx.Value(pairKey{}).(uint64)
	return id
}

type selectionTrace struct {
	job                                         uint64
	preempted                                   bool
	prep                                        *preparation
	start                                       time.Time
	wait, gate, validate, cache, remote, verify time.Duration
	mode, decision, prepared, operations        string
	opens                                       int
	connect, inventory, upload, selectTime      time.Duration
}

func traceFor(ctx context.Context) *selectionTrace {
	t, _ := ctx.Value(traceKey{}).(*selectionTrace)
	return t
}

func (t *selectionTrace) frame(op, mode string, elapsed time.Duration) {
	t.mode = mode
	if len(t.operations) < 96 {
		if t.operations != "" {
			t.operations += ","
		}
		t.operations += op
	}
	switch op {
	case "INV3":
		t.inventory += elapsed
	case "PRE3", "UPL3":
		t.upload += elapsed
	default:
		t.selectTime += elapsed
	}
}

func (t *selectionTrace) report(stage, configured string, records, proof []byte, stats Stats, err error) {
	elapsed := time.Since(t.start)
	digest := ""
	if err == nil && len(proof) > 0 {
		digest = hashString(proof)
	}
	slog.Info("P0 aggregation timing", "stage", stage, "configured", configured, "session", t.mode, "job", t.job, "preempted", t.preempted,
		"snapshot", hashString(records), "proof_sha256", digest, "success", err == nil,
		"decision", t.decision, "prepared", t.prepared, "remote_hit", stats.RemoteHit,
		"local_hit", stats.LocalHit, "small_cpu", stats.SmallCPU, "trees", stats.Trees,
		"uploaded", stats.Uploaded, "restored", stats.Restored, "ops", t.operations, "opens", t.opens,
		"wait_us", t.wait.Microseconds(), "gate_us", t.gate.Microseconds(), "validate_us", t.validate.Microseconds(),
		"cache_us", t.cache.Microseconds(), "remote_us", t.remote.Microseconds(), "connect_us", t.connect.Microseconds(),
		"inventory_us", t.inventory.Microseconds(), "upload_us", t.upload.Microseconds(), "select_us", t.selectTime.Microseconds(),
		"verify_us", t.verify.Microseconds(), "total_us", elapsed.Microseconds())
}

func hashString(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
