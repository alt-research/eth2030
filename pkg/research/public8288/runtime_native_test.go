//go:build public8288_native

package public8288

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/execution"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/txpool"
	"github.com/ethereum/go-ethereum/rlp"
)

type selection struct {
	*txpool.TxPool
	tx *types.Transaction
}

func (s selection) Pending() []*types.Transaction { return []*types.Transaction{s.tx} }

func TestP2Native(t *testing.T) {
	c := p0(t)
	ext := c.FrameExtensions(0)
	v := runtimeVectors(t)
	ctx := t.Context()
	cfg := v6.Config{Package: os.Getenv("P1_PACKAGE"), Socket: os.Getenv("P1_SOCKET"), Backend: "metal", Generation: 1, Scope: [32]byte{2}}
	for i := range cfg.Region {
		cfg.Region[i] = byte(i)
	}
	r, e := dep.NewPublicRunner(cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if e = r.Ready(ctx); e != nil {
		t.Fatal(e)
	}
	for mode := 0; mode <= 1; mode++ {
		raw := wrapper(t, v, mode)
		if !bytes.Equal(keccak(raw, 32), unhex(v.Wrappers[mode])) {
			t.Fatal("wrapper pin")
		}
		origin, e := dep.VerifyWrapper(ctx, raw, ext, nil, r)
		if e != nil {
			t.Fatal("wrapper", mode, e)
		}
		if mode == 0 {
			stats, e := r.PreparePublic(ctx, []*dep.VerifiedWrapper{origin})
			if e != nil || stats.Uploaded != 16 || stats.Trees == 0 {
				t.Fatal("prepare", stats, e)
			}
			stats, e = r.PreparePublic(ctx, []*dep.VerifiedWrapper{origin})
			if e != nil || stats.Uploaded != 0 || stats.Trees != 0 {
				t.Fatal("reuse", stats, e)
			}
		}
		txs, e := origin.Transactions()
		if e != nil {
			t.Fatal(e)
		}
		if mode == 1 {
			testPayloads(t, ext, r, txs)
		}
		built, e := dep.AttachPayloadProof(types.NewBlock(&types.Header{Number: big.NewInt(1)}, &types.Body{Transactions: txs}), read(t, "v6.proof"), ext)
		if e != nil || *built.Header().BlockDepsHash != types.HexToHash(v.Block) {
			t.Fatal("digest", e)
		}
		if _, e = dep.VerifyBlock(ctx, r, built, ext); e != nil {
			t.Fatal(e)
		}
		raw[len(raw)-1] ^= 1
		if _, e = dep.VerifyWrapper(ctx, raw, ext, nil, r); !errors.Is(e, dep.ErrRejected) {
			t.Fatal("altered input", mode, e)
		}
	}
	t.Run("pool-16-plus-1", func(t *testing.T) { testPoolDelta(t, r, c, v) })
	var mixed *types.Transaction
	for _, row := range v.Cases {
		if row.Name == "mixed" {
			mixed = decode(t, c, unhex(row.Wire))
		}
	}
	f := mixed.Inner().(*types.FrameTx8141)
	// A wallet requires both the resolved inline and mode-5 claims. Restrict the
	// test account to these exact fixed vector bytes, then approve both scopes.
	h, _ := f.ProofProfile12714().SigningHash40()
	_, inline, _, _ := f.ProofProfile12714().PublicClaim(0, h)
	rows, _ := f.PublicDependencies()
	var code []byte
	for _, claim := range [][]byte{inline, rows[0][20:]} {
		for off := 0; off < len(claim); off += 32 {
			var word [32]byte
			copy(word[:], claim[off:])
			code = append(code, 0x7f)
			code = append(code, word[:]...)
			code = append(code, 0x60, byte(off), 0x52)
		}
		code = append(code, 0x60, 70, 0x5f, 0x61, 0x81, 0xa3, 0xb4, 0x61)
		dst := len(code) + 6
		code = append(code, byte(dst>>8), byte(dst), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
	}
	code = append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
	db := state.NewMemoryStateDB()
	eips.ApplyBuilderRequestGenesis(db)
	g := (&config.Genesis{Config: c, ExtraData: []byte(dep.PublicProfile), GasLimit: 30000000, BaseFee: big.NewInt(1), Alloc: config.GenesisAlloc{f.Sender: {Nonce: f.Nonce, Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil), Code: code}}}).SetupGenesisBlock(db)
	newPool := func() *txpool.TxPool {
		p := txpool.New(txpool.DefaultConfig(), db)
		p.SetForkRules(c, 0)
		p.SetBaseFee(big.NewInt(1))
		p.ConfigurePublic8288(r)
		return p
	}
	pool := newPool()
	if _, e = pool.AddDependencyWrapper(ctx, wrapper(t, v, 0, "mixed"), r); e != nil {
		t.Fatal("mixed admission", e)
	}
	if pool.Get(mixed.Hash()) == nil {
		t.Fatal("missing admitted tx")
	}
	// Keep only one active ID with the original 16-claim aggregate. Restart
	// from a freshly loaded journal without access to any direct signatures.
	j, e := dep.NewPublicJournal(filepath.Join(t.TempDir(), "p0.json"), g.Hash())
	if e != nil {
		t.Fatal(e)
	}
	if e = j.Commit([]dep.StoredWrapper{{ActiveIDs: []types.Hash{mixed.Hash()}, Wrapper: wrapper(t, v, 1)}}); e != nil {
		t.Fatal(e)
	}
	records, e := j.Load()
	if e != nil {
		t.Fatal(e)
	}
	pool = newPool()
	origin, e := dep.VerifyWrapper(ctx, records[0].Wrapper, ext, nil, r)
	if e != nil {
		t.Fatal(e)
	}
	if e = pool.RestoreDependency8288(ctx, origin, mixed.Hash()); e != nil {
		t.Fatal(e)
	}
	builder := block.NewBlockBuilder(c, nil, selection{pool, pool.Get(mixed.Hash())})
	builder.SetDependency8288Runner(r)
	builder.SetState(db.Dup())
	slot := uint64(1)
	built, receipts, e := builder.BuildBlock(g.Header(), &block.BuildBlockAttributes{Timestamp: 12, SlotNumber: &slot, GasLimit: g.GasLimit()})
	if e != nil || len(receipts) != 1 {
		t.Fatal("build", e, len(receipts))
	}
	proof, ok := built.DependencyProof8288()
	if !ok || len(proof) == 0 || bytes.Equal(proof, read(t, "v6.proof")) || receipts[0].TxHash != mixed.Hash() || receipts[0].FrameResults8141[1].GasUsed.Execution != 6000 {
		t.Fatal("selection or charges")
	}
	processor := execution.NewStateProcessor(c).WithDependency8288Runner(r)
	replay := db.Dup()
	if _, e = processor.ProcessWithBAL(built, replay); e != nil || replay.GetRoot() != built.Root() {
		t.Fatal("replay", e)
	}
	bad, e := dep.AttachPayloadProof(built, read(t, "v6.proof"), ext)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = dep.VerifyBlock(ctx, r, bad, ext); !errors.Is(e, dep.ErrRejected) {
		t.Fatal("superset", e)
	}
	if _, e = dep.VerifyBlock(ctx, nil, built, ext); !errors.Is(e, dep.ErrUnavailable) {
		t.Fatal("unavailable", e)
	}
	var env tx
	wire, _ := mixed.EncodeRLP()
	if e = rlp.DecodeBytes(wire[1:], &env); e != nil {
		t.Fatal(e)
	}
	env.Frames[0].Data[70] ^= 1
	altered := decode(t, c, append([]byte{6}, encode(env)...))
	if altered.Hash() == mixed.Hash() || altered.SigningHash() != mixed.SigningHash() {
		t.Fatal("witness binding")
	}
	if e = r.PreflightPublic(ctx, altered.Inner().(*types.FrameTx8141)); !errors.Is(e, dep.ErrRejected) {
		t.Fatal("bad inline", e)
	}
}

func testPayloads(t *testing.T, ext types.FrameExtensions, r *dep.Runner, txs []*types.Transaction) map[string]string {
	observed := map[string]string{}
	var cases [][7]string
	if e := json.Unmarshal(read(t, "payloads.json"), &cases); e != nil {
		t.Fatal(e)
	}
	proof := read(t, "v6.proof")
	changed := bytes.Clone(proof)
	changed[len(changed)-1] ^= 1
	proofs := map[string][]byte{"v6": proof, "v7": read(t, "v7.proof"), "changed": changed, "empty": {}, "oversized": make([]byte, 1<<20+1)}
	sets := map[string][]*types.Transaction{"all": txs, "empty": {}, "subset": txs[:1]}
	makeBlock := func(key string) *types.Block {
		return types.NewBlock(&types.Header{Number: big.NewInt(1)}, &types.Body{Transactions: sets[key]})
	}
	for _, tc := range cases {
		t.Run(tc[0], func(t *testing.T) {
			block, err := dep.AttachPayloadProof(makeBlock(tc[1]), proofs[tc[2]], ext)
			if err == nil {
				committed, e := dep.AttachPayloadProof(makeBlock(tc[3]), proofs[tc[4]], ext)
				if e != nil {
					t.Fatal(e)
				}
				block = block.WithHeader(committed.Header())
				var backend dep.NativeBackend
				if tc[5] == "available" {
					backend = r
				}
				_, err = dep.VerifyBlock(t.Context(), backend, block, ext)
			}
			verdict := "VALID"
			switch {
			case errors.Is(err, dep.ErrUnavailable):
				verdict = "SYNCING"
			case errors.Is(err, dep.ErrRejected):
				verdict = "INVALID"
			case err != nil:
				t.Fatal(err)
			}
			observed["payload/"+tc[0]] = verdict
			if verdict != tc[6] {
				t.Fatal("payload classification", verdict, tc[6], err)
			}
		})
	}
	return observed
}

// Distinct isolated test accounts exercise atomic pool admission independently
// of the common sender and consecutive nonces in the cross-client corpus.
func testPoolDelta(t *testing.T, r *dep.Runner, c *config.ChainConfig, v set) {
	ctx := t.Context()
	db := state.NewMemoryStateDB()
	p := txpool.New(txpool.DefaultConfig(), db)
	p.SetForkRules(c, 0)
	p.SetBaseFee(big.NewInt(1))
	p.ConfigurePublic8288(r)
	records := read(t, "records.bin")
	for _, row := range v.Cases {
		if row.Name != "inline" {
			continue
		}
		f := decode(t, c, unhex(row.Wire)).Inner().(*types.FrameTx8141)
		profile := f.ProofProfile12714()
		h, _ := profile.SigningHash40()
		_, claim, sig, err := profile.PublicClaim(0, h)
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, claim[2:]...)
		records = append(records, 0, 0, 0, 0)
		records = append(records, sig...)
	}
	var txs []*types.Transaction
	var ids []types.Hash
	for i := 0; i < 17; i++ {
		d := records[5718*i : 5718*(i+1)]
		a := types.ProofClaimsVerifierAddresses()[2]
		row := append(a[:], 36, 32)
		row = append(row, d[:68]...)
		sender := types.Address{0: 0x99, 19: byte(i)}
		db.SetCode(sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
		db.AddBalance(sender, big.NewInt(100000000))
		x, e := types.NewPublic8288Transaction(&types.FrameProof12714{Sender: sender, ChainID: c.ChainID, Frames: []types.Frame8141{
			{Mode: 5, Data: row, Limits: types.FrameGasLimits{Execution: 3000}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}},
		}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(1)}})
		if e != nil {
			t.Fatal(e)
		}
		if e = p.AddLocal(x); e == nil {
			t.Fatal("detached Mode 5")
		}
		raw, e := dep.EncodePublicWrapper([]*types.Transaction{x}, [][]byte{d[72:]}, nil)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = p.AddDependencyWrapper(ctx, raw, r); e != nil {
			t.Fatal("admit", i, e)
		}
		ids = append(ids, x.Hash())
		txs = append(txs, x)
		if i < 15 {
			continue
		}
		inputs, e := p.Public8288Inputs(ids)
		if e != nil {
			t.Fatal(e)
		}
		stats, e := r.PreparePublic(ctx, inputs)
		if e != nil || stats.Uploaded != 0 || i == 16 && stats.Restored != 16 {
			t.Fatal("pool delta", i, stats, e)
		}
		if i == 16 {
			keep := []*types.Transaction{txs[0], txs[15], txs[16]}
			proof, e := r.AggregatePublic(ctx, keep, c.FrameExtensions(0), inputs)
			if e != nil {
				t.Fatal(e)
			}
			b, e := dep.AttachPayloadProof(types.NewBlock(&types.Header{Number: big.NewInt(1)}, &types.Body{Transactions: keep}), proof, c.FrameExtensions(0))
			if e != nil {
				t.Fatal(e)
			}
			if _, e = dep.VerifyBlock(ctx, r, b, c.FrameExtensions(0)); e != nil {
				t.Fatal(e)
			}
		}
	}
}

// Exercise the same block classifications without starting a prover or opening a sidecar.
func TestInteropNativeOffline(t *testing.T) {
	c := p0(t)
	cfg := v6.Config{Package: os.Getenv("P1_PACKAGE"), Socket: filepath.Join(t.TempDir(), "absent"), Backend: "cuda", Generation: 1, Scope: [32]byte{2}}
	r, e := dep.NewPublicRunner(cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if e = r.Ready(t.Context()); e != nil {
		t.Fatal(e)
	}
	var txs []*types.Transaction
	for _, row := range runtimeVectors(t).Cases {
		txs = append(txs, decode(t, c, unhex(row.Wire)))
	}
	ext := c.FrameExtensions(0)
	verdicts := testPayloads(t, ext, r, txs)
	if out := os.Getenv("P9_OBSERVATIONS"); out != "" {
		observed := observeInterop(t)
		for k, v := range verdicts {
			observed[k] = v
		}
		if t.Failed() || len(observed) != 84 {
			t.Fatal("incomplete interoperability replay")
		}
		f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = json.NewEncoder(f).Encode(observed); err != nil {
			t.Fatal(err)
		}
	}
	if dir := os.Getenv("P10_RESULTS"); dir != "" {
		for _, name := range []string{"0.proof", "1.proof"} {
			proof, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			candidate, err := dep.AttachPayloadProof(types.NewBlock(&types.Header{Number: big.NewInt(1)}, &types.Body{Transactions: txs}), proof, ext)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = dep.VerifyBlock(t.Context(), r, candidate, ext); err != nil {
				t.Fatal(name, err)
			}
		}
	}
}
