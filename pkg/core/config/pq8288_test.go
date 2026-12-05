package config

import (
	"encoding/json"
	"github.com/eth2030/eth2030/core/state"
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

func TestPQ8288GenesisCommitsExplicitEmptyDependencyProof(t *testing.T) {
	c := config8288()
	g := &Genesis{Config: c, Timestamp: 1800000000, GasLimit: 30000000}
	block := g.ToBlock()
	empty, _ := types.DependenciesHash8288(nil)
	h := block.Header()
	if h.DependencyProofHash == nil || *h.DependencyProofHash != empty || h.BlockDepsHash == nil || *h.BlockDepsHash != empty {
		t.Fatal("private genesis missing empty proof commitments")
	}
	if proof, ok := block.DependencyProof8288(); !ok || len(proof) != 0 {
		t.Fatal("genesis proof availability lost")
	}
	old := *c
	old.PQ8288 = nil
	g.Config = &old
	if h := g.ToBlock().Header(); h.DependencyProofHash != nil || h.BlockDepsHash != nil {
		t.Fatal("old genesis implicitly changed")
	}
}

func TestPQ8288ActualGenesisAllocationRetainsProofAvailability(t *testing.T) {
	g := &Genesis{Config: config8288(), Timestamp: 1800000000, GasLimit: 30000000}
	block := g.SetupGenesisBlock(state.NewMemoryStateDB())
	if proof, ok := block.DependencyProof8288(); !ok || len(proof) != 0 {
		t.Fatal("actual allocated genesis lost explicit empty proof")
	}
}
