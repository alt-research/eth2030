package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

type retained struct {
	Multi            bool
	Keys             []byte
	First            uint64
	Batches          []uint64
	Transactions     []types.Hash
	Proof            []byte
	Deps, Commitment types.Hash
}

// Rebuild the exact signed candidate union without trusting either EL's
// projection, the coordinator or its caches.
func (b retained) entries() ([]byte, error) {
	return b.indexedEntries(&replayIndex{})
}

// A long replay sends the same ordered public corpus for every block.
// Reuse only reconstructed transactions. Always derive the live union
// and independently check the proof and both commitments for each block.
type replayIndex struct {
	keys   []byte
	actors map[types.Hash]*types.Transaction
}

func (b retained) indexedEntries(index *replayIndex) ([]byte, error) {
	limit := 512
	if b.Multi {
		// A scheduled payload may include many individually bounded wrappers.
		limit = dep.MaxScheduledTransactions
	}
	if len(b.Transactions) == 0 || len(b.Transactions) > limit {
		return nil, fmt.Errorf("unexpected candidate count")
	}
	if b.Batches != nil && len(b.Batches) != len(b.Transactions) {
		return nil, fmt.Errorf("inconsistent batch mapping")
	}
	if b.Multi && (index.actors == nil || !bytes.Equal(index.keys, b.Keys)) {
		candidates, err := users(b.Keys)
		if err != nil {
			return nil, err
		}
		actors := make(map[types.Hash]*types.Transaction, len(candidates))
		for _, tx := range candidates {
			actors[tx.Hash()] = tx
		}
		index.keys, index.actors = bytes.Clone(b.Keys), actors
	}
	var all []types.PublicDependency
	for i, id := range b.Transactions {
		batch := b.First + uint64(i)
		if b.Batches != nil {
			batch = b.Batches[i]
		}
		var tx *types.Transaction
		if b.Multi {
			tx = index.actors[id]
			if tx == nil {
				return nil, fmt.Errorf("unknown user at %d", i)
			}
		} else {
			var e error
			tx, e = candidate(b.Keys, batch)
			if e != nil {
				return nil, e
			}
		}
		if tx.Hash() != id {
			return nil, fmt.Errorf("unexpected transaction at %d", i)
		}
		rows, e := tx.Inner().(*types.FrameTx8141).PublicDependencies()
		if e != nil {
			return nil, e
		}
		all = append(all, rows...)
	}
	slices.SortFunc(all, func(a, b types.PublicDependency) int { return bytes.Compare(a[:], b[:]) })
	if len(slices.Compact(all)) != len(all) {
		return nil, fmt.Errorf("unexpected duplicate signing claim")
	}
	var entries []byte
	for _, row := range all {
		entries = append(entries, row[:]...)
	}
	return entries, nil
}

func verify(in io.Reader, out io.Writer, archive string) error {
	v, e := v6.OpenVerifier(archive, "")
	if e != nil {
		return e
	}
	defer v.Close()
	d := json.NewDecoder(in)
	var index replayIndex
	for {
		var b retained
		if e := d.Decode(&b); e != nil {
			if e == io.EOF {
				return nil
			}
			return e
		}
		entries, e := b.indexedEntries(&index)
		if e != nil {
			return e
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		e = v.VerifyCommitments(ctx, entries, b.Proof, b.Deps, b.Commitment)
		cancel()
		if e != nil {
			return e
		}
		if _, e = fmt.Fprintln(out, b.Commitment.Hex()); e != nil {
			return e
		}
	}
}
