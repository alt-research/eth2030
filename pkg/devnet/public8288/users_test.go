package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"slices"
	"testing"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestFullInventoryVerification(t *testing.T) {
	const n = dep.MaxScheduledTransactions
	keys := make([]byte, 2*n*36)
	for i := 0; i < 2*n; i++ {
		binary.BigEndian.PutUint32(keys[i*36:], uint32(i+1))
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	b := retained{Multi: true, Keys: keys}
	for _, tx := range txs[:n] {
		b.Transactions = append(b.Transactions, tx.Hash())
	}
	if entries, err := b.entries(); err != nil || len(entries) != 90*n {
		t.Fatal(len(entries), err)
	}
	b.Transactions = append(b.Transactions, txs[n].Hash())
	if _, err := b.entries(); err == nil {
		t.Fatal("oversized inventory")
	}
}

func TestIndependentUsers(t *testing.T) {
	keys := make([]byte, maxUsers*36)
	for i := 0; i < maxUsers; i++ {
		binary.BigEndian.PutUint32(keys[i*36:], uint32(i+1))
	}
	txs, e := users(keys)
	if e != nil {
		t.Fatal(e)
	}
	var digests bytes.Buffer
	if err := hashes(bytes.NewReader(keys), &digests); err != nil {
		t.Fatal(err)
	}
	seen := map[types.Address]bool{}
	for i, tx := range txs {
		f := tx.Inner().(*types.FrameTx8141)
		rows, err := f.PublicDependencies()
		h := tx.SigningHash()
		if seen[f.Sender] || f.Nonce != 0 || err != nil || len(rows) != 1 || !bytes.Equal(rows[0][22:58], keys[i*36:][:36]) || !bytes.Equal(rows[0][58:], digests.Next(32)) || !bytes.Equal(rows[0][58:], h[:]) {
			t.Fatal(i, err)
		}
		seen[f.Sender] = true
	}
	if _, err := dep.EncodePublicWrapper(txs[:17], nil, []byte{1}); err == nil {
		t.Fatal("exceeded wrapper bound")
	}
	// Paired cold workers must exchange these as local artifacts. The
	// wire dependency cap is independent of the transaction count cap.
	if _, err := dep.EncodePublicWrapper(txs[:256], nil, []byte{1}); err == nil {
		t.Fatal("accepted 256 independent dependencies on the wire")
	}
	if projected, err := claims(txs[:256]); err != nil || len(projected) != 256*72 {
		t.Fatal("local subtree projection", err)
	}
	b := retained{Multi: true, Keys: keys, Transactions: []types.Hash{txs[maxUsers-1].Hash(), txs[2].Hash()}}
	if rows, err := b.entries(); err != nil || len(rows) != 180 {
		t.Fatal(err)
	}
	b.Transactions[0] = b.Transactions[1]
	if _, err := b.entries(); err == nil {
		t.Fatal("duplicate")
	}
	b.Transactions[0] = types.Hash{}
	if _, err := b.entries(); err == nil {
		t.Fatal("unrelated user")
	}
}

func TestMalformedUsers(t *testing.T) {
	k := testKeys()
	duplicate := bytes.Clone(k)
	copy(duplicate, duplicate[36:72])
	zero := bytes.Clone(k)
	zero[0] = 0
	for _, bad := range [][]byte{nil, duplicate, zero, k[:len(k)-1], k[:36*15], append(k, make([]byte, 36)...), make([]byte, 2048*36)} {
		if _, err := users(bad); err == nil {
			t.Fatal("accepted malformed keys")
		}
	}
}

func TestModeOneManifestBinding(t *testing.T) {
	keys := testKeys()
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, tx := range txs {
		ids = append(ids, tx.Hash().Hex())
	}
	slices.Sort(ids)
	check := func(raw []byte) error {
		b, e := json.Marshal(map[string]any{"keys": keys, "groups": []any{map[string]any{"ids": ids, "wrapper": raw}}})
		if e != nil {
			t.Fatal(e)
		}
		if len(b)*(maxUsers/groupSize) > manifestLimit {
			t.Fatal("scaled Mode 1 manifest would truncate")
		}
		return checkGroups(bytes.NewReader(b))
	}
	// A real-sized v6 leaf must fit even at maximum stream length.
	large, err := dep.EncodePublicWrapper(txs, nil, make([]byte, 170000))
	if err != nil || check(large) != nil {
		t.Fatal("large Mode 1 manifest", err)
	}
	raw, e := dep.EncodePublicWrapper(txs, nil, []byte{1})
	if e != nil || check(raw) != nil {
		t.Fatal(e)
	}
	sigs := make([][]byte, len(txs))
	for i := range sigs {
		sigs[i] = make([]byte, 5646)
	}
	direct, e := dep.EncodePublicWrapper(txs, sigs, nil)
	if e != nil {
		t.Fatal(e)
	}
	if check(direct) == nil {
		t.Fatal("Mode 0 manifest")
	}
	ids[0] = ids[1]
	if check(raw) == nil {
		t.Fatal("wrong hash")
	}
}

func TestScheduledInventoryJournal(t *testing.T) {
	keys := make([]byte, 1024*36)
	for i := 0; i < 1024; i++ {
		binary.BigEndian.PutUint32(keys[i*36:], uint32(i+1))
	}
	txs, e := users(keys)
	if e != nil {
		t.Fatal(e)
	}
	var groups []dep.StoredWrapper
	for i := 0; i < len(txs); i += 16 {
		raw, e := dep.EncodePublicWrapper(txs[i:i+16], nil, []byte{1})
		if e != nil {
			t.Fatal(e)
		}
		group := dep.StoredWrapper{Wrapper: raw}
		for _, tx := range txs[i : i+16] {
			group.ActiveIDs = append(group.ActiveIDs, tx.Hash())
		}
		groups = append(groups, group)
	}
	file := t.TempDir() + "/public.json"
	legacy, e := dep.NewPublicJournal(file, types.Hash{1})
	if e != nil {
		t.Fatal(e)
	}
	scheduled, e := dep.NewScheduledPublicJournal(file, types.Hash{1})
	if e != nil {
		t.Fatal(e)
	}
	if e = legacy.Commit(groups[:16]); e != nil {
		t.Fatal(e)
	}
	if got, e := scheduled.Load(); e != nil || len(got) != 16 {
		t.Fatal("legacy recovery", e)
	}
	if e = scheduled.Commit(groups); e != nil {
		t.Fatal(e)
	}
	if _, e := legacy.Load(); e == nil {
		t.Fatal("legacy budget changed")
	}
	extra := dep.StoredWrapper{Wrapper: groups[0].Wrapper, ActiveIDs: []types.Hash{{1}}}
	if e = scheduled.Commit(append(groups, extra)); e == nil {
		t.Fatal("oversized inventory")
	}
	if got, e := scheduled.Load(); e != nil || len(got) != 64 {
		t.Fatal("failed recovery", e)
	}
}

func TestP5ReplayIndex(t *testing.T) {
	keys := testKeys()
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	var index replayIndex
	b := retained{Keys: keys, Multi: true, Transactions: []types.Hash{txs[1].Hash()}}
	first, err := b.indexedEntries(&index)
	if err != nil {
		t.Fatal(err)
	}
	b.Transactions[0] = txs[2].Hash()
	if second, err := b.indexedEntries(&index); err != nil || bytes.Equal(first, second) {
		t.Fatal("reused wrong union", err)
	}
	copy(keys[:36], keys[36:72])
	if _, err := b.indexedEntries(&index); err == nil {
		t.Fatal("changed corpus passed")
	}
	b.Keys = bytes.Clone(index.keys)
	b.Transactions = append(b.Transactions, b.Transactions[0])
	if _, err := b.indexedEntries(&index); err == nil {
		t.Fatal("cached duplicate passed")
	}
}
