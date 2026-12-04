package leanvm

import (
	"errors"
	"testing"
)

func TestCanonicalClaimStatement(t *testing.T) {
	a := Claim{Key: [32]byte{1}, Message: [32]byte{2}}
	b := Claim{Key: [32]byte{2}, Message: [32]byte{1}}
	input := []Claim{a, b, a}
	cs, err := CanonicalClaims(input)
	if err != nil || len(cs) != 2 || cs[0] != b || cs[1] != a {
		t.Fatalf("message-key order: %v %v", cs, err)
	}
	cs[0] = a
	if input[1] != b {
		t.Fatal("aliased input")
	}
	if _, err := CanonicalClaims([]Claim{{}}); !errors.Is(err, ErrStatement) {
		t.Fatal(err)
	}
	if _, err := CanonicalClaims(make([]Claim, MaxClaims+1)); !errors.Is(err, ErrBudget) {
		t.Fatal(err)
	}
	for _, proof := range [][]byte{nil, make([]byte, MaxProofBytes+1)} {
		if _, err := checkProof(proof, []Claim{a}); !errors.Is(err, ErrProofSize) {
			t.Fatal(err)
		}
	}
	if _, err := checkProof([]byte{1}, nil); !errors.Is(err, ErrStatement) {
		t.Fatal(err)
	}
}
