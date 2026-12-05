package config

import (
	"errors"
	"github.com/eth2030/eth2030/core/types"
)

// PQ8288Config selects the private fresh-genesis complete/stripped identity.
// This is not a published fork assignment, and never enabled in public presets.
type PQ8288Config struct {
	Profile string  `json:"profile"`
	Time    *uint64 `json:"time"`
}

func (c *ChainConfig) IsPQ8288(time uint64) bool {
	return c != nil && c.PQ8288 != nil && c.PQ8288.Profile == types.PQ8288GenesisRevision && isTimestampForked(c.PQ8288.Time, time) && c.IsProofClaims(time)
}
func (c *ChainConfig) ValidatePQ8288() error {
	if c == nil || c.PQ8288 == nil {
		return nil
	}
	p := c.PQ8288
	if p.Profile != types.PQ8288GenesisRevision || p.Time == nil || *p.Time != 0 {
		return errors.New("PQ8288 requires the explicit private profile active from genesis")
	}
	if c.Proof12714Revision != types.LatestProofClaimsRevision || !c.IsProofClaims(0) {
		return errors.New("PQ8288 requires latest mode-3 PROOF active from genesis")
	}
	return nil
}
