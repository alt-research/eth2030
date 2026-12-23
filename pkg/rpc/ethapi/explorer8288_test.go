package ethapi

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/rpc/internal/testutil"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

type explorerHistory struct {
	*testutil.MockBackend
	proof             []byte
	available, active bool
	err               error
}

func (h *explorerHistory) ExplorerProof8288(*types.Block) ([]byte, bool, bool, error) {
	return h.proof, h.available, h.active, h.err
}

func TestExplorerAggregation8288(t *testing.T) {
	const fixtures = "../../research/public8288/fixtures/"
	read := func(name string) []byte {
		b, e := os.ReadFile(fixtures + name)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	var v struct {
		Cases []struct{ Name, Wire string }
		Deps  string `json:"block_deps_hash"`
		Proof string `json:"dependency_proof_hash"`
	}
	if err := json.Unmarshal(read("vectors.json"), &v); err != nil {
		t.Fatal(err)
	}
	h := &explorerHistory{MockBackend: testutil.NewMockBackend(), available: true, active: true, proof: read("v6.proof")}
	header := h.Headers[42].Copy()
	proof, deps := types.HexToHash(v.Proof), types.HexToHash(v.Deps)
	header.DependencyProofHash, header.BlockDepsHash = &proof, &deps
	body := &types.Body{Withdrawals: []*types.Withdrawal{}}
	for _, c := range v.Cases {
		wire, err := hex.DecodeString(c.Wire)
		if err != nil {
			t.Fatal(err)
		}
		tx, err := types.DecodeTxRLP(wire)
		if err != nil {
			t.Fatal(err)
		}
		if err = tx.BindProofClaimsAtRevision(types.Public8288Revision); err != nil {
			t.Fatal(err)
		}
		body.Transactions = append(body.Transactions, tx)
	}
	block := types.NewBlock(header, body)
	h.Blocks[42] = block
	api := NewEthAPI(h, nil)
	call := func(args ...any) *Response {
		req := &Request{Method: "eth_getBlockAggregation8288"}
		for _, a := range args {
			p, _ := json.Marshal(a)
			req.Params = append(req.Params, p)
		}
		return api.HandleRequest(req)
	}
	id := block.Hash().Hex()
	for _, r := range []*Response{call(), call("0x01"), call(id, nil), call(id, "true"), call(id, true, false)} {
		if r.Error == nil || r.Error.Code != ErrCodeInvalidParams {
			t.Fatalf("invalid request: %+v", r)
		}
	}
	get := func(args ...any) map[string]any {
		t.Helper()
		r := call(args...)
		if r.Error != nil {
			t.Fatal(r.Error)
		}
		return r.Result.(map[string]any)
	}
	m := get(id)
	if m["blockHash"] != id || m["proofAvailable"] != true || m["dependencyProof"] != nil || m["proofBytes"] != hexutil.EncodeUint64(uint64(len(h.proof))) || m["uniqueClaims"] != "0x10" || m["declarations"] != "0x13" || m["inlineProofs"] != "0x2" {
		t.Fatalf("unexpected counters: %v", m)
	}
	if get(id, true)["dependencyProof"] != hexutil.Encode(h.proof) {
		t.Fatal("missing requested proof")
	}
	// RLP includes the transaction and withdrawal lists, never the separate proof.
	encoded, err := block.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	want := hexutil.EncodeUint64(uint64(len(encoded)))
	for _, full := range []bool{false, true} {
		result, _ := json.Marshal(FormatBlock(block, full))
		var out struct{ Size string }
		if json.Unmarshal(result, &out) != nil || out.Size != want || formatBlockAsMap(block, full)["size"] != want {
			t.Fatal("block size", full, out.Size, want)
		}
	}
	h.active = false
	if r := call(id); r.Error != nil || string(r.Result.(json.RawMessage)) != "null" {
		t.Fatal("legacy profile misidentified")
	}
	h.active = true
	h.HistoryOldest = 43
	if r := call(id); r.Error == nil || r.Error.Code != ErrCodeHistoryPruned {
		t.Fatal("pruning bypassed")
	}
	h.HistoryOldest = 0
	h.proof[0] ^= 1
	if call(id).Error == nil {
		t.Fatal("accepted corrupt proof")
	}
	h.err = errors.New("read failure")
	h.proof = nil
	h.available = false
	if call(id).Error == nil {
		t.Fatal("ignored corrupt storage")
	}
	h.err = nil
	if m := get(id, true); m["proofAvailable"] != false || m["proofBytes"] != nil || m["dependencyProof"] != nil {
		t.Fatal("missing proof treated as empty")
	}
	h.available = true
	empty := types.Hash(crypto.Keccak256Hash(nil))
	header.BlockDepsHash = &empty
	bad := types.NewBlock(header, body)
	h.Blocks[42] = bad
	if call(bad.Hash().Hex()).Error == nil {
		t.Fatal("accepted wrong union")
	}
	header.DependencyProofHash = &empty
	b := types.NewBlock(header, nil)
	h.Blocks[42] = b
	if get(b.Hash().Hex(), true)["dependencyProof"] != "0x" {
		t.Fatal("missing empty proof")
	}
	if r := call(id); string(r.Result.(json.RawMessage)) != "null" || r.Error != nil {
		t.Fatal("substituted new head")
	}
}
