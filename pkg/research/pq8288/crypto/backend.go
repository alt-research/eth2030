// Package leanvm adapts the pinned generic leanVM signature aggregation backend.
// It is an opt-in research dependency, never a substitute for block validation.
package leanvm

import (
	"bytes"
	"errors"
	"sort"
)

const (
	Revision               = "17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b"
	BindingsVersion        = "0.19.2"
	ProtocolVersion uint32 = 1
	SignatureBytes         = 7740
	MaxProofBytes          = 1 << 20
	MaxClaims              = 87381
	MaxChildren            = 16
	// MaxSigningInputs is a local proving-job budget, not a validity rule.
	MaxSigningInputs = 256
)

var (
	ErrUnavailable = errors.New("leanVM backend unavailable; build with -tags leanvm and supported cgo platform")
	ErrBudget      = errors.New("leanVM local job budget exceeded")
	ErrStatement   = errors.New("leanVM empty or invalid claim statement")
	ErrProofSize   = errors.New("leanVM proof length outside 1..1048576")
)

type Claim struct{ Key, Message [32]byte }
type SignedMessage struct {
	Claim     Claim
	Signature []byte
}

// Artifact has no native handle. Every consumer must authenticate these claims
// from its own transactions and call Verify; peer-supplied claims are not trusted.
type Artifact struct {
	Proof  []byte
	Claims []Claim
}
type Backend struct{ ready bool }

// CanonicalClaims uses the EIP-8288 message-then-key order (not leanVM's order).
func CanonicalClaims(input []Claim) ([]Claim, error) {
	if len(input) > MaxClaims {
		return nil, ErrBudget
	}
	out := append([]Claim(nil), input...)
	for _, c := range out {
		if c.Key == ([32]byte{}) {
			return nil, ErrStatement
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if cmp := bytes.Compare(out[i].Message[:], out[j].Message[:]); cmp != 0 {
			return cmp < 0
		}
		return bytes.Compare(out[i].Key[:], out[j].Key[:]) < 0
	})
	n := 0
	for _, c := range out {
		if n == 0 || out[n-1] != c {
			out[n] = c
			n++
		}
	}
	return out[:n], nil
}

func checkProof(proof []byte, claims []Claim) ([]Claim, error) {
	if len(proof) == 0 || len(proof) > MaxProofBytes {
		return nil, ErrProofSize
	}
	cs, err := CanonicalClaims(claims)
	if err != nil {
		return nil, err
	}
	if len(cs) == 0 {
		return nil, ErrStatement
	}
	return cs, nil
}

func (b *Backend) check() error {
	if b == nil || !b.ready {
		return ErrUnavailable
	}
	return nil
}

// Merge builds a tree rather than passing more than sixteen children to a
// native step. The 256-child cap is a local job budget, not a consensus bound.
func (b *Backend) Merge(children []Artifact) (Artifact, error) {
	if err := b.check(); err != nil {
		return Artifact{}, err
	}
	if len(children) > 256 {
		return Artifact{}, ErrBudget
	}
	if len(children) == 0 {
		return Artifact{}, ErrStatement
	}
	level := append([]Artifact(nil), children...)
	for len(level) > MaxChildren {
		next := make([]Artifact, 0, (len(level)+MaxChildren-1)/MaxChildren)
		for start := 0; start < len(level); start += MaxChildren {
			a, err := b.Prove(level[start:min(start+MaxChildren, len(level))], nil, nil)
			if err != nil {
				return Artifact{}, err
			}
			next = append(next, a)
		}
		level = next
	}
	return b.Prove(level, nil, nil)
}
