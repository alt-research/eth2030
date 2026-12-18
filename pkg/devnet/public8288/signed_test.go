package main

import (
	"bytes"
	"io"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func testKeys() []byte {
	keys := make([]byte, 576)
	for i := 0; i < 16; i++ {
		keys[i*36] = byte(i + 1)
	}
	return keys
}

func TestSignedUnion(t *testing.T) {
	keys := testKeys()
	var ids []types.Hash
	for n := uint64(9); n <= 10; n++ {
		tx, err := candidate(keys, n)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, tx.Hash())
		rows, err := tx.Inner().(*types.FrameTx8141).PublicDependencies()
		h := tx.SigningHash()
		if err != nil || len(rows) != 16 || h == (types.Hash{}) {
			t.Fatal("invalid candidate", err)
		}
		for i, row := range rows {
			if !bytes.Equal(row[58:], h[:]) || !bytes.Equal(row[22:58], keys[i*36:(i+1)*36]) {
				t.Fatal("wrong claim")
			}
		}
	}
	b := retained{Keys: keys, First: 9, Transactions: ids}
	entries, err := b.entries()
	if err != nil || len(entries) != 32*90 {
		t.Fatal(err)
	}
	for i := 90; i < len(entries); i += 90 {
		if bytes.Compare(entries[i-90:i], entries[i:i+90]) >= 0 {
			t.Fatal("not a canonical union")
		}
	}
	permuted := retained{Keys: keys, Batches: []uint64{10, 9}, Transactions: []types.Hash{ids[1], ids[0]}}
	if again, e := permuted.entries(); e != nil || !bytes.Equal(entries, again) {
		t.Fatal("claim union changed on a legal permutation", e)
	}
	for _, bad := range []retained{{Keys: keys, Batches: []uint64{10}, Transactions: ids}, {Keys: keys, Batches: []uint64{10, 9}, Transactions: ids}, {Keys: keys, First: 10, Transactions: ids}, {Keys: keys, First: 9, Transactions: []types.Hash{ids[1], ids[0]}}, {Keys: keys, First: 9, Transactions: []types.Hash{ids[0], ids[0]}}, {Keys: keys}} {
		if _, err := bad.entries(); err == nil {
			t.Fatal("wrong block accepted")
		}
	}
}
func TestSignedInput(t *testing.T) {
	keys := testKeys()
	for _, bad := range [][]byte{keys[:575], make([]byte, 576), bytes.Repeat(keys[:36], 16), append(bytes.Clone(keys[36:]), keys[:36]...)} {
		if _, err := candidate(bad, 0); err == nil {
			t.Fatal("accepted invalid keys")
		}
	}
	var out bytes.Buffer
	if err := stream(io.MultiReader(bytes.NewReader(keys), bytes.NewReader(make([]byte, 5646*16-1))), &out, 1); err == nil || out.Len() != 32 {
		t.Fatal("partial wrapper")
	}
}

func TestInterveningSlotForEachPublicNonce(t *testing.T) {
	for i := uint64(250); i <= 258; i++ {
		tx, err := candidate(testKeys(), i)
		if err != nil {
			t.Fatal(err)
		}
		f := tx.Inner().(*types.FrameTx8141)
		if f.Sender[19] != 2+byte(i%16) || f.Nonce != i/16 {
			t.Fatalf("sender and nonce mismatch for batch %d", i)
		}
	}
}
