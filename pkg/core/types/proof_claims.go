package types

import (
	"errors"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

// ProofClaimsRevision pins EIPs PR #12714. Empty chain revision preserves the
// historical 9c7074e0 experiment. Neither profile is a public fork assignment.
const ProofClaimsRevision = "44613661f29dd3f1323f4d8abe425edfec9a4d6f"

// BindProofClaims fixes the identifying-hash policy before a transaction enters
// node consumers. It never changes signed/trie bytes. Separate atomic caches
// prevent a prior structural/legacy hash read from poisoning latest lookup.
func (tx *Transaction) BindProofClaims() {
	if f, ok := tx.inner.(*FrameTx8141); ok && f.ProofProfile12714() != nil {
		tx.proofClaims.Store(true)
	}
}
func (tx *Transaction) UsesProofClaims() bool { return tx.proofClaims.Load() }
func NewFrameTransactionClaims(p *FrameProof12714) *Transaction {
	tx := NewFrameTransaction12714(p)
	tx.BindProofClaims()
	return tx
}

// IdentifyingHash binds every proof digest in frame order, including duplicates
// and committed proofs. The two-item RLP is a hash preimage, never trie data.
func (p *FrameProof12714) IdentifyingHash() (Hash, error) {
	signing, err := p.SigningHash()
	if err != nil {
		return Hash{}, err
	}
	var digests []byte
	for _, f := range p.Frames {
		if f.Mode == ModeProof12714 {
			if len(f.Data) < 64 {
				return Hash{}, errors.New("short proof claim")
			}
			digests = append(digests, crypto.Keccak256(f.Data[64:])...)
		}
	}
	witness := crypto.Keccak256(digests)
	preimage, err := rlp.EncodeToBytes([]any{signing, witness})
	if err != nil {
		return Hash{}, err
	}
	return Hash(crypto.Keccak256Hash([]byte{FrameTxType}, preimage)), nil
}

// ProofClaimsVerifierAddresses returns the addresses assigned by the pinned EIP.
// Return values prevent a caller from mutating the protocol's address table.
func ProofClaimsVerifierAddresses() [3]Address {
	return [3]Address{{18: 0x81, 19: 0xa1}, {18: 0x81, 19: 0xa2}, {18: 0x81, 19: 0xa3}}
}
