package txpool

import (
	"bytes"
	"context"
	"errors"
	"sort"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// Dependency8288Active owns immutable single-transaction views of all retained
// mode5 transactions, including queued transactions. No mutable pool pointer
// escapes. Caller can finish a head-independent proof across harmless heads.
func (pool *TxPool) Dependency8288Active() ([]*dependency8288.VerifiedWrapper, types.FrameExtensions, error) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	ext := pool.frameConfig.FrameExtensions(pool.frameTime)
	ids := make([]types.Hash, 0, len(pool.lookup.mode5Wrappers))
	for id := range pool.lookup.mode5Wrappers {
		if pool.lookup.Get(id) != nil {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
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

func (pool *TxPool) mode5ExactActiveLocked(verified *dependency8288.VerifiedWrapper) bool {
	ids := verified.IDs()
	if len(ids) == 0 || len(ids) != len(pool.lookup.mode5Wrappers) {
		return false
	}
	for _, id := range ids {
		if pool.lookup.Get(id) == nil || pool.lookup.mode5Wrappers[id] == nil {
			return false
		}
	}
	return true
}

func (pool *TxPool) Dependency8288RoundCurrent(verified *dependency8288.VerifiedWrapper) bool {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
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
