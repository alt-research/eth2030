package public8288

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/ssz"
)

func TestInterop(t *testing.T) {
	observed := observeInterop(t)
	if len(observed) != 72 {
		t.Fatal("incomplete observations")
	}
}

func observeInterop(t *testing.T) map[string]any {
	observed := make(map[string]any)
	var v struct {
		Control string
		Reject  map[string]string
		Engine  []struct {
			Transactions, Proof string
			Commitments         bool
		}
	}
	raw, err := os.ReadFile("interop.json")
	if err != nil || json.Unmarshal(raw, &v) != nil || len(v.Reject) != 20 || len(v.Engine) != 21 {
		t.Fatal("interop corpus", err)
	}
	c := p0(t)
	valid := func(wire string) bool {
		x, e := types.DecodeTxRLP(unhex(wire))
		if e != nil {
			return false
		}
		c.BindProofTransaction(x, 0)
		f, ok := x.Inner().(*types.FrameTx8141)
		return ok && f.ValidateWithExtensions(c.FrameExtensions(0)) == nil
	}
	observed["control"] = valid(v.Control)
	if observed["control"] != true {
		t.Fatal("control rejected")
	}
	var invalid map[string]string
	if err := json.Unmarshal(read(t, "invalid.json"), &invalid); err != nil {
		t.Fatal(err)
	}
	for group, wires := range map[string]map[string]string{"reject": v.Reject, "invalid": invalid} {
		for name, wire := range wires {
			key := group + "/" + name
			observed[key] = valid(wire)
			if observed[key] == true {
				t.Error("accepted", name)
			}
		}
	}
	var all []*types.Transaction
	for _, row := range runtimeVectors(t).Cases {
		tx := decode(t, c, unhex(row.Wire))
		all = append(all, tx)
		frame := tx.Inner().(*types.FrameTx8141)
		hash, err := frame.ProofProfile12714().SigningHash40()
		if err != nil {
			t.Fatal(err)
		}
		deps, err := frame.PublicDependencies()
		if err != nil {
			t.Fatal(err)
		}
		resolved := []string{}
		for union := types.PublicUnion(deps); len(union) > 0; union = union[90:] {
			resolved = append(resolved, hex.EncodeToString(union[:90]))
		}
		id := tx.Hash()
		observed["valid/"+row.Name] = map[string]any{"hash40": hex.EncodeToString(hash[:]), "tx_hash": hex.EncodeToString(id[:]), "deps": resolved, "proof_gas": uint64(len(deps)) * types.DependencyProofGas8288}
	}
	proofs := map[string][]byte{"absent": nil, "null": nil, "empty": {}, "v6": read(t, "v6.proof"), "v7": read(t, "v7.proof"), "limit": make([]byte, 1<<20), "over": make([]byte, 1<<20+1)}
	candidate := types.NewBlock(&types.Header{Number: big.NewInt(1)}, &types.Body{Transactions: all})
	block, e := dep.AttachPayloadProof(candidate, proofs["v6"], c.FrameExtensions(0))
	if e != nil {
		t.Fatal(e)
	}
	observed["dependency_proof_hash"] = hex.EncodeToString(block.Header().DependencyProofHash[:])
	observed["block_deps_hash"] = hex.EncodeToString(block.Header().BlockDepsHash[:])
	for name, b := range map[string][]byte{"ssz_proof_root": proofs["v6"], "empty_ssz_proof_root": {}} {
		root := ssz.MixInLength(ssz.Merkleize(ssz.Pack(b), dep.MaxProofBytes/ssz.BytesPerChunk), uint64(len(b)))
		observed[name] = hex.EncodeToString(root[:])
	}
	for _, test := range v.Engine {
		t.Run(test.Transactions+"-"+test.Proof, func(t *testing.T) {
			want, ok := proofs[test.Proof]
			if !ok {
				t.Fatal("unknown proof")
			}
			var txs [][]byte
			if test.Transactions == "all" {
				for _, x := range runtimeVectors(t).Cases {
					txs = append(txs, unhex(x.Wire))
				}
			} else if test.Transactions == "inline" {
				txs = append(txs, unhex(v.Control))
			} else if test.Transactions != "empty" {
				t.Fatal("unknown tx set")
			}
			var p payload.ExecutionPayloadV3
			p.Transactions = txs
			var deps []types.PublicDependency
			for _, raw := range txs {
				rows, e := decode(t, c, raw).Inner().(*types.FrameTx8141).PublicDependencies()
				if e != nil {
					t.Fatal(e)
				}
				deps = append(deps, rows...)
			}
			var b payload.ExecutionPayloadBodyV3
			b.Transactions = txs
			for _, obj := range []any{&p, &b} {
				data, e := json.Marshal(obj)
				if e != nil {
					t.Fatal(e)
				}
				var m map[string]json.RawMessage
				if e = json.Unmarshal(data, &m); e != nil {
					t.Fatal(e)
				}
				delete(m, "dependencyProof")
				if test.Proof == "null" {
					m["dependencyProof"] = json.RawMessage("null")
				} else if want != nil {
					m["dependencyProof"], _ = json.Marshal("0x" + hex.EncodeToString(want))
				}
				data, e = json.Marshal(m)
				if e != nil {
					t.Fatal(e)
				}
				p.DependencyProof = []byte{1}
				b.DependencyProof = []byte{1}
				if e = json.Unmarshal(data, obj); e != nil {
					t.Fatal(e)
				}
				got := p.DependencyProof
				if obj == &b {
					got = b.DependencyProof
				}
				if (got == nil) != (want == nil) || !bytes.Equal(got, want) {
					t.Fatal("presence or bytes changed")
				}
				// Shape only. A v7 proof can be committed but must fail native v6 verification.
				shape := got != nil && len(got) <= dep.MaxProofBytes && (len(got) == 0) == (len(deps) == 0)
				observed["shape/"+test.Transactions+"/"+test.Proof] = shape
				if shape != test.Commitments {
					t.Fatal("commitment shape")
				}
				out, e := json.Marshal(obj)
				if e != nil {
					t.Fatal(e)
				}
				if want == nil {
					if obj == &p {
						delete(m, "dependencyProof")
					} else {
						m["dependencyProof"] = json.RawMessage("null")
					}
				}
				var back map[string]json.RawMessage
				if json.Unmarshal(out, &back) != nil || !bytes.Equal(back["dependencyProof"], m["dependencyProof"]) {
					t.Fatal("proof re-encoding")
				}
			}
		})
	}
	return observed
}
