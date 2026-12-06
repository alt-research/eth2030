package node

import (
	"testing"
	"time"
)

func TestEngineTimeoutIsBoundedAndForwarded(t *testing.T) {
	for _, duration := range []time.Duration{-1, 2*time.Minute + 1} {
		cfg := DefaultConfig()
		cfg.EngineTimeout = duration
		if err := cfg.Validate(); err == nil {
			t.Fatal("unbounded Engine budget accepted", duration)
		}
	}
	cfg := DefaultConfig()
	if cfg.EngineTimeout != 8*time.Second {
		t.Fatal("historical default changed")
	}
	cfg.EngineTimeout = time.Minute
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	n := &Node{config: &cfg}
	if toNodeDeps(n).Config().EngineTimeout != time.Minute {
		t.Fatal("native adapter lost the explicit Engine budget")
	}
}
