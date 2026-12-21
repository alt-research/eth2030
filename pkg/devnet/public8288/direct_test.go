package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/ethereum/go-ethereum/rlp"
)

func TestDirectBlock(t *testing.T) {
	keys := make([]byte, 1024*36)
	for i := range 1024 {
		binary.BigEndian.PutUint32(keys[i*36:], uint32(i+1))
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	var lanes [3]proveDirect
	var calls [3]int
	for i := range lanes {
		lanes[i] = func(ctx context.Context, out, raw []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
			calls[i]++
			if len(children) == 0 {
				if len(raw) != 256*5718 || len(out) != 256*72 || !bytes.Equal(out[:72], raw[:72]) {
					t.Error("leaf partition")
				}
			} else {
				if i != 2 || len(children) != 4 || len(raw) != 0 {
					t.Error("merge")
				}
				for k, a := range children {
					if !bytes.Equal(a.Claims, out[k*256*72:][:256*72]) || !bytes.Equal(a.Proof, []byte{byte(min(k, 2))}) {
						t.Error("merge order")
					}
				}
			}
			return []byte{byte(i)}, v6.Stats{}, nil
		}
	}
	sigs := make([]byte, 1024*5646)
	result, err := directBlock(t.Context(), lanes, txs, sigs)
	if err != nil {
		t.Fatal(err)
	}
	var b dep.PublicBundle
	if calls != [3]int{1, 1, 3} || len(result.IDs) != 64 || len(result.Bundle) > dep.PublicBundleLimit || rlp.DecodeBytes(result.Bundle, &b) != nil || !bytes.Equal(b.Proof, []byte{2}) {
		t.Fatal(calls, len(result.Bundle))
	}
	failed := errors.New("unavailable")
	lanes[1] = func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		return nil, v6.Stats{}, failed
	}
	if r, e := directBlock(t.Context(), lanes, txs, sigs); !errors.Is(e, failed) || r.Bundle != nil {
		t.Fatal("published partial bundle", e)
	}
}
