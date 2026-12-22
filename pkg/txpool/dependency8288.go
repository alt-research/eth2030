package txpool

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"sort"
	"time"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/metrics"
)

var ErrDependencyHeadChanged = errors.New("mode5 wrapper head generation changed; retry")
var ErrDependencyCapacity = errors.New("mode5 active dependency capacity exceeded; retry later")
var ErrDependencyAdmission = errors.New("mode5 wrapper not eligible on current pool state")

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
	verified, err := pool.AdmitDependencyWrapper(ctx, raw, native)
	if err != nil {
		return nil, err
	}
	return verified.IDs(), nil
}

// AdmitDependencyWrapper returns the sealed object only after atomic state
// admission. Peer code uses it to bind recovery replies to complete wire bytes.
func (pool *TxPool) AdmitDependencyWrapper(ctx context.Context, raw []byte, native dependency8288.NativeBackend) (*dependency8288.VerifiedWrapper, error) {
	return pool.admitDependencyWrapper(ctx, raw, native, false)
}

// AdmitPeerDependencyWrapper binds local scheduling provenance to authenticated
// peer ingress. Users cannot set this flag in wrapper RLP or an RPC parameter.
func (pool *TxPool) AdmitPeerDependencyWrapper(ctx context.Context, raw []byte, native dependency8288.NativeBackend) (*dependency8288.VerifiedWrapper, error) {
	return pool.admitDependencyWrapper(ctx, raw, native, true)
}

func (pool *TxPool) admitDependencyWrapper(ctx context.Context, raw []byte, native dependency8288.NativeBackend, peer bool) (*dependency8288.VerifiedWrapper, error) {
	received := time.Now()
	pool.mu.Lock()
	// A complete local public origin is already sealed. Do not queue a
	// duplicate native verification or race the head while acknowledging it.
	if peer && pool.publicRunner.StreamingPublic() && ctx.Err() == nil {
		if w := pool.matchPublicOriginLocked(raw); w != nil {
			pool.mu.Unlock()
			return w.AsPeerInput()
		}
	}
	if pool.mode5Admission == nil {
		pool.mode5Admission = make(chan struct{}, 2)
	}
	slots := pool.mode5Admission
	select {
	case slots <- struct{}{}:
	default:
		pool.mu.Unlock()
		return nil, dependency8288.ErrBusy
	}
	generation := pool.headGeneration
	cfg := pool.frameConfig
	ext := cfg.FrameExtensions(pool.frameTime)
	pool.mu.Unlock()
	defer func() { <-slots }()
	verified, err := dependency8288.VerifyWrapper(ctx, raw, ext, mode5Resolver{pool}, native)
	if err != nil {
		return nil, err
	}
	if peer {
		verified, err = verified.AsPeerInput()
		if err != nil {
			return nil, err
		}
	}
	// P0 verification resolves only complete wire transactions and proof
	// inputs. State-dependent checks still run in addLocked on the new head.
	batch, err := prepareGroup([]*dependency8288.VerifiedWrapper{verified})
	if err != nil {
		return nil, err
	}
	if cfg.IsPublic8288() && verified.SamePublicWire(raw) {
		batch.rules, batch.ext, batch.received = cfg, ext, received
	}
	if _, err = pool.installPrepared(ctx, batch, generation, true); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDependencyAdmission, err)
	}
	return verified, nil
}

func (pool *TxPool) installMode5Verified(ctx context.Context, verified *dependency8288.VerifiedWrapper, generation uint64, persist bool) ([]types.Hash, error) {
	return pool.installVerifiedGroup(ctx, []*dependency8288.VerifiedWrapper{verified}, generation, persist)
}

// Stage all origins against a single head and persist once. No reader can
// observe a partial group, including when a late transaction conflicts.
func (pool *TxPool) installVerifiedGroup(ctx context.Context, group []*dependency8288.VerifiedWrapper, generation uint64, persist bool) ([]types.Hash, error) {
	batch, err := prepareGroup(group)
	if err != nil {
		return nil, err
	}
	return pool.installPrepared(ctx, batch, generation, persist)
}

type preparedGroup struct {
	group, origins []*dependency8288.VerifiedWrapper
	transactions   []*types.Transaction
	ids            []types.Hash
	rules          *config.ChainConfig
	ext            types.FrameExtensions
	received       time.Time
}

func prepareGroup(group []*dependency8288.VerifiedWrapper) (*preparedGroup, error) {
	var transactions []*types.Transaction
	var ids []types.Hash
	var origins []*dependency8288.VerifiedWrapper
	for _, w := range group {
		batch, err := w.Transactions()
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, batch...)
		ids = append(ids, w.IDs()...)
		for range batch {
			origins = append(origins, w)
		}
	}
	if len(ids) == 0 {
		return nil, dependency8288.ErrRejected
	}
	return &preparedGroup{group: group, origins: origins, transactions: transactions, ids: ids}, nil
}

func (pool *TxPool) installPrepared(ctx context.Context, batch *preparedGroup, generation uint64, persist bool) ([]types.Hash, error) {
	group, origins, transactions, ids := batch.group, batch.origins, batch.transactions, batch.ids
	start := time.Now()
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if batch.rules != nil {
		if batch.rules != pool.frameConfig || !batch.rules.IsPublic8288() || !batch.ext.Dependency8288 ||
			batch.ext.ProofClaimsRevision != types.Public8288Revision || batch.ext != pool.frameConfig.FrameExtensions(pool.frameTime) {
			return nil, ErrDependencyHeadChanged
		}
	} else if generation != pool.headGeneration {
		return nil, ErrDependencyHeadChanged
	}
	// Peer admission can change the inventory without changing the head
	// while we decode the group outside the lock. The read-side check is
	// only a fast path. Never replace a different live origin here.
	if len(group) > 1 && !pool.bundleFitsLocked(group) {
		return nil, errBundleChanged
	}
	locked := time.Now()
	staged := pool.stageMode5Locked()
	if len(group) > 1 {
		if staged.lookup.Count() == 0 {
			staged.stageIndex = &bundleIndex{senders: make(map[types.Address]bool, len(ids)), payers: make(map[types.Address]bool, len(ids))}
		}
		staged.stageSizes = make(map[*types.Transaction]uint64, len(ids))
	}
	added := 0
	for i, tx := range transactions {
		verified := origins[i]
		// A duplicate P0 announcement must not replace local proving
		// material or downgrade its scheduling provenance.
		if pool.publicRunner != nil && verified.IsPeerInput() && staged.lookup.Get(tx.Hash()) != nil && staged.lookup.mode5Wrappers[tx.Hash()] != nil {
			continue
		}
		staged.lookup.mode5Wrappers[tx.Hash()] = verified
		if staged.lookup.Get(tx.Hash()) != nil {
			continue
		}
		if len(group) > 1 && i%32 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err := staged.addLocked(tx, false); err != nil {
			return nil, err
		}
		added++
		if idx := staged.stageIndex; idx != nil {
			frame, ok := tx.Inner().(*types.FrameTx8141)
			payer, hasPayer := staged.lookup.framePayers[tx.Hash()]
			if !ok || !hasPayer || staged.lookup.Count() != added {
				staged.stageIndex = nil
			} else {
				idx.senders[frame.Sender] = true
				idx.payers[payer] = true
				idx.bytes += transactionPoolBytes(tx)
			}
		}
	}
	for _, id := range ids {
		if staged.lookup.Get(id) == nil {
			return nil, errors.New("wrapper transactions conflict or exceed atomic capacity")
		}
	}
	if added == 0 && pool.publicRunner != nil && len(group) == 1 && group[0].IsPeerInput() {
		return ids, nil
	}
	limit := dependency8288.MaxWrapperTransactions
	if pool.publicRunner.ScheduledPublic() {
		limit = dependency8288.MaxScheduledTransactions
	}
	if len(staged.lookup.mode5Wrappers) > limit {
		return nil, ErrDependencyCapacity
	}
	// Retained objects are a bounded standby queue, not one wrapper. Every
	// incoming wrapper still has its own16-dependency/16-MiB limits; the round
	// selector separately caps the includable frontier. Queued objects must not
	// consume that frontier or invalidate an in-flight proof on every arrival.
	seen := make(map[*dependency8288.VerifiedWrapper]struct{})
	var retained uint64
	for _, wrapper := range staged.lookup.mode5Wrappers {
		origin := wrapper.Origin()
		if _, ok := seen[origin]; !ok {
			seen[origin] = struct{}{}
			retained += wrapper.RetainedBytes()
			if retained > MaxMode5RetainedBytes {
				return nil, errors.New("mode5 retained material budget")
			}
		}
	}
	stagedAt := time.Now()
	if len(group) > 1 && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if persist && pool.mode5Persist != nil {
		records, err := staged.mode5SnapshotLocked()
		if err != nil {
			return nil, err
		}
		// Respect cancellation during staging, but once persistence starts
		// a successful durable commit must also become visible in memory.
		if len(group) > 1 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err = pool.mode5Persist(records); err != nil {
			return nil, err
		}
	}
	if len(group) > 1 {
		slog.Info("public bundle install", "lock_us", locked.Sub(start).Microseconds(), "stage_us", stagedAt.Sub(locked).Microseconds(), "journal_us", time.Since(stagedAt).Microseconds(), "added", added)
	}
	if pool.publicRunner.PairedPublic() {
		// Validation, pool contention and the journal are part of the
		// transaction's wait. Never refresh age on a later peer echo.
		stamp := batch.received
		if stamp.IsZero() {
			stamp = time.Now()
		}
		staged.lookup.markPublicAdmission(ids, stamp)
	}
	pool.lookup, pool.pending, pool.queue = staged.lookup, staged.pending, staged.queue
	if pool.publicWake != nil {
		select {
		case pool.publicWake <- struct{}{}:
		default:
		}
	}
	for range added {
		metrics.TxPoolAdded.Inc()
	}
	metrics.TxPoolPending.Set(int64(len(pool.pending)))
	metrics.TxPoolQueued.Set(int64(len(pool.queue)))
	return ids, nil
}

// Lock order is pool then journal; journal loading must release its own mutex
// before native verification or pool restoration. The hook is startup-only.
func (pool *TxPool) SetDependency8288Persistence(commit func([]dependency8288.StoredWrapper) error) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.mode5Persist = commit
}
func (pool *TxPool) mode5SnapshotLocked() ([]dependency8288.StoredWrapper, error) {
	groups := make(map[*dependency8288.VerifiedWrapper][]types.Hash)
	for id, owned := range pool.lookup.mode5Wrappers {
		if pool.lookup.Get(id) != nil {
			groups[owned.Origin()] = append(groups[owned.Origin()], id)
		}
	}
	var records []dependency8288.StoredWrapper
	for origin, ids := range groups {
		raw, err := origin.CompleteWire()
		if err != nil {
			return nil, err
		}
		sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
		records = append(records, dependency8288.StoredWrapper{Wrapper: raw, ActiveIDs: ids})
	}
	return records, nil
}
func (pool *TxPool) Dependency8288Snapshot() ([]dependency8288.StoredWrapper, error) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.mode5SnapshotLocked()
}

// RestoreDependency8288 never treats a file checksum as proof authority. Its
// caller first natively verifies the complete original object, then selects a
// surviving transaction. Persist once after the entire replay succeeds, so a
// crash midway cannot truncate the original recoverable material.
func (pool *TxPool) RestoreDependency8288(ctx context.Context, verified *dependency8288.VerifiedWrapper, id types.Hash) error {
	selected, err := verified.Select([]types.Hash{id})
	if err != nil {
		return err
	}
	pool.mu.RLock()
	generation := pool.headGeneration
	pool.mu.RUnlock()
	_, err = pool.installMode5Verified(ctx, selected, generation, false)
	return err
}

func (pool *TxPool) stageMode5Locked() *TxPool {
	staged := &TxPool{publicRunner: pool.publicRunner, config: pool.config, frameConfig: pool.frameConfig, frameTime: pool.frameTime, frameNumber: pool.frameNumber, frameSlot: pool.frameSlot, chainID: pool.chainID, pqForkKnown: pool.pqForkKnown, pqActive: pool.pqActive, state: pool.state, codeReader: pool.codeReader, baseFee: pool.baseFee, blobBaseFee: pool.blobBaseFee, suggestor: pool.suggestor, pending: make(map[types.Address]*txSortedList), queue: make(map[types.Address]*txSortedList), lookup: newTxLookup()}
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
	if pool.lookup.publicSince != nil {
		staged.lookup.publicSince = maps.Clone(pool.lookup.publicSince)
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
		origin := owned.Origin()
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		c, d := owned.ProvingInputs()
		children = append(children, c...)
		direct = append(direct, d...)
	}
	return children, direct, nil
}

// ConfigurePublic8288 is called before journal replay. Verification is local,
// and a coalesced wakeup lets the prover work outside the pool mutex.
func (pool *TxPool) ConfigurePublic8288(r *dependency8288.Runner) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if r.IsPublic() {
		pool.publicRunner = r
		pool.publicWake = make(chan struct{}, 1)
	}
}

// waitPublicPreparation allows one delayed retry per admission burst.
// A new wake takes precedence. Always re-snapshot after the wait, so a
// removed transaction or a different branch never inherits a queued job.
func waitPublicPreparation(ctx context.Context, wake <-chan struct{}, retry time.Duration) (fresh, ok bool) {
	var expired <-chan time.Time
	if retry > 0 {
		timer := time.NewTimer(retry)
		defer timer.Stop()
		expired = timer.C
	}
	select {
	case <-ctx.Done():
		return false, false
	case <-wake:
		return true, true
	case <-expired:
		return false, true
	}
}

func (pool *TxPool) RunPublic8288(ctx context.Context) {
	if path := os.Getenv("ETH2030_PUBLIC8288_BUNDLE_SOCKET"); path != "" && pool.publicRunner.StreamingPublic() {
		done := make(chan struct{})
		go func() { defer close(done); pool.publicIngress(ctx, path) }()
		defer func() { <-done }()
	}
	var retry time.Duration
	for {
		fresh, ok := waitPublicPreparation(ctx, pool.publicWake, retry)
		if !ok {
			return
		}
		retry = 0
		if pool.publicRunner.ScheduledPublic() {
			// Coalesce a burst before taking the immutable snapshot. A continuous
			// stream must still make progress, and a final build never waits here.
			quiet, limit := 350*time.Millisecond, 4*time.Second
			if pool.publicRunner.PairedPublic() {
				pool.mu.RLock()
				if pool.publicRunner.StreamingPublic() && pool.frameNumber > 0 {
					quiet, limit = 20*time.Millisecond, 60*time.Millisecond
				} else if pool.frameNumber == 0 {
					// Let initial RPC and gossip bursts settle together. This
					// only delays speculative work, never a foreground proof.
					quiet, limit = 1200*time.Millisecond, 15*time.Second
				}
				pool.mu.RUnlock()
			}
			if !settlePublic(ctx, pool.publicWake, quiet, limit) {
				return
			}
		}
		pool.mu.RLock()
		stream := pool.publicRunner.StreamingPublic() && pool.frameNumber > 0
		ids := make([]types.Hash, 0, len(pool.lookup.mode5Wrappers))
		for id := range pool.lookup.mode5Wrappers {
			ids = append(ids, id)
		}
		pool.mu.RUnlock()
		sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
		var snapshot []*dependency8288.VerifiedWrapper
		var e error
		var ages map[types.Hash]time.Duration
		if stream {
			snapshot, ages, e = pool.Public8288TimedInputs(ids)
		} else {
			snapshot, e = pool.Public8288Inputs(ids)
		}
		if stream && e == nil && len(snapshot) > 5 {
			// A mined prefix may have removed the first ID of an origin.
			// Use the oldest remaining ID, as in the foreground planner.
			age := make(map[*dependency8288.VerifiedWrapper]time.Duration, len(snapshot))
			for _, w := range snapshot {
				for _, id := range w.IDs() {
					age[w] = max(age[w], ages[id])
				}
			}
			sort.SliceStable(snapshot, func(i, j int) bool { return age[snapshot[i]] > age[snapshot[j]] })
			more, err := pool.publicRunner.PrepareStream(ctx, snapshot)
			if more {
				retry = 80 * time.Millisecond
			}
			if err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("P8 preparation failed", "error", err)
				retry = 0
			}
			continue
		}
		if e == nil && pool.publicRunner.PairedPublic() && len(snapshot) >= 2 && len(snapshot) <= 4 &&
			!pool.pairedWaveFits(ids, time.Now()) {
			continue
		}
		if e == nil && pool.publicRunner.EconomicPublic() && len(snapshot) > 5 {
			// Both peers may share an accelerator. On a moving head
			// coalesce speculative work and re-snapshot after the wait.
			pool.mu.RLock()
			wait := idlePreparationDelay(pool.frameNumber, pool.frameTime, time.Now())
			pool.mu.RUnlock()
			if wait > 0 {
				// A recovery timer must not grant itself another retry on
				// a moving head. Leave the next wake to fresh admissions.
				if !fresh {
					continue
				}
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
				select {
				case pool.publicWake <- struct{}{}:
				default:
				}
				continue
			}
		}
		if e == nil {
			if _, err := pool.publicRunner.PreparePublic(ctx, snapshot); err != nil && ctx.Err() == nil && !errors.Is(err, context.Canceled) {
				slog.Warn("P0 preparation failed, builder will retry", "error", err)
				if fresh && pool.publicRunner.PairedPublic() && len(snapshot) > 5 && dependency8288.RetryPublicPair(err) {
					retry = 30 * time.Second
				}
			}
		}
	}
}

// Admission time is local monotonic policy state. Never accept it from a
// peer or serialize it into a journal or a statement. Replay starts a new wait.
func (l *txLookup) markPublicAdmission(ids []types.Hash, now time.Time) {
	if l.publicSince == nil {
		l.publicSince = make(map[types.Hash]time.Time)
	}
	for _, id := range ids {
		if first, ok := l.publicSince[id]; !ok || now.Before(first) {
			l.publicSince[id] = now
		}
	}
}

func (pool *TxPool) Public8288TimedInputs(ids []types.Hash) ([]*dependency8288.VerifiedWrapper, map[types.Hash]time.Duration, error) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	w, err := pool.publicInputsLocked(ids)
	if err != nil {
		return nil, nil, err
	}
	ages := make(map[types.Hash]time.Duration, len(ids))
	now := time.Now()
	for _, id := range ids {
		if t, ok := pool.lookup.publicSince[id]; ok {
			ages[id] = max(0, now.Sub(t))
		}
	}
	return w, ages, nil
}

func (pool *TxPool) Public8288Inputs(ids []types.Hash) ([]*dependency8288.VerifiedWrapper, error) {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.publicInputsLocked(ids)
}

func (pool *TxPool) publicInputsLocked(ids []types.Hash) ([]*dependency8288.VerifiedWrapper, error) {
	var out []*dependency8288.VerifiedWrapper
	seen := map[*dependency8288.VerifiedWrapper]bool{}
	for _, id := range ids {
		w := pool.lookup.mode5Wrappers[id]
		tx := pool.lookup.Get(id)
		if w == nil || tx == nil {
			return nil, dependency8288.ErrUnavailable
		}
		f, ok := tx.Inner().(*types.FrameTx8141)
		if !ok || !f.IsPublic8288() || !w.Coverage().AuthorizesFrame(f) {
			return nil, dependency8288.ErrUnavailable
		}
		if o := w.Origin(); !seen[o] {
			seen[o] = true
			out = append(out, o)
		}
	}
	return out, nil
}

// PublicRelayGroups returns immutable origins without copying proofs or doing
// any recursive proving under the pool lock.
func (pool *TxPool) PublicRelayGroups() map[*dependency8288.VerifiedWrapper][]types.Hash {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	groups := map[*dependency8288.VerifiedWrapper][]types.Hash{}
	if pool.publicRunner != nil {
		for id, w := range pool.lookup.mode5Wrappers {
			if pool.lookup.Get(id) != nil {
				groups[w.Origin()] = append(groups[w.Origin()], id)
			}
		}
	}
	return groups
}

func settlePublic(ctx context.Context, wake <-chan struct{}, quiet, maxWait time.Duration) bool {
	idle, limit := time.NewTimer(quiet), time.NewTimer(maxWait)
	defer idle.Stop()
	defer limit.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-idle.C:
			return true
		case <-limit.C:
			return true
		case <-wake:
			idle.Reset(quiet)
		}
	}
}

func idlePreparationDelay(height, stamp uint64, now time.Time) time.Duration {
	if height == 0 {
		return 0
	}
	return min(6*time.Second, max(time.Duration(0), time.Unix(int64(stamp), 0).Add(6*time.Second).Sub(now)))
}

// Skip speculative pair preparation when even the optimistic next gas
// limit cannot hold the wave. Never delay foreground execution or import.
func (pool *TxPool) pairedWaveFits(ids []types.Hash, now time.Time) bool {
	if len(ids) == 0 || len(ids) > 64 {
		return false
	}
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	limit := pool.config.BlockGasLimit
	limit += limit / 1024
	gap := ^uint64(0)
	for _, id := range ids {
		// An old remainder already has foreground priority. Starting
		// another speculative merge with the new wave races that proposal.
		if t, ok := pool.lookup.publicSince[id]; ok && now.Sub(t) >= dependency8288.PublicPairMinAge {
			return false
		}
		tx := pool.lookup.Get(id)
		if tx == nil {
			return false
		}
		f, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			return false
		}
		b, err := f.GasBudget()
		floor := max(b.Intrinsic, b.CalldataFloor)
		if err != nil || floor > limit {
			return false
		}
		limit -= floor
		gap = min(gap, b.ExecutionReservation-floor)
	}
	return limit >= gap
}

// PublicBuildView pins the validation policy and immutable proof handles
// during one candidate execution. Never use the view for admission, pending
// selection or final proof lookup. Reconcile local policy outcomes once, in
// order, for the same live wrapper and head only.
func (pool *TxPool) PublicBuildView() (*TxPool, func(types.Hash, bool), func()) {
	pool.mu.RLock()
	view := &TxPool{config: pool.config, frameTime: pool.frameTime, frameConfig: pool.frameConfig, publicRunner: pool.publicRunner, lookup: newTxLookup()}
	view.lookup.mode5Wrappers = maps.Clone(pool.lookup.mode5Wrappers)
	generation := pool.headGeneration
	pool.mu.RUnlock()
	type result struct {
		hash     types.Hash
		approved bool
	}
	var outcomes []result
	record := func(hash types.Hash, approved bool) { outcomes = append(outcomes, result{hash, approved}) }
	return view, record, func() {
		if len(outcomes) == 0 {
			return
		}
		pool.mu.Lock()
		defer pool.mu.Unlock()
		if pool.headGeneration != generation {
			return
		}
		for _, item := range outcomes {
			if w := view.lookup.mode5Wrappers[item.hash]; w != nil && w == pool.lookup.mode5Wrappers[item.hash] {
				pool.frameBuildResultLocked(item.hash, item.approved)
			}
		}
		outcomes = nil
	}
}

// PublicRelayOrder preserves local FIFO within a burst without exporting
// timestamps, modifying wire bytes or holding the pool while forwarding.
// A partial origin inherits the oldest still-live member's arrival.
func (pool *TxPool) PublicRelayOrder(groups map[*dependency8288.VerifiedWrapper][]types.Hash) []*dependency8288.VerifiedWrapper {
	order := make([]*dependency8288.VerifiedWrapper, 0, len(groups))
	earliest := make(map[*dependency8288.VerifiedWrapper]time.Time, len(groups))
	pool.mu.RLock()
	for origin, ids := range groups {
		order = append(order, origin)
		for _, id := range ids {
			t := pool.lookup.publicSince[id]
			if !t.IsZero() && (earliest[origin].IsZero() || t.Before(earliest[origin])) {
				earliest[origin] = t
			}
		}
	}
	pool.mu.RUnlock()
	sort.Slice(order, func(i, j int) bool { return earliest[order[i]].Before(earliest[order[j]]) })
	return order
}
