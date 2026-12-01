package config

import (
	"errors"
	"github.com/eth2030/eth2030/core/types"
)

// Proof12714VerifierConfig assigns experiment-only addresses to the pinned
// proposal's TBD verifier slots. Never installed by a public-network preset.
type Proof12714VerifierConfig struct {
	Secp256k1   types.Address `json:"secp256k1"`
	P256        types.Address `json:"p256"`
	LeanSPHINCS types.Address `json:"leansphincs"`
}

func (c *ChainConfig) IsProof12714(time uint64) bool {
	return c != nil && c.IsMerge() && c.IsHogota(time) && isTimestampForked(c.Proof12714Time, time)
}

func (c *ChainConfig) IsEIP8298Deferred(time uint64) bool {
	return c != nil && c.IsEIP8298(time) && isTimestampForked(c.EIP8298DeferredTime, time)
}
func (c *ChainConfig) validateProof12714() error {
	if c.EIP8298DeferredTime != nil && (c.EIP8298Time == nil || *c.EIP8298DeferredTime != *c.EIP8298Time) {
		return errors.New("deferred adoption requires a separate EIP-8298 genesis profile; no transition is selected")
	}

	if c.Proof12714Time == nil {
		if c.Proof12714Verifiers != nil {
			return errors.New("PROOF verifier assignments require an explicit schedule")
		}
		return nil
	}
	if c.HogotaTime == nil || *c.Proof12714Time < *c.HogotaTime || c.GlamsterdanTime == nil || *c.Proof12714Time < *c.GlamsterdanTime || c.Proof12714Verifiers == nil {
		return errors.New("PROOF profile requires Hegota, prerequisite gas schedule and explicit verifier addresses")
	}
	if c.EIP8504Time != nil || c.EIP8250Time != nil || c.EIP7906Time != nil || c.EIP8151Time != nil || c.SSZBlockTime != nil || c.IPlusTime != nil || c.PQDraft != nil || c.ExperimentalLegacyFrames {
		return errors.New("PROOF profile has an unspecified companion/pure-precompile composition")
	}
	seen := map[types.Address]bool{}
	v := c.Proof12714Verifiers
	for _, a := range []types.Address{v.Secp256k1, v.P256, v.LeanSPHINCS} {
		for _, b := range a[:18] {
			if b != 0 {
				return errors.New("PROOF verifier address outside precompile range")
			}
		}
		if uint16(a[18])<<8|uint16(a[19]) < 0x200 || seen[a] {
			return errors.New("PROOF verifier address overlaps reserved space or another verifier")
		}
		seen[a] = true
	}
	return nil
}
