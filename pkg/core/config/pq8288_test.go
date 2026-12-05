package config

import (
	"encoding/json"
	"github.com/eth2030/eth2030/core/types"
	"testing"
)

func config8288() *ChainConfig {
	c := *TestConfigHogota
	z := uint64(0)
	c.Proof12714Time = &z
	c.Proof12714Revision = types.LatestProofClaimsRevision
	c.Proof12714Verifiers = ProofClaimsVerifiers()
	c.PQ8288 = &PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &z}
	return &c
}
func TestPQ8288PrivateGenesisAuthorityPersistsAndCannotReinterpretHistory(t *testing.T) {
	c := config8288()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if !c.IsPQ8288(0) || !c.FrameExtensions(0).PQ8288 {
		t.Fatal("profile lost at genesis")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err := json.Unmarshal(raw, &restored); err != nil || !restored.IsPQ8288(0) {
		t.Fatal("persisted selection lost", err)
	}
	old := *c
	old.PQ8288 = nil
	if old.IsPQ8288(0) || MainnetConfig.IsPQ8288(0) || SepoliaConfig.IsPQ8288(0) {
		t.Fatal("implicit activation")
	}
	for _, pair := range [][2]*ChainConfig{{c, &old}, {&old, c}} {
		if CheckConfigCompatible(pair[0], pair[1], 0, 0) == nil {
			t.Fatal("changed identity of the same genesis history")
		}
	}
	for _, name := range []string{"unknown", "future", "missing-time", "old-proof", "unscheduled-proof"} {
		t.Run(name, func(t *testing.T) {
			bad := config8288()
			switch name {
			case "unknown":
				bad.PQ8288.Profile = "latest"
			case "future":
				n := uint64(1)
				bad.PQ8288.Time = &n
			case "missing-time":
				bad.PQ8288.Time = nil
			case "old-proof":
				bad.Proof12714Revision = types.ProofClaimsRevision
			case "unscheduled-proof":
				bad.Proof12714Time = nil
			}
			if bad.Validate() == nil {
				t.Fatal("invalid composition admitted")
			}
		})
	}
}
