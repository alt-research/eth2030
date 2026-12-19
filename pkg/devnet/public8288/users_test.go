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

func TestIndependentUsers(t *testing.T) {
	keys := make([]byte, 1024*36)
	for i := 0; i < 1024; i++ {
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
	b := retained{Multi: true, Keys: keys, Transactions: []types.Hash{txs[1000].Hash(), txs[2].Hash()}}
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
		return checkGroups(bytes.NewReader(b))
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
