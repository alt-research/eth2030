package config

import (
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func mode5Config() *ChainConfig {
	c := config8288()
	c.PQ8288 = nil
	z := uint64(0)
	c.EIP8250Time, c.EIP7906Time = &z, &z
	c.Dependency8288 = &Dependency8288Config{Profile: dependency8288.Profile, Time: &z, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex)}
	return c
}
func TestDependency8288IndependentGenesisAndPersistence(t *testing.T) {
	c := mode5Config()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if !c.FrameExtensions(0).Dependency8288 || c.IsPQ8288(0) || MainnetConfig.IsDependency8288(0) {
		t.Fatal("profile isolation")
	}
	raw, _ := json.Marshal(c)
	var restored ChainConfig
	if err := json.Unmarshal(raw, &restored); err != nil || restored.Validate() != nil || !restored.IsDependency8288(0) {
		t.Fatal("persisted profile lost", err)
	}
	g := &Genesis{Config: c, Timestamp: 1800000000, GasLimit: 30000000}
	block := g.SetupGenesisBlock(state.NewMemoryStateDB())
	if _, err := dependency8288.VerifyBlock(t.Context(), nil, block, c.FrameExtensions(0)); err != nil {
		t.Fatal("allocated genesis not available-empty", err)
	}
	old := *c
	old.Dependency8288 = nil
	for _, pair := range [][2]*ChainConfig{{c, &old}, {&old, c}} {
		if CheckConfigCompatible(pair[0], pair[1], 0, 0) == nil {
			t.Fatal("genesis reinterpretation admitted")
		}
	}
}

func TestDependency8288RetainsExplicitPQRequestSafety(t *testing.T) {
	c := mode5Config()
	c.Dependency8288.Requests = PQRequestsGenesisProfile
	if err := c.Validate(); err != nil || !c.IsPQRequests(0) {
		t.Fatal("explicit PQ requests not selected", err)
	}
	c.PQRegistration = &PQRegistrationConfig{}
	if err := c.Validate(); err == nil {
		t.Fatal("invalid request-registration composition bypassed validation")
	}
}
func TestDependency8288RejectsUnpinnedOrMixedConfiguration(t *testing.T) {
	for _, name := range []string{"vk", "revision", "protocol", "private", "8504", "no-keyed", "no-assert", "future", "requests"} {
		t.Run(name, func(t *testing.T) {
			c := mode5Config()
			switch name {
			case "vk":
				c.Dependency8288.VerifyingKey[0] ^= 1
			case "revision":
				c.Dependency8288.SDKRevision = "latest"
			case "protocol":
				c.Dependency8288.ProofProtocol = 1
			case "private":
				c.PQ8288 = config8288().PQ8288
			case "8504":
				z := uint64(0)
				c.EIP8504Time = &z
			case "no-keyed":
				c.EIP8250Time = nil
			case "no-assert":
				c.EIP7906Time = nil
			case "future":
				n := uint64(1)
				c.Dependency8288.Time = &n
			case "requests":
				c.Dependency8288.Requests = "latest"
			}
			if c.Validate() == nil {
				t.Fatal("invalid mode5 profile accepted")
			}
		})
	}
}

func TestNativeInclusionListsRequireExplicitFreshSDK022Profile(t *testing.T) {
	legacy := mode5Config()
	native := mode5Config()
	native.Dependency8288.InclusionLists = NativePQInclusionListsProfile
	if native.Validate() == nil {
		t.Fatal("native IL accepted without SDK022 requests")
	}
	native.Dependency8288.Requests = PQRequestsNativeProfile
	if err := native.Validate(); err != nil || !native.IsNativePQInclusionLists(0) || !native.UsesBogotaInclusionLists(0) {
		t.Fatal("native IL selection", err)
	}
	if legacy.IsNativePQInclusionLists(0) || legacy.UsesBogotaInclusionLists(0) {
		t.Fatal("old private genesis changed meaning")
	}
	raw, err := json.Marshal(native)
	if err != nil {
		t.Fatal(err)
	}
	var restored ChainConfig
	if err := json.Unmarshal(raw, &restored); err != nil || restored.Validate() != nil || !restored.IsNativePQInclusionLists(0) {
		t.Fatal("native IL persistence", err)
	}
	for _, pair := range [][2]*ChainConfig{{native, legacy}, {legacy, native}} {
		if CheckConfigCompatible(pair[0], pair[1], 0, 0) == nil {
			t.Fatal("native IL reinterpreted persisted genesis")
		}
	}
	native.Dependency8288.InclusionLists = "latest"
	if native.Validate() == nil {
		t.Fatal("unpinned IL composition")
	}
}
