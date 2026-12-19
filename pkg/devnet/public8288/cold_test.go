package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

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

func TestColdBranches(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	var hits [4]int
	if err := coldBranches(ctx, func(_ context.Context, lane, index int) error {
		if lane != index%2 {
			return errors.New("wrong lane")
		}
		hits[index]++
		return nil
	}); err != nil || hits != [4]int{1, 1, 1, 1} {
		t.Fatal(err, hits)
	}
	started, drained := make(chan struct{}), make(chan struct{})
	failure := errors.New("unavailable")
	err := coldBranches(ctx, func(ctx context.Context, lane, index int) error {
		if index >= 2 {
			return errors.New("continued on failed pair")
		}
		if lane == 1 {
			close(started)
			<-ctx.Done()
			close(drained)
			return ctx.Err()
		}
		select {
		case <-started:
			return failure
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
	select {
	case <-drained:
	default:
		t.Fatal("sibling still active")
	}
	cancel()
	if err := coldBranches(ctx, func(context.Context, int, int) error { t.Fatal("started after cancellation"); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
