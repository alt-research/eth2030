package main

import "testing"

func TestPQ8288ProverFlagsConfigureIndependentAggregation(t *testing.T) {
	cfg, exit, code := parseFlags([]string{
		"--pq8288.prover-url", "http://pq-aggregator:8388",
		"--pq8288.prover-token", "/private/aggregator.token",
	})
	if exit || code != 0 {
		t.Fatal("independent aggregation service configuration is unavailable")
	}
	if cfg.PQ8288ProverURL != "http://pq-aggregator:8388" || cfg.PQ8288ProverToken != "/private/aggregator.token" {
		t.Fatal("aggregation service flags were not bound to node configuration")
	}
}
