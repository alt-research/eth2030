package txpool

import (
	"context"
	"errors"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/metrics"
)

var ErrDependencyHeadChanged = errors.New("mode5 wrapper head generation changed; retry")
var ErrDependencyCapacity = errors.New("mode5 active dependency capacity exceeded; retry later")

const MaxMode5RetainedBytes = 64 << 20

type mode5Resolver struct{ pool *TxPool }

func (r mode5Resolver) Resolve(ctx context.Context, id types.Hash) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.pool.mu.RLock()
	defer r.pool.mu.RUnlock()
	if owned := r.pool.lookup.mode5Wrappers[id]; owned != nil {
		if raw, ok := owned.Wire(id); ok {
			return raw, nil
		}
	}
	return nil, dependency8288.ErrReferenceUnavailable
}

// AddDependencyWrapper performs expensive native verification outside the pool
// lock, then validates state and all reservations on a private staging pool.
// Nothing is installed unless every transaction succeeds on the same head.
func (pool *TxPool) AddDependencyWrapper(ctx context.Context, raw []byte, native dependency8288.NativeBackend) ([]types.Hash, error) {
	pool.mu.RLock()
	generation := pool.headGeneration
	ext := pool.frameConfig.FrameExtensions(pool.frameTime)
	pool.mu.RUnlock()
	verified, err := dependency8288.VerifyWrapper(ctx, raw, ext, mode5Resolver{pool}, native)
	if err != nil {
		return nil, err
	}
	transactions, err := verified.Transactions()
	if err != nil {
		return nil, err
	}
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if generation != pool.headGeneration {
		return nil, ErrDependencyHeadChanged
	}
	staged := pool.stageMode5Locked()
	added := 0
	for _, tx := range transactions {
		staged.lookup.mode5Wrappers[tx.Hash()] = verified
		if staged.lookup.Get(tx.Hash()) != nil {
			continue
		}
		if err = staged.addLocked(tx, false); err != nil {
			return nil, err
		}
		added++
	}
	for _, id := range verified.IDs() {
		if staged.lookup.Get(id) == nil {
			return nil, errors.New("wrapper transactions conflict or exceed atomic capacity")
		}
	}
	// Active capacity is measured from retained transactions, not from old
	// aggregate supersets whose extra claims still need native pruning.
	var union []types.FrameDependency8288
	for _, tx := range staged.lookup.all {
		if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() {
			deps, err := f.DependenciesDraft8288()
			if err != nil {
				return nil, err
			}
			union = types.SortDependencies8504(append(union, deps...))
			if len(union) > dependency8288.MaxWrapperDependencies {
				return nil, ErrDependencyCapacity
			}
		}
	}
	seen := make(map[*dependency8288.VerifiedWrapper]struct{})
	var retained uint64
	for _, wrapper := range staged.lookup.mode5Wrappers {
		if _, ok := seen[wrapper]; !ok {
			seen[wrapper] = struct{}{}
			retained += wrapper.RetainedBytes()
			if retained > MaxMode5RetainedBytes {
				return nil, errors.New("mode5 retained material budget")
			}
		}
	}
	pool.lookup, pool.pending, pool.queue = staged.lookup, staged.pending, staged.queue
	for range added {
		metrics.TxPoolAdded.Inc()
	}
	metrics.TxPoolPending.Set(int64(len(pool.pending)))
	metrics.TxPoolQueued.Set(int64(len(pool.queue)))
	return verified.IDs(), nil
}

func (pool *TxPool) stageMode5Locked() *TxPool {
	staged := &TxPool{config: pool.config, frameConfig: pool.frameConfig, frameTime: pool.frameTime, frameNumber: pool.frameNumber, frameSlot: pool.frameSlot, chainID: pool.chainID, pqForkKnown: pool.pqForkKnown, pqActive: pool.pqActive, state: pool.state, codeReader: pool.codeReader, baseFee: pool.baseFee, blobBaseFee: pool.blobBaseFee, suggestor: pool.suggestor, pending: make(map[types.Address]*txSortedList), queue: make(map[types.Address]*txSortedList), lookup: newTxLookup()}
	staged.staging = true
	for _, tx := range pool.lookup.all {
		staged.lookup.Add(tx)
	}
	for id, validation := range pool.lookup.frameValidations {
		staged.lookup.installFrameValidation(id, validation)
	}
	for id, payer := range pool.lookup.framePayers {
		staged.lookup.framePayers[id] = payer
	}
	for id, count := range pool.lookup.frameBuildFailures {
		staged.lookup.frameBuildFailures[id] = count
	}
	for id, owned := range pool.lookup.mode5Wrappers {
		staged.lookup.mode5Wrappers[id] = owned
	}
	for address, list := range pool.pending {
		staged.pending[address] = &txSortedList{items: append([]*types.Transaction(nil), list.items...)}
	}
	for address, list := range pool.queue {
		staged.queue[address] = &txSortedList{items: append([]*types.Transaction(nil), list.items...)}
	}
	return staged
}

// Dependency8288Coverage returns immutable native evidence for candidate-state
// prefix execution. It never reconstructs an aggregate from missing raw proofs.
func (pool *TxPool) Dependency8288Coverage(id types.Hash) *dependency8288.Verified {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.lookup.mode5Wrappers[id].Coverage()
}

func (pool *TxPool) Dependency8288Inputs(ids []types.Hash) ([]dependency8288.Artifact, []dependency8288.Signature, error) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	seen := make(map[*dependency8288.VerifiedWrapper]struct{})
	var children []dependency8288.Artifact
	var direct []dependency8288.Signature
	for _, id := range ids {
		tx := pool.lookup.Get(id)
		if tx == nil {
			return nil, nil, dependency8288.ErrUnavailable
		}
		frame, ok := tx.Inner().(*types.FrameTx8141)
		if !ok || !frame.HasDependencyFrames8288() {
			continue
		}
		owned := pool.lookup.mode5Wrappers[id]
		if owned == nil || !owned.Coverage().AuthorizesFrame(frame) {
			return nil, nil, dependency8288.ErrUnavailable
		}
		if _, ok := seen[owned]; ok {
			continue
		}
		seen[owned] = struct{}{}
		c, d := owned.ProvingInputs()
		children = append(children, c...)
		direct = append(direct, d...)
	}
	return children, direct, nil
}
