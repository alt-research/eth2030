//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package pq8288

import (
	"bytes"
	"errors"
	shared "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/pqlab/crypto"
	"testing"
)

var labVerifiers = shared.Verifiers{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: labVerifier}

func signedFixture(t *testing.T, b *leanvm.Backend, seed [32]byte, nonce uint64) (*types.FrameProof12714, leanvm.SignedMessage) {
	t.Helper()
	probe, err := b.SignFixture(seed, [32]byte{})
	if err != nil {
		t.Fatal(err)
	}
	p := fixture()
	p.Nonce = nonce
	copy(p.Frames[0].Data[:32], probe.Claim.Key[:])
	h, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	s, err := b.SignFixture(seed, h)
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data[64:], s.Signature)
	return p, s
}

func TestFreshPQHasClaimAuthorization(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, s := signedFixture(t, b, [32]byte{4}, 0)
	x := mustNew(t, p, Proof040)
	if err := x.AuthorizePQ(labVerifiers, s.Claim.Key); err != nil {
		t.Fatal(err)
	}
	claims, err := x.VerifyProtocolClaims(labVerifiers)
	if err != nil {
		t.Fatal(err)
	}
	var word [32]byte
	copy(word[12:], labVerifier[:])
	h, _ := x.SigningHash()
	if !claims.HasClaim(word, s.Claim.Key, h) || claims.HasClaim(word, s.Claim.Key, [32]byte{}) {
		t.Fatal("zero sentinel leaked into HASCLAIM")
	}
	word[0] = 1
	if claims.HasClaim(word, s.Claim.Key, h) {
		t.Fatal("verifier word truncated")
	}
	if err := x.AuthorizePQ(labVerifiers, [32]byte{99}); err == nil {
		t.Fatal("wrong wallet key authorized")
	}
	for _, name := range []string{"signature", "message", "key", "body", "chain", "nonce", "fee", "gas", "verifier", "unverified-extra"} {
		t.Run(name, func(t *testing.T) {
			q, err := x.CompleteCopy()
			if err != nil {
				t.Fatal(err)
			}
			switch name {
			case "signature":
				q.Frames[0].Data[777] ^= 1
			case "message":
				q.Frames[0].Data[63] = 1
			case "key":
				q.Frames[0].Data[0] ^= 1
			case "body":
				q.Frames[1].Data = []byte{1}
			case "chain":
				q.ChainID.Add(q.ChainID, q.ChainID)
			case "nonce":
				q.Nonce++
			case "fee":
				q.Fees.MaxFee.Add(q.Fees.MaxFee, q.Fees.MaxFee)
			case "gas":
				q.Frames[0].Limits.Execution = 13299
			case "verifier":
				q.Frames[0].Target = &labVerifiers.P256
			case "unverified-extra":
				bad := q.Frames[0]
				bad.Data = bytes.Clone(bad.Data)
				bad.Data[400] ^= 1
				q.Frames = append([]types.Frame8141{q.Frames[0], bad}, q.Frames[1:]...)
			}
			y, err := New(q, Proof040)
			if err != nil {
				return
			}
			if err := y.AuthorizePQ(labVerifiers, s.Claim.Key); err == nil {
				t.Fatal("invalid transaction/policy accepted")
			}
		})
	}
	// An explicit-message claim keeps its proof valid under frame reorder and
	// duplicates, but does not authorize the transaction signing hash.
	q, _ := x.CompleteCopy()
	copy(q.Frames[0].Data[32:64], s.Claim.Message[:])
	q.Frames = append([]types.Frame8141{q.Frames[0], q.Frames[0]}, q.Frames[1:]...)
	y := mustNew(t, q, Proof040)
	set, err := y.VerifyProtocolClaims(labVerifiers)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.set) != 1 {
		t.Fatal("duplicate claims inflated threshold")
	}
	if err := y.AuthorizePQ(labVerifiers, s.Claim.Key); err == nil {
		t.Fatal("unrelated explicit-message signature authorized modified transaction")
	}
	bad := q.Frames[0]
	bad.Data = bytes.Clone(bad.Data)
	bad.Data[500] ^= 1
	q.Frames[1] = bad
	z := mustNew(t, q, Proof040)
	if partial, err := z.VerifyProtocolClaims(labVerifiers); err == nil || partial != nil {
		t.Fatal("invalid later proof exposed a partially verified claim set")
	}
}

func TestFreshPQStrippingExactAggregateAndSharedPrune(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, a := signedFixture(t, b, [32]byte{5}, 0)
	q, c := signedFixture(t, b, [32]byte{6}, 1)
	x := mustNew(t, p, Aggregation870)
	y := mustNew(t, q, Aggregation870)
	xs, err := x.Strip([]int{0}, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	ys, err := y.Strip([]int{0}, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := b.Prove(nil, []leanvm.SignedMessage{a, c}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockProof(b, []*Transaction{xs, ys}, labVerifier, proof.Proof); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockProof(b, []*Transaction{xs}, labVerifier, proof.Proof); err == nil {
		t.Fatal("superset accepted")
	}
	// Keeping one of two transactions that share a claim still requires it.
	deps, err := BlockDependencies([]*Transaction{xs, xs}, labVerifier)
	if err != nil || len(deps) != 1 {
		t.Fatal(err)
	}
	pruned, err := b.Prove([]leanvm.Artifact{proof}, nil, deps)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockProof(b, []*Transaction{xs, xs}, labVerifier, pruned.Proof); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockProof(b, []*Transaction{xs, ys}, labVerifier, pruned.Proof); err == nil {
		t.Fatal("missing claim accepted")
	}
	if err := VerifyBlockProof(nil, []*Transaction{xs}, labVerifier, pruned.Proof); !errors.Is(err, leanvm.ErrUnavailable) {
		t.Fatal("backend failure reported as validity", err)
	}
	if err := VerifyBlockProof(b, []*Transaction{x, ys}, labVerifier, pruned.Proof); err == nil {
		t.Fatal("proof for inline rather than stripped set accepted")
	}
}
