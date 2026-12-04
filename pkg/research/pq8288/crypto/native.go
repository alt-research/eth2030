//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package leanvm

import (
	"bytes"
	"fmt"
	"runtime"
	"slices"
	"sync"

	"golang.org/x/sys/cpu"
	leanpq "leanvm.org/go"
)

// Serialize the entire proving job, including native child import/ownership.
// Callers must bound queued goroutines; Go cancellation cannot cancel native work.
var proving sync.Mutex

func New(threads int) (*Backend, error) {
	if runtime.GOARCH == "amd64" && (!cpu.X86.HasAVX2 || !cpu.X86.HasPCLMULQDQ) {
		return nil, fmt.Errorf("%w: AVX2/PCLMULQDQ required", ErrUnavailable)
	}
	if got := leanpq.ProtocolVersion(); got != ProtocolVersion {
		return nil, fmt.Errorf("%w: protocol version %d", ErrUnavailable, got)
	}
	if err := leanpq.Setup(threads); err != nil {
		return nil, fmt.Errorf("%w: setup: %v", ErrUnavailable, err)
	}
	return &Backend{ready: true}, nil
}

// SignFixture derives a stateless key from an explicitly supplied fixture seed.
// This is not a wallet/key-custody API. It closes the secret native handle and
// never returns the seed. Public reproducible seeds must never hold real funds.
func (b *Backend) SignFixture(seed, message [32]byte) (SignedMessage, error) {
	if err := b.check(); err != nil {
		return SignedMessage{}, err
	}
	k, err := leanpq.SphincsSecretKeyFromSeed(seed)
	if err != nil {
		return SignedMessage{}, err
	}
	defer k.Close()
	pk, err := k.PublicKey()
	if err != nil {
		return SignedMessage{}, err
	}
	sig, err := k.Sign(message)
	if err != nil {
		return SignedMessage{}, err
	}
	return SignedMessage{Claim: Claim{Key: pk, Message: message}, Signature: bytes.Clone(sig[:])}, nil
}

func (b *Backend) VerifySignature(s SignedMessage) error {
	if err := b.check(); err != nil {
		return err
	}
	if len(s.Signature) != SignatureBytes {
		return fmt.Errorf("invalid leanSPHINCS signature length")
	}
	return leanpq.SphincsVerify(s.Claim.Key, s.Claim.Message, leanpq.SphincsSignature(s.Signature))
}

func nativeClaims(claims []Claim) []leanpq.Claim {
	out := make([]leanpq.Claim, len(claims))
	for i, c := range claims {
		out[i] = leanpq.Claim{PublicKey: c.Key, Message: c.Message}
	}
	return out
}

func (b *Backend) Verify(proof []byte, claims []Claim) error {
	if err := b.check(); err != nil {
		return err
	}
	cs, err := checkProof(proof, claims)
	if err != nil {
		return err
	}
	a, err := leanpq.AggregateFromBytes(proof, nil, nativeClaims(cs))
	if err != nil {
		return fmt.Errorf("leanVM exact-claim verification: %w", err)
	}
	a.Close()
	return nil
}

// Prove verifies all children and raw signatures. A nil keep proves their union;
// a nonnil keep uses real aggregate_only proving, never subset verification.
func (b *Backend) Prove(children []Artifact, signatures []SignedMessage, keep []Claim) (Artifact, error) {
	if err := b.check(); err != nil {
		return Artifact{}, err
	}
	if len(children) > MaxChildren || len(signatures) > MaxSigningInputs {
		return Artifact{}, ErrBudget
	}
	if len(children)+len(signatures) == 0 {
		return Artifact{}, ErrStatement
	}
	var selected []Claim
	var err error
	if keep != nil {
		selected, err = CanonicalClaims(keep)
		if err != nil {
			return Artifact{}, err
		}
		if len(selected) == 0 {
			return Artifact{}, ErrStatement
		}
	}
	// Acquire before importing any native children: queued jobs must not retain
	// expensive verified native objects while another job is proving.
	proving.Lock()
	defer proving.Unlock()
	expectedSet := make(map[Claim]struct{})
	childClaims := make([][]Claim, len(children))
	for i, child := range children {
		cs, e := checkProof(child.Proof, child.Claims)
		if e != nil {
			return Artifact{}, e
		}
		childClaims[i] = cs
		for _, c := range cs {
			expectedSet[c] = struct{}{}
		}
		if len(expectedSet) > MaxClaims {
			return Artifact{}, ErrBudget
		}
	}
	for _, s := range signatures {
		if len(s.Signature) != SignatureBytes || s.Claim.Key == ([32]byte{}) {
			return Artifact{}, ErrStatement
		}
		expectedSet[s.Claim] = struct{}{}
		if len(expectedSet) > MaxClaims {
			return Artifact{}, ErrBudget
		}
	}
	if keep != nil {
		for _, c := range selected {
			if _, ok := expectedSet[c]; !ok {
				return Artifact{}, ErrStatement
			}
		}
	} else {
		for c := range expectedSet {
			selected = append(selected, c)
		}
		selected, err = CanonicalClaims(selected)
		if err != nil {
			return Artifact{}, err
		}
	}
	// Native ownership is scoped to this call, including every failure path.
	nativeChildren := make([]*leanpq.Aggregate, 0, len(children))
	defer func() {
		for _, a := range nativeChildren {
			a.Close()
		}
	}()
	for i, child := range children {
		a, e := leanpq.AggregateFromBytes(child.Proof, nil, nativeClaims(childClaims[i]))
		if e != nil {
			return Artifact{}, fmt.Errorf("invalid child: %w", e)
		}
		nativeChildren = append(nativeChildren, a)
	}
	raw := make([]leanpq.SphincsSignedMessage, len(signatures))
	for i, s := range signatures {
		if err := b.VerifySignature(s); err != nil {
			return Artifact{}, err
		}
		raw[i] = leanpq.SphincsSignedMessage{PublicKey: s.Claim.Key, Message: s.Claim.Message, Signature: leanpq.SphincsSignature(s.Signature)}
	}
	var result *leanpq.Aggregate
	if keep == nil {
		result, err = leanpq.AggregateSignatures(nativeChildren, nil, raw)
	} else {
		result, err = leanpq.AggregateSignaturesOnly(nativeChildren, nil, raw, nil, nativeClaims(selected))
	}
	if err != nil {
		return Artifact{}, fmt.Errorf("leanVM proving: %w", err)
	}
	defer result.Close()
	proof, err := result.Bytes()
	if err != nil {
		return Artifact{}, err
	}
	claims, err := result.SphincsClaims()
	if err != nil {
		return Artifact{}, err
	}
	cs := make([]Claim, len(claims))
	for i, c := range claims {
		cs[i] = Claim{Key: c.PublicKey, Message: c.Message}
	}
	cs, err = CanonicalClaims(cs)
	if err != nil {
		return Artifact{}, err
	}
	if !slices.Equal(cs, selected) {
		return Artifact{}, fmt.Errorf("native result differs from requested exact statement")
	}
	if err := b.Verify(proof, selected); err != nil {
		return Artifact{}, err
	}
	return Artifact{Proof: bytes.Clone(proof), Claims: cs}, nil
}
