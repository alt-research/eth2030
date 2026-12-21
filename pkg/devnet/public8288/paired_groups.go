package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"golang.org/x/sync/errgroup"
)

// Each device gets one initial leaf. Give subsequent leaves to the next
// available device. Window credits are released only by ordered publication,
// so a stalled device cannot buffer an entire corpus on the other lane.
func streamPairs(ctx context.Context, count int, out io.Writer, prove func(context.Context, int, int) (map[string]any, error)) error {
	if count < 2 {
		return errors.New("two independent groups required")
	}
	const window = 8
	jobs := make(chan int)
	type result struct {
		index int
		row   map[string]any
	}
	done := make(chan result)
	g, ctx := errgroup.WithContext(ctx)
	for lane := range 2 {
		g.Go(func() error {
			for i := lane; ; {
				if err := ctx.Err(); err != nil {
					return err
				}
				row, err := prove(ctx, lane, i)
				if err != nil {
					return err
				}
				row["lane"] = lane
				select {
				case <-ctx.Done():
					return ctx.Err()
				case done <- result{i, row}:
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case j, ok := <-jobs:
					if !ok {
						return nil
					}
					i = j
				}
			}
		})
	}
	enc := json.NewEncoder(out)
	g.Go(func() error {
		defer close(jobs)
		pending := make(map[int]map[string]any)
		for first, next := 0, 2; first < count; {
			var send chan int
			if next < count && next-first < window {
				send = jobs
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case send <- next:
				next++
			case item := <-done:
				pending[item.index] = item.row
				for pending[first] != nil {
					if err := enc.Encode(pending[first]); err != nil {
						return err
					}
					delete(pending, first)
					first++
				}
			}
		}
		return nil
	})
	return g.Wait()
}

func pairedGroups(ctx context.Context, in io.Reader, out io.Writer, pkg string, sockets [2]string, limit int) error {
	if err := dep.CheckPublicPair("cuda", sockets[0], sockets[1], filepath.Dir(sockets[0])); err != nil {
		return err
	}
	keys, sigs, txs, err := readUsers(in, limit, true)
	if err != nil {
		return err
	}
	cfg := v6.Config{Package: pkg, Backend: "cuda", Generation: 1, Session: "liv3", Scope: sha256.Sum256(keys)}
	for i := range cfg.Region {
		cfg.Region[i] = byte(i)
	}
	var lanes [2]*dep.Runner
	for i, socket := range sockets {
		cfg.Socket = socket
		r, err := dep.NewPublicRunner(cfg)
		if err != nil {
			return err
		}
		defer r.Close()
		lanes[i] = r
	}
	return streamPairs(ctx, limit/groupSize, out, func(ctx context.Context, lane, i int) (map[string]any, error) {
		job, stop := context.WithTimeout(ctx, 30*time.Second)
		defer stop()
		row, _, _, err := buildLeaf(job, lanes[lane], keys, sigs, txs, i*groupSize)
		return row, err
	})
}
