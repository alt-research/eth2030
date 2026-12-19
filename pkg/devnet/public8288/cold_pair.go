package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

// Four independent subtrees stay local as v6 artifacts. A wire wrapper
// allows only 16 distinct dependencies, even though it can carry 256
// transactions. Each worker has a dedicated client. A failure cancels the
// sibling and both must drain before the caller may close either client.
func coldBranches(ctx context.Context, run func(context.Context, int, int) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var wg sync.WaitGroup
	for lane := 0; lane < 2; lane++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := lane; index < 4 && ctx.Err() == nil; index += 2 {
				if err := run(ctx, lane, index); err != nil {
					cancel(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	return context.Cause(ctx)
}

// A devnet-only comparison using two explicitly supplied GPU routes. The
// collector checks every subtree, including those it generated itself.
func coldPair(ctx context.Context, enc *json.Encoder, cfg v6.Config, second string, check *v6.Verifier, groups []coldGroup, txs []*types.Transaction, trial int) error {
	var clients [2]*dep.Runner
	var inputs [2][]*dep.VerifiedWrapper
	for i := range clients {
		if i == 1 {
			cfg.Socket = second
		}
		r, err := dep.NewEconomicPublicRunner(cfg)
		if err != nil {
			return err
		}
		defer r.Close()
		clients[i] = r
		inputs[i], err = admitCold(ctx, r, groups, txs)
		if err != nil {
			return err
		}
	}
	collector, err := v6.New(cfg)
	if err != nil {
		return err
	}
	defer collector.Close()
	var children [4]v6.Artifact
	var times [4]int64
	start := time.Now()
	err = coldBranches(ctx, func(ctx context.Context, lane, index int) error {
		mark := time.Now()
		part := txs[index*256:][:256]
		proof, err := clients[lane].AggregatePublic(ctx, part, extensions, inputs[lane][index*16:][:16])
		if err != nil {
			return err
		}
		statement, err := claims(part)
		children[index] = v6.Artifact{Claims: statement, Proof: proof}
		times[index] = time.Since(mark).Microseconds()
		return err
	})
	if err != nil {
		return err
	}
	parallel := time.Since(start)
	for _, child := range children {
		if err = check.Verify(ctx, child); err != nil {
			return err
		}
	}
	want, err := claims(txs)
	if err != nil {
		return err
	}
	proof, _, err := collector.Prove(ctx, want, nil, children[:])
	elapsed := time.Since(start)
	if err != nil {
		return err
	}
	if err = check.Verify(ctx, v6.Artifact{Claims: want, Proof: proof}); err != nil {
		return err
	}
	return enc.Encode(map[string]any{"trial": trial, "claims": len(txs), "prepare_us": elapsed.Microseconds(), "parallel_us": parallel.Microseconds(), "branch_us": times, "bytes": len(proof), "sha256": fmt.Sprintf("%x", sha256.Sum256(proof))})
}
