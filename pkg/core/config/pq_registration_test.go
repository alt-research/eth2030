package config

import (
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func registrationConfig() *ChainConfig {
	c := *TestConfig
	at := uint64(100)
	c.PQRegistration = &PQRegistrationConfig{Profile: PQRegistrationHeze2f, Time: &at,
		ValidatorAddress: types.HexToAddress("0x8483000000000000000000000000000000000001"),
		BuilderAddress:   types.HexToAddress("0x8483000000000000000000000000000000000002")}
	return &c
}
func TestPQRegistrationProfileAndActivation(t *testing.T) {
	if TestConfig.IsPQRegistration(1000) {
		t.Fatal("default config activated registration")
	}
	for _, test := range []struct {
		profile            string
		validator, builder byte
	}{{PQRegistrationHeze2f, 5, 6}, {PQRegistrationDraftEdba, 6, 7}} {
		c := registrationConfig()
		c.PQRegistration.Profile = test.profile
		if err := c.Validate(); err != nil {
			t.Fatal(err)
		}
		v, b, err := c.PQRegistration.RequestTypes()
		if err != nil || v != test.validator || b != test.builder {
			t.Fatalf("wrong source-specific tags: %d %d %v", v, b, err)
		}
		if c.IsPQRegistration(99) || !c.IsPQRegistration(100) {
			t.Fatal("activation boundary changed")
		}
		c.PQRegistration.Time = nil
		if c.IsPQRegistration(1000) {
			t.Fatal("unscheduled profile activated")
		}
	}
}
func TestPQRegistrationRejectsAmbiguousNetworkParameters(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*ChainConfig)
	}{
		{"unknown profile", func(c *ChainConfig) { c.PQRegistration.Profile = "latest" }},
		{"same addresses", func(c *ChainConfig) { c.PQRegistration.BuilderAddress = c.PQRegistration.ValidatorAddress }},
		{"zero", func(c *ChainConfig) { c.PQRegistration.ValidatorAddress = types.Address{} }},
		{"precompile", func(c *ChainConfig) { c.PQRegistration.ValidatorAddress = types.HexToAddress("0x0c") }},
		{"P256 precompile", func(c *ChainConfig) { c.PQRegistration.ValidatorAddress = types.HexToAddress("0x0100") }},
		{"configured PROOF verifier", func(c *ChainConfig) {
			c.Proof12714Verifiers = ProofClaimsVerifiers()
			c.PQRegistration.ValidatorAddress = c.Proof12714Verifiers.LeanSPHINCS
		}},
		{"existing queue", func(c *ChainConfig) { c.PQRegistration.BuilderAddress = types.BuilderExitRequestAddress }},
		{"missing Amsterdam", func(c *ChainConfig) { c.AmsterdamTime = nil }},
		{"before Amsterdam", func(c *ChainConfig) { at := uint64(101); c.AmsterdamTime = &at }},
		{"chain overflow", func(c *ChainConfig) { c.ChainID = new(big.Int).Lsh(big.NewInt(1), 256) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := registrationConfig()
			test.change(c)
			if c.ValidatePQRegistration() == nil {
				t.Fatal("ambiguous profile accepted")
			}
		})
	}
}
