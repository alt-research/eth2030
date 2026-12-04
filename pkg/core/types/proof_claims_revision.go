package types

import "errors"

// LatestProofClaimsRevision pins the mode-3 PROOF assignment. The older mode-4
// claims revision remains independently selectable; neither is a public fork.
const LatestProofClaimsRevision = "75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0"
const ModeProofClaims75fa uint8 = 3

func IsProofClaimsRevision(revision string) bool {
	return revision == ProofClaimsRevision || revision == LatestProofClaimsRevision
}

func proofClaimsMode(revision string) (uint8, error) {
	switch revision {
	case ProofClaimsRevision:
		return ModeProof12714, nil
	case LatestProofClaimsRevision:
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
		Proof12714: true, ProofClaims: true, ProofClaimsRevision: revision,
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
	return tx != nil && !tx.proof12714 && index >= 0 && index < len(tx.Frames) && tx.Frames[index].Mode == ModeAssert7906
}
