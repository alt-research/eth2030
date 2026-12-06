package main

import (
	"testing"
	"time"
)

func TestEngineTimeoutFlagUsesDurationAndRetainsValidation(t *testing.T) {
	cfg, exit, code := parseFlags([]string{"--engine.timeout", "45s"})
	if exit || code != 0 || cfg.EngineTimeout != 45*time.Second {
		t.Fatal("explicit Engine duration was not parsed", exit, code, cfg.EngineTimeout)
	}
	cfg, exit, _ = parseFlags([]string{"--engine.timeout", "3m"})
	if !exit && cfg.Validate() == nil {
		t.Fatal("unbounded CLI Engine duration accepted")
	}
}
