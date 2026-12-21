package public8288

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
)

func TestInterop(t *testing.T) {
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
	if !valid(v.Control) {
		t.Fatal("control rejected")
	}
	for name, wire := range v.Reject {
		if valid(wire) {
			t.Error("accepted", name)
		}
	}
	proofs := map[string][]byte{"absent": nil, "null": nil, "empty": {}, "v6": read(t, "v6.proof"), "v7": read(t, "v7.proof"), "limit": make([]byte, 1<<20), "over": make([]byte, 1<<20+1)}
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
				if (got != nil && len(got) <= dep.MaxProofBytes && (len(got) == 0) == (len(deps) == 0)) != test.Commitments {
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
}
