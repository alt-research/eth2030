package main

import "testing"

func TestMode5ProverFlagsDoNotSelectPrivateAggregationService(t *testing.T) {
	cfg, exit, code := parseFlags([]string{"--dependency8288.prover-url", "http://mode5-prover:8390", "--dependency8288.prover-token", "/private/mode5.token"})
	if exit || code != 0 {
		t.Fatal("mode5 service flags unavailable")
	}
	if cfg.Dependency8288ProverURL != "http://mode5-prover:8390" || cfg.Dependency8288ProverToken != "/private/mode5.token" || cfg.PQ8288ProverURL != "" || cfg.PQ8288ProverToken != "" {
		t.Fatal("mode5 and private proof-service settings were conflated")
	}
	cfg.Dependency8288ProverToken = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("service URL without token file accepted")
	}
}
