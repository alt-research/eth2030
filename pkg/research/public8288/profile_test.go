// Offline EL vector reader. Nothing in this package installs a transaction type.
package public8288

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
	"golang.org/x/crypto/sha3"
)

type frame struct {
	Mode, Flags uint64
	Target      []byte
	Limits      [2]uint64
	Value       uint64
	Data        []byte
}
type tx struct {
	Chain  uint64
	Keys   [][]byte
	Nonce  uint64
	Sender []byte
	Frames []frame
	Fees   [2]uint64
	Blobs  [][]byte
}
type vector struct {
	Name, Wire, Preimage, Hash40 string
	Witness                      string `json:"witness_hash"`
	ID                           string `json:"tx_hash"`
	Deps                         []string
	Gas                          uint64 `json:"proof_gas"`
}
type set struct {
	Cases    []vector
	Claims   string
	Block    string   `json:"block_deps_hash"`
	Proof    string   `json:"dependency_proof_hash"`
	Wrappers []string `json:"wrapper_hashes"`
	Sha256   map[string]string
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, e := os.ReadFile("fixtures/" + name)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func unhex(x string) []byte {
	b, err := hex.DecodeString(x)
	if err != nil {
		panic(err)
	}
	return b
}
func encode(x any) []byte {
	b, err := rlp.EncodeToBytes(x)
	if err != nil {
		panic(err)
	}
	return b
}
func keccak(b []byte, n int) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(b)
	out := make([]byte, n)
	if _, err := io.ReadFull(h.(io.Reader), out); err != nil {
		panic(err)
	}
	return out
}

var addr = unhex("00000000000000000000000000000000000081a3")

func claim(b []byte) bool {
	return len(b) == 70 && b[0] == 36 && b[1] == 32 && !bytes.Equal(b[2:38], make([]byte, 36))
}

// Only the fixture subset of 8141 is needed. This is not a general transaction validator.
func parse(wire []byte) (vector, error) {
	var x tx
	bad := errors.New("invalid profile encoding")
	if len(wire) < 2 || wire[0] != 6 || rlp.DecodeBytes(wire[1:], &x) != nil || len(x.Keys) != 0 || len(x.Sender) != 20 || len(x.Frames) == 0 {
		return vector{}, bad
	}
	var frames []any
	var digests []byte
	var entries [][]byte
	phase := uint64(0)
	for _, f := range x.Frames {
		var data any = f.Data
		if f.Mode == 3 || f.Mode == 5 {
			if f.Flags != 0 || f.Value != 0 || f.Limits[1] != 0 {
				return vector{}, bad
			}
		}
		switch f.Mode {
		case 3:
			if phase != 0 || !bytes.Equal(f.Target, addr) || f.Limits[0] < 21300 || len(f.Data) != 5716 || !claim(f.Data[:70]) {
				return vector{}, bad
			}
			data = []any{f.Data[:70], uint64(len(f.Data) - 70)}
			digests = append(digests, keccak(f.Data[70:], 32)...)
		case 5:
			n := len(f.Data) / 90
			if phase > 1 || len(f.Target) != 0 || n == 0 || n > 256 || len(f.Data)%90 != 0 || f.Limits[0] != uint64(n)*3000 {
				return vector{}, bad
			}
			phase = 1
			for i := 0; i < len(f.Data); i += 90 {
				b := f.Data[i : i+90]
				if !bytes.Equal(b[:20], addr) || !claim(b[20:]) {
					return vector{}, bad
				}
				entries = append(entries, b)
			}
		case 0, 1, 2:
			phase = 2
		default:
			return vector{}, bad
		}
		frames = append(frames, []any{f.Mode, f.Flags, f.Target, f.Limits, f.Value, data})
	}
	pre := append([]byte{6}, encode([]any{x.Chain, x.Keys, x.Nonce, x.Sender, frames, x.Fees, x.Blobs})...)
	h := keccak(pre, 40)
	wh := keccak(digests, 32)
	id := keccak(append([]byte{6}, encode([]any{h[:32], wh})...), 32)
	var deps []string
	for _, entry := range entries {
		if bytes.Equal(entry[58:], make([]byte, 32)) {
			copy(entry[58:], h[:32])
		}
		deps = append(deps, hex.EncodeToString(entry))
	}
	slices.Sort(deps)
	return vector{Preimage: hex.EncodeToString(pre), Hash40: hex.EncodeToString(h), Witness: hex.EncodeToString(wh),
		ID: hex.EncodeToString(id), Deps: slices.Compact(deps), Gas: 30000 * uint64(len(entries))}, nil
}

// The guest accepts reordered and repeated claims. A wrapper must have one
// canonical encoding even when the underlying proof would still verify.
func exactWrapperSet(txs, supplied [][]byte) bool {
	if len(supplied) == 0 || len(supplied) > 16 {
		return false
	}
	var expected []string
	last := ""
	for _, wire := range txs {
		x, err := parse(wire)
		if err != nil || x.ID <= last || len(x.Deps) == 0 || len(x.Deps) > 16 {
			return false
		}
		expected = append(expected, x.Deps...)
		last = x.ID
	}
	slices.Sort(expected)
	expected = slices.Compact(expected)
	return slices.EqualFunc(expected, supplied, func(a string, b []byte) bool { return a == hex.EncodeToString(b) })
}

func TestPublicVectors(t *testing.T) {
	var v set
	if err := json.Unmarshal(read(t, "vectors.json"), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Cases) != 7 || len(v.Wrappers) != 2 || len(v.Sha256) != 3 {
		t.Fatal("missing cases")
	}
	for name, hash := range v.Sha256 {
		got := sha256.Sum256(read(t, name))
		if hex.EncodeToString(got[:]) != hash {
			t.Fatal(name)
		}
	}
	var union []string
	var txs [][]byte
	ids := map[string][]byte{}
	var order []string
	for _, row := range v.Cases {
		wire := unhex(row.Wire)
		actual, err := parse(wire)
		if err != nil || actual.Preimage != row.Preimage || actual.Hash40 != row.Hash40 || actual.Witness != row.Witness || actual.ID != row.ID ||
			actual.Gas != row.Gas || !slices.Equal(actual.Deps, row.Deps) {
			t.Fatal(row.Name, err)
		}
		if len(actual.Deps) > 0 {
			union = append(union, actual.Deps...)
			ids[actual.ID] = wire
			order = append(order, actual.ID)
		}
		if row.Name == "inline" {
			var altered tx
			if err := rlp.DecodeBytes(wire[1:], &altered); err != nil {
				t.Fatal(err)
			}
			altered.Frames[0].Data[70] ^= 1
			changed, e := parse(append([]byte{6}, encode(altered)...))
			if e != nil || changed.Hash40 != actual.Hash40 || changed.ID == actual.ID || changed.Witness == actual.Witness {
				t.Fatal("proof digest binding")
			}
		}
	}
	slices.Sort(order)
	for _, id := range order {
		txs = append(txs, ids[id])
	}
	slices.Sort(union)
	records := read(t, "records.bin")
	var claims, header []byte
	var deps, sigs [][]byte
	for _, d := range slices.Compact(union) {
		dep := unhex(d)
		deps = append(deps, dep)
		header = append(header, dep...)
		c := append(dep[22:], 0, 0, 0, 0)
		if len(records) < 5718 || !bytes.Equal(c, records[:72]) {
			t.Fatal("record mismatch")
		}
		claims = append(claims, c...)
		sigs = append(sigs, records[72:5718])
		records = records[5718:]
	}
	proof := read(t, "v6.proof")
	if len(deps) != 16 || len(records) != 0 || hex.EncodeToString(claims) != v.Claims || hex.EncodeToString(keccak(header, 32)) != v.Block ||
		len(proof) == 0 || len(proof) > 1<<20 || hex.EncodeToString(keccak(proof, 32)) != v.Proof {
		t.Fatal("block commitments")
	}
	shuffled := slices.Clone(deps)
	shuffled[1], shuffled[0] = shuffled[0], shuffled[1]
	repeated := slices.Clone(deps)
	repeated[1] = repeated[0]
	reversed := slices.Clone(txs)
	slices.Reverse(reversed)
	if !exactWrapperSet(txs, deps) || exactWrapperSet(reversed, deps) || exactWrapperSet(txs, shuffled) ||
		exactWrapperSet(txs, repeated) || exactWrapperSet(txs, deps[1:]) || exactWrapperSet(txs, append(slices.Clone(deps), deps[0])) {
		t.Fatal("wrapper admission")
	}
	for mode, content := range []any{sigs, proof} {
		raw := encode([]any{txs, uint64(mode), []any{deps, content}})
		if hex.EncodeToString(keccak(raw, 32)) != v.Wrappers[mode] {
			t.Fatal("wrapper", mode)
		}
	}
}

func TestRejectMalformed(t *testing.T) {
	var cases map[string]string
	if e := json.Unmarshal(read(t, "invalid.json"), &cases); e != nil || len(cases) != 19 {
		t.Fatal(len(cases), e)
	}
	for name, wire := range cases {
		if _, err := parse(unhex(wire)); err == nil {
			t.Error("accepted", name)
		}
	}
}

// A shared mode number never permits guessing the grammar from the length.
// 16 new records and 15 legacy triples both occupy exactly 1440 bytes.
func TestLegacyIsolationAndDeclarationBoundary(t *testing.T) {
	old := make([]byte, 96)
	old[31] = 0x10
	old[95] = 1
	legacy := bytes.Repeat(old, 15)
	if _, err := types.ParseFrameDependencies8288(legacy); err != nil {
		t.Fatal(err)
	}
	var v set
	if err := json.Unmarshal(read(t, "vectors.json"), &v); err != nil {
		t.Fatal(err)
	}
	var x tx
	if err := rlp.DecodeBytes(unhex(v.Cases[2].Wire)[1:], &x); err != nil {
		t.Fatal(err)
	}
	entry := x.Frames[0].Data
	if _, err := types.ParseFrameDependencies8288(bytes.Repeat(entry, 16)); err == nil {
		t.Fatal("P0 accepted as SDK022")
	}
	x.Frames[0].Data = legacy
	x.Frames[0].Limits[0] = 16 * 3000
	if _, err := parse(append([]byte{6}, encode(x)...)); err == nil {
		t.Fatal("SDK022 accepted as P0")
	}
	x.Frames[0].Data = bytes.Repeat(entry, 256)
	x.Frames[0].Limits[0] = 256 * 3000
	actual, err := parse(append([]byte{6}, encode(x)...))
	if err != nil || len(actual.Deps) != 1 || actual.Gas != 256*30000 {
		t.Fatal("256 declarations must pay 256 charges before mempool policy", err)
	}
}

func TestProfilePin(t *testing.T) {
	raw, err := os.ReadFile("profile.json")
	if err != nil {
		t.Fatal(err)
	}
	var pin struct {
		Profile, Activation, Verifier, Guest string
		Revision, Protocol                   int
		Format                               string `json:"format_id"`
		Source                               string `json:"verifier_source"`
	}
	if err = json.Unmarshal(raw, &pin); err != nil {
		t.Fatal(err)
	}
	if pin.Profile != "eth2030-8288-p0-v6" || pin.Activation != "offline-only" || pin.Protocol != 6 || pin.Revision != 3 ||
		pin.Verifier != hex.EncodeToString(addr) || pin.Guest != "8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d" ||
		pin.Source != "c61a17c4349fc810cb3715cf6d7ae71a871da365" {
		t.Fatal("profile drift")
	}
	// Revision 3 binds the verifier source and full IV, even for a same-number guest.
	desc := map[string]any{"claims": "key-message-set-v1", "guest": pin.Guest, "message": 36, "proof": "lean-pq-aggregate-v1", "protocol": pin.Protocol, "public_key": 36, "rate": 2, "scheme": "leanSPHINCS", "signature": 5646, "verifier": pin.Source}
	blob, err := json.Marshal(desc)
	if err != nil {
		t.Fatal(err)
	}
	id := sha256.Sum256(append([]byte("leanvm/format/v1\x00"), blob...))
	if hex.EncodeToString(id[:]) != pin.Format {
		t.Fatal("format id")
	}
}
