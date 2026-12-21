package types

import "errors"

// WithReservedNonceKeys8141 selects d44d2fd4's empty nonce_keys wire field.
// Like WithProofClaimsRevision, this selects metadata without mutating the
// original. It grants no fork or keyed-nonce authority; validate with the actual
// chain extensions before admission. Select this before creating any proof.
func (p *FrameProof12714) WithReservedNonceKeys8141() (*FrameProof12714, error) {
	if p == nil || !p.proofClaims || p.ProofMode() != ModeProofClaims75fa || len(p.nonceKeys8250) != 0 {
		return nil, errors.New("reserved nonce_keys requires latest PROOF and an empty key list")
	}
	selected := *p
	selected.nonce8250 = true
	selected.nonceKeys8250 = nil
	return &selected, nil
}
