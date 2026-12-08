package config

import (
	"errors"
	"github.com/eth2030/eth2030/core/types"
)

// PQ8288Config selects the private fresh-genesis complete/stripped identity.
// This is not a published fork assignment, and never enabled in public presets.
type PQ8288Config struct {
	Profile  string  `json:"profile"`
	Time     *uint64 `json:"time"`
	Requests string  `json:"requests,omitempty"`
}

const PQRequestsGenesisProfile = "pq-fe2a31bd-xmss-v1"

// PQRequestsNativeProfile is the independent1556-byte SDK0.22 request family.
// It never reinterprets a legacy private genesis or its frozen contract bytes.
const PQRequestsNativeProfile = "pq780d3d1f-xmss022-v1"

func (c *ChainConfig) IsPQRequests(time uint64) bool {
	return c.IsPQ8288(time) && c.PQ8288.Requests == PQRequestsGenesisProfile || c.IsDependency8288(time) && (c.Dependency8288.Requests == PQRequestsGenesisProfile || c.Dependency8288.Requests == PQRequestsNativeProfile)
}

func (c *ChainConfig) IsNativePQRequests(time uint64) bool {
	return c.IsDependency8288(time) && c.Dependency8288.Requests == PQRequestsNativeProfile
}

func (c *ChainConfig) IsPQ8288(time uint64) bool {
	return c != nil && c.PQ8288 != nil && c.PQ8288.Profile == types.PQ8288GenesisRevision && isTimestampForked(c.PQ8288.Time, time) && c.IsProofClaims(time)
}
func (c *ChainConfig) ValidatePQ8288() error {
	if c == nil || c.PQ8288 == nil {
		return nil
	}
	p := c.PQ8288
	if p.Requests != "" && p.Requests != PQRequestsGenesisProfile {
		return errors.New("unknown private PQ request profile")
	}
	if p.Requests != "" && (c.ChainID == nil || c.ChainID.Sign() <= 0 || c.ChainID.BitLen() > 256) {
		return errors.New("private PQ requests require a positive uint256 chain ID")
	}
	if p.Requests != "" {
		if !c.IsAmsterdam(0) {
			return errors.New("private PQ requests require Amsterdam from genesis")
		}
		reserved := []types.Address{c.DepositContractAddress}
		if c.PQRegistration != nil {
			reserved = append(reserved, c.PQRegistration.ValidatorAddress, c.PQRegistration.BuilderAddress)
		}
		if c.PQDraft != nil {
			reserved = append(reserved, c.PQDraft.SigRecover, c.PQDraft.MLDSA, c.PQDraft.MLDSAETH)
		}
		if c.Proof12714Verifiers != nil {
			v := c.Proof12714Verifiers
			reserved = append(reserved, v.Secp256k1, v.P256, v.LeanSPHINCS)
		}
		private := types.PQGenesisRequestAddresses()
		for _, address := range append(private[:], types.PQGenesisXMSSVerifierAddress()) {
			for _, other := range reserved {
				if address == other {
					return errors.New("private PQ request address collision")
				}
			}
		}
	}
	if p.Profile != types.PQ8288GenesisRevision || p.Time == nil || *p.Time != 0 {
		return errors.New("PQ8288 requires the explicit private profile active from genesis")
	}
	if c.Proof12714Revision != types.LatestProofClaimsRevision || !c.IsProofClaims(0) {
		return errors.New("PQ8288 requires latest mode-3 PROOF active from genesis")
	}
	return nil
}
