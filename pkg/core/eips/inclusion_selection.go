package eips

import (
	"bytes"
	"crypto/sha256"
	"sort"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

// SelectDiverseTransactionsForInclusionList is local EIP-7805 selection policy.
// A fresh unpredictable seed is supplied for each request. Sender queues are
// visited round-robin in seeded order; account-nonce predecessors precede their
// successors. Keyed replay domains are independent of the account nonce queue.
// No validation, fee, gas, block, or omission rule is changed here.
func SelectDiverseTransactionsForInclusionList(pending []*types.Transaction, maxBytes int, seed [32]byte) ([][]byte, int) {
	return SelectDiverseTransactionsForInclusionListPolicy(pending, maxBytes, seed, nil)
}

// SelectDiverseTransactionsForInclusionListPolicy is an explicit local policy
// hook. Callers admitting mode5 must independently provide exact sealed crypto
// authority. Base7805 remains the default. Keyed nonce queues use the complete
// canonical key set rather than per-transaction hashes, preserving predecessors.
func SelectDiverseTransactionsForInclusionListPolicy(pending []*types.Transaction, maxBytes int, seed [32]byte, eligible func(*types.Transaction) bool) ([][]byte, int) {
	type queue struct {
		id   string
		rank [32]byte
		txs  []*types.Transaction
		next int
	}
	if maxBytes <= 0 {
		return nil, 0
	}
	byID := make(map[string]*queue)
	seen := make(map[types.Hash]bool)
	for _, tx := range pending {
		if tx == nil {
			continue
		}
		if eligible == nil {
			if types.IsFOCILExcluded(tx) {
				continue
			}
		} else if !eligible(tx) {
			continue
		}
		var sender types.Address
		var independent bool
		if frame, ok := tx.Inner().(*types.FrameTx8141); ok {
			sender = frame.Sender
			profile := frame.NonceProfile8250()
			independent = profile != nil && len(profile.NonceKeys) != 0
		} else if cached := tx.Sender(); cached != nil {
			sender = *cached
		} else {
			// Input is the admitted pool snapshot; do not invent a sender for
			// an unauthenticated envelope or recover signatures during selection.
			continue
		}
		hash := tx.Hash()
		if seen[hash] {
			continue
		}
		seen[hash] = true
		id := append([]byte{0}, sender[:]...)
		if independent {
			id[0] = 1
			frame := tx.Inner().(*types.FrameTx8141)
			raw, err := rlp.EncodeToBytes(frame.NonceProfile8250().NonceKeys)
			if err != nil {
				continue
			}
			id = append(id, raw...)
		}
		key := string(id)
		q := byID[key]
		if q == nil {
			input := append(append([]byte(nil), seed[:]...), id...)
			q = &queue{id: key, rank: sha256.Sum256(input)}
			byID[key] = q
		}
		q.txs = append(q.txs, tx)
	}
	queues := make([]*queue, 0, len(byID))
	for _, q := range byID {
		sort.SliceStable(q.txs, func(i, j int) bool { return q.txs[i].Nonce() < q.txs[j].Nonce() })
		queues = append(queues, q)
	}
	sort.Slice(queues, func(i, j int) bool {
		if n := bytes.Compare(queues[i].rank[:], queues[j].rank[:]); n != 0 {
			return n < 0
		}
		return queues[i].id < queues[j].id
	})
	var selected [][]byte
	total := 0
	for len(queues) != 0 {
		remaining := queues[:0]
		for _, q := range queues {
			tx := q.txs[q.next]
			// Reuse the canonical byte/encoding/blob contract. A blocked head
			// also blocks its account-nonce successors, while other queues run.
			entry, err := tx.EncodeRLP()
			size := len(entry)
			if err != nil || size > maxBytes-total {
				continue
			}
			selected = append(selected, entry)
			total += size
			q.next++
			if q.next < len(q.txs) && q.txs[q.next].Nonce() == tx.Nonce()+1 && tx.Nonce() != ^uint64(0) {
				remaining = append(remaining, q)
			}
		}
		queues = remaining
	}
	return selected, total
}
