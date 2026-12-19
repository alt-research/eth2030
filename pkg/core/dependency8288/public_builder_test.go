package dependency8288

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	v6 "github.com/eth2030/eth2030/core/public8288"
)

func testStatement(start, end int) []byte {
	b := make([]byte, (end-start)*72)
	for i := start; i < end; i++ {
		binary.BigEndian.PutUint32(b[(i-start)*72:], uint32(i+1))
	}
	return b
}

func TestRecursiveCandidateChanges(t *testing.T) {
	var children []v6.Artifact
	var cropped []byte
	for i := 0; i < 64; i++ {
		child := v6.Artifact{Claims: testStatement(i*16, i*16+16), Proof: []byte{byte(i)}}
		children = append(children, child)
		if i%4 != 0 {
			cropped = append(cropped, child.Claims[:12*72]...)
		}
	}
	for _, test := range []struct {
		target []byte
		calls  int
	}{
		{testStatement(0, 1024), 5}, {cropped, 4}, {children[18].Claims, 1}, {testStatement(0, 1024), 5},
	} {
		calls := 0
		prove := func(ctx context.Context, out, records []byte, group []v6.Artifact) ([]byte, v6.Stats, error) {
			calls++
			if len(records) != 0 || len(group) > 16 || len(group) == 0 {
				t.Fatal("fan-in")
			}
			var all []byte
			for _, a := range group {
				if len(a.Proof) == 1 && !bytes.Equal(a.Claims, testStatement(int(a.Proof[0])*16, int(a.Proof[0])*16+16)) {
					t.Fatal("mutated child")
				}
				all = append(all, a.Claims...)
			}
			for len(out) > 0 {
				if !bytes.Contains(all, out[:72]) || !bytes.Contains(test.target, out[:72]) {
					t.Fatal("wrong selection")
				}
				out = out[72:]
			}
			return []byte("checked"), v6.Stats{}, nil
		}
		proof, err := aggregateSelection(context.Background(), test.target, nil, append(children, children...), prove)
		if err != nil || string(proof) != "checked" || calls != test.calls {
			t.Fatal(calls, err)
		}
	}
}

func TestRecursiveSelectionFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	prove := func(_ context.Context, out, records []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		return nil, v6.Stats{}, v6.ErrRejected
	}
	var children []v6.Artifact
	for i := 0; i < 17; i++ {
		children = append(children, v6.Artifact{Claims: testStatement(i, i+1), Proof: []byte{1}})
	}
	if _, err := aggregateSelection(ctx, testStatement(0, 18), nil, children, prove); !errors.Is(err, ErrUnavailable) || calls != 0 {
		t.Fatal(err, calls)
	}
	if _, err := aggregateSelection(ctx, testStatement(0, 17), nil, children, prove); !errors.Is(err, ErrRejected) || calls != 1 {
		t.Fatal(err, calls)
	}
	cancel()
	if _, err := aggregateSelection(ctx, testStatement(0, 17), nil, children, prove); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestPublicMixedPruneKeepsPreparedInventory(t *testing.T) {
	// Preserve the exact PRE3 record inventory, including one displaced claim.
	// Only selected rows may appear in the resulting intermediate artifact.
	records := make([]byte, 257*5718)
	for i := 0; i < 257; i++ {
		copy(records[i*5718:], testStatement(i, i+1))
	}
	first := v6.Artifact{Claims: testStatement(257, 260), Proof: []byte{1}}
	second := v6.Artifact{Claims: testStatement(258, 261), Proof: []byte{2}}
	redundant := v6.Artifact{Claims: testStatement(1, 7), Proof: []byte{3}}
	target := testStatement(1, 261)
	calls := 0
	prove := func(ctx context.Context, out, raw []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
		calls++
		switch calls {
		case 1:
			if !bytes.Equal(raw, records) || len(children) != 0 || !bytes.Equal(out, testStatement(1, 257)) {
				t.Fatal("lost prepared snapshot or selected an evicted claim")
			}
		case 2:
			if len(raw) != 0 || len(children) != 3 || !bytes.Equal(out, target) || !bytes.Equal(children[2].Claims, testStatement(1, 257)) || !bytes.Equal(children[0].Claims, first.Claims) || !bytes.Equal(children[1].Claims, second.Claims) {
				t.Fatal("incorrect recursive statement")
			}
		default:
			t.Fatal("redundant work")
		}
		return []byte{4}, v6.Stats{}, nil
	}
	_, err := aggregateSelection(context.Background(), target, records, []v6.Artifact{redundant, first, second}, prove)
	if err != nil || calls != 2 {
		t.Fatal(err, calls)
	}
}
