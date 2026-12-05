package types

import (
	"bytes"
	"errors"
)

// WithDependencyProof8288 attaches an owned availability record. Nil here means
// the explicit empty proof; an unaugmented decoded RLP block remains unavailable.
// The proof is committed by the header and never appended to the RLP block body.
func (b *Block) WithDependencyProof8288(proof []byte) (*Block, error) {
	if len(proof) > PQ8288MaxProofBytes {
		return nil, errors.New("PQ8288 dependency proof exceeds 1 MiB")
	}
	out := NewBlock(b.header, &b.body)
	out.dependencyProof8288 = append([]byte{}, proof...)
	return out, nil
}
func (b *Block) DependencyProof8288() ([]byte, bool) {
	if b == nil || b.dependencyProof8288 == nil {
		return nil, false
	}
	return bytes.Clone(b.dependencyProof8288), true
}

// WithHeader preserves out-of-body proof availability while replacing header
// fields such as the computed genesis state root. Both values are owned copies.
func (b *Block) WithHeader(header *Header) *Block {
	out := NewBlock(header, &b.body)
	out.dependencyProof8288 = bytes.Clone(b.dependencyProof8288)
	return out
}
