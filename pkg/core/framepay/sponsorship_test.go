package framepay

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func sponsorshipEnvelope() (*types.FrameTx8141, types.Address) {
	payer := types.Address{19: 2}
	return &types.FrameTx8141{ChainID: big.NewInt(1), Sender: types.Address{19: 1},
		Fees:   types.FrameFeeBudget{MaxFee: big.NewInt(100), MaxPriorityFeePerGas: big.NewInt(1)},
		Frames: []types.Frame8141{{Mode: types.ModeVerify, Flags: 2}, {Mode: types.ModeVerify, Flags: 1, Target: &payer}, {Mode: types.ModeSender}}}, payer
}

func TestSponsorshipPolicyRequiresExplicitCappedGrant(t *testing.T) {
	tx, payer := sponsorshipEnvelope()
	if err := (SponsorshipPolicy{MaxFee: big.NewInt(100)}).Authorize(tx, payer, types.FrameExtensions{}); !errors.Is(err, ErrUncompensatedSponsorship) {
		t.Fatal("implicit reliance on body repayment authorized", err)
	}
	for _, cap := range []*big.Int{nil, big.NewInt(-1), new(big.Int), big.NewInt(99), new(big.Int).Lsh(big.NewInt(1), 256)} {
		if err := (SponsorshipPolicy{UncompensatedGrant: true, MaxFee: cap}).Authorize(tx, payer, types.FrameExtensions{}); err == nil {
			t.Fatal("invalid/insufficient grant accepted", cap)
		}
	}
	policy := SponsorshipPolicy{UncompensatedGrant: true, MaxFee: big.NewInt(100)}
	if err := policy.Authorize(tx, payer, types.FrameExtensions{}); err != nil {
		t.Fatal("exact signed fee boundary rejected", err)
	}
	tx.Fees.MaxFee.Add(tx.Fees.MaxFee, big.NewInt(1))
	if err := policy.Authorize(tx, payer, types.FrameExtensions{}); err == nil {
		t.Fatal("changed envelope bypassed grant")
	}
	if policy.MaxFee.Int64() != 100 {
		t.Fatal("authorization mutated policy budget")
	}
}

func TestSponsorshipPolicyDoesNotTrustBodyOrAssertionSuccess(t *testing.T) {
	tx, payer := sponsorshipEnvelope()
	// Calldata may promise a token transfer; it cannot make repayment durable.
	tx.Frames[2].Data = []byte{0xa9, 0x05, 0x9c, 0xbb}
	tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeAssert7906})
	extensions := types.FrameExtensions{Assert7906: true}
	if err := (SponsorshipPolicy{MaxFee: big.NewInt(100)}).Authorize(tx, payer, extensions); !errors.Is(err, ErrUncompensatedSponsorship) {
		t.Fatal("token/ASSERT shape was treated as reimbursement", err)
	}
	policy := SponsorshipPolicy{UncompensatedGrant: true, MaxFee: big.NewInt(100)}
	if err := policy.Authorize(tx, payer, extensions); err != nil {
		t.Fatal("explicit bounded grant incorrectly forbids assertions", err)
	}
	if err := policy.Authorize(tx, payer, types.FrameExtensions{}); err == nil {
		t.Fatal("unselected extension accepted")
	}
	if err := policy.Authorize(tx, types.Address{19: 3}, extensions); err == nil {
		t.Fatal("different payer authorized")
	}
	tx.Frames[1].Flags = 0
	if err := policy.Authorize(tx, payer, extensions); err == nil {
		t.Fatal("missing payment approval authorized")
	}
	tx.Frames[1].Flags = 1
	tx.Frames = append(tx.Frames[:2], tx.Frames[1])
	if err := policy.Authorize(tx, payer, extensions); err == nil {
		t.Fatal("ambiguous payer approvals authorized")
	}
	if err := policy.Authorize(nil, payer, extensions); err == nil {
		t.Fatal("nil envelope authorized")
	}
}
