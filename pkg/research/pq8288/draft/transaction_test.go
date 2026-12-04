package pq8288

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/pqlab/crypto"
	crypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

var labVerifier = types.HexToAddress("0x1003")

func fixture() *types.FrameProof12714 {
	data := make([]byte, 64+leanvm.SignatureBytes)
	data[31] = 1
	return &types.FrameProof12714{ChainID: big.NewInt(1337), Sender: types.Address{19: 0xaa}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{
		{Mode: types.ModeProof12714, Target: &labVerifier, Data: data, Limits: types.FrameGasLimits{Execution: VerifierCallGas}},
		{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
	}}
}

func mustNew(t *testing.T, p *types.FrameProof12714, r Revision) *Transaction {
	t.Helper()
	x, e := New(p, r)
	if e != nil {
		t.Fatal(e)
	}
	return x
}
func rawBytes(t *testing.T, x *Transaction) []byte {
	t.Helper()
	b, e := x.Encode()
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestDecodeAllocationBounds(t *testing.T) {
	// Many one-byte RLP items used to be decoded into large slices before
	// arity checks. Exercise every public parser layer, not just a helper.
	raw := rawBytes(t, mustNew(t, fixture(), Aggregation870))
	var base []rlp.RawValue
	if err := rlp.DecodeBytes(raw[1:], &base); err != nil {
		t.Fatal(err)
	}
	list := func(items []rlp.RawValue) rlp.RawValue {
		b, err := rlp.EncodeToBytes(items)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	many := make([]rlp.RawValue, 10000)
	for i := range many {
		many[i] = rlp.RawValue{0x80}
	}
	for _, level := range []string{"envelope", "frames", "frame-fields", "stripped-pair", "blob-hashes"} {
		t.Run(level, func(t *testing.T) {
			fields := append([]rlp.RawValue(nil), base...)
			switch level {
			case "envelope":
				fields = many
			case "frames":
				fields[3] = list(many)
			case "frame-fields":
				fields[3] = list([]rlp.RawValue{list(many)})
			case "stripped-pair":
				f := []rlp.RawValue{{4}, {0x80}, {0x80}, {0xc0}, {0xc0}, list(many)}
				fields[3] = list([]rlp.RawValue{list(f)})
			case "blob-hashes":
				hash := make([]byte, 33)
				hash[0], hash[1] = 0xa0, 1
				hashes := make([]rlp.RawValue, 10000)
				for i := range hashes {
					hashes[i] = hash
				}
				fields[5] = list(hashes)
			}
			malicious := append([]byte{types.FrameTxType}, list(fields)...)
			var err error
			allocs := testing.AllocsPerRun(3, func() {
				_, err = Decode(malicious, Aggregation870, Block, labVerifier)
			})
			limit := float64(256)
			if level == "blob-hashes" {
				limit = 16
			}
			if err == nil || allocs > limit {
				t.Fatalf("unbounded/reaccepted malformed list: allocations=%v err=%v", allocs, err)
			}
			t.Logf("%d-byte hostile list rejected with %.0f allocations", len(malicious), allocs)
		})
	}
}

func TestUpstream040HashVectors(t *testing.T) {
	data, err := os.ReadFile("../../../../specs/hegota/experiments/pq-8288-i0-i2/transaction-hash-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ Name, RawTransaction, SigHash, TxHash string }
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatal("missing upstream cases")
	}
	for _, v := range rows {
		t.Run(v.Name, func(t *testing.T) {
			raw, err := hex.DecodeString(v.RawTransaction[2:])
			if err != nil {
				t.Fatal(err)
			}
			x, err := Decode(raw, Proof040, Complete, types.Address{})
			if err != nil {
				t.Fatal(err)
			}
			sig, err := x.SigningHash()
			if err != nil || sig.Hex() != v.SigHash {
				t.Fatalf("sig %s %v", sig, err)
			}
			id, err := x.IdentifyingHash()
			if err != nil || id.Hex() != v.TxHash {
				t.Fatalf("id %s %v", id, err)
			}
			if !bytes.Equal(raw, rawBytes(t, x)) {
				t.Fatal("hash mutated canonical wire encoding")
			}
		})
	}
}

func TestStrippedFormsAndIdentityConflict(t *testing.T) {
	p := fixture()
	complete := mustNew(t, p, Aggregation870)
	before := rawBytes(t, complete)
	x, err := complete.Strip([]int{0}, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	encoded := rawBytes(t, x)
	if len(before)-len(encoded) < 7000 {
		t.Fatal("signature not stripped")
	}
	decoded, err := Decode(encoded, Aggregation870, Block, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, rawBytes(t, decoded)) {
		t.Fatal("noncanonical roundtrip")
	}
	a, _ := complete.SigningHash()
	b, _ := decoded.SigningHash()
	if a != b {
		t.Fatal("signing hash changed")
	}
	ga, _ := complete.GasBudget()
	gb, _ := decoded.GasBudget()
	if ga != gb {
		t.Fatalf("gas changed %+v %+v", ga, gb)
	}
	n, _ := decoded.DataLength(0)
	if n != 7804 {
		t.Fatal(n)
	}
	l, _ := decoded.CompleteEncodedLength()
	if l != len(before) {
		t.Fatal("wrong RLP length reconstruction")
	}
	if _, err := decoded.CompleteCopy(); !errors.Is(err, ErrMissingWitness) {
		t.Fatal("invented recovered proof", err)
	}
	if _, err := decoded.IdentifyingHash(); !errors.Is(err, ErrMissingWitness) {
		t.Fatal(err)
	}
	if _, err := complete.IdentifyingHash(); !errors.Is(err, ErrUndefinedIdentity) {
		t.Fatal(err)
	}
	if _, err := Decode(encoded, Proof040, Block, labVerifier); !errors.Is(err, ErrComposition) {
		t.Fatal(err)
	}
	if _, err := Decode(encoded, Aggregation870, Complete, labVerifier); err == nil {
		t.Fatal("bare stripped transaction accepted")
	}
	if _, err := Decode(encoded, Aggregation870, PoolAggregate, labVerifier); err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(before, Aggregation870, PoolAggregate, labVerifier); err == nil {
		t.Fatal("inline served as aggregate form")
	}
	if !bytes.Equal(before, rawBytes(t, complete)) {
		t.Fatal("strip modified input")
	}
	if !errors.Is(ActivationError(), ErrComposition) {
		t.Fatal("unresolved activation opened")
	}
	// Two possible witnesses give the same stripped form but different 040 IDs.
	p2 := fixture()
	p2.Frames[0].Data[64] = 1
	y := mustNew(t, p2, Aggregation870)
	ys, err := y.Strip([]int{0}, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, rawBytes(t, ys)) {
		t.Fatal("counterexample should elide both witnesses identically")
	}
	id1, _ := mustNew(t, p, Proof040).IdentifyingHash()
	id2, _ := mustNew(t, p2, Proof040).IdentifyingHash()
	if id1 == id2 {
		t.Fatal("latest8141 must bind original witness")
	}
}

func changeFrame(t *testing.T, raw []byte, index int, mutate func([]rlp.RawValue)) []byte {
	t.Helper()
	var fields []rlp.RawValue
	var frames [][]rlp.RawValue
	if err := rlp.DecodeBytes(raw[1:], &fields); err != nil {
		t.Fatal(err)
	}
	if err := rlp.DecodeBytes(fields[3], &frames); err != nil {
		t.Fatal(err)
	}
	mutate(frames[index])
	fields[3], _ = rlp.EncodeToBytes(frames)
	payload, _ := rlp.EncodeToBytes(fields)
	return append([]byte{6}, payload...)
}

func TestStrippedNegativeBoundaries(t *testing.T) {
	x := mustNew(t, fixture(), Aggregation870)
	s, err := x.Strip([]int{0}, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	raw := rawBytes(t, s)
	enc := func(v any) rlp.RawValue {
		b, e := rlp.EncodeToBytes(v)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	cases := map[string]func([]rlp.RawValue){
		"non-proof-list":       func(f []rlp.RawValue) { f[0] = enc(uint8(2)) },
		"read":                 func(f []rlp.RawValue) { f[1] = enc(uint8(16)) },
		"commit":               func(f []rlp.RawValue) { f[1] = enc(uint8(8)) },
		"other-verifier":       func(f []rlp.RawValue) { f[2] = enc(types.Address{19: 4}) },
		"gas":                  func(f []rlp.RawValue) { f[3] = enc(types.FrameGasLimits{Execution: 13299}) },
		"state":                func(f []rlp.RawValue) { f[3] = enc(types.FrameGasLimits{Execution: 13300, State: 1}) },
		"zero-key":             func(f []rlp.RawValue) { f[5] = enc([]any{make([]byte, 64), uint64(7740)}) },
		"wrong-length":         func(f []rlp.RawValue) { f[5] = enc([]any{append([]byte{1}, make([]byte, 63)...), uint64(7741)}) },
		"short-claim":          func(f []rlp.RawValue) { f[5] = enc([]any{make([]byte, 63), uint64(7740)}) },
		"extra":                func(f []rlp.RawValue) { f[5] = enc([]any{make([]byte, 64), uint64(7740), uint64(1)}) },
		"noncanonical-integer": func(f []rlp.RawValue) { f[5] = enc([]rlp.RawValue{enc(make([]byte, 64)), {0x82, 0, 1}}) },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			bad := changeFrame(t, raw, 0, mut)
			if _, err := Decode(bad, Aggregation870, Block, labVerifier); err == nil {
				t.Fatal("accepted invalid stripped frame")
			}
		})
	}
	for _, bad := range [][]byte{nil, {6, 0xc0}, append(raw, 0), make([]byte, (8<<20)+1)} {
		if _, err := Decode(bad, Aggregation870, Block, labVerifier); err == nil {
			t.Fatal("invalid envelope")
		}
	}
	if _, err := Decode(raw, "unknown", Block, labVerifier); err == nil {
		t.Fatal("unlocked revision")
	}
	if _, err := Decode(raw, Aggregation870, Context(99), labVerifier); err == nil {
		t.Fatal("unknown context")
	}
}

func TestDependencyResolutionOrderAndEligibility(t *testing.T) {
	p := fixture()
	a := p.Frames[0]
	a.Data = bytes.Clone(a.Data)
	a.Data[31] = 1
	a.Data[63] = 2
	b := a
	b.Data = bytes.Clone(a.Data)
	b.Data[31] = 2
	b.Data[63] = 1
	p.Frames = append([]types.Frame8141{a, b, a}, p.Frames[1:]...)
	x := mustNew(t, p, Aggregation870)
	cs, err := x.Dependencies(labVerifier)
	if err != nil || len(cs) != 2 || cs[0].Key[31] != 2 {
		t.Fatal(cs, err)
	}
	s, err := x.Strip([]int{0, 1}, labVerifier)
	if err != nil {
		t.Fatal(err)
	}
	deps, err := BlockDependencies([]*Transaction{s, s}, labVerifier)
	if err != nil || len(deps) != 2 {
		t.Fatal(deps, err)
	}
	encoded, _ := DependencyBytes(deps)
	if len(encoded) != 192 || encoded[31] != 0x10 || encoded[63] != 1 || encoded[95] != 2 {
		t.Fatal("not scheme||message||original key")
	}
	if parsed, err := ParseDependencies(encoded); err != nil || len(parsed) != 2 || parsed[0] != deps[0] {
		t.Fatal("dependency parse", err)
	}
	for _, name := range []string{"reserved", "padding", "zero-key", "duplicate", "order", "length"} {
		t.Run("parse-"+name, func(t *testing.T) {
			bad := bytes.Clone(encoded)
			switch name {
			case "reserved":
				bad[31] = 0x11
			case "padding":
				bad[0] = 1
			case "zero-key":
				clear(bad[64:96])
			case "duplicate":
				bad = append(bad, bad[:96]...)
			case "order":
				bad = append(bytes.Clone(encoded[96:]), encoded[:96]...)
			case "length":
				bad = bad[:len(bad)-1]
			}
			if _, err := ParseDependencies(bad); err == nil {
				t.Fatal("accepted invalid canonical dependency list")
			}
		})
	}
	dh, _ := DependencyHash(deps)
	var msgKey []byte
	for _, c := range deps {
		msgKey = append(msgKey, c.Message[:]...)
		msgKey = append(msgKey, c.Key[:]...)
	}
	if dh != types.BytesToHash(crypto.Keccak256(msgKey)) || dh == types.BytesToHash(crypto.Keccak256(encoded)) {
		t.Fatal("commitment/coverage digest confusion")
	}
	for _, name := range []string{"read", "commit", "wrong-verifier", "wrong-length", "gas"} {
		t.Run(name, func(t *testing.T) {
			p := fixture()
			p.Frames[0].Data[63] = 2
			switch name {
			case "read":
				p.Frames[0].Flags = 16
			case "commit":
				p.Frames[0].Flags = 8
			case "wrong-verifier":
				other := types.Address{19: 4}
				p.Frames[0].Target = &other
			case "wrong-length":
				p.Frames[0].Data = p.Frames[0].Data[:7803]
			case "gas":
				p.Frames[0].Limits.Execution = 13299
			}
			x := mustNew(t, p, Aggregation870)
			cs, e := x.Dependencies(labVerifier)
			if e != nil || len(cs) != 0 {
				t.Fatal(cs, e)
			}
			if _, e := x.Strip([]int{0}, labVerifier); e == nil {
				t.Fatal("stripped ineligible proof")
			}
		})
	}
	empty, _ := DependencyHash(nil)
	if empty != types.BytesToHash(crypto.Keccak256(nil)) {
		t.Fatal("empty commitment")
	}
	if err := VerifyBlockProof(nil, nil, labVerifier, nil); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBlockProof(nil, nil, labVerifier, []byte{1}); err == nil {
		t.Fatal("nonempty proof without dependencies")
	}
}

func TestPublicMempoolDependencyLimitIsNotBlockValidity(t *testing.T) {
	if err := (*Transaction)(nil).CheckPublicMempoolDependencyLimit(labVerifier); err == nil {
		t.Fatal("nil transaction passed a policy check")
	}
	if err := mustNew(t, fixture(), Proof040).CheckPublicMempoolDependencyLimit(labVerifier); err == nil {
		t.Fatal("mixed revision passed a policy check")
	}
	if err := mustNew(t, fixture(), Aggregation870).CheckPublicMempoolDependencyLimit(types.Address{}); err == nil {
		t.Fatal("unassigned verifier hid all dependencies")
	}
	for _, n := range []int{16, 17} {
		p := fixture()
		frames := make([]types.Frame8141, n)
		indices := make([]int, n)
		for i := range frames {
			frames[i] = p.Frames[0]
			frames[i].Data = bytes.Clone(p.Frames[0].Data)
			frames[i].Data[31] = byte(i + 1)
			indices[i] = i
		}
		p.Frames = append(frames, p.Frames[1])
		complete := mustNew(t, p, Aggregation870)
		stripped, err := complete.Strip(indices, labVerifier)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range []*Transaction{complete, stripped} {
			if err := x.CheckPublicMempoolDependencyLimit(labVerifier); (err == nil) != (n == 16) {
				t.Fatalf("%d distinct dependencies: %v", n, err)
			}
		}
		// More than sixteen dependencies is not a block encoding prohibition.
		if _, err := Decode(rawBytes(t, stripped), Aggregation870, Block, labVerifier); err != nil {
			t.Fatal(err)
		}
		if cs, err := BlockDependencies([]*Transaction{stripped}, labVerifier); err != nil || len(cs) != n {
			t.Fatal("public policy leaked into block relation", err)
		}
		if n == 17 {
			for i := range p.Frames[:n] {
				p.Frames[i].Data[31] = 1
			}
			shared := mustNew(t, p, Aggregation870)
			if err := shared.CheckPublicMempoolDependencyLimit(labVerifier); err != nil {
				t.Fatal("counted frames instead of distinct resolved claims", err)
			}
		}
	}
}

func TestBlobCountAndHashBoundaries(t *testing.T) {
	p := fixture()
	p.BlobVersionedHashes = make([]types.Hash, types.FrameMaxBlobs)
	for i := range p.BlobVersionedHashes {
		p.BlobVersionedHashes[i][0] = 1
	}
	x := mustNew(t, p, Proof040)
	if copy, err := x.CompleteCopy(); err != nil || len(copy.BlobVersionedHashes) != types.FrameMaxBlobs {
		t.Fatal("valid EIP-7594 per-transaction bound rejected", err)
	}
	p.BlobVersionedHashes = append(p.BlobVersionedHashes, types.Hash{0: 1})
	if _, err := New(p, Proof040); err == nil {
		t.Fatal("oversized blob hash list accepted")
	}
	p.BlobVersionedHashes = p.BlobVersionedHashes[:types.FrameMaxBlobs]
	p.BlobVersionedHashes[0][0] = 0
	if _, err := New(p, Proof040); err == nil {
		t.Fatal("blob-count preflight bypassed versioned-hash validation")
	}
}

func TestRevisionVisibilityAndImmutability(t *testing.T) {
	p := fixture()
	x := mustNew(t, p, Proof040)
	before := rawBytes(t, x)
	p.ChainID.SetInt64(99)
	p.Frames[0].Data[64] ^= 1
	if !bytes.Equal(before, rawBytes(t, x)) {
		t.Fatal("constructor alias")
	}
	copy, err := x.CompleteCopy()
	if err != nil {
		t.Fatal(err)
	}
	copy.Frames[0].Data[0] ^= 1
	if !bytes.Equal(before, rawBytes(t, x)) {
		t.Fatal("export alias")
	}
	for current := range x.p.Frames {
		if _, err := x.FrameData(current, 0); err == nil {
			t.Fatal("PROOF data visible")
		}
	}
	if _, err := x.FrameData(1, 1); err != nil {
		t.Fatal(err)
	}
	p = fixture()
	p.Frames[0].Flags = 16
	if _, err := New(p, Proof040); err == nil {
		t.Fatal("READ admitted")
	}
	if _, err := New(p, Aggregation870); err != nil {
		t.Fatal("historical readable proof changed", err)
	}
}

func FuzzDecodeResearch(f *testing.F) {
	raw, _ := fixture().Encode()
	f.Add(raw)
	f.Add([]byte{6, 0xc0})
	f.Fuzz(func(t *testing.T, raw []byte) {
		x, err := Decode(raw, Aggregation870, Block, labVerifier)
		if err != nil {
			return
		}
		out, err := x.Encode()
		if err != nil || !bytes.Equal(out, raw) {
			t.Fatal("noncanonical accepted roundtrip", err)
		}
	})
}
