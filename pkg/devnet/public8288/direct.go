package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
	"golang.org/x/sync/errgroup"
)

type directResult struct {
	Bundle []byte
	IDs    [][]types.Hash
	LeafUS [4]int64
	RootUS int64
}

type proveDirect func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error)

// Partition in claim order, independently of transaction order in a wrapper.
// The fast device takes a second leaf, then merges all four verified results.
func directBlock(ctx context.Context, lanes [3]proveDirect, txs []*types.Transaction, sigs []byte) (directResult, error) {
	var b dep.PublicBundle
	var result directResult
	if len(txs) != 1024 || len(sigs) != 1024*5646 {
		return result, fmt.Errorf("incomplete block")
	}
	output, err := claims(txs)
	if err != nil || len(output) != 1024*72 {
		return result, fmt.Errorf("invalid user claims")
	}
	raw := make([]byte, 0, 1024*5718)
	for j := range b.Wrappers {
		group := txs[j*16:][:16]
		var signatures [][]byte
		var ids []types.Hash
		for k, tx := range group {
			i := j*16 + k
			sig := sigs[i*5646:][:5646]
			signatures = append(signatures, sig)
			raw = append(raw, output[i*72:][:72]...)
			raw = append(raw, sig...)
			ids = append(ids, tx.Hash())
		}
		b.Wrappers[j], err = dep.EncodePublicWrapper(group, signatures, nil)
		if err != nil {
			return result, err
		}
		result.IDs = append(result.IDs, ids)
	}
	children := make([]v6.Artifact, 4)
	g, job := errgroup.WithContext(ctx)
	for lane, prove := range lanes {
		g.Go(func() error {
			for i := lane; i < 4; i++ {
				start := time.Now()
				part := output[i*256*72:][:256*72]
				proof, _, e := prove(job, part, raw[i*256*5718:][:256*5718], nil)
				if e != nil {
					return fmt.Errorf("leaf %d: %w", i, e)
				}
				result.LeafUS[i] = time.Since(start).Microseconds()
				children[i] = v6.Artifact{Claims: part, Proof: proof}
				if lane != 2 {
					break
				}
			}
			return nil
		})
	}
	if err = g.Wait(); err != nil {
		return result, err
	}
	start := time.Now()
	b.Proof, _, err = lanes[2](ctx, output, nil, children)
	if err != nil {
		return result, fmt.Errorf("root: %w", err)
	}
	result.RootUS = time.Since(start).Microseconds()
	result.Bundle, err = rlp.EncodeToBytes(b)
	return result, err
}

func direct(ctx context.Context, args []string) error {
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	keys, sigs, txs, err := readUsers(f, 4096, true)
	if err != nil {
		return err
	}
	region, err := hex.DecodeString(args[2])
	if err != nil || len(region) != 32 {
		return fmt.Errorf("invalid region")
	}
	var lanes [3]proveDirect
	for i, sock := range args[3:] {
		if slices.Contains(args[3:3+i], sock) {
			return fmt.Errorf("duplicate lane")
		}
		c, e := v6.New(v6.Config{Package: args[1], Backend: "cuda", Scope: sha256.Sum256(keys), Region: [32]byte(region), Generation: 1, Socket: sock, Session: "pip3", SingleAttemptAGG3: true})
		if e != nil {
			return e
		}
		defer c.Close()
		if e = c.ReadyForAggregation(ctx); e != nil {
			return e
		}
		lanes[i] = func(ctx context.Context, out, raw []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
			if len(children) == 0 {
				return c.ProveCold(ctx, out, raw, nil)
			}
			return c.Prove(ctx, out, raw, children)
		}
	}
	out := json.NewEncoder(os.Stdout)
	if err = out.Encode("ready"); err != nil {
		return err
	}
	for i := 0; i < len(txs); i += 1024 {
		if _, err = io.ReadFull(os.Stdin, make([]byte, 1)); err != nil {
			return err
		}
		job, cancel := context.WithTimeout(ctx, 10*time.Second)
		res, e := directBlock(job, lanes, txs[i:][:1024], sigs[i*5646:][:1024*5646])
		cancel()
		if e != nil {
			return e
		}
		if err = out.Encode(res); err != nil {
			return err
		}
	}
	return nil
}
