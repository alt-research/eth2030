package framepay

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/eth2030/eth2030/core/types"
)

// SponsorshipPolicy is a local signing policy, never a transaction-validity or
// public-pool rule. Body transfers are rollbackable under EIP-8141/7906 and
// therefore cannot establish durable reimbursement for the approving payer.
// This policy supports explicit grants only; token-backed credit requires a
// separately specified and audited authorization/settlement mechanism.
type SponsorshipPolicy struct {
	UncompensatedGrant bool
	MaxFee             *big.Int
}

var ErrUncompensatedSponsorship = errors.New("sponsorship requires an explicit uncompensated grant; body repayment is not guaranteed")

// Authorize checks the complete unsigned envelope immediately before signing.
// It bounds the signed max_fee, not a simulation's provisional gas estimate or
// current max_cost. It does not certify successful validation or application
// execution and grants no mempool exception.
func (p SponsorshipPolicy) Authorize(tx *types.FrameTx8141, payer types.Address, extensions types.FrameExtensions) error {
	if !p.UncompensatedGrant {
		return ErrUncompensatedSponsorship
	}
	if p.MaxFee == nil || p.MaxFee.Sign() <= 0 || p.MaxFee.BitLen() > 256 {
		return errors.New("sponsorship requires a positive uint256 maximum fee")
	}
	if tx == nil {
		return errors.New("sponsorship requires a Frame envelope")
	}
	if err := tx.ValidateStructure8141(extensions); err != nil {
		return fmt.Errorf("sponsorship envelope: %w", err)
	}
	if tx.Fees.MaxFee.Cmp(p.MaxFee) > 0 {
		return errors.New("signed max_fee exceeds the sponsor's authorized grant")
	}
	payments := 0
	for _, frame := range tx.Frames {
		if frame.Mode != types.ModeVerify || frame.Flags&types.FrameApprovePayment == 0 {
			continue
		}
		target := tx.Sender
		if frame.Target != nil {
			target = *frame.Target
		}
		if target != payer {
			return errors.New("declared payment target differs from the authorized sponsor")
		}
		payments++
	}
	if payments != 1 {
		return errors.New("sponsorship requires exactly one declared payment approval")
	}
	return nil
}
