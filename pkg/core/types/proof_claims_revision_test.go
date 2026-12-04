package types

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestProofClaimsMode3OfficialVectors(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/hegota/experiments/proof-claims-75fa26cc/transaction-hash-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ Name, RawTransaction, SigHash, TxHash string }
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 5 {
		t.Fatalf("expected five upstream cases, got %d", len(vectors))
	}
	for _, vector := range vectors {
		t.Run(vector.Name, func(t *testing.T) {
			wire, err := hex.DecodeString(strings.TrimPrefix(vector.RawTransaction, "0x"))
			if err != nil {
				t.Fatal(err)
			}
			profile, err := DecodeProofClaimsAtRevision(wire, LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			if err := profile.Validate(); err != nil {
				t.Fatal(err)
			}
			signing, err := profile.SigningHash()
			if err != nil || signing != HexToHash(vector.SigHash) {
				t.Fatal("upstream signing hash mismatch", signing, err)
			}
			identity, err := profile.IdentifyingHash()
			if err != nil || identity != HexToHash(vector.TxHash) {
				t.Fatal("upstream identity mismatch", identity, err)
			}
			encoded, err := profile.Encode()
			if err != nil || !bytes.Equal(encoded, wire) {
				t.Fatal("revision metadata changed trie bytes", err)
			}
			tx, err := DecodeTxRLP(wire)
			if err != nil {
				t.Fatal(err)
			}
			tx.BindProofClaims()
			if tx.Hash() != identity || tx.SigningHash() != signing {
				t.Fatal("native identity differs")
			}
			frame := tx.Inner().(*FrameTx8141)
			hasProof := frame.ProofCount12714() != 0
			latest := FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision}
			if err := frame.ValidateWithExtensions(latest); err != nil {
				t.Fatal(err)
			}
			if err := frame.ValidateWithExtensions(FrameExtensions{Proof12714: true, ProofClaims: true}); hasProof && err == nil {
				t.Fatal("mode 3 accepted by historical mode-4 authority")
			}
			if _, err := NewFrameTransactionClaimsAtRevision(profile, ProofClaimsRevision); hasProof && err == nil {
				t.Fatal("constructor silently aliased revisions")
			}
			selected, err := NewFrameTransactionClaimsAtRevision(profile, LatestProofClaimsRevision)
			if err != nil || selected.Hash() != identity {
				t.Fatal("selected constructor differs", err)
			}
		})
	}
}

func TestProofClaimsRevisionRejectsWrongModeAndProofReads(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/hegota/experiments/proof-hasclaim-native/transaction-hash-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ RawTransaction string }
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	var wire []byte
	var legacy *FrameProof12714
	for _, vector := range vectors {
		wire, _ = hex.DecodeString(strings.TrimPrefix(vector.RawTransaction, "0x"))
		legacy, err = DecodeProofClaimsAtRevision(wire, ProofClaimsRevision)
		if err != nil {
			t.Fatal(err)
		}
		if len(legacy.Frames) > 0 && legacy.Frames[0].Mode == ModeProof12714 {
			break
		}
	}
	if legacy == nil || legacy.Frames[0].Mode != ModeProof12714 {
		t.Fatal("missing historical proof fixture")
	}
	tx, err := NewFrameTransactionClaimsAtRevision(legacy, ProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Inner().(*FrameTx8141).ValidateWithExtensions(FrameExtensions{
		Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision,
	}); err == nil {
		t.Fatal("mode 4 accepted by mode-3 authority")
	}
	for _, revision := range []string{ProofClaimsRevision, LatestProofClaimsRevision} {
		selected, err := legacy.WithProofClaimsRevision(revision)
		if err != nil {
			t.Fatal(err)
		}
		selected.Frames = append([]Frame8141(nil), legacy.Frames...)
		selected.Frames[0].Mode = selected.ProofMode()
		selected.Frames[0].Flags |= ProofReadFlag12714
		if selected.Validate() == nil {
			t.Fatal("READ flag accepted by claims revision", revision)
		}
		if _, err := selected.FrameData(len(selected.Frames)-1, 0); err == nil {
			t.Fatal("claims proof bytes exposed", revision)
		}
	}
	if _, err := DecodeProofClaimsAtRevision(wire, "latest"); err == nil {
		t.Fatal("unpinned revision accepted")
	}
	if _, err := NewFrameTransactionClaimsAtRevision(nil, LatestProofClaimsRevision); err == nil {
		t.Fatal("nil profile accepted")
	}
}
