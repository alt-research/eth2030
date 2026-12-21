package config

import (
	"errors"

	"github.com/eth2030/eth2030/core/types"
)

// BogotaDevnet3Revision selects the official devnet's Frames-only composition.
// Unlike historical Hogota/Heze experiments, it does not activate FOCIL. It is
// an explicit fresh-genesis selection, never inferred from transaction bytes.
const BogotaDevnet3Revision = "bogota-devnet3-75fa26cc-v1"

func (c *ChainConfig) IsBogotaDevnet3(time uint64) bool {
	return c != nil && c.BogotaDevnet3 == BogotaDevnet3Revision && c.IsHogota(time) && c.IsProofClaims(time) && c.IsEIP8250(time) && c.IsEIP7906(time)
}

// UsesBogotaInclusionLists retains the legacy FOCIL composition while allowing
// the independently selected Frames-only and private-PQ profiles to use the
// Amsterdam Engine surface without requiring a driving-CL inclusion-list view.
func (c *ChainConfig) UsesBogotaInclusionLists(time uint64) bool {
	return c.IsNativePQInclusionLists(time) || c.IsHogota(time) && !c.IsPQ8288(time) && !c.IsDependency8288(time) && !c.IsBogotaDevnet3(time)
}

func (c *ChainConfig) validateBogotaDevnet3() error {
	if c.BogotaDevnet3 == "" {
		return nil
	}
	if c.BogotaDevnet3 != BogotaDevnet3Revision || c.PQ8288 != nil || c.Proof12714Revision != types.LatestProofClaimsRevision {
		return errors.New("unknown or incompatible Bogota devnet-3 profile")
	}
	for _, at := range []*uint64{c.HogotaTime, c.Proof12714Time, c.EIP8250Time, c.EIP7906Time} {
		if at == nil || *at != 0 {
			return errors.New("Bogota devnet-3 requires latest PROOF/keyed/ASSERT active from genesis")
		}
	}
	return nil
}
