package main

import (
	"strings"
	"testing"
)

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

func TestIndependentProverFlagsKeepLocalAndRemoteBuildsSeparate(t *testing.T) {
	cfg, exit, code := parseFlags([]string{"--dependency8288.prover-url", "http://gpu:8391",
		"--dependency8288.prover-token", "/private/prover.token", "--dependency8288.prover-api", "v4",
		"--dependency8288.worker-sha256", strings.Repeat("a", 64),
		"--dependency8288.prover-worker-sha256", strings.Repeat("b", 64)})
	if exit || code != 0 || cfg.Dependency8288ProverAPI != "v4" || cfg.Dependency8288ProverSHA256 == cfg.Dependency8288WorkerSHA256 {
		t.Fatal("independent build flags unavailable")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.Dependency8288ProverSHA256 = ""
	if err := cfg.Validate(); err != nil {
		t.Fatal("remote reported build receipt became cryptographic authority", err)
	}
	for _, api := range []string{"v1", "automatic", "V4"} {
		cfg.Dependency8288ProverAPI = api
		if err := cfg.Validate(); err == nil {
			t.Fatal("implicit or historical API accepted", api)
		}
	}
	cfg.Dependency8288ProverAPI = "v4"
	cfg.Dependency8288ProverSHA256 = "not-a-digest"
	if err := cfg.Validate(); err == nil {
		t.Fatal("malformed build receipt accepted")
	}
}

func TestIncrementalProverIsExplicitAndPreservesDefaults(t *testing.T) {
	defaults, _, _ := parseFlags(nil)
	if defaults.Dependency8288ProverAPI != "" || defaults.Dependency8288ProverURL != "" || defaults.Dependency8288ProverToken != "" {
		t.Fatal("legacy default changed")
	}
	cfg, exit, code := parseFlags([]string{"--dependency8288.prover-url", "https://provider.example",
		"--dependency8288.prover-token", "/private/tenant.token", "--dependency8288.prover-api", "v5"})
	if exit || code != 0 || cfg.Dependency8288ProverAPI != "v5" {
		t.Fatal("incremental flags unavailable")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}
