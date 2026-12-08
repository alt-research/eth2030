package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func TestInclusionMaterialCanonicalBoundsAndAvailableEmpty(t *testing.T) {
	digest, err := DependenciesHash(nil)
	if err != nil {
		t.Fatal(err)
	}
	empty := InclusionMaterial{Transactions: [][]byte{}, DependenciesHash: digest, Proof: []byte{}}
	raw, err := EncodeInclusionMaterial(empty)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeInclusionMaterial(raw)
	if err != nil || decoded.Transactions == nil || decoded.Proof == nil || len(decoded.Transactions) != 0 || len(decoded.Proof) != 0 {
		t.Fatal("available-empty lost", decoded, err)
	}
	verified, err := BuildInclusionProof(t.Context(), nil, [][]byte{}, extensions(), nil, nil)
	if err != nil {
		t.Fatal("empty IL needs no prover", err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := BuildInclusionProof(canceled, nil, [][]byte{}, extensions(), nil, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatal("canceled empty production published authority", err)
	}
	if _, err := BuildInclusionProof(t.Context(), nil, [][]byte{}, types.FrameExtensions{}, nil, nil); !errors.Is(err, ErrRejected) {
		t.Fatal("wrong profile published authority", err)
	}
	got, err := verified.Material()
	if err != nil || got.DependenciesHash != digest || got.Transactions == nil || got.Proof == nil {
		t.Fatal("empty export", err)
	}
	if zero, err := new(VerifiedInclusion).Material(); !errors.Is(err, ErrUnavailable) || zero.Proof != nil {
		t.Fatal("zero value exported authority", err)
	}
	for _, bad := range []InclusionMaterial{
		{}, {Transactions: [][]byte{}, Proof: nil},
		{Transactions: [][]byte{{}}, Proof: []byte{}},
		{Transactions: [][]byte{make([]byte, MaxInclusionTransactionBytes+1)}, Proof: []byte{}},
		{Transactions: [][]byte{}, Proof: make([]byte, MaxProofBytes+1)},
	} {
		if _, err := EncodeInclusionMaterial(bad); err == nil {
			t.Fatal("invalid material encoded")
		}
	}
	oversizedProof, _ := rlp.EncodeToBytes([]any{[][]byte{}, digest, make([]byte, MaxProofBytes+1)})
	oversizedTransactions, _ := rlp.EncodeToBytes([]any{[][]byte{make([]byte, MaxInclusionTransactionBytes+1)}, digest, []byte{}})
	zeroTransaction, _ := rlp.EncodeToBytes([]any{[][]byte{{}}, digest, []byte{}})
	shortDigest, _ := rlp.EncodeToBytes([]any{[][]byte{}, []byte{1}, []byte{}})
	extraField, _ := rlp.EncodeToBytes([]any{[][]byte{}, digest, []byte{}, uint64(1)})
	excessiveItems := make([][]byte, MaxInclusionTransactionBytes+1)
	for i := range excessiveItems {
		excessiveItems[i] = []byte{1}
	}
	tooMany, _ := rlp.EncodeToBytes([]any{excessiveItems, digest, []byte{}})
	for _, bad := range [][]byte{nil, {0xc0}, append(bytes.Clone(raw), 0), oversizedProof, oversizedTransactions, zeroTransaction, shortDigest, extraField, tooMany, make([]byte, MaxInclusionMaterialBytes+1)} {
		if _, err := DecodeInclusionMaterial(bad); !errors.Is(err, ErrRejected) {
			t.Fatal("invalid wire material", err)
		}
	}
}

func TestInclusionMaterialExportDoesNotBorrowVerifiedProofOrTransactions(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	digest, _ := DependenciesHash(deps)
	// This unit test exercises ownership/codec only; the native campaign separately
	// verifies the actual circuit and complete17-claim IL proof with the real SDK.
	verified, err := VerifyInclusionProof(t.Context(), new(faultBackend), [][]byte{wire}, digest, []byte{1}, extensions())
	if err != nil {
		t.Fatal(err)
	}
	material, err := verified.Material()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := EncodeInclusionMaterial(material)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeInclusionMaterial(raw)
	if err != nil {
		t.Fatal(err)
	}
	material.Transactions[0][0] ^= 1
	material.Proof[0] ^= 1
	decoded.Transactions[0][0] ^= 1
	decoded.Proof[0] ^= 1
	fresh, err := verified.Material()
	if err != nil || !bytes.Equal(fresh.Transactions[0], wire) || !bytes.Equal(fresh.Proof, []byte{1}) || fresh.DependenciesHash != types.Hash(digest) {
		t.Fatal("borrowed output corrupted authority", err)
	}
}
