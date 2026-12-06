package config

import (
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestBogota3CompositionAuthorityAndPrivateIsolation(t *testing.T) {
	c := *TestConfigHogota
	z := uint64(0)
	c.Proof12714Time, c.Proof12714Revision, c.Proof12714Verifiers = &z, types.LatestProofClaimsRevision, ProofClaimsVerifiers()
	c.EIP8250Time, c.EIP7906Time = &z, &z
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	e := c.FrameExtensions(0)
	if !e.KeyedNonces || !e.Assert7906 || e.ProofClaimsRevision != types.LatestProofClaimsRevision {
		t.Fatal("composition not propagated")
	}
	raw, _ := json.Marshal(c)
	var restored ChainConfig
	if err := json.Unmarshal(raw, &restored); err != nil || restored.Validate() != nil || restored.FrameExtensions(0) != e {
		t.Fatal("persisted authority changed", err)
	}
	old := c
	old.Proof12714Revision = types.ProofClaimsRevision
	if old.Validate() == nil {
		t.Fatal("old mode-4 revision accepted new companions")
	}
	private := c
	private.PQ8288 = &PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &z}
	if private.Validate() == nil {
		t.Fatal("silently extended immutable private aggregation profile")
	}
	if CheckConfigCompatible(&old, &c, 1, 1) == nil {
		t.Fatal("revision reinterpreted executed history")
	}
	frames := c
	frames.BogotaDevnet3 = BogotaDevnet3Revision
	if err := frames.Validate(); err != nil || !frames.IsBogotaDevnet3(0) || frames.UsesBogotaInclusionLists(0) {
		t.Fatal("Frames-only devnet activated FOCIL", err)
	}
	if !c.UsesBogotaInclusionLists(0) {
		t.Fatal("historical inclusion-list composition removed")
	}
	if CheckConfigCompatible(&c, &frames, 1, 1) == nil || CheckConfigCompatible(&frames, &c, 1, 1) == nil {
		t.Fatal("executed Engine profile silently changed")
	}
	bad := frames
	bad.BogotaDevnet3 = "latest"
	if bad.Validate() == nil {
		t.Fatal("unpinned profile accepted")
	}
	bad = frames
	bad.EIP8250Time = nil
	if bad.Validate() == nil {
		t.Fatal("incomplete devnet combination accepted")
	}
}
