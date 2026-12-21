package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"
)

func TestPairedGroupsDynamicOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var data bytes.Buffer
	full := make(chan struct{})
	err := streamPairs(ctx, 32, &data, func(ctx context.Context, lane, i int) (map[string]any, error) {
		if i == 0 {
			select {
			case <-full:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		if i == 7 {
			close(full)
		}
		return map[string]any{"first": 16 * i}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&data)
	for i := range 32 {
		var row struct{ First, Lane int }
		if err := dec.Decode(&row); err != nil || row.First != 16*i || i == 0 && row.Lane != 0 || i > 0 && i < 8 && row.Lane != 1 {
			t.Fatal(i, row, err)
		}
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

type brokenSink struct{}

func (brokenSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestPairedGroupsFault(t *testing.T) {
	for _, worker := range []bool{true, false} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		ready := make(chan struct{})
		err := streamPairs(ctx, 128, brokenSink{}, func(ctx context.Context, lane, i int) (map[string]any, error) {
			if lane == 1 {
				close(ready)
				<-ctx.Done()
				return nil, ctx.Err()
			}
			select {
			case <-ready:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			if worker {
				return nil, io.ErrUnexpectedEOF
			}
			return map[string]any{}, nil
		})
		cancel()
		if worker && !errors.Is(err, io.ErrUnexpectedEOF) || !worker && !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(worker, err)
		}
	}
}
