//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package leanvm

import (
	"bytes"
	"errors"
	"github.com/eth2030/eth2030/crypto/leansphincs"
	leanpq "leanvm.org/go"
	"testing"
	"time"
)

func TestRealSignAggregatePrune(t *testing.T) {
	b, err := New(2)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	a, err := b.SignFixture([32]byte{1}, [32]byte{0x41})
	if err != nil {
		t.Fatal(err)
	}
	c, err := b.SignFixture([32]byte{2}, [32]byte{0x42})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []SignedMessage{a, c} {
		if err := b.VerifySignature(s); err != nil {
			t.Fatal(err)
		}
		if !leansphincs.Verify(s.Claim.Key[:], s.Claim.Message[:], s.Signature) {
			t.Fatal("independent Go verifier disagrees")
		}
	}
	t.Logf("fresh signing and independent verification: %v", time.Since(start))
	leaf, err := b.Prove(nil, []SignedMessage{a, c}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("real aggregate %d bytes, elapsed %v", len(leaf.Proof), time.Since(start))
	if err := b.Verify(leaf.Proof, []Claim{c.Claim, a.Claim, a.Claim}); err != nil {
		t.Fatal(err)
	}
	if err := b.Verify(leaf.Proof, []Claim{a.Claim}); err == nil {
		t.Fatal("subset accepted")
	}
	pruned, err := b.Prove([]Artifact{leaf}, nil, []Claim{c.Claim})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Verify(pruned.Proof, []Claim{c.Claim}); err != nil {
		t.Fatal(err)
	}
	if err := b.Verify(pruned.Proof, leaf.Claims); err == nil {
		t.Fatal("pruning did not remove a claim")
	}
	t.Logf("recursive prune %d bytes, elapsed %v", len(pruned.Proof), time.Since(start))
	t.Run("concurrent-pruning", func(t *testing.T) {
		errors := make(chan error, 2)
		for _, claim := range leaf.Claims {
			go func(c Claim) {
				result, err := b.Prove([]Artifact{leaf}, nil, []Claim{c})
				if err == nil {
					err = b.Verify(result.Proof, []Claim{c})
				}
				errors <- err
			}(claim)
		}
		for range 2 {
			if err := <-errors; err != nil {
				t.Fatal(err)
			}
		}
	})
	t.Run("wrong-set-and-artifact", func(t *testing.T) {
		for _, claims := range [][]Claim{{a.Claim}, {a.Claim, c.Claim, {Key: [32]byte{3}}}, {{Key: a.Claim.Key, Message: [32]byte{0xff}}}} {
			if err := b.Verify(leaf.Proof, claims); err == nil {
				t.Fatal("accepted wrong statement")
			}
		}
		for _, proof := range [][]byte{nil, {1}, append([]byte{1}, leaf.Proof...), append(bytes.Clone(leaf.Proof), 0), make([]byte, MaxProofBytes+1)} {
			if err := b.Verify(proof, leaf.Claims); err == nil {
				t.Fatal("accepted malformed proof")
			}
		}
		bad := bytes.Clone(leaf.Proof)
		bad[len(bad)/2] ^= 1
		if err := b.Verify(bad, leaf.Claims); err == nil {
			t.Fatal("accepted mutation")
		}
		if _, err := b.Prove([]Artifact{{Proof: leaf.Proof, Claims: []Claim{a.Claim}}}, nil, nil); err == nil {
			t.Fatal("trusted child's false claims")
		}
	})
	t.Run("invalid-inputs-and-prune", func(t *testing.T) {
		bad := a
		bad.Signature = bytes.Clone(a.Signature)
		bad.Signature[333] ^= 1
		if err := b.VerifySignature(bad); err == nil {
			t.Fatal("invalid raw signature")
		}
		if leansphincs.Verify(bad.Claim.Key[:], bad.Claim.Message[:], bad.Signature) {
			t.Fatal("Go accepted invalid raw signature")
		}
		if _, err := b.Prove(nil, []SignedMessage{bad}, nil); err == nil {
			t.Fatal("proved invalid input")
		}
		if _, err := b.Prove([]Artifact{leaf}, nil, []Claim{}); !errors.Is(err, ErrStatement) {
			t.Fatal(err)
		}
		if _, err := b.Prove([]Artifact{leaf}, nil, []Claim{{Key: [32]byte{9}}}); err == nil {
			t.Fatal("created uncovered claim")
		}
		if _, err := b.Prove(make([]Artifact, 17), nil, nil); !errors.Is(err, ErrBudget) {
			t.Fatal(err)
		}
		if _, err := b.Prove(nil, make([]SignedMessage, 257), nil); !errors.Is(err, ErrBudget) {
			t.Fatal(err)
		}
		again, err := b.SignFixture([32]byte{1}, a.Claim.Message)
		if err != nil || !bytes.Equal(again.Signature, a.Signature) || again.Claim != a.Claim {
			t.Fatal("deterministic fixture changed", err)
		}
	})
	t.Run("merge-tree", func(t *testing.T) {
		children := make([]Artifact, 17)
		for i := range children {
			children[i] = leaf
		}
		merged, err := b.Merge(children)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Verify(merged.Proof, leaf.Claims); err != nil {
			t.Fatal(err)
		}
		if _, err := b.Merge(make([]Artifact, 257)); !errors.Is(err, ErrBudget) {
			t.Fatal(err)
		}
	})
	t.Run("union-with-new-signature", func(t *testing.T) {
		merged, err := b.Prove([]Artifact{pruned}, []SignedMessage{a}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Verify(merged.Proof, leaf.Claims); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("XMSS-claim-is-not-SPHINCS", func(t *testing.T) {
		k, err := leanpq.XmssSecretKeyFromSeed([32]byte{7})
		if err != nil {
			t.Fatal(err)
		}
		defer k.Close()
		pk, err := k.PublicKey()
		if err != nil {
			t.Fatal(err)
		}
		msg := [32]byte{1}
		sig, err := k.Sign(msg, 0)
		if err != nil {
			t.Fatal(err)
		}
		mixed, err := leanpq.AggregateSignatures(nil, []leanpq.XmssSignedMessage{{PublicKey: pk, Message: msg, Signature: sig}}, []leanpq.SphincsSignedMessage{{PublicKey: a.Claim.Key, Message: a.Claim.Message, Signature: leanpq.SphincsSignature(a.Signature)}})
		if err != nil {
			t.Fatal(err)
		}
		defer mixed.Close()
		proof, err := mixed.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Verify(proof, []Claim{a.Claim}); err == nil {
			t.Fatal("accepted hidden XMSS claim")
		}
	})
}

func TestProvePreflightBudget(t *testing.T) {
	b, err := New(2)
	if err != nil {
		t.Fatal(err)
	}
	// Invalid proof bytes must never reach native import when the combined
	// statement already exceeds the local input budget.
	claims := make([]Claim, MaxClaims+1)
	for i := range claims {
		claims[i].Key[0] = 1
		claims[i].Message[0] = byte(i)
		claims[i].Message[1] = byte(i >> 8)
		claims[i].Message[2] = byte(i >> 16)
	}
	children := []Artifact{{Proof: []byte{0}, Claims: claims[:MaxClaims/2]}, {Proof: []byte{0}, Claims: claims[MaxClaims/2:]}}
	if _, err := b.Prove(children, nil, nil); !errors.Is(err, ErrBudget) {
		t.Fatalf("union budget not checked before native import: %v", err)
	}
	if _, err := b.Prove(children[:1], nil, []Claim{{Key: [32]byte{9}}}); !errors.Is(err, ErrStatement) {
		t.Fatalf("uncovered selection reached native import: %v", err)
	}
}

func BenchmarkLeanVM(b *testing.B) {
	backend, err := New(2)
	if err != nil {
		b.Fatal(err)
	}
	a, err := backend.SignFixture([32]byte{1}, [32]byte{2})
	if err != nil {
		b.Fatal(err)
	}
	c, err := backend.SignFixture([32]byte{3}, [32]byte{4})
	if err != nil {
		b.Fatal(err)
	}
	leaf, err := backend.Prove(nil, []SignedMessage{a, c}, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("sign_fixture_including_keygen", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := backend.SignFixture([32]byte{1}, [32]byte{2}); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("raw_verify", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if err := backend.VerifySignature(a); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("aggregate_two", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := backend.Prove(nil, []SignedMessage{a, c}, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("aggregate_verify", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if err := backend.Verify(leaf.Proof, leaf.Claims); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("prune_one", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := backend.Prove([]Artifact{leaf}, nil, []Claim{a.Claim}); err != nil {
				b.Fatal(err)
			}
		}
	})
}
