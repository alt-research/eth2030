package types

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"github.com/ethereum/go-ethereum/rlp"
	"os"
	"strings"
	"testing"
)

func vectors8288(t *testing.T) map[string]struct{ Complete, Stripped, SignatureHash, PrivateTransactionID, MergedProofID, Key, ResolvedMessage, DepsHash string } {
	t.Helper()
	raw, err := os.ReadFile("../../../specs/hegota/experiments/pq8288-genesis/codec-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Cases map[string]struct {
			Complete             string `json:"complete"`
			Stripped             string `json:"stripped"`
			SignatureHash        string `json:"signature_hash"`
			PrivateTransactionID string `json:"private_transaction_id"`
			MergedProofID        string `json:"merged_proof_id"`
			Key                  string `json:"key"`
			ResolvedMessage      string `json:"resolved_message"`
			DepsHash             string `json:"deps_hash"`
		}
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	result := make(map[string]struct{ Complete, Stripped, SignatureHash, PrivateTransactionID, MergedProofID, Key, ResolvedMessage, DepsHash string })
	for name, v := range document.Cases {
		result[name] = struct{ Complete, Stripped, SignatureHash, PrivateTransactionID, MergedProofID, Key, ResolvedMessage, DepsHash string }{v.Complete, v.Stripped, v.SignatureHash, v.PrivateTransactionID, v.MergedProofID, v.Key, v.ResolvedMessage, v.DepsHash}
	}
	return result
}
func unhex8288(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPQ8288IndependentPrivateGenesisCodecAndIdentity(t *testing.T) {
	for name, v := range vectors8288(t) {
		t.Run(name, func(t *testing.T) {
			full, err := DecodeProofClaimsAtRevision(unhex8288(t, v.Complete), LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			original := bytes.Clone(full.Frames[0].Data)
			merged, err := full.IdentifyingHash()
			if err != nil || merged != HexToHash(v.MergedProofID) {
				t.Fatal("merged PROOF identity changed", merged, err)
			}
			stripped, err := full.StripProofs8288([]int{0})
			if err != nil {
				t.Fatal(err)
			}
			raw, err := stripped.Encode()
			if err != nil || !bytes.Equal(raw, unhex8288(t, v.Stripped)) {
				t.Fatal("independent stripped encoding", err)
			}
			if !bytes.Equal(original, full.Frames[0].Data) {
				t.Fatal("stripping mutated the complete witness")
			}
			if _, err := stripped.IdentifyingHash(); err == nil {
				t.Fatal("manufactured witness-bound identity from stripped data")
			}
			fullGas, err := full.GasBudget()
			if err != nil {
				t.Fatal(err)
			}
			strippedGas, err := stripped.GasBudget()
			if err != nil || fullGas != strippedGas {
				t.Fatal("stripping changed gas", err)
			}
			deps, err := stripped.StrippedDependencies8288()
			if err != nil || len(deps) != 1 || deps[0].Key != HexToHash(v.Key) || deps[0].Message != HexToHash(v.ResolvedMessage) {
				t.Fatal("incorrect transaction-derived statement", deps, err)
			}
			hash, err := DependenciesHash8288(deps)
			if err != nil || hash != HexToHash(v.DepsHash) {
				t.Fatal("independent dependency commitment", hash, err)
			}
			for _, wire := range []string{v.Complete, v.Stripped} {
				tx, err := DecodeTxRLP(unhex8288(t, wire))
				if err != nil {
					t.Fatal(err)
				}
				if tx.UsesPQ8288() {
					t.Fatal("wire decoding activated private identity")
				}
				tx.BindProofClaims()
				_ = tx.Hash() // A previous historical cache cannot poison the private identity.
				if err := tx.BindPQ8288(); err != nil {
					t.Fatal(err)
				}
				if tx.Hash() != HexToHash(v.PrivateTransactionID) || tx.SigningHash() != HexToHash(v.SignatureHash) {
					t.Fatal("private stable identity mismatch")
				}
				frame := tx.Inner().(*FrameTx8141)
				ext := FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision}
				if wire == v.Stripped && frame.ValidateWithExtensions(ext) == nil {
					t.Fatal("stripped frame accepted without profile")
				}
				ext.PQ8288 = true
				if err := frame.ValidateWithExtensions(ext); err != nil {
					t.Fatal(err)
				}
				encoded, err := EncodeFrameTx8141(frame)
				if err != nil || !bytes.Equal(encoded, unhex8288(t, wire)) {
					t.Fatal("native trie bytes changed", err)
				}
			}
		})
	}
}

func TestPQ8288StrippingRejectsIneligibleFramesAndKeepsOldProfiles(t *testing.T) {
	for _, v := range vectors8288(t) {
		for _, name := range []string{"read", "commit", "wrong-verifier", "low-gas", "zero-key", "length", "state-gas"} {
			t.Run(name, func(t *testing.T) {
				p, err := DecodeProofClaimsAtRevision(unhex8288(t, v.Complete), LatestProofClaimsRevision)
				if err != nil {
					t.Fatal(err)
				}
				switch name {
				case "read":
					p.Frames[0].Flags = ProofReadFlag12714
				case "commit":
					p.Frames[0].Flags = ProofCommitFlag12714
				case "wrong-verifier":
					a := Address{19: 1}
					p.Frames[0].Target = &a
				case "low-gas":
					p.Frames[0].Limits.Execution--
				case "zero-key":
					clear(p.Frames[0].Data[:32])
				case "length":
					p.Frames[0].Data = p.Frames[0].Data[:len(p.Frames[0].Data)-1]
				case "state-gas":
					p.Frames[0].Limits.State = 1
				}
				if _, err := p.StripProofs8288([]int{0}); err == nil {
					t.Fatal("ineligible proof stripped")
				}
			})
		}
		break
	}
}

func TestPQ8288BoundedStrippedPairsAndCanonicalDependencyOrder(t *testing.T) {
	d1 := Dependency8288{Key: Hash{2}, Message: Hash{1}}
	d2 := Dependency8288{Key: Hash{1}, Message: Hash{2}}
	deps, err := CanonicalDependencies8288([]Dependency8288{d2, d1, d1})
	if err != nil || len(deps) != 2 || deps[0] != d1 {
		t.Fatal(deps, err)
	}
	for _, bad := range [][]Dependency8288{{d2, d1}, {d1, d1}, {{}}} {
		if _, err := DependenciesHash8288(bad); err == nil {
			t.Fatal("noncanonical list committed")
		}
	}
	for _, v := range vectors8288(t) {
		fields, frames, err := proofRawFields8288(unhex8288(t, v.Stripped))
		if err != nil {
			t.Fatal(err)
		}
		frames[0][5], err = rlp.EncodeToBytes(make([][]byte, 100000))
		if err != nil {
			t.Fatal(err)
		}
		bad, err := packProofFields8288(fields, frames)
		if err != nil {
			t.Fatal(err)
		}
		allocations := testing.AllocsPerRun(3, func() { _, err = DecodeProof12714(bad) })
		if err == nil || allocations > 160 {
			t.Fatal("oversized stripped pair allocated before rejection", allocations, err)
		}
		break
	}
}
