package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"
	"time"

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

func TestRecursiveInventory(t *testing.T) {
	keys := make([]byte, 1024*36)
	for i := range 1024 {
		binary.BigEndian.PutUint32(keys[36*i:], uint32(1+i))
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	origins := make([][]byte, 64)
	for i := range origins {
		origins[i], err = dep.EncodePublicWrapper(txs[16*i:][:16], nil, []byte{byte(i)})
		if err != nil {
			t.Fatal(err)
		}
	}
	prove := func(ctx context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		if len(raw) > 0 || !(len(out) == 1024*72 && len(in) == 4 || len(out) == 256*72 && len(in) == 16) {
			t.Error("bad fan-in")
		}
		var rows []byte
		for _, a := range in {
			rows = append(rows, a.Claims...)
		}
		if !bytes.Equal(rows, out) {
			t.Error("wrong recursive coverage")
		}
		return []byte{88}, v6.Stats{Trees: 1}, nil
	}
	lanes := [3]proveDirect{prove, prove, prove}
	got, err := fullBlock(t.Context(), lanes, txs, nil, origins)
	if err != nil || len(got.IDs) != 64 {
		t.Fatal(err)
	}
	origins[0] = origins[1]
	if _, e := fullBlock(t.Context(), lanes, txs, nil, origins); e == nil {
		t.Fatal("wrong user subset")
	}
	if _, e := fullBlock(t.Context(), lanes, txs, make([]byte, 1024*5646), origins); e == nil {
		t.Fatal("mixed input")
	}
}

func TestWarmLanes(t *testing.T) {
	var calls [3]int
	var lanes [3]proveDirect
	for i := range lanes {
		lanes[i] = func(ctx context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
			if len(in) != 1 || len(raw) != 0 || len(out) != 15*72 || !bytes.Equal(out, in[0].Claims[:15*72]) {
				t.Error("wrong probe")
			}
			calls[i]++
			return []byte{1}, v6.Stats{Trees: 1}, nil
		}
	}
	if err := warmLanes(t.Context(), lanes); err != nil || calls != [3]int{1, 1, 1} {
		t.Fatal(err, calls)
	}
	lanes[1] = func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error) {
		return nil, v6.Stats{}, dep.ErrUnavailable
	}
	if err := warmLanes(t.Context(), lanes); !errors.Is(err, dep.ErrUnavailable) {
		t.Fatal("missed required GPU")
	}
}

func TestRecursiveOverlapRejectsFailedSibling(t *testing.T) {
	keys := make([]byte, 1024*36)
	for i := range 1024 {
		binary.BigEndian.PutUint32(keys[36*i:], uint32(i+1))
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	origins := make([][]byte, 64)
	for i := range origins {
		origins[i], err = dep.EncodePublicWrapper(txs[i*16:][:16], nil, []byte{byte(i)})
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	first := make(chan struct{})
	failed := errors.New("fourth subtree failed")
	prove := func(ctx context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
		if len(in) != 16 {
			t.Error("merged a partial inventory")
			return nil, v6.Stats{}, dep.ErrRejected
		}
		switch in[0].Proof[0] {
		case 32:
			close(first)
			<-ctx.Done()
			return nil, v6.Stats{}, ctx.Err()
		case 48:
			select {
			case <-first:
				return nil, v6.Stats{}, failed
			case <-ctx.Done():
				return nil, v6.Stats{}, ctx.Err()
			}
		}
		return []byte{1}, v6.Stats{}, nil
	}
	got, err := fullBlock(ctx, [3]proveDirect{prove, prove, prove}, txs, nil, origins)
	if !errors.Is(err, failed) || got.Bundle != nil {
		t.Fatal(err)
	}
}
