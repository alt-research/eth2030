package types

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestPQ8288IndependentHeaderAndOutOfBodyProofAvailability(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/hegota/experiments/pq8288-genesis/header-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct {
		Proof      string `json:"proof"`
		ProofHash  string `json:"dependency_proof_hash"`
		DepsHash   string `json:"block_deps_hash"`
		HeaderRLP  string `json:"header_rlp"`
		HeaderHash string `json:"header_hash"`
		OldRLP     string `json:"old_header_rlp"`
		OldHash    string `json:"old_header_hash"`
	}
	if err := json.Unmarshal(raw, &vector); err != nil {
		t.Fatal(err)
	}
	old, err := DecodeHeaderRLP(unhex8288(t, vector.OldRLP))
	if err != nil {
		t.Fatal(err)
	}
	if old.Hash() != HexToHash(vector.OldHash) || old.DependencyProofHash != nil || old.BlockDepsHash != nil {
		t.Fatal("old header changed")
	}
	header, err := DecodeHeaderRLP(unhex8288(t, vector.HeaderRLP))
	if err != nil {
		t.Fatal(err)
	}
	if header.DependencyProofHash == nil || *header.DependencyProofHash != HexToHash(vector.ProofHash) || header.BlockDepsHash == nil || *header.BlockDepsHash != HexToHash(vector.DepsHash) || header.DependencyWitnessesHash != nil {
		t.Fatal("new commitments decoded into a different profile")
	}
	encoded, err := header.EncodeRLP()
	if err != nil || !bytes.Equal(encoded, unhex8288(t, vector.HeaderRLP)) || header.Hash() != HexToHash(vector.HeaderHash) {
		t.Fatal("independent header commitment differs", err)
	}
	copied := header.Copy()
	copied.DependencyProofHash[0] ^= 1
	copied.BlockDepsHash[0] ^= 1
	if *header.DependencyProofHash != HexToHash(vector.ProofHash) || *header.BlockDepsHash != HexToHash(vector.DepsHash) {
		t.Fatal("header copy aliases commitments")
	}
	block := NewBlock(header, &Body{Withdrawals: []*Withdrawal{}})
	if _, ok := block.DependencyProof8288(); ok {
		t.Fatal("unavailable proof invented")
	}
	proof := unhex8288(t, vector.Proof)
	attached, err := block.WithDependencyProof8288(proof)
	if err != nil {
		t.Fatal(err)
	}
	proof[0] ^= 1
	stored, ok := attached.DependencyProof8288()
	if !ok || !bytes.Equal(stored, unhex8288(t, vector.Proof)) {
		t.Fatal("proof input aliases storage")
	}
	stored[0] ^= 1
	stored, _ = attached.DependencyProof8288()
	if !bytes.Equal(stored, unhex8288(t, vector.Proof)) {
		t.Fatal("proof getter aliases storage")
	}
	wire, err := attached.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(wire, stored) {
		t.Fatal("proof bytes appended to RLP body")
	}
	restored, err := DecodeBlockRLP(wire)
	if err != nil || restored.Hash() != attached.Hash() {
		t.Fatal("RLP block commitment changed", err)
	}
	if _, ok := restored.DependencyProof8288(); ok {
		t.Fatal("RLP body manufactured an availability record")
	}
	empty, err := block.WithDependencyProof8288(nil)
	if err != nil {
		t.Fatal(err)
	}
	if proof, ok := empty.DependencyProof8288(); !ok || len(proof) != 0 {
		t.Fatal("explicit empty proof differs from unavailable")
	}
	if _, err := block.WithDependencyProof8288(make([]byte, PQ8288MaxProofBytes+1)); err == nil {
		t.Fatal("unbounded proof attachment")
	}
	bad := header.Copy()
	bad.BlockDepsHash = nil
	if _, err := bad.EncodeRLP(); err == nil {
		t.Fatal("partial commitments accepted")
	}
	bad = header.Copy()
	bad.DependencyWitnessesHash = &EmptyRootHash
	if _, err := bad.EncodeRLP(); err == nil {
		t.Fatal("incompatible 8504/8288 commitments accepted")
	}
}
