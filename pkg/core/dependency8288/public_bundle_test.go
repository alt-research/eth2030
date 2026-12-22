package dependency8288

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func TestPublicBundleBoundsAndGate(t *testing.T) {
	r := &Runner{tree: testPairTree(t)}
	ext := types.FrameExtensions{Dependency8288: true, ProofClaimsRevision: types.Public8288Revision}
	malformed := PublicBundle{Proof: []byte{1}}
	data, err := rlp.EncodeToBytes(malformed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.VerifyPublicBundle(t.Context(), data, ext); !errors.Is(err, ErrRejected) {
		t.Fatal(err)
	}
	r.tree.pair.stream = &publicStream{dir: t.TempDir()}
	for _, b := range [][]byte{nil, data, append(data, 0), make([]byte, PublicBundleLimit+1)} {
		if _, err = r.VerifyPublicBundle(t.Context(), b, ext); !errors.Is(err, ErrRejected) || len(r.tree.nodes) != 0 {
			t.Fatal("malformed inventory changed cache", err)
		}
	}
}

func TestPublicBundleFullAndReplacedRecords(t *testing.T) {
	tree := testPairTree(t)
	tree.pair.stream = &publicStream{dir: t.TempDir()}
	raw := make([]byte, MaxScheduledTransactions*5718)
	var claims []byte
	for i := range MaxScheduledTransactions {
		d := raw[i*5718:]
		binary.BigEndian.PutUint32(d, uint32(i+1))
		claims = append(claims, d[:72]...)
	}
	proof := []byte{42}
	tree.rememberStream(v6.Artifact{Claims: claims, Proof: proof})
	if rest, nodes := tree.reuseRecords(raw, true); len(rest) != 0 || len(nodes) != 1 || !bytes.Equal(nodes[0].Proof, proof) {
		t.Fatal("exact full root missed")
	}
	// One replacement must not inherit a full root from another branch.
	raw[0] = 255
	if rest, nodes := tree.reuseRecords(raw, true); !bytes.Equal(rest, raw) || len(nodes) != 0 {
		t.Fatal("stale full root supplied coverage")
	}
}

func TestRecursiveBundleScopeAndReuse(t *testing.T) {
	tree := testPairTree(t)
	tree.pair.stream = &publicStream{dir: t.TempDir()}
	var group []*VerifiedWrapper
	for i := range 64 {
		rows := make([]byte, 16*72)
		for j := range 16 {
			binary.BigEndian.PutUint32(rows[j*72:], uint32(i*16+j+1))
		}
		group = append(group, &VerifiedWrapper{valid: true, public: &publicMaterial{
			raw: []byte{byte(i), 7}, child: v6.Artifact{Claims: rows, Proof: []byte{42}},
		}})
	}
	if !group[0].SamePublicWire([]byte{0, 7}) || group[0].SamePublicWire([]byte{0, 8}) || (*VerifiedWrapper)(nil).SamePublicWire(nil) {
		t.Fatal("wrong wire")
	}
	union, err := bundleClaims(group)
	if err != nil || len(union) != 1024*72 {
		t.Fatal(err)
	}
	tree.rememberStream(v6.Artifact{Claims: union, Proof: []byte{42}})
	_, children, _ := publicInputs(group)
	if more, err := tree.streamPart(t.Context(), children, func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		t.Fatal("computed an exact bundle twice")
		return nil, v6.Stats{}, nil
	}); err != nil || more {
		t.Fatal("exact root should end preparation", err)
	}
	group[63].public.child = group[0].public.child
	if _, err = bundleClaims(group); !errors.Is(err, ErrRejected) {
		t.Fatal("overlapping origins")
	}
	group[63].public.child = v6.Artifact{}
	group[63].public.records = make([]byte, 16*5718)
	if _, err = bundleClaims(group); !errors.Is(err, ErrRejected) {
		t.Fatal("mixed origins")
	}
}

func TestRecursiveOriginsFraming(t *testing.T) {
	frame := func(mode uint8, material any) []byte {
		raw, err := rlp.EncodeToBytes([]any{[][]byte{{1}}, mode, []any{[]types.PublicDependency{{}}, material}})
		if err != nil {
			t.Fatal(err)
		}
		return append(binary.BigEndian.AppendUint32(nil, uint32(len(raw))), raw...)
	}
	item := frame(1, []byte{1})
	all := bytes.Repeat(item, 64)
	r := bytes.NewReader(append(bytes.Clone(all), 42))
	got, err := readRecursiveOrigins(r)
	if err != nil || r.Len() != 1 || !bytes.Equal(got[63], item[4:]) {
		t.Fatal("lost proof boundary", err)
	}
	for _, bad := range [][]byte{all[:len(all)-1], make([]byte, 4), binary.BigEndian.AppendUint32(nil, PublicWrapperBytes+1),
		append(frame(0, [][]byte{{1}}), all...), bytes.Repeat(frame(1, make([]byte, PublicBundleLimit/64)), 64)} {
		if _, err := readRecursiveOrigins(bytes.NewReader(bad)); !errors.Is(err, ErrRejected) {
			t.Fatal("accepted invalid inventory framing", err)
		}
	}
}
