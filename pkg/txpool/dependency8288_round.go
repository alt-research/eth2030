package txpool

import (
	"bytes"
	"context"
	"errors"
	"sort"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// Dependency8288Active returns one bounded, sticky includable frontier. Pending
// nonce predecessors stay ordered; future queued transactions never enter a
// proof. New admissions wait in bounded standby while a frontier is alive, so a
// slow genuine prover can finish despite continuous arrivals. Removed/expired
// members are pruned first; a new frontier starts when no old member survives.
func (pool *TxPool) Dependency8288Active() ([]*dependency8288.VerifiedWrapper, types.FrameExtensions, error) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	ext := pool.frameConfig.FrameExtensions(pool.frameTime)
	ids, err := pool.mode5FrontierLocked()
	if err != nil {
		return nil, ext, err
	}
	views := make([]*dependency8288.VerifiedWrapper, 0, len(ids))
	for _, id := range ids {
		view, err := pool.lookup.mode5Wrappers[id].Select([]types.Hash{id})
		if err != nil {
			return nil, ext, err
		}
		views = append(views, view)
	}
	return views, ext, nil
}

func (pool *TxPool) mode5FrontierLocked() ([]types.Hash, error) {
	pending := pool.pendingFlatLocked()
	old := make(map[types.Hash]bool, len(pool.mode5Active))
	for _, id := range pool.mode5Active {
		old[id] = true
	}
	// A suffix cannot survive if a reorg introduced a mode5 nonce predecessor
	// outside the old frontier. Keyed transactions have independent ordering.
	blocked := make(map[types.Address]bool)
	var survivors []types.Hash
	for _, tx := range pending {
		id := tx.Hash()
		if pool.lookup.mode5Wrappers[id] == nil {
			continue
		}
		sender := pool.senderOf(tx)
		if old[id] && (keyedFrame8250(tx) || !blocked[sender]) {
			survivors = append(survivors, id)
		}
		if !old[id] && !keyedFrame8250(tx) {
			blocked[sender] = true
		}
	}
	if len(survivors) != 0 {
		pool.mode5Active = survivors
	} else {
		ids, err := pool.selectMode5FrontierLocked(pending)
		if err != nil {
			return nil, err
		}
		pool.mode5Active = ids
	}
	sort.Slice(pool.mode5Active, func(i, j int) bool { return bytes.Compare(pool.mode5Active[i][:], pool.mode5Active[j][:]) < 0 })
	return pool.mode5Active, nil
}

// Authenticated peer aggregates precede direct user objects, ranked by useful
// pending members. Within the same class pendingFlat supplies fee/hash order.
// Select only nonce heads; advance a sender after selecting its predecessor.
func (pool *TxPool) selectMode5FrontierLocked(pending []*types.Transaction) ([]types.Hash, error) {
	selected, exhausted := make(map[types.Hash]bool), make(map[types.Hash]bool)
	var ids []types.Hash
	var union []types.FrameDependency8288
	var wireBytes uint64
	for len(ids) < dependency8288.MaxWrapperTransactions {
		blocked := make(map[types.Address]bool)
		var best *types.Transaction
		bestPeer, bestUseful := false, 0
		for _, tx := range pending {
			id := tx.Hash()
			owned := pool.lookup.mode5Wrappers[id]
			if owned == nil || selected[id] {
				continue
			}
			sender, keyed := pool.senderOf(tx), keyedFrame8250(tx)
			eligible := !blocked[sender] || keyed
			if !keyed {
				blocked[sender] = true
			}
			if !eligible || exhausted[id] {
				continue
			}
			peer, useful := owned.IsPeerInput(), 0
			if peer {
				for _, other := range pending {
					otherID := other.Hash()
					if candidate := pool.lookup.mode5Wrappers[otherID]; candidate != nil && candidate.Origin() == owned.Origin() && !selected[otherID] && !exhausted[otherID] {
						useful++
					}
				}
			}
			if best == nil || (peer && !bestPeer) || (peer && bestPeer && useful > bestUseful) {
				best, bestPeer, bestUseful = tx, peer, useful
			}
		}
		if best == nil {
			break
		}
		id := best.Hash()
		owned := pool.lookup.mode5Wrappers[id]
		wire, ok := owned.Wire(id)
		if !ok {
			return nil, errors.New("missing retained mode5 wire")
		}
		deps, err := best.Inner().(*types.FrameTx8141).DependenciesDraft8288()
		if err != nil {
			return nil, err
		}
		next := types.SortDependencies8504(append(append([]types.FrameDependency8288(nil), union...), deps...))
		if len(next) > dependency8288.MaxWrapperDependencies || wireBytes+uint64(len(wire)) > 14<<20 {
			exhausted[id] = true
			continue
		}
		union, wireBytes = next, wireBytes+uint64(len(wire))
		selected[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}

func (pool *TxPool) mode5ExactActiveLocked(verified *dependency8288.VerifiedWrapper) bool {
	if verified == nil {
		return false
	}
	active, err := pool.mode5FrontierLocked()
	ids := verified.IDs()
	if err != nil || len(ids) == 0 || len(ids) != len(active) {
		return false
	}
	set := make(map[types.Hash]bool, len(active))
	for _, id := range active {
		set[id] = true
	}
	for _, id := range ids {
		if !set[id] {
			return false
		}
	}
	return true
}

func (pool *TxPool) Dependency8288RoundCurrent(verified *dependency8288.VerifiedWrapper) bool {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	return pool.mode5ExactActiveLocked(verified)
}

// PublishDependency8288Round executes the final active-set guard and publication
// under one pool lock. The callback may only enqueue nonblocking peer work; it
// must never call back into the pool. A changed head is harmless only when its
// revalidation retained exactly these IDs. Admission/removal cannot interleave.
func (pool *TxPool) PublishDependency8288Round(ctx context.Context, verified *dependency8288.VerifiedWrapper, publish func() error) error {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if !pool.frameConfig.FrameExtensions(pool.frameTime).Dependency8288 || !pool.mode5ExactActiveLocked(verified) {
		return ErrDependencyHeadChanged
	}
	if publish == nil {
		return errors.New("missing mode5 round publisher")
	}
	unchanged := true
	for _, id := range verified.IDs() {
		if pool.lookup.mode5Wrappers[id] != verified {
			unchanged = false
			break
		}
	}
	if unchanged {
		return publish()
	}
	// Retain the exact aggregate for builders and restart. Persist before
	// publication; a failed disk write must not claim a durable active round.
	staged := pool.stageMode5Locked()
	for _, id := range verified.IDs() {
		staged.lookup.mode5Wrappers[id] = verified
	}
	if pool.mode5Persist != nil {
		records, err := staged.mode5SnapshotLocked()
		if err != nil {
			return err
		}
		if err = pool.mode5Persist(records); err != nil {
			return err
		}
	}
	pool.lookup = staged.lookup
	return publish()
}

func (pool *TxPool) ResolveDependency8288(ctx context.Context, id types.Hash) ([]byte, error) {
	return (mode5Resolver{pool}).Resolve(ctx, id)
}

// FlushDependency8288 persists removals too, after all request/peer workers have
// drained. Startup re-verifies this file; it never serves as crypto authority.
func (pool *TxPool) FlushDependency8288() error {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if pool.mode5Persist == nil {
		return nil
	}
	records, err := pool.mode5SnapshotLocked()
	if err != nil {
		return err
	}
	return pool.mode5Persist(records)
}

// HasDependency8288Wrapper is a subset query used only after native authority
// has already been established for the exact complete wrapper. Pool resets own
// state revalidation; wire-bound IDs cannot change witness bytes in place.
func (pool *TxPool) HasDependency8288Wrapper(verified *dependency8288.VerifiedWrapper) bool {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	ids := verified.IDs()
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if pool.lookup.Get(id) == nil || pool.lookup.mode5Wrappers[id] == nil {
			return false
		}
	}
	return true
}

// Re-admit sealed immutable native evidence while rerunning current state,
// nonce, payer and capacity checks. This never derives authority from a hash.
func (pool *TxPool) AdmitVerifiedDependency8288(ctx context.Context, verified *dependency8288.VerifiedWrapper) error {
	pool.mu.RLock()
	generation := pool.headGeneration
	pool.mu.RUnlock()
	_, err := pool.installMode5Verified(ctx, verified, generation, true)
	return err
}
