package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

var extensions = types.FrameExtensions{ProofClaimsRevision: types.Public8288Revision, Dependency8288: true, Proof12714: true, ProofClaims: true, ReservedNonceKeys8141: true}

func claims(txs []*types.Transaction) ([]byte, error) {
	var rows []types.PublicDependency
	for _, tx := range txs {
		d, e := tx.Inner().(*types.FrameTx8141).PublicDependencies()
		if e != nil {
			return nil, e
		}
		rows = append(rows, d...)
	}
	if len(rows) != len(txs) {
		return nil, fmt.Errorf("one dependency per user required")
	}
	return v6.Project(types.PublicUnion(rows))
}

func sweep(ctx context.Context, in io.Reader, out io.Writer, pkg, socket string, limit int, scheduled, groupsOnly bool) error {
	keys, sigs, txs, e := readUsers(in, limit, groupsOnly)
	if e != nil {
		return e
	}
	cfg := v6.Config{Package: pkg, Socket: socket, Backend: "cuda", Generation: 1, Session: "liv3", Scope: sha256.Sum256(keys)}
	for i := range cfg.Region {
		cfg.Region[i] = byte(i)
	}
	runner, e := dep.NewPublicRunner(cfg)
	if e != nil {
		return e
	}
	defer runner.Close()
	directRunner, recursiveRunner := runner, runner
	if scheduled {
		// Distinct inventories keep the Mode 0 and Mode 1 controls independent.
		directRunner, e = dep.NewScheduledPublicRunner(cfg)
		if e != nil {
			return e
		}
		defer directRunner.Close()
		recursiveRunner, e = dep.NewScheduledPublicRunner(cfg)
		if e != nil {
			return e
		}
		defer recursiveRunner.Close()
	}
	check, e := v6.OpenVerifier(pkg, "")
	if e != nil {
		return e
	}
	defer check.Close()
	enc := json.NewEncoder(out)
	var direct, children []*dep.VerifiedWrapper
	for start := 0; start < limit; start += groupSize {
		row, w, verified, err := buildLeaf(ctx, runner, keys, sigs, txs, start)
		if err != nil {
			return err
		}
		direct = append(direct, w)
		children = append(children, verified)
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	if groupsOnly {
		return nil
	}
	widths := []int{16, 32, 33, 34, 35, 36, 37, 38, 40, 48, 64, 128, 256, 512, 1024}
	// A short independent run scans every width around the crossover.
	if limit == 64 {
		widths = nil
		for n := 16; n <= 40; n++ {
			widths = append(widths, n)
		}
		widths = append(widths, 48, 64)
	}
	for _, n := range widths {
		if n > limit {
			break
		}
		groups := (n + groupSize - 1) / groupSize
		kinds := []string{"direct", "recursive"}
		if n&(n-1) == 0 {
			kinds = append(kinds, "pruned")
		}
		full, err := claims(txs[:n])
		if err != nil {
			return err
		}
		for _, kind := range kinds {
			selected := txs[:n]
			inputs := children[:groups]
			if kind == "direct" {
				inputs = direct[:groups]
			}
			if kind == "pruned" {
				selected = nil
				for i, tx := range txs[:n] {
					if i%4 != 3 {
						selected = append(selected, tx)
					}
				}
			}
			want, e := claims(selected)
			if e != nil {
				return e
			}
			active := recursiveRunner
			if kind == "direct" {
				active = directRunner
			}
			var prep time.Duration
			var stats v6.Stats
			if scheduled && kind != "pruned" {
				before := time.Now()
				stats, e = active.PreparePublic(ctx, inputs)
				prep = time.Since(before)
				if e != nil {
					return fmt.Errorf("prepare %s %d: %w", kind, n, e)
				}
			}
			final, cancel := ctx, func() {}
			if scheduled {
				final, cancel = context.WithTimeout(ctx, 2400*time.Millisecond)
			}
			begin := time.Now()
			proof, e := active.AggregatePublic(final, selected, extensions, inputs)
			cancel()
			elapsed := time.Since(begin)
			if e != nil {
				return fmt.Errorf("%s %d: %w", kind, n, e)
			}
			if e = check.Verify(ctx, v6.Artifact{Claims: want, Proof: proof}); e != nil {
				return e
			}
			if kind == "pruned" && !errors.Is(check.Verify(ctx, v6.Artifact{Claims: full, Proof: proof}), v6.ErrRejected) {
				return fmt.Errorf("wrong union was not rejected")
			}
			row := map[string]any{"kind": kind, "n": n, "selected": len(selected), "us": elapsed.Microseconds(), "bytes": len(proof), "proof": proof, "raw_bytes": 5646 * len(selected), "sha256": fmt.Sprintf("%x", sha256.Sum256(proof))}
			if scheduled {
				row["prepare_us"] = prep.Microseconds()
				row["prepare_trees"] = stats.Trees
				row["budget_us"] = 2400000
			}
			if e = enc.Encode(row); e != nil {
				return e
			}
		}
	}
	return nil
}

func readUsers(in io.Reader, limit int, groupsOnly bool) ([]byte, []byte, []*types.Transaction, error) {
	const unit = 36 + 5646
	capacity := 1024
	if groupsOnly {
		capacity = maxUsers
	}
	corpus, e := io.ReadAll(io.LimitReader(in, int64(capacity*unit+1)))
	if e != nil {
		return nil, nil, nil, e
	}
	count := len(corpus) / unit
	if len(corpus)%unit != 0 || limit > count || (groupsOnly && limit != count) || limit < groupSize || limit&(limit-1) != 0 {
		return nil, nil, nil, fmt.Errorf("invalid corpus or limit")
	}
	keys := corpus[:count*36]
	sigs := corpus[count*36:]
	txs, e := users(keys)
	if e != nil {
		return nil, nil, nil, e
	}
	return keys, sigs, txs, nil
}
func buildLeaf(ctx context.Context, runner *dep.Runner, keys, sigs []byte, txs []*types.Transaction, start int) (map[string]any, *dep.VerifiedWrapper, *dep.VerifiedWrapper, error) {
	group := txs[start : start+groupSize]
	signatures := make([][]byte, groupSize)
	for i := range signatures {
		signatures[i] = sigs[(i+start)*5646:][:5646]
	}
	raw, e := dep.EncodePublicWrapper(group, signatures, nil)
	if e != nil {
		return nil, nil, nil, e
	}
	w, e := dep.VerifyWrapper(ctx, raw, extensions, nil, runner)
	if e != nil {
		return nil, nil, nil, fmt.Errorf("admission %d: %w", start, e)
	}

	begin := time.Now()
	proof, e := runner.AggregatePublic(ctx, group, extensions, []*dep.VerifiedWrapper{w})
	if e != nil {
		return nil, nil, nil, fmt.Errorf("leaf %d: %w", start, e)
	}
	elapsed := time.Since(begin)
	child, e := dep.EncodePublicWrapper(group, nil, proof)
	if e != nil {
		return nil, nil, nil, e
	}
	verified, e := dep.VerifyWrapper(ctx, child, extensions, nil, runner)
	if e != nil {
		return nil, nil, nil, e
	}

	return map[string]any{"kind": "leaf", "first": start, "keys": keys[start*36:][:groupSize*36], "tx": verified.IDs(), "wrapper": child, "bytes": len(proof), "us": elapsed.Microseconds(), "mode0_bytes": len(raw)}, w, verified, nil
}
