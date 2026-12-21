package block

import (
	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

type buildCandidate struct {
	tx        *types.Transaction
	inclusion bool
	queued    bool
	included  bool
}

// inclusionQueue wakes omitted Profile 1 candidates only when the sender's
// actual balance/nonce/code changes, and only at its current nonce. Reverse
// nonce chains do not repeatedly execute all future transactions. Frames and
// blob carriers are excluded from obligations, without filtering normal pool
// candidates or activating the proposed AA-VOPS enforcement.
type inclusionQueue struct {
	ready        []*buildCandidate
	position     int
	waiting      map[types.Address]map[uint64][]*buildCandidate
	all          []*buildCandidate
	frameWaiting map[*buildCandidate]bool
}

func newInclusionQueue(raw [][]byte, pending []*types.Transaction, _ TxPoolReader, policies ...func(*types.Transaction) bool) *inclusionQueue {
	q := &inclusionQueue{waiting: make(map[types.Address]map[uint64][]*buildCandidate), frameWaiting: make(map[*buildCandidate]bool)}
	seen := make(map[types.Hash]bool)
	add := func(tx *types.Transaction, il bool) {
		if tx == nil || seen[tx.Hash()] {
			return
		}
		seen[tx.Hash()] = true
		c := &buildCandidate{tx: tx, inclusion: il}
		q.all = append(q.all, c)
		q.enqueue(c)
	}
	for _, data := range raw {
		tx, err := types.DecodeBlockTransaction(data)
		if err != nil {
			continue
		}
		if len(policies) > 0 {
			if !policies[0](tx) {
				continue
			}
		} else if types.IsFOCILExcluded(tx) {
			continue
		}
		add(tx, true)
	}
	for _, tx := range pending {
		add(tx, false)
	}
	return q
}
func (q *inclusionQueue) enqueue(c *buildCandidate) {
	if c.included || c.queued {
		return
	}
	c.queued = true
	q.ready = append(q.ready, c)
}
func (q *inclusionQueue) next() (*buildCandidate, bool) {
	for q.position < len(q.ready) {
		c := q.ready[q.position]
		q.ready[q.position] = nil
		q.position++
		c.queued = false
		if !c.included {
			return c, true
		}
	}
	return nil, false
}
func (q *inclusionQueue) block(c *buildCandidate) {
	if !c.inclusion {
		return
	}
	if c.tx.HasDependencyFrames8288() {
		q.frameWaiting[c] = true
		return
	}
	if sender := c.tx.Sender(); sender != nil {
		if q.waiting[*sender] == nil {
			q.waiting[*sender] = make(map[uint64][]*buildCandidate)
		}
		q.waiting[*sender][c.tx.Nonce()] = append(q.waiting[*sender][c.tx.Nonce()], c)
	}
}
func (q *inclusionQueue) wake(db state.StateDB, changes *bal.BlockAccessList) {
	// Keyed Frames may depend on multiple nonce keys, helpers or payer state;
	// the scalar-EOA sender/nonce optimization is not sound for these ILs.
	for candidate := range q.frameWaiting {
		q.enqueue(candidate)
		delete(q.frameWaiting, candidate)
	}
	if changes == nil {
		for _, c := range q.all {
			if c.inclusion {
				q.enqueue(c)
			}
		}
		q.waiting = make(map[types.Address]map[uint64][]*buildCandidate)
	} else {
		for _, e := range changes.Entries {
			if e.BalanceChange == nil && e.NonceChange == nil && e.CodeChange == nil {
				continue
			}
			byNonce := q.waiting[e.Address]
			nonce := db.GetNonce(e.Address)
			for _, c := range byNonce[nonce] {
				q.enqueue(c)
			}
			delete(byNonce, nonce)
		}
	}
}
