package backend

import (
	"testing"
	"time"

	"github.com/eth2030/eth2030/engine/payload"
)

func TestConfiguredEngineWaitRemainsBounded(t *testing.T) {
	n := newTestBackendNode(t)
	n.config.EngineTimeout = 20 * time.Millisecond
	b := NewEngineBackend(n)
	t.Cleanup(b.Close)
	id := payload.PayloadID{1}
	b.payloads[id] = &pendingPayload{done: make(chan struct{})}
	start := time.Now()
	if _, err := b.awaitPayload(id); err == nil {
		t.Fatal("unfinished payload escaped its configured deadline")
	}
	if elapsed := time.Since(start); elapsed >= time.Second {
		t.Fatal("payload retrieval ignored configured local budget", elapsed)
	}
}
