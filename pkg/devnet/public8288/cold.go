package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

type coldGroup struct {
	Kind          string
	First         int
	Keys, Wrapper []byte
	Tx            []types.Hash
}

func readCold(in io.Reader) ([]coldGroup, []byte, error) {
	dec := json.NewDecoder(io.LimitReader(in, 180<<20))
	var groups []coldGroup
	var keys []byte
	for i := 0; i < 64; i++ {
		var g coldGroup
		if err := dec.Decode(&g); err != nil {
			return nil, nil, err
		}
		if g.Kind != "leaf" || g.First != i*groupSize || len(g.Keys) != 36*groupSize || len(g.Tx) != groupSize || len(g.Wrapper) == 0 || len(g.Wrapper) > dep.PublicWrapperBytes {
			return nil, nil, fmt.Errorf("invalid cold input %d", i)
		}
		keys = append(keys, g.Keys...)
		groups = append(groups, g)
	}
	if dec.Decode(new(json.RawMessage)) != io.EOF {
		return nil, nil, errors.New("expected only 64 groups")
	}
	return groups, keys, nil
}

// Compare fresh local inventories on an already running service. The same
// sealed public groups go through the real admission path on every pass.
// Counterbalance order to expose any effect of a warm remote service.
func coldComparison(ctx context.Context, in io.Reader, out io.Writer, pkg string, sockets []string) error {
	groups, keys, err := readCold(in)
	if err != nil {
		return err
	}
	txs, err := users(keys)
	if err != nil {
		return err
	}
	cfg := v6.Config{Package: pkg, Socket: sockets[0], Backend: "cuda", Generation: 1, Session: "liv3", Scope: sha256.Sum256(keys)}
	for i := range cfg.Region {
		cfg.Region[i] = byte(i)
	}
	check, err := v6.OpenVerifier(pkg, "")
	if err != nil {
		return err
	}
	defer check.Close()
	enc := json.NewEncoder(out)
	if len(sockets) == 2 {
		if sockets[0] == sockets[1] {
			return errors.New("expected distinct prover sockets")
		}
		for trial := 0; trial < 2; trial++ {
			if err := coldPair(ctx, enc, cfg, sockets[1], check, groups, txs, trial); err != nil {
				return err
			}
		}
		return nil
	}
	for trial, p2 := range []bool{false, true, true, false} {
		if err := coldTrial(ctx, enc, cfg, check, trial, p2, groups, txs); err != nil {
			return fmt.Errorf("trial %d: %w", trial, err)
		}
	}
	return nil
}

func coldTrial(ctx context.Context, enc *json.Encoder, cfg v6.Config, check *v6.Verifier, trial int, p2 bool, groups []coldGroup, txs []*types.Transaction) error {
	open := dep.NewScheduledPublicRunner
	if p2 {
		open = dep.NewEconomicPublicRunner
	}
	r, err := open(cfg)
	if err != nil {
		return err
	}
	defer r.Close()
	inputs, err := admitCold(ctx, r, groups, txs)
	if err != nil {
		return err
	}
	slog.Info("cold preparation", "trial", trial, "p2", p2)
	start := time.Now()
	stats, err := r.PreparePublic(ctx, inputs)
	prep := time.Since(start)
	if err != nil {
		return err
	}
	if stats.Trees == 0 || stats.Uploaded != 0 {
		return errors.New("missing recursive preparation")
	}
	full, err := claims(txs)
	if err != nil {
		return err
	}
	for _, count := range []int{len(txs), 40} {
		want, err := claims(txs[:count])
		if err != nil {
			return err
		}
		final, cancel := context.WithTimeout(ctx, 2400*time.Millisecond)
		start = time.Now()
		proof, err := r.AggregatePublic(final, txs[:count], extensions, inputs[:(count+groupSize-1)/groupSize])
		elapsed := time.Since(start)
		cancel()
		if err != nil {
			return err
		}
		if err = check.Verify(ctx, v6.Artifact{Claims: want, Proof: proof}); err != nil {
			return err
		}
		if count < len(txs) && !errors.Is(check.Verify(ctx, v6.Artifact{Claims: full, Proof: proof}), v6.ErrRejected) {
			return errors.New("prune accepted as full")
		}
		if err = enc.Encode(map[string]any{"trial": trial, "economic": p2, "claims": count, "prepare_us": prep.Microseconds(), "trees": stats.Trees, "final_us": elapsed.Microseconds(), "bytes": len(proof), "sha256": fmt.Sprintf("%x", sha256.Sum256(proof))}); err != nil {
			return err
		}
	}
	return nil
}

func admitCold(ctx context.Context, r *dep.Runner, groups []coldGroup, txs []*types.Transaction) ([]*dep.VerifiedWrapper, error) {
	var inputs []*dep.VerifiedWrapper
	for _, g := range groups {
		w, err := dep.VerifyWrapper(ctx, g.Wrapper, extensions, nil, r)
		if err != nil {
			return nil, err
		}
		if !slices.Equal(g.Tx, w.IDs()) {
			return nil, fmt.Errorf("wrong wrapper IDs at %d", g.First)
		}
		for _, tx := range txs[g.First : g.First+groupSize] {
			if !slices.Contains(g.Tx, tx.Hash()) {
				return nil, fmt.Errorf("wrong user at %d", g.First)
			}
		}
		inputs = append(inputs, w)
	}
	return inputs, nil
}
