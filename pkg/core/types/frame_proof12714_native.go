package types

import "errors"

// NewFrameTransaction12714 copies a six-field profile into the shared native
// Frame representation. The private discriminator is never an RLP field.
func NewFrameTransaction12714(p *FrameProof12714) *Transaction {
	tx := NewTransaction(&FrameTx8141{proof12714: true, nonce8250: p.nonce8250, nonceKeys8250: p.nonceKeys8250, stripped8288: copyStripped8288(p.stripped8288), ChainID: p.ChainID, Nonce: p.Nonce, Sender: p.Sender, Frames: p.Frames, Fees: p.Fees, BlobVersionedHashes: p.BlobVersionedHashes})
	if p.public8288 {
		tx.inner.(*FrameTx8141).proofModeAuthority.Store(publicAuthority)
	} else if p.proofMode != 0 {
		tx.inner.(*FrameTx8141).proofModeAuthority.Store(uint32(p.proofMode))
	}
	return tx
}

func (tx *FrameTx8141) ProofProfile12714() *FrameProof12714 {
	if !tx.proof12714 {
		return nil
	}
	public := tx.IsPublic8288()
	return &FrameProof12714{public8288: public, dependency8288: public, nonce8250: tx.nonce8250, nonceKeys8250: tx.nonceKeys8250, stripped8288: copyStripped8288(tx.stripped8288), proofMode: tx.ProofMode12714(), proofClaims: tx.ProofMode12714() == ModeProofClaims75fa, ChainID: tx.ChainID, Nonce: tx.Nonce, Sender: tx.Sender, Frames: tx.Frames, Fees: tx.Fees, BlobVersionedHashes: tx.BlobVersionedHashes}
}

func (tx *FrameTx8141) ProofCount12714() int {
	if !tx.proof12714 {
		return 0
	}
	n := 0
	for n < len(tx.Frames) && tx.Frames[n].Mode == tx.ProofMode12714() {
		n++
	}
	return n
}

func (tx *FrameTx8141) validationPrefix12714(timestamp uint64) (int, error) {
	start := tx.ProofCount12714()
	logical := *tx
	logical.proof12714 = false
	logical.Frames = tx.Frames[start:]
	// Recent roots compose after all leading proofs in the latest claims profile.
	for _, f := range logical.Frames {
		if tx.ProofMode12714() != ModeProofClaims75fa && f.Mode == ModeVerify && f.Target != nil && *f.Target == RecentRootAddress {
			return 0, errors.New("PROOF/recent-root public prefix composition is not selected")
		}
	}
	end, err := logical.validationPrefixBase8141(timestamp)
	if err != nil {
		return 0, err
	}
	var execution, state uint64
	for _, f := range tx.Frames[:start+end+1] {
		execution += f.Limits.Execution
		state += f.Limits.State
	}
	if execution > 100000 || state > 500000 {
		return 0, errors.New("PROOF prefix exceeds declared validation budget")
	}
	return start + end, nil
}
