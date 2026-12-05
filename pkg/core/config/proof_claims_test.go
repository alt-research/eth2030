package config

import (
	"encoding/json"
	"github.com/eth2030/eth2030/core/types"
	"testing"
)

func TestProofClaimsRevisionIsExplicitPersistedAndIncompatible(t *testing.T) {
	cfg := *TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = types.ProofClaimsRevision
	cfg.Proof12714Verifiers = ProofClaimsVerifiers()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	wrong := cfg
	addresses := *cfg.Proof12714Verifiers
	addresses.Secp256k1 = types.HexToAddress("0x1001")
	wrong.Proof12714Verifiers = &addresses
	if wrong.Validate() == nil {
		t.Fatal("latest revision accepted non-EIP verifier assignments")
	}
	b, err := json.Marshal(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err = json.Unmarshal(b, &restored); err != nil || !restored.IsProofClaims(0) {
		t.Fatal("revision lost", err)
	}
	historical := cfg
	historical.Proof12714Revision = ""
	if CheckConfigCompatible(&cfg, &historical, 1, 1) == nil || CheckConfigCompatible(&historical, &cfg, 1, 1) == nil {
		t.Fatal("executed history silently changed identity/opcodes")
	}
	for _, bad := range []string{"latest", "040e94a4", "unknown"} {
		broken := cfg
		broken.Proof12714Revision = bad
		if broken.Validate() == nil {
			t.Fatal("unrecognized revision", bad)
		}
	}
	cfg.Proof12714Time = nil
	cfg.Proof12714Verifiers = nil
	if cfg.Validate() == nil {
		t.Fatal("revision without schedule")
	}
}

func TestProofClaimsMode3AuthorityAndHistoryRemainSeparate(t *testing.T) {
	base := *TestConfigHogota
	zero := uint64(0)
	base.Proof12714Time, base.Proof12714Verifiers = &zero, ProofClaimsVerifiers()
	old := base
	old.Proof12714Revision = types.ProofClaimsRevision
	latest := base
	latest.Proof12714Revision = types.LatestProofClaimsRevision
	for _, cfg := range []*ChainConfig{&old, &latest} {
		if err := cfg.Validate(); err != nil {
			t.Fatal(err)
		}
		if !cfg.IsProofClaims(0) || cfg.FrameExtensions(0).ProofClaimsRevision != cfg.Proof12714Revision {
			t.Fatal("revision did not reach frame validation")
		}
		encoded, _ := json.Marshal(cfg)
		var restored ChainConfig
		if err := json.Unmarshal(encoded, &restored); err != nil || restored.Proof12714Revision != cfg.Proof12714Revision {
			t.Fatal("persisted authority changed", err)
		}
	}
	if CheckConfigCompatible(&old, &latest, 1, 1) == nil || CheckConfigCompatible(&latest, &old, 1, 1) == nil {
		t.Fatal("active mode assignment silently changed across history")
	}
}
