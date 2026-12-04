package config

import (
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestLatestAdoptionRevisionAuthorityAndCompatibility(t *testing.T) {
	var missing *ChainConfig
	if missing.Validate() == nil {
		t.Fatal("nil configuration accepted")
	}
	cfg := *TestConfigHogota
	zero := uint64(0)
	cfg.EIP8298Time, cfg.EIP8298DeferredTime, cfg.EIP8298Revision = &zero, &zero, DeferredAdoptionRevision
	cfg.Proof12714Time, cfg.Proof12714Revision, cfg.Proof12714Verifiers = &zero, types.ProofClaimsRevision, ProofClaimsVerifiers()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err := json.Unmarshal(raw, &restored); err != nil || !restored.IsLatestAdoption(0) {
		t.Fatal("adoption revision not persisted", err)
	}
	old := cfg
	old.EIP8298Revision = ""
	if CheckConfigCompatible(&cfg, &old, 1, 0) == nil || CheckConfigCompatible(&old, &cfg, 1, 0) == nil {
		t.Fatal("executed history silently reinterpreted")
	}
	for _, name := range []string{"unknown", "no-schedule", "immediate", "wrong-gas", "old-proof"} {
		t.Run(name, func(t *testing.T) {
			bad := cfg
			switch name {
			case "unknown":
				bad.EIP8298Revision = "latest"
			case "no-schedule":
				bad.EIP8298Time = nil
			case "immediate":
				bad.EIP8298DeferredTime = nil
			case "wrong-gas":
				bad.GlamsterdanTime = nil
			case "old-proof":
				bad.Proof12714Revision = ""
			}
			if bad.Validate() == nil {
				t.Fatal("invalid adoption composition accepted")
			}
		})
	}
}
