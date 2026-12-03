package types

import (
	"bytes"
	"math/big"
	"testing"
)

func TestProof12714DecodeBounds(t *testing.T) {
	fixture := func(frames, blobs int) []byte {
		p := &FrameProof12714{ChainID: big.NewInt(1), Frames: make([]Frame8141, frames), BlobVersionedHashes: make([]Hash, blobs)}
		for i := range p.BlobVersionedHashes {
			p.BlobVersionedHashes[i][0] = 1
		}
		raw, err := p.Encode()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	for name, raw := range map[string][]byte{"frames": fixture(10000, 0), "blob-hashes": fixture(1, 10000)} {
		t.Run(name, func(t *testing.T) {
			for _, generic := range []bool{false, true} {
				var err error
				allocs := testing.AllocsPerRun(3, func() {
					if generic {
						_, err = DecodeTxRLP(raw)
					} else {
						_, err = DecodeProof12714(raw)
					}
				})
				if err == nil || allocs > 32 {
					t.Fatalf("generic=%v, allocations=%v err=%v", generic, allocs, err)
				}
				t.Logf("generic=%v: %d-byte oversized collection rejected with %.0f allocations", generic, len(raw), allocs)
			}
		})
	}
	for _, raw := range [][]byte{fixture(1, 0), fixture(frame8141MaxFrames, FrameMaxBlobs)} {
		x, err := DecodeProof12714(raw)
		if err != nil || x.Validate() != nil {
			t.Fatal("valid boundary rejected", err)
		}
		encoded, err := x.Encode()
		if err != nil || !bytes.Equal(raw, encoded) {
			t.Fatal("valid wire encoding changed", err)
		}
		if _, err := DecodeTxRLP(raw); err != nil {
			t.Fatal("generic decoder rejected a valid boundary", err)
		}
	}
}
