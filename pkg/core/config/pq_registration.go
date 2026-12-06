package config

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/eth2030/eth2030/core/types"
)

const (
	PQRegistrationHeze2f    = "consensus-specs-2f2bf7128c"
	PQRegistrationDraftEdba = "eip8483-edba685d7f"
)

// PQRegistrationConfig binds exact request tags and explicit devnet allocations.
// The draft leaves CREATE2 salts/addresses TBD. Configuring this object never
// installs code or modifies imported state. A nil Time keeps system calls off.
type PQRegistrationConfig struct {
	Profile          string        `json:"profile"`
	Time             *uint64       `json:"time"`
	ValidatorAddress types.Address `json:"validatorAddress"`
	BuilderAddress   types.Address `json:"builderAddress"`
}

func (p *PQRegistrationConfig) RequestTypes() (byte, byte, error) {
	if p == nil {
		return 0, 0, errors.New("PQ registration profile is absent")
	}
	switch p.Profile {
	case PQRegistrationHeze2f:
		return 5, 6, nil
	case PQRegistrationDraftEdba:
		return 6, 7, nil
	default:
		return 0, 0, fmt.Errorf("unknown PQ registration profile %q", p.Profile)
	}
}

func (c *ChainConfig) IsPQRegistration(time uint64) bool {
	return c != nil && c.PQRegistration != nil && !c.IsPQRequests(time) && isTimestampForked(c.PQRegistration.Time, time)
}

func (c *ChainConfig) ValidatePQRegistration() error {
	if c == nil || c.PQRegistration == nil {
		return nil
	}
	p := c.PQRegistration
	if _, _, err := p.RequestTypes(); err != nil {
		return err
	}
	if c.ChainID == nil || c.ChainID.Sign() <= 0 || c.ChainID.BitLen() > 256 {
		return errors.New("PQ registration chain ID must fit a positive uint256")
	}
	if p.Time != nil && (c.AmsterdamTime == nil || *p.Time < *c.AmsterdamTime) {
		return errors.New("PQ registration requires prior or simultaneous Amsterdam activation")
	}
	if p.ValidatorAddress == p.BuilderAddress {
		return errors.New("PQ registration addresses must be distinct")
	}
	reserved := []types.Address{types.SystemAddress, types.DepositContractAddress, c.DepositContractAddress,
		types.WithdrawalRequestAddress, types.ConsolidationRequestAddress,
		types.BuilderDepositRequestAddress, types.BuilderExitRequestAddress,
		types.HexToAddress("0x0000F90827F1C53a10cb7A02335B175320002935"),
		types.HexToAddress("0x000F3df6D732807Ef1319fB7B8bB8522d0Beac02"),
		types.HexToAddress("0x4e59b44847b379578588920ca78fbf26c0b4956c")}
	if c.PQDraft != nil {
		reserved = append(reserved, c.PQDraft.SigRecover, c.PQDraft.MLDSA, c.PQDraft.MLDSAETH)
	}
	if v := c.Proof12714Verifiers; v != nil {
		reserved = append(reserved, v.Secp256k1, v.P256, v.LeanSPHINCS)
	}
	for _, address := range []types.Address{p.ValidatorAddress, p.BuilderAddress} {
		if new(big.Int).SetBytes(address[:]).Cmp(big.NewInt(256)) <= 0 {
			return errors.New("PQ registration address overlaps the precompile range")
		}
		for _, other := range reserved {
			if address == other {
				return fmt.Errorf("PQ registration address %s is reserved", address.Hex())
			}
		}
	}
	return nil
}
