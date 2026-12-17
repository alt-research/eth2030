package types

import "errors"

// LatestProofClaimsRevision pins the mode-3 PROOF assignment. The older mode-4
// claims revision remains independently selectable; neither is a public fork.
const LatestProofClaimsRevision = "75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0"
const ModeProofClaims75fa uint8 = 3

func IsProofClaimsRevision(revision string) bool {
	return revision == ProofClaimsRevision || revision == LatestProofClaimsRevision || revision == Public8288Revision
}

func proofClaimsMode(revision string) (uint8, error) {
	switch revision {
	case ProofClaimsRevision:
		return ModeProof12714, nil
	case LatestProofClaimsRevision, Public8288Revision:
		return ModeProofClaims75fa, nil
	default:
		return 0, errors.New("unknown PROOF claims revision")
	}
}

// ProofMode is metadata for the selected standalone decoder, never an RLP field.
func (p *FrameProof12714) ProofMode() uint8 {
	if p != nil && p.proofMode == ModeProofClaims75fa {
		return ModeProofClaims75fa
	}
	return ModeProof12714
}

func (p *FrameProof12714) WithProofClaimsRevision(revision string) (*FrameProof12714, error) {
	mode, err := proofClaimsMode(revision)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("nil PROOF transaction")
	}
	copy := *p
	if p.public8288 && revision != Public8288Revision {
		return nil, errors.New("P0 envelope cannot change revision")
	}
	copy.public8288 = revision == Public8288Revision
	if copy.public8288 {
		if !p.nonce8250 || len(p.nonceKeys8250) != 0 || len(p.stripped8288) != 0 {
			return nil, errors.New("P0 requires a full seven-field envelope and empty nonce_keys")
		}
		copy.dependency8288 = true
	}
	copy.proofMode = mode
	copy.proofClaims = true
	return &copy, nil
}

func DecodeProofClaimsAtRevision(raw []byte, revision string) (*FrameProof12714, error) {
	p, err := DecodeProof12714(raw)
	if err != nil {
		return nil, err
	}
	return p.WithProofClaimsRevision(revision)
}

func NewFrameTransactionClaimsAtRevision(p *FrameProof12714, revision string) (*Transaction, error) {
	selected, err := p.WithProofClaimsRevision(revision)
	if err != nil {
		return nil, err
	}
	tx := NewFrameTransactionClaims(selected)
	if err := tx.inner.(*FrameTx8141).ValidateWithExtensions(FrameExtensions{
		Proof12714: true, ProofClaims: true, ProofClaimsRevision: revision, Dependency8288: selected.public8288, ReservedNonceKeys8141: selected.public8288,
	}); err != nil {
		return nil, err
	}
	return tx, nil
}

// ProofMode12714 recognizes the frame discriminator in a six-field envelope.
// Chain-selected FrameExtensions still reject the other revision's mode before
// admission/execution. No fork activation or hash policy is inferred here.
func (tx *FrameTx8141) ProofMode12714() uint8 {
	if tx != nil && tx.proof12714 {
		if tx.proofModeAuthority != nil && tx.proofModeAuthority.Load() != 0 {
			return uint8(tx.proofModeAuthority.Load())
		}
		if tx.nonce8250 {
			return ModeProofClaims75fa
		}
		for _, frame := range tx.Frames {
			if frame.Mode == ModeProofClaims75fa {
				return ModeProofClaims75fa
			}
		}
	}
	return ModeProof12714
}

// The historical ASSERT assignment belongs to the signature-list profile.
// Numeric mode 3 in a six-field PROOF envelope is never an ASSERT frame.
func (tx *FrameTx8141) IsAssertionFrame7906(index int) bool {
	if tx == nil || index < 0 || index >= len(tx.Frames) {
		return false
	}
	if tx.proof12714 {
		return tx.ProofMode12714() == ModeProofClaims75fa && tx.Frames[index].Mode == ModeAssertClaims7906
	}
	return tx.Frames[index].Mode == ModeAssert7906
}
