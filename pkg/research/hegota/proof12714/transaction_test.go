package proof12714

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func sample() *Transaction {
	target := types.BytesToAddress([]byte{0x10, 1})
	data := make([]byte, 67)
	data[31] = 1
	data[65] = 1
	return &Transaction{ChainID: big.NewInt(1337), Sender: types.BytesToAddress([]byte{1}), Fees: types.FrameFeeBudget{MaxFee: big.NewInt(100000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{
		{Mode: 4, Target: &target, Limits: types.FrameGasLimits{Execution: 10000}, Data: data},
		{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 20000}, Data: []byte{0}},
	}}
}

func TestIndependentWireHashPricing(t *testing.T) {
	raw, e := os.ReadFile("../../../../specs/hegota/experiments/m0-m1/proof-goldens.json")
	if e != nil {
		t.Fatal(e)
	}
	var corpus struct {
		Profile string
		Cases   []struct {
			ID, Raw, Hash string
			SigningHash   string `json:"signing_hash"`
			Budget        types.FrameGasBudget
		}
	}
	if e = json.Unmarshal(raw, &corpus); e != nil {
		t.Fatal(e)
	}
	if corpus.Profile != Profile || len(corpus.Cases) != 14 {
		t.Fatal("wrong or incomplete independent corpus")
	}
	for _, v := range corpus.Cases {
		t.Run(v.ID, func(t *testing.T) {
			wire := unhex(t, v.Raw)
			tx, e := Decode(wire)
			if e != nil {
				t.Fatal(e)
			}
			if e = tx.Validate(); e != nil {
				t.Fatal(e)
			}
			encoded, e := tx.Encode()
			if e != nil || !bytes.Equal(encoded, wire) {
				t.Fatal("wire mismatch", e)
			}
			h, e := tx.Hash()
			if e != nil || !bytes.Equal(h[:], unhex(t, v.Hash)) {
				t.Fatal("transaction hash mismatch", e)
			}
			h, e = tx.SigningHash()
			if e != nil || !bytes.Equal(h[:], unhex(t, v.SigningHash)) {
				t.Fatal("signing hash mismatch", e)
			}
			b, e := tx.GasBudget()
			if e != nil || b != v.Budget {
				t.Fatalf("budget %+v want %+v: %v", b, v.Budget, e)
			}
			for _, decode := range []func([]byte) (*types.Transaction, error){types.DecodeTxRLP, types.DecodePooledTransaction} {
				native, err := decode(wire)
				if err != nil {
					t.Fatal("native historical reader", err)
				}
				frame, ok := native.Inner().(*types.FrameTx8141)
				if !ok || frame.ProofProfile12714() == nil {
					t.Fatal("profile discriminator lost")
				}
				if frame.ValidateWithExtensions(types.FrameExtensions{}) == nil {
					t.Fatal("unselected profile admitted")
				}
				roundtrip, err := native.EncodeRLP()
				if err != nil || !bytes.Equal(roundtrip, wire) {
					t.Fatal("native wire mismatch", err)
				}
			}
		})
	}
}

func TestCanonicalDecodingAndProfileSeparation(t *testing.T) {
	tx := sample()
	raw, _ := tx.Encode()
	for _, v := range [][]byte{nil, {0x05}, append(bytes.Clone(raw), 0), append([]byte{0x05}, raw[1:]...)} {
		if _, e := Decode(v); e == nil {
			t.Fatal("accepted invalid envelope")
		}
	}
	legacy := &types.FrameTx8141{ChainID: tx.ChainID, Sender: tx.Sender, Fees: tx.Fees, Frames: tx.Frames}
	old, _ := types.EncodeFrameTx8141(legacy)
	if _, e := Decode(old); e == nil {
		t.Fatal("accepted signature-list envelope")
	}
	// RLP integers cannot have a leading zero or use a non-minimal encoding.
	var fields []rlp.RawValue
	_ = rlp.DecodeBytes(raw[1:], &fields)
	fields[1] = []byte{0x81, 0x00}
	payload, _ := rlp.EncodeToBytes(fields)
	if _, e := Decode(append([]byte{6}, payload...)); e == nil {
		t.Fatal("accepted noncanonical nonce")
	}
}

func TestStaticNegativeBoundaries(t *testing.T) {
	cases := map[string]func(*Transaction){
		"negative-chain": func(x *Transaction) { x.ChainID = big.NewInt(-1) },
		"wide-fee":       func(x *Transaction) { x.Fees.MaxFee = new(big.Int).Lsh(big.NewInt(1), 256) },
		"nonce-overflow": func(x *Transaction) { x.Nonce = math.MaxUint64 },
		"empty":          func(x *Transaction) { x.Frames = nil },
		"65-frames": func(x *Transaction) {
			for len(x.Frames) < 65 {
				x.Frames = append(x.Frames, x.Frames[1])
			}
		},
		"unknown-mode":        func(x *Transaction) { x.Frames[0].Mode = 5 },
		"assert-unselected":   func(x *Transaction) { x.Frames[0].Mode = 3 },
		"unknown-flags":       func(x *Transaction) { x.Frames[0].Flags = 32 },
		"approval-proof":      func(x *Transaction) { x.Frames[0].Flags = 1 },
		"atomic-proof":        func(x *Transaction) { x.Frames[0].Flags = 4 },
		"late-proof":          func(x *Transaction) { x.Frames[0], x.Frames[1] = x.Frames[1], x.Frames[0] },
		"proof-state":         func(x *Transaction) { x.Frames[0].Limits.State = 1 },
		"short-claim":         func(x *Transaction) { x.Frames[0].Data = x.Frames[0].Data[:63] },
		"zero-key":            func(x *Transaction) { clear(x.Frames[0].Data[:32]) },
		"canonical-commit":    func(x *Transaction) { x.Frames[0].Flags = 8 },
		"proof-value":         func(x *Transaction) { x.Frames[0].Value = big.NewInt(1) },
		"foreign-approval":    func(x *Transaction) { a := types.BytesToAddress([]byte{2}); x.Frames[1].Target = &a },
		"verify-atomic":       func(x *Transaction) { x.Frames[1].Flags = 4 },
		"ordinary-proof-flag": func(x *Transaction) { x.Frames[1].Flags = 16 },
		"huge-execution":      func(x *Transaction) { x.Frames[0].Limits.Execution = 1 << 24 },
		"gas-overflow":        func(x *Transaction) { x.Frames[1].Limits.State = math.MaxUint64 },
		"blob-version":        func(x *Transaction) { x.BlobVersionedHashes = []types.Hash{{2}} },
		"too-many-blobs": func(x *Transaction) {
			x.BlobVersionedHashes = make([]types.Hash, 7)
			for i := range x.BlobVersionedHashes {
				x.BlobVersionedHashes[i][0] = 1
			}
		},
		"oversized-data": func(x *Transaction) { x.Frames[0].Data = make([]byte, (1<<24)/64+1); x.Frames[0].Data[31] = 1 },
	}
	for n, mutate := range cases {
		t.Run(n, func(t *testing.T) {
			tx := sample()
			mutate(tx)
			if e := tx.Validate(); e == nil {
				t.Fatal("invalid case accepted")
			}
		})
	}
}

func TestProofHashCommitmentsAndNoMutation(t *testing.T) {
	tx := sample()
	before, _ := tx.Encode()
	h, _ := tx.SigningHash()
	b, _ := tx.GasBudget()
	tx.Frames[0].Data[64] ^= 255
	h2, _ := tx.SigningHash()
	b2, _ := tx.GasBudget()
	if h != h2 || b != b2 {
		t.Fatal("same-length uncommitted replacement changed signed gas or hash")
	}
	tx.Frames[0].Flags = CommitFlag
	tx.Frames[0].Data[32] = 1
	h, _ = tx.SigningHash()
	tx.Frames[0].Data[64] ^= 255
	h2, _ = tx.SigningHash()
	if h == h2 {
		t.Fatal("committed proof not bound")
	}
	after, _ := tx.Encode()
	_, _ = tx.SigningHash()
	again, _ := tx.Encode()
	if !bytes.Equal(after, again) || bytes.Equal(before, after) {
		t.Fatal("hash mutated transaction or control unchanged")
	}
}

func TestClaimResolutionAndVisibility(t *testing.T) {
	tx := sample()
	h, _ := tx.SigningHash()
	c, e := tx.Claim(0)
	if e != nil {
		t.Fatal(e)
	}
	input := c.Input(h)
	if !bytes.Equal(input[32:64], h[:]) || c.Message != (types.Hash{}) {
		t.Fatal("incorrect canonical resolution")
	}
	for _, mode := range []uint8{0, 1, 2, 4} {
		for _, flags := range []uint8{0, ReadFlag, CommitFlag, ReadFlag | CommitFlag} {
			tx.Frames[1].Mode = mode
			tx.Frames[0].Flags = flags
			data, e := tx.FrameData(1, 0)
			want := mode == 1 && flags&ReadFlag != 0
			if (e == nil) != want {
				t.Fatalf("visibility mode=%d flags=%d", mode, flags)
			}
			if want {
				if !bytes.Equal(data[32:64], make([]byte, 32)) {
					t.Fatal("resolved encoded message")
				}
				data[0] ^= 1
				if data[0] == tx.Frames[0].Data[0] {
					t.Fatal("data aliases transaction")
				}
			}
		}
	}
	if _, e = tx.Claim(8); e == nil {
		t.Fatal("out-of-bounds claim")
	}
	tx.Frames[1].Mode = 1
	if _, e = tx.Claim(1); e == nil {
		t.Fatal("non-proof claim")
	}
	if _, e = tx.FrameData(0, 1); e == nil {
		t.Fatal("pure verifier read frame data")
	}
	c.Proof[0] ^= 1
	if c.Proof[0] == tx.Frames[0].Data[64] {
		t.Fatal("claim aliases transaction")
	}
}

func FuzzDecodeNeverPanics(f *testing.F) {
	raw, _ := sample().Encode()
	f.Add(raw)
	f.Add([]byte{6, 0xc0})
	f.Fuzz(func(t *testing.T, b []byte) {
		tx, e := Decode(b)
		if e != nil {
			return
		}
		encoded, e := tx.Encode()
		if e != nil || !bytes.Equal(encoded, b) {
			t.Fatal("noncanonical decode")
		}
		_ = tx.Validate()
		_, _ = tx.SigningHash()
		_, _ = tx.GasBudget()
	})
}
