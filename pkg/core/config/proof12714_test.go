package config

import (
	"github.com/eth2030/eth2030/core/types"
	"testing"
)

func TestProof12714ConfigurationIsolationAndCompatibility(t *testing.T) {
	makeConfig := func() *ChainConfig {
		c := *TestConfigHogota
		z := uint64(0)
		c.Proof12714Time = &z
		c.Proof12714Verifiers = &Proof12714VerifierConfig{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: types.HexToAddress("0x1003")}
		return &c
	}
	for _, name := range []string{"valid", "missing-schedule", "missing-addresses", "duplicate-address", "rip-address", "out-of-range", "8504", "8250", "7906", "8151", "ssz", "i-plus", "no-gas-schedule", "orphan-deferred"} {
		t.Run(name, func(t *testing.T) {
			c := makeConfig()
			z := uint64(0)
			switch name {
			case "missing-schedule":
				c.Proof12714Time = nil
			case "missing-addresses":
				c.Proof12714Verifiers = nil
			case "duplicate-address":
				c.Proof12714Verifiers.P256 = c.Proof12714Verifiers.Secp256k1
			case "rip-address":
				c.Proof12714Verifiers.P256 = types.HexToAddress("0x100")
			case "out-of-range":
				c.Proof12714Verifiers.P256[0] = 1
			case "8504":
				c.EIP8504Time = &z
			case "8250":
				c.EIP8250Time = &z
			case "7906":
				c.EIP7906Time = &z
			case "8151":
				c.EIP8151Time = &z
			case "ssz":
				c.SSZBlockTime = &z
			case "i-plus":
				c.IPlusTime = &z
			case "no-gas-schedule":
				c.GlamsterdanTime = nil
			case "orphan-deferred":
				c.EIP8298DeferredTime = &z
			}
			if (c.Validate() == nil) != (name == "valid") {
				t.Fatalf("config %v", c.Validate())
			}
		})
	}
	a, b := makeConfig(), makeConfig()
	b.Proof12714Verifiers.P256[19] = 4
	if CheckConfigCompatible(a, b, 1, 1) == nil {
		t.Fatal("active verifier identity changed silently")
	}
	if MainnetConfig.Proof12714Time != nil || SepoliaConfig.Proof12714Time != nil {
		t.Fatal("public network activated experiment")
	}
}
