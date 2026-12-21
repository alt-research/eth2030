package public8288

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestPublicInitialDialIsDistinctFromLostReply(t *testing.T) {
	c := &Client{cfg: Config{Socket: filepath.Join(t.TempDir(), "offline")}}
	calls := 0
	attempt := func(*session) error { calls++; return errDisconnected }
	if err := c.remote(context.Background(), attempt); !errors.Is(err, ErrRouteNotStarted) || calls != 0 {
		t.Fatal(err, calls)
	}
	a, b := net.Pipe()
	defer b.Close()
	c.conn = &session{Conn: a}
	if err := c.remote(context.Background(), attempt); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrRouteNotStarted) || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestPublicPairedLostAGG3Reply(t *testing.T) {
	for _, paired := range []bool{true, false} {
		t.Run(fmt.Sprint(paired), func(t *testing.T) {
			c := &Client{cfg: Config{SingleAttemptAGG3: paired, Socket: filepath.Join(t.TempDir(), "unavailable")}}
			seen := make(chan string, 1)
			c.conn = scripted(t, func(req []byte) []byte { seen <- string(req[:4]); return nil })
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			var stats Stats
			trace := new(selectionTrace)
			ctx = context.WithValue(ctx, traceKey{}, trace)
			proof, err := c.aggregate(ctx, []byte{1}, nil, []Artifact{{Proof: []byte{1}}}, &stats)
			if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrAggregateUnconfirmed) != paired ||
				errors.Is(err, ErrRouteNotStarted) || proof != nil || c.conn != nil || stats != (Stats{}) ||
				(trace.opens == 0) != paired || <-seen != "AGG3" {
				t.Fatal(err, stats, trace.opens)
			}
		})
	}
}

func TestPublicPreparedVerifierDoesNotWaitForImport(t *testing.T) {
	// Separate gates make this test independent of native package availability.
	importGate := make(chan struct{}, 1)
	importGate <- struct{}{}
	c := Client{local: &Verifier{worker: worker{gate: make(chan struct{}, 1), closed: true}}, proofCheck: &worker{gate: importGate}}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	claim := make([]byte, 72)
	claim[0] = 1
	if err := c.VerifyPrepared(ctx, Artifact{Claims: claim, Proof: []byte{1}}); !errors.Is(err, ErrUnavailable) || ctx.Err() != nil {
		t.Fatal(err)
	}
	if err := c.ReadyForAggregation(ctx); !errors.Is(err, ErrUnavailable) || ctx.Err() != nil {
		t.Fatal(err)
	}
}

func TestPublicPairedStaleIdleSocketCanReconnect(t *testing.T) {
	a, b := net.Pipe()
	b.Close()
	c := &Client{cfg: Config{SingleAttemptAGG3: true, Socket: filepath.Join(t.TempDir(), "offline")}, conn: &session{Conn: a}}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	trace := new(selectionTrace)
	ctx = context.WithValue(ctx, traceKey{}, trace)
	_, err := c.aggregate(ctx, []byte{1}, nil, []Artifact{{Proof: []byte{1}}}, new(Stats))
	if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrAggregateUnconfirmed) || trace.opens != 1 || c.conn != nil {
		t.Fatal(err, trace.opens)
	}
}
