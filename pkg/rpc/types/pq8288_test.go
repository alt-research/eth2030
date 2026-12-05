package rpctypes

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestPQ8288RPCExposesIndependentHeaderCommitmentsAndPreservesOldHeaders(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/hegota/experiments/pq8288-genesis/header-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct {
		HeaderRLP  string `json:"header_rlp"`
		HeaderHash string `json:"header_hash"`
		ProofHash  string `json:"dependency_proof_hash"`
		DepsHash   string `json:"block_deps_hash"`
		OldRLP     string `json:"old_header_rlp"`
		OldHash    string `json:"old_header_hash"`
	}
	if err := json.Unmarshal(raw, &vector); err != nil {
		t.Fatal(err)
	}
	decode := func(s string) *types.Header {
		data, err := hex.DecodeString(s[2:])
		if err != nil {
			t.Fatal(err)
		}
		h, err := types.DecodeHeaderRLP(data)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	for _, old := range []bool{false, true} {
		h, expectedHash := decode(vector.HeaderRLP), vector.HeaderHash
		if old {
			h, expectedHash = decode(vector.OldRLP), vector.OldHash
		}
		block := types.NewBlock(h, &types.Body{})
		for _, view := range []any{FormatHeader(h), FormatBlock(block, false), FormatBlock(block, true)} {
			encoded, err := json.Marshal(view)
			if err != nil {
				t.Fatal(err)
			}
			var result map[string]any
			if err := json.Unmarshal(encoded, &result); err != nil {
				t.Fatal(err)
			}
			if result["hash"] != expectedHash {
				t.Fatal("independent existing header hash changed")
			}
			if old {
				if _, exists := result["dependencyProofHash"]; exists {
					t.Fatal("old header acquired dependency proof commitment")
				}
				if _, exists := result["blockDepsHash"]; exists {
					t.Fatal("old header acquired dependency list commitment")
				}
			} else if result["dependencyProofHash"] != vector.ProofHash || result["blockDepsHash"] != vector.DepsHash {
				t.Fatal("RPC omitted independently frozen header commitments")
			}
		}
	}
}
