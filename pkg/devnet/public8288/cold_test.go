package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestColdInventory(t *testing.T) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for i := 0; i < 64; i++ {
		if err := enc.Encode(coldGroup{Kind: "leaf", First: i * groupSize, Keys: make([]byte, 36*groupSize), Tx: make([]types.Hash, groupSize), Wrapper: []byte{1}}); err != nil {
			t.Fatal(err)
		}
	}
	raw := buf.Bytes()
	if g, k, err := readCold(bytes.NewReader(raw)); err != nil || len(g) != 64 || len(k) != 1024*36 {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{raw[:len(raw)/2], append(bytes.Clone(raw), '0'), bytes.Replace(raw, []byte("leaf"), []byte("other"), 1), bytes.Replace(raw, []byte(`"First":16`), []byte(`"First":0`), 1)} {
		if _, _, err := readCold(bytes.NewReader(bad)); err == nil {
			t.Fatal("accepted invalid inventory")
		}
	}
}
