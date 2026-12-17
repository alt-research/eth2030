package public8288

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func p0(t *testing.T) *config.ChainConfig {
	t.Helper()
	c := *config.TestConfigHogota
	z := uint64(0)
	c.ChainID = big.NewInt(8288001)
	c.Proof12714Revision = types.Public8288Revision
	c.Proof12714Time, c.EIP8141ReservedNonceKeysTime = &z, &z
	c.Proof12714Verifiers = config.ProofClaimsVerifiers()
	c.Dependency8288 = &config.Dependency8288Config{Profile: dep.PublicProfile, Time: &z, SDKRevision: dep.PublicSDK, ProofProtocol: 6, VerifyingKey: types.HexToHash(dep.PublicVK)}
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
	return &c
}
func runtimeVectors(t *testing.T) set {
	t.Helper()
	var v set
	if err := json.Unmarshal(read(t, "vectors.json"), &v); err != nil {
		t.Fatal(err)
	}
	return v
}
func decode(t *testing.T, c *config.ChainConfig, wire []byte) *types.Transaction {
	t.Helper()
	x, e := types.DecodeTxRLP(wire)
	if e != nil {
		t.Fatal(e)
	}
	_ = x.Hash()
	c.BindProofTransaction(x, 0)
	if e = x.Inner().(*types.FrameTx8141).ValidateWithExtensions(c.FrameExtensions(0)); e != nil {
		t.Fatal(e)
	}
	return x
}
func TestP0Runtime(t *testing.T) {
	c := p0(t)
	for _, v := range runtimeVectors(t).Cases {
		t.Run(v.Name, func(t *testing.T) {
			wire := unhex(v.Wire)
			x := decode(t, c, wire)
			f := x.Inner().(*types.FrameTx8141)
			h, e := f.ProofProfile12714().SigningHash40()
			if e != nil || !bytes.Equal(h[:], unhex(v.Hash40)) || x.SigningHash() != types.Hash(h[:32]) || x.Hash() != types.HexToHash(v.ID) {
				t.Fatalf("h=%x id=%s err=%v", h, x.Hash(), e)
			}
			if raw, e := x.EncodeRLP(); e != nil || !bytes.Equal(raw, wire) {
				t.Fatal("trie bytes", e)
			}
			d, e := f.PublicDependencies()
			if e != nil || uint64(len(d))*30000 != v.Gas {
				t.Fatal(e)
			}
			union := types.PublicUnion(d)
			if len(union) != 90*len(v.Deps) {
				t.Fatal("union")
			}
			for i := range v.Deps {
				if !bytes.Equal(union[i*90:(i+1)*90], unhex(v.Deps[i])) {
					t.Fatal("resolved entry", i)
				}
			}
			b, e := f.GasBudget()
			if e != nil {
				t.Fatal(e)
			}
			floor, intrinsic := 12000+v.Gas, 12000+v.Gas+uint64(len(f.Frames))*475
			for _, frame := range f.Frames {
				floor += 64 * uint64(len(encode(frame)))
				for i, v := range frame.Data {
					if v == 0 && (frame.Mode != 3 || i < 70) {
						intrinsic += 4
					} else {
						intrinsic += 16
					}
				}
			}
			if b.Intrinsic != intrinsic || b.CalldataFloor != floor || x.Gas() != b.MaxGas {
				t.Fatal(b, intrinsic, floor)
			}
			if x.BindProofClaimsAtRevision(types.LatestProofClaimsRevision) == nil {
				t.Fatal("rebound public identity")
			}
			old, _ := types.DecodeTxRLP(wire)
			if old.BindProofClaimsAtRevision(types.LatestProofClaimsRevision) != nil || old.BindProofClaimsAtRevision(types.Public8288Revision) == nil {
				t.Fatal("legacy binding")
			}
		})
	}
	var invalid map[string]string
	if e := json.Unmarshal(read(t, "invalid.json"), &invalid); e != nil {
		t.Fatal(e)
	}
	for name, wire := range invalid {
		x, e := types.DecodeTxRLP(unhex(wire))
		if e != nil {
			continue
		}
		c.BindProofTransaction(x, 0)
		if f, ok := x.Inner().(*types.FrameTx8141); ok && f.ValidateWithExtensions(c.FrameExtensions(0)) == nil {
			t.Error("accepted", name)
		}
	}
}

func TestPublicGenesisPins(t *testing.T) {
	z := uint64(0)
	for i, mutate := range []func(*config.ChainConfig){
		func(c *config.ChainConfig) { c.Dependency8288 = nil },
		func(c *config.ChainConfig) { c.Dependency8288.ProofProtocol = 7 },
		func(c *config.ChainConfig) { c.Dependency8288.SDKRevision = dep.LeanVMRevision },
		func(c *config.ChainConfig) { c.Dependency8288.VerifyingKey = types.HexToHash(dep.VerificationKeyHex) },
		func(c *config.ChainConfig) { c.EIP8250Time = &z },
		func(c *config.ChainConfig) { c.EIP7906Time = &z },
		func(c *config.ChainConfig) { c.EIP8141ReservedNonceKeysTime = nil },
		func(c *config.ChainConfig) { c.Proof12714Revision = types.LatestProofClaimsRevision },
		func(c *config.ChainConfig) { c.Dependency8288.Requests = config.PQRequestsNativeProfile },
	} {
		c := p0(t)
		mutate(c)
		if c.Validate() == nil {
			t.Error("accepted profile mutation", i)
		}
	}
}

func wrapper(t *testing.T, v set, mode int, names ...string) []byte {
	var selected []vector
	for _, row := range v.Cases {
		if len(row.Deps) > 0 && (len(names) == 0 || slices.Contains(names, row.Name)) {
			selected = append(selected, row)
		}
	}
	slices.SortFunc(selected, func(a, b vector) int { return bytes.Compare(unhex(a.ID), unhex(b.ID)) })
	var wires, deps, sigs [][]byte
	var rows []string
	for _, row := range selected {
		wires = append(wires, unhex(row.Wire))
		rows = append(rows, row.Deps...)
	}
	slices.Sort(rows)
	records := read(t, "records.bin")
	for _, d := range slices.Compact(rows) {
		raw := unhex(d)
		deps = append(deps, raw)
		for b := records; len(b) > 0; b = b[5718:] {
			if bytes.Equal(raw[22:], b[:68]) {
				sigs = append(sigs, b[72:5718])
				break
			}
		}
	}
	var material any = sigs
	if mode == 1 {
		material = read(t, "v6.proof")
	}
	return encode([]any{wires, uint64(mode), []any{deps, material}})
}

func TestP0WrapperWireAndIsolation(t *testing.T) {
	c, v := p0(t), runtimeVectors(t)
	var txs []*types.Transaction
	for _, row := range v.Cases {
		if len(row.Deps) > 0 {
			txs = append(txs, decode(t, c, unhex(row.Wire)))
		}
	}
	var sigs [][]byte
	for b := read(t, "records.bin"); len(b) > 0; b = b[5718:] {
		sigs = append(sigs, b[72:5718])
	}
	proof := read(t, "v6.proof")
	for mode := range 2 {
		var raw []byte
		var e error
		if mode == 0 {
			raw, e = dep.EncodePublicWrapper(txs, sigs, nil)
		} else {
			raw, e = dep.EncodePublicWrapper(txs, nil, proof)
		}
		if e != nil || !bytes.Equal(raw, wrapper(t, v, mode)) || !bytes.Equal(keccak(raw, 32), unhex(v.Wrappers[mode])) {
			t.Fatal("P0 encoder", mode, e)
		}
		if _, e = dep.DecodeWrapper(raw); e == nil {
			t.Fatal("legacy decoder accepted P0")
		}
		if _, e = dep.VerifyWrapper(t.Context(), raw, c.FrameExtensions(0), nil, nil); !errors.Is(e, dep.ErrUnavailable) {
			t.Fatal("local verifier missing", e)
		}
	}
	if _, e := dep.EncodePublicWrapper(txs, sigs, proof); e == nil {
		t.Fatal("both modes")
	}
	if _, e := dep.EncodePublicWrapper(append(txs, txs[0]), nil, proof); e == nil {
		t.Fatal("duplicate")
	}
	type input struct {
		Txs     [][]byte
		Mode    uint8
		Content struct {
			Deps [][]byte
			Sigs [][]byte
		}
	}
	for i, mutate := range []func(*input){
		func(w *input) { w.Txs = nil },
		func(w *input) { w.Txs[0] = make([]byte, 32) },
		func(w *input) { slices.Reverse(w.Txs) },
		func(w *input) { w.Txs[0] = w.Txs[1] },
		func(w *input) { w.Mode = 2 },
		func(w *input) { w.Content.Deps[0] = make([]byte, 96) },
		func(w *input) { w.Content.Deps[0] = w.Content.Deps[1] },
		func(w *input) { slices.Reverse(w.Content.Deps) },
		func(w *input) { w.Content.Deps = w.Content.Deps[1:]; w.Content.Sigs = w.Content.Sigs[1:] },
		func(w *input) { w.Content.Sigs = nil },
	} {
		var w input
		if e := rlp.DecodeBytes(wrapper(t, v, 0), &w); e != nil {
			t.Fatal(e)
		}
		mutate(&w)
		if _, e := dep.VerifyWrapper(t.Context(), encode(w), c.FrameExtensions(0), nil, nil); !errors.Is(e, dep.ErrRejected) {
			t.Fatal("invalid wrapper", i, e)
		}
	}
}

func TestPublicRuntimePolicyVersusConsensus(t *testing.T) {
	c := p0(t)
	v := runtimeVectors(t).Cases[2]
	var x tx
	if e := rlp.DecodeBytes(unhex(v.Wire)[1:], &x); e != nil {
		t.Fatal(e)
	}
	entry := bytes.Clone(x.Frames[0].Data)
	for _, n := range []int{16, 17, 256} {
		x.Frames[0].Data = bytes.Repeat(entry, n)
		for i := range n {
			x.Frames[0].Data[i*90+89] = byte(i)
		}
		x.Frames[0].Limits[0] = uint64(n * 3000)
		tx := decode(t, c, append([]byte{6}, encode(x)...))
		f := tx.Inner().(*types.FrameTx8141)
		if _, e := f.ValidationPrefix8141WithExtensions(0, c.FrameExtensions(0)); (e == nil) != (n <= 16) {
			t.Fatal("prefix", n, e)
		}
		if _, e := dep.EncodePublicWrapper([]*types.Transaction{tx}, nil, []byte{1}); (e == nil) != (n <= 16) {
			t.Fatal("wrapper cap", n, e)
		}
		if _, e := dep.AttachPayloadProof(types.NewBlock(&types.Header{}, &types.Body{Transactions: []*types.Transaction{tx}}), []byte{1}, c.FrameExtensions(0)); e != nil {
			t.Fatal("policy leaked into payload reconstruction", n, e)
		}
	}
	x.Keys = [][]byte{{1}}
	keyed, e := types.DecodeTxRLP(append([]byte{6}, encode(x)...))
	if e != nil {
		t.Fatal(e)
	}
	c.BindProofTransaction(keyed, 0)
	if keyed.Inner().(*types.FrameTx8141).ValidateWithExtensions(c.FrameExtensions(0)) == nil {
		t.Fatal("keyed P0 transaction")
	}
}
