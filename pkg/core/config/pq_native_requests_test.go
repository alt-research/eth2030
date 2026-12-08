package config

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestNativePQRequestGenesisSeparatesRuntimeAndPersistedProfile(t *testing.T) {
	cfg := mode5Config()
	cfg.Dependency8288.Requests = PQRequestsNativeProfile
	if err := cfg.Validate(); err != nil || !cfg.IsPQRequests(0) || !cfg.IsNativePQRequests(0) {
		t.Fatal("native request profile", err)
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err := json.Unmarshal(encoded, &restored); err != nil || restored.Validate() != nil || !restored.IsNativePQRequests(0) {
		t.Fatal("native profile persistence", err)
	}
	native := NativePQGenesisRequestContractAlloc()
	old := PQGenesisRequestContractAlloc()
	for address, account := range native {
		if len(account.Code) == 0 || bytes.Equal(account.Code, old[address].Code) {
			t.Fatal("signature families share runtime", address)
		}
	}
	g := &Genesis{Config: cfg, Alloc: native}
	if err := g.ValidatePQGenesisRequests(); err != nil {
		t.Fatal(err)
	}
	g.Alloc = old
	if g.ValidatePQGenesisRequests() == nil {
		t.Fatal("native profile accepted legacy request code")
	}
	legacy := config8288()
	legacy.PQ8288.Requests = PQRequestsNativeProfile
	if legacy.Validate() == nil {
		t.Fatal("native request profile reinterpreted legacy private genesis")
	}
	legacy = mode5Config()
	legacy.Dependency8288.Requests = PQRequestsGenesisProfile
	if legacy.Validate() != nil || legacy.IsNativePQRequests(0) {
		t.Fatal("legacy request interpretation changed")
	}
	for _, pair := range [][2]*ChainConfig{{cfg, legacy}, {legacy, cfg}} {
		if CheckConfigCompatible(pair[0], pair[1], 0, 0) == nil {
			t.Fatal("request signature family reinterpreted persisted genesis")
		}
	}
}
