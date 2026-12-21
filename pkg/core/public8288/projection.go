package public8288

import (
	"bytes"
	"context"

	"golang.org/x/crypto/sha3"
)

const entrySize = 90

// Project takes the locally resolved and sorted public P0 dependency set.
// Resolution (including H32 substitution) belongs to the transaction reader.
// Never discard the verifier or claim lengths before validating them.
func Project(entries []byte) ([]byte, error) {
	if len(entries)%entrySize != 0 {
		return nil, ErrRejected
	}
	claims := make([]byte, 0, len(entries)/entrySize*claimSize)
	for i := 0; i < len(entries); i += entrySize {
		d := entries[i : i+entrySize]
		if [18]byte(d) != [18]byte{} || [4]byte(d[18:]) != [4]byte{0x81, 0xa3, 36, 32} {
			return nil, ErrRejected
		}
		if i > 0 && bytes.Compare(entries[i-entrySize:i], d) >= 0 {
			return nil, ErrRejected
		}
		if [36]byte(d[22:]) == [36]byte{} {
			return nil, ErrRejected
		}
		claims = append(claims, d[22:]...)
		claims = append(claims, 0, 0, 0, 0)
	}
	return claims, nil
}

func keccak(data []byte) [32]byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(data)
	return [32]byte(h.Sum(nil))
}

// VerifyCommitments is the local boundary after the caller has checked field
// presence and reconstructed the exact set from its own transactions.
func (c *Verifier) VerifyCommitments(ctx context.Context, entries, proof []byte, depsHash, proofHash [32]byte) error {
	if len(proof) > maxProof || (len(entries) == 0) != (len(proof) == 0) || keccak(entries) != depsHash || keccak(proof) != proofHash {
		return ErrRejected
	}
	if len(entries) == 0 {
		return nil
	}
	claims, err := Project(entries)
	if err != nil {
		return err
	}
	return c.Verify(ctx, Artifact{Claims: claims, Proof: proof})
}
