package types

import (
	"errors"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

// ProofClaimsRevision pins EIPs PR #12714. Empty chain revision preserves the
// historical 9c7074e0 experiment. Neither profile is a public fork assignment.
const ProofClaimsRevision = "c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a"

// BindProofClaims fixes the identifying-hash policy before a transaction enters
// node consumers. It never changes signed/trie bytes. Separate atomic caches
// prevent a prior structural/legacy hash read from poisoning latest lookup.
func (tx *Transaction) BindProofClaims() {
	if f, ok := tx.inner.(*FrameTx8141); ok && f.ProofProfile12714() != nil && len(f.stripped8288) == 0 {
		tx.proofClaims.Store(true)
	}
}
func (tx *Transaction) UsesProofClaims() bool { return tx.proofClaims.Load() || tx.pq8288.Load() }
func NewFrameTransactionClaims(p *FrameProof12714) *Transaction {
	tx := NewFrameTransaction12714(p)
	tx.BindProofClaims()
	return tx
}

// IdentifyingHash binds every proof digest in frame order, including duplicates
// and committed proofs. The two-item RLP is a hash preimage, never trie data.
func (p *FrameProof12714) IdentifyingHash() (Hash, error) {
	if p != nil && len(p.stripped8288) != 0 {
		return Hash{}, errors.New("stripped proof has no witness-bound identifying hash")
	}
	signing, err := p.SigningHash()
	if err != nil {
		return Hash{}, err
	}
	var digests []byte
	for _, f := range p.Frames {
		if f.Mode == p.ProofMode() {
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
