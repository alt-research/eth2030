package dependency8288

import (
	"bytes"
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
