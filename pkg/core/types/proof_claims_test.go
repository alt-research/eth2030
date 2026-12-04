package types

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestProofClaimsOfficialIdentifyingHashVectors(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/hegota/experiments/proof-hasclaim-native/transaction-hash-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ Name, RawTransaction, SigHash, TxHash string }
	if err = json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 5 {
		t.Fatalf("missing official vectors: %d", len(vectors))
	}
	for _, v := range vectors {
		t.Run(v.Name, func(t *testing.T) {
			wire, err := hex.DecodeString(strings.TrimPrefix(v.RawTransaction, "0x"))
			if err != nil {
				t.Fatal(err)
			}
			tx, err := DecodeTxRLP(wire)
			if err != nil {
				t.Fatal(err)
			}
			historical := tx.Hash() // Exercise a structural hash read before selected binding.
			tx.BindProofClaims()
			if tx.Hash() != HexToHash(v.TxHash) || tx.SigningHash() != HexToHash(v.SigHash) {
				t.Fatal("official hash mismatch", tx.Hash(), tx.SigningHash())
			}
			original, err := tx.EncodeRLP()
			if err != nil || !bytes.Equal(original, wire) {
				t.Fatal("hash preimage replaced trie payload", err)
			}
			plain, err := DecodeTxRLP(original)
			if err != nil || plain.Hash() != historical {
				t.Fatal("historical decoding changed", err)
			}
		})
	}
}

func TestProofClaimsRejectReadWithoutChangingHistoricalProfile(t *testing.T) {
	p := &FrameProof12714{Frames: []Frame8141{{Mode: 4, Flags: ProofReadFlag12714, Data: append([]byte{1}, make([]byte, 63)...), Limits: FrameGasLimits{Execution: 10000}}}}
	f := NewFrameTransaction12714(p).Inner().(*FrameTx8141)
	if err := f.ValidateWithExtensions(FrameExtensions{Proof12714: true}); err != nil {
		t.Fatal(err)
	}
	if err := f.ValidateWithExtensions(FrameExtensions{Proof12714: true, ProofClaims: true}); err == nil {
		t.Fatal("latest profile admitted READ flag")
	}
}
