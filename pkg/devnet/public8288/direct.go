package main

import (
	"bytes"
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
	Bundle    []byte
	IDs       [][]types.Hash
	LeafUS    [4]int64
	RootUS    int64
	ServiceUS int64
}

type proveDirect func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error)

// Partition in claim order, independently of transaction order in a wrapper.
// The fast device takes a second leaf, then merges all four verified results.
func directBlock(ctx context.Context, lanes [3]proveDirect, txs []*types.Transaction, sigs []byte) (directResult, error) {
	return fullBlock(ctx, lanes, txs, sigs, nil)
}

func fullBlock(ctx context.Context, lanes [3]proveDirect, txs []*types.Transaction, sigs []byte, origins [][]byte) (directResult, error) {
	var b dep.PublicBundle
	var result directResult
	if len(txs) != 1024 || !(len(sigs) == 1024*5646 && len(origins) == 0 || len(sigs) == 0 && len(origins) == 64) {
		return result, fmt.Errorf("incomplete block")
	}
	output, err := claims(txs)
	if err != nil || len(output) != 1024*72 {
		return result, fmt.Errorf("invalid user claims")
	}
	var raw []byte
	var inputs []v6.Artifact
	if len(sigs) > 0 {
		raw = make([]byte, 0, 1024*5718)
	}
	for j := range b.Wrappers {
		group := txs[j*16:][:16]
		var signatures [][]byte
		var ids []types.Hash
		for k, tx := range group {
			ids = append(ids, tx.Hash())
			if len(origins) > 0 {
				continue
			}
			i := j*16 + k
			sig := sigs[i*5646:][:5646]
			signatures = append(signatures, sig)
			raw = append(raw, output[i*72:][:72]...)
			raw = append(raw, sig...)

		}
		var proof []byte
		if len(origins) > 0 {
			var wire struct {
				Txs     rlp.RawValue
				Mode    uint8
				Content struct {
					Deps  rlp.RawValue
					Proof []byte
				}
			}
			if rlp.DecodeBytes(origins[j], &wire) != nil || wire.Mode != 1 || len(wire.Content.Proof) == 0 {
				return result, dep.ErrRejected
			}
			proof = wire.Content.Proof
			inputs = append(inputs, v6.Artifact{Claims: output[j*16*72:][:16*72], Proof: proof})
		}
		b.Wrappers[j], err = dep.EncodePublicWrapper(group, signatures, proof)
		if err == nil && len(origins) > 0 && !bytes.Equal(b.Wrappers[j], origins[j]) {
			return result, dep.ErrRejected
		}
		if err != nil {
			return result, err
		}
		result.IDs = append(result.IDs, ids)
	}
	children := make([]v6.Artifact, 4)
	g, job := errgroup.WithContext(ctx)
	// On the dedicated recursive lane the second job can verify its
	// inputs while the first owns the GPU. Results are ordered by range,
	// never by completion time. Raw mode keeps its serial lane contract.
	leaf := func(i int) error {
		start := time.Now()
		part := output[i*256*72:][:256*72]
		var records []byte
		var childrenIn []v6.Artifact
		if len(inputs) > 0 {
			childrenIn = inputs[i*16:][:16:16]
		} else {
			records = raw[i*256*5718:][:256*5718]
		}
		proof, _, e := lanes[min(i, 2)](job, part, records, childrenIn)
		if e != nil {
			return fmt.Errorf("leaf %d: %w", i, e)
		}
		if len(proof) == 0 {
			return dep.ErrRejected
		}
		result.LeafUS[i] = time.Since(start).Microseconds()
		children[i] = v6.Artifact{Claims: part, Proof: proof}
		return nil
	}
	for i := range 3 {
		g.Go(func() error {
			if err := leaf(i); err != nil {
				return err
			}
			if i == 2 && len(inputs) == 0 {
				return leaf(3)
			}
			return nil
		})
	}
	if len(inputs) > 0 {
		g.Go(func() error { return leaf(3) })
	}
	if err = g.Wait(); err != nil {
		return result, err
	}
	start := time.Now()
	if err = ctx.Err(); err != nil {
		return result, err
	}
	b.Proof, _, err = lanes[2](ctx, output, nil, children)
	if err != nil {
		return result, fmt.Errorf("root: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	if len(b.Proof) == 0 {
		return result, dep.ErrRejected
	}
	result.RootUS = time.Since(start).Microseconds()
	if len(origins) > 0 {
		// Wrappers are already in flight on both local sockets.
		result.Bundle = b.Proof
	} else {
		result.Bundle, err = rlp.EncodeToBytes(b)
	}
	return result, err
}

func readOrigins(in io.Reader) ([]byte, [][]byte, []*types.Transaction, error) {
	decoder := json.NewDecoder(io.LimitReader(in, 128<<20))
	var keys []byte
	var origins [][]byte
	for i := range 512 {
		var row struct {
			Kind          string
			First         int
			Keys, Wrapper []byte
		}
		err := decoder.Decode(&row)
		if err == io.EOF && i == 256 {
			break
		}
		if err != nil || row.Kind != "leaf" || row.First != 16*i || len(row.Keys) != 16*36 || len(row.Wrapper) == 0 || len(row.Wrapper) > dep.PublicWrapperBytes {
			return nil, nil, nil, dep.ErrRejected
		}
		keys = append(keys, row.Keys...)
		origins = append(origins, row.Wrapper)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, nil, nil, dep.ErrRejected
	}
	txs, err := users(keys)
	return keys, origins, txs, err
}

// Prove a strict subset of the pinned public fixture on each route. This
// exercises CUDA initialization without preparing any submitted inventory.
func warmLanes(ctx context.Context, lanes [3]proveDirect) error {
	claims, proof, err := v6.ReadinessVector()
	if err != nil {
		return err
	}
	g, job := errgroup.WithContext(ctx)
	for i, prove := range lanes {
		g.Go(func() error {
			_, _, e := prove(job, claims[:15*72], nil, []v6.Artifact{{Claims: claims, Proof: proof}})
			if e != nil {
				return fmt.Errorf("warm lane %d: %w", i, e)
			}
			return nil
		})
	}
	return g.Wait()
}

func direct(ctx context.Context, args []string, recursive bool) error {
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	var keys, sigs []byte
	var txs []*types.Transaction
	var origins [][]byte
	if recursive {
		keys, origins, txs, err = readOrigins(f)
	} else {
		keys, sigs, txs, err = readUsers(f, 4096, true)
	}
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
		c, e := v6.New(v6.Config{Package: args[1], Backend: "cuda", Scope: sha256.Sum256(keys), Region: [32]byte(region), Generation: 1, Socket: sock, Session: "pip3", SingleAttemptAGG3: true, ConcurrentRecursive: recursive})
		if e != nil {
			return e
		}
		defer c.Close()
		if e = c.ReadyForAggregation(ctx); e != nil {
			return e
		}
		lanes[i] = func(ctx context.Context, out, raw []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
			var proof []byte
			var stats v6.Stats
			var e error
			if len(children) == 0 {
				proof, stats, e = c.ProveCold(ctx, out, raw, nil)
			} else {
				proof, stats, e = c.Prove(ctx, out, raw, children)
			}
			if e == nil && (stats.Trees <= 0 || stats.LocalHit || stats.RemoteHit || stats.SmallCPU) {
				return nil, stats, fmt.Errorf("lane %d missing fresh GPU work", i)
			}
			return proof, stats, e
		}
	}
	out := json.NewEncoder(os.Stdout)
	warm, cancel := context.WithTimeout(ctx, 25*time.Second)
	start := time.Now()
	err = warmLanes(warm, lanes)
	cancel()
	if err != nil {
		return err
	}
	if err = out.Encode(map[string]int64{"ready_us": time.Since(start).Microseconds()}); err != nil {
		return err
	}
	for i := 0; i < len(txs); i += 1024 {
		if _, err = io.ReadFull(os.Stdin, make([]byte, 1)); err != nil {
			return err
		}
		started := time.Now()
		job, cancel := context.WithTimeout(ctx, 10*time.Second)
		var batch []byte
		var wrappers [][]byte
		if recursive {
			wrappers = origins[i/16:][:64]
		} else {
			batch = sigs[i*5646:][:1024*5646]
		}
		res, e := fullBlock(job, lanes, txs[i:][:1024], batch, wrappers)
		cancel()
		if e != nil {
			return e
		}
		res.ServiceUS = time.Since(started).Microseconds()
		if err = out.Encode(res); err != nil {
			return err
		}
	}
	return nil
}
