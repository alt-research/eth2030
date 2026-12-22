package main

import (
	"bytes"
	"context"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

func TestSlotWindow(t *testing.T) {
	base := time.Unix(1797945763, 0)
	at := func(ms int) time.Time { return base.Add(time.Duration(ms) * time.Millisecond) }
	for _, c := range []struct{ now, last, want int }{
		{1, 0, 660}, {660, 0, 660}, {750, 0, 750}, {801, 0, 4660}, {8200, 500, 8660},
		{8200, 670, 8660}, {8200, 780, 8680}, {8700, 660, 8700}, {8820, 660, 12660}, {16200, 660, 16660},
	} {
		var last time.Time
		if c.last > 0 {
			last = at(c.last)
		}
		if got := sendAt(at(c.now), last, base); !got.Equal(at(c.want)) {
			t.Fatalf("%+v: %v", c, got.Sub(base))
		}
	}
	// Thousands of fsync and scheduler delays must not accumulate.
	for i := 0; i < 10000; i++ {
		p := at(i*8000 + 660)
		last := p.Add(time.Duration(2+i%13) * time.Millisecond)
		if got := sendAt(p.Add(7950*time.Millisecond), last, base); !got.Equal(p.Add(cadence)) {
			t.Fatalf("phase drift at %d: %v", i, got.Sub(p))
		}
	}
	// Late inclusion must skip a proposal instead of compressing the next interval.
	last := at(660)
	for i := 0; i < 256; i++ {
		now := last.Add(7600 * time.Millisecond)
		if i%17 == 0 {
			now = now.Add(2 * time.Second)
		}
		next := sendAt(now, last, base)
		phase := next.Sub(base) % rc3Slot
		if next.Sub(last) < cadence-100*time.Millisecond || next.Before(now) || phase < sendPhase || phase > latestPhase {
			t.Fatal(i, next)
		}
		last = next
	}
}

func TestSuccessorBinding(t *testing.T) {
	fee := big.NewInt(1e9)
	a, b := sample(), sample()
	b.Address[17]++
	b.Public = bytes.Repeat([]byte{53}, 36)
	st := &state{Wallets: []wallet{a, b}, Pending: &submission{Nonces: []uint64{3, 7}}}
	txs, ns, err := successor(st, fee)
	must(t, err)
	if !slices.Equal(ns, []uint64{4, 8}) || st.Pending.Nonces[0] != 3 {
		t.Fatal("changed predecessor")
	}
	ids := []types.Hash{txs[0].Hash(), txs[1].Hash()}
	slices.SortFunc(ids, func(a, b types.Hash) int { return bytes.Compare(a[:], b[:]) })
	s := &submission{Wire: []byte{1}, IDs: ids, Nonces: ns}
	if !matches(s, txs, ns) || matches(s, txs, []uint64{3, 8}) {
		t.Fatal("wrong stage binding")
	}
	txs[0], err = candidate(a, 4, big.NewInt(1e9+1))
	must(t, err)
	if matches(s, txs, ns) {
		t.Fatal("fee mismatch")
	}
	st.Pending.Nonces[0] = ^uint64(0)
	if _, _, err = successor(st, fee); err == nil {
		t.Fatal("nonce wrapped")
	}
	st.Staged = s
	if _, _, err = successor(st, fee); err == nil {
		t.Fatal("overwrote stage")
	}
}

func TestStagedRecoveryAndBarrier(t *testing.T) {
	root := t.TempDir()
	dir, pass := filepath.Join(root, "sender"), filepath.Join(root, "pass")
	must(t, os.WriteFile(pass, bytes.Repeat([]byte{42}, 32), 0600))
	v, st, err := openVault(dir, pass, true)
	must(t, err)
	st.Wallets = []wallet{sample()}
	st.Pending = &submission{IDs: []types.Hash{{1}}, Nonces: []uint64{3}, Wire: []byte("pending")}
	fee := big.NewInt(1e9)
	txs, ns, err := successor(st, fee)
	must(t, err)
	st.Staged = &submission{IDs: []types.Hash{txs[0].Hash()}, Nonces: ns, Wire: []byte("next sealed wire")}
	st.LastAttempt = 123
	must(t, v.save(st))
	must(t, v.lock.Close())
	v, st, err = openVault(dir, pass, false)
	must(t, err)
	defer v.lock.Close()
	if st.LastAttempt != 123 || string(st.Pending.Wire) != "pending" || string(st.Staged.Wire) != "next sealed wire" {
		t.Fatal("lost history")
	}
	a, b := newStub(), newStub()
	a.receiptHash, b.receiptHash = a.canonical, b.canonical
	n := network{a.serve(t), b.serve(t)}
	ctx := context.Background()
	release := func(ctx context.Context) error {
		return releaseStage(ctx, n, v, st, time.Now().Add(-660*time.Millisecond), time.Time{}, types.Hash{2}, fee)
	}
	if release(ctx) == nil {
		t.Fatal("released with previous batch pending")
	}
	partial := network{n[0], newStub().serve(t)}
	if err := confirmEvery(ctx, partial, v, st, 50*time.Millisecond, 10*time.Millisecond); err == nil || st.Pending == nil || st.Staged == nil {
		t.Fatal("partial confirmation")
	}
	must(t, confirmEvery(ctx, n, v, st, time.Second, 10*time.Millisecond))
	if st.Next[0] != 4 || st.Pending != nil || st.Staged == nil {
		t.Fatal("wrong promotion")
	}
	a.nonce.Store(4)
	b.nonce.Store(3)
	if release(ctx) == nil {
		t.Fatal("disagreement")
	}
	a.nonce.Store(3)
	if release(ctx) == nil {
		t.Fatal("rollback")
	}
	a.nonce.Store(5)
	b.nonce.Store(5)
	if release(ctx) == nil {
		t.Fatal("stale stage")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if release(canceled) == nil || st.Pending != nil || st.Staged == nil {
		t.Fatal("canceled")
	}
	a.nonce.Store(4)
	b.nonce.Store(4)
	must(t, release(ctx))
	if st.Staged != nil || string(st.Pending.Wire) != "next sealed wire" || a.sends.Load()+b.sends.Load() != 0 {
		t.Fatal("stage/submit separation")
	}
}
