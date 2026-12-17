package config

import (
	"errors"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// Dependency8288Config is a new experimental genesis profile. Its circuit and
// structured dependency digest are explicit project bindings for EIP TBDs.
// Historical private genesis configurations keep their original interpretation.
const NativePQInclusionListsProfile = "eth2030-pq-il-v1"

type Dependency8288Config struct {
	Profile        string     `json:"profile"`
	Time           *uint64    `json:"time"`
	SDKRevision    string     `json:"sdkRevision"`
	ProofProtocol  uint32     `json:"proofProtocol"`
	VerifyingKey   types.Hash `json:"verifyingKey"`
	Requests       string     `json:"requests,omitempty"`
	InclusionLists string     `json:"inclusionLists,omitempty"`
}

func (c *ChainConfig) IsDependency8288(time uint64) bool {
	return c != nil && c.Dependency8288 != nil && (c.Dependency8288.Profile == dependency8288.Profile || c.IsPublic8288()) && isTimestampForked(c.Dependency8288.Time, time) && c.IsProofClaims(time)
}
func (c *ChainConfig) IsNativePQInclusionLists(time uint64) bool {
	return c.IsDependency8288(time) && c.Dependency8288.InclusionLists == NativePQInclusionListsProfile
}

func (c *ChainConfig) ValidateDependency8288() error {
	if c != nil && c.Proof12714Revision == types.Public8288Revision && !c.IsPublic8288() {
		return errors.New("public 8141 requires the independent P0 genesis")
	}
	if c == nil || c.Dependency8288 == nil {
		return nil
	}
	p := c.Dependency8288
	if c.IsPublic8288() {
		if p.Time == nil || *p.Time != 0 || p.SDKRevision != dependency8288.PublicSDK || p.ProofProtocol != 6 || p.VerifyingKey != types.HexToHash(dependency8288.PublicVK) || p.Requests != "" || p.InclusionLists != "" {
			return errors.New("invalid P0 v6 genesis pins")
		}
		if c.ChainID == nil || !c.ChainID.IsUint64() || c.ChainID.Uint64() <= 1 || c.PQ8288 != nil || c.BogotaDevnet3 != "" || c.EIP8504Time != nil || c.EIP8250Time != nil || c.EIP7906Time != nil || !c.IsProofClaims(0) || !c.IsEIP8141ReservedNonceKeys(0) {
			return errors.New("P0 requires an independent genesis with reserved empty nonce_keys and no legacy extensions")
		}
		return nil
	}
	if p.InclusionLists != "" && (p.InclusionLists != NativePQInclusionListsProfile || p.Requests != PQRequestsNativeProfile) {
		return errors.New("native IL requires the explicit native SDK022 request subprofile")
	}
	if p.Profile != dependency8288.Profile || p.Time == nil || *p.Time != 0 || p.SDKRevision != dependency8288.LeanVMRevision || p.ProofProtocol != dependency8288.ProofProtocol || p.VerifyingKey != types.HexToHash(dependency8288.VerificationKeyHex) {
		return errors.New("mode5 requires the pinned genesis profile, SDK protocol and native VK")
	}
	if c.PQ8288 != nil || c.BogotaDevnet3 != "" || c.EIP8504Time != nil || c.Proof12714Revision != types.LatestProofClaimsRevision || !c.IsProofClaims(0) {
		return errors.New("mode5 requires latest PROOF and excludes historical private/8504 profiles")
	}
	// No compatibility transition is specified for this independent devnet.
	for _, at := range []*uint64{c.Proof12714Time, c.EIP8250Time, c.EIP7906Time} {
		if at == nil || *at != 0 {
			return errors.New("mode5 requires PROOF/keyed/ASSERT from genesis")
		}
	}
	// Reuse the unchanged private-request address/chain-domain safety checks,
	// while retaining independent transaction identity and proof protocols.
	clone := *c
	clone.Dependency8288 = nil
	requests := p.Requests
	if requests == PQRequestsNativeProfile {
		// Reuse only the common allocation/domain collision checks. The native
		// subprofile selects separate bytecode and crypto in its actual genesis.
		requests = PQRequestsGenesisProfile
	}
	clone.PQ8288 = &PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: p.Time, Requests: requests}
	return clone.ValidatePQ8288()
}

func (c *ChainConfig) IsPublic8288() bool {
	return c != nil && c.Dependency8288 != nil && c.Dependency8288.Profile == dependency8288.PublicProfile && c.Proof12714Revision == types.Public8288Revision
}
