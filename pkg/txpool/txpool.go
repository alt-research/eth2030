package txpool

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/eth2030/eth2030/core/execution"
	"math/big"
	"sort"
	"sync"
	"time"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/gas"
	corestate "github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/log"
	"github.com/eth2030/eth2030/metrics"
	"github.com/eth2030/eth2030/txpool/frametx"
	"github.com/eth2030/eth2030/txpool/pricing"
)

var txpoolLog = log.Default().Module("eth/txpool")

// Type aliases re-exported from sub-packages for backward compatibility.
type (
	PaymasterApprover = frametx.PaymasterApprover
	FrameStateReader  = frametx.FrameStateReader
)

// Pool constants.
const (
	// PriceBump is the minimum gas price bump percentage for replace-by-fee.
	PriceBump = 10

	// MaxPoolSize is the maximum number of transactions the pool holds.
	MaxPoolSize = 4096

	// MaxPerSender is the maximum number of transactions per sender.
	MaxPerSender = 64

	// MaxTxSize is the maximum allowed encoded transaction size (128KB).
	MaxTxSize = 128 * 1024

	// MaxNonceGap is the maximum allowed gap between a transaction's nonce
	// and the sender's current state nonce. Transactions with nonces too far
	// ahead are rejected to prevent memory exhaustion from nonce-gap attacks.
	MaxNonceGap = 64

	// EIP-2930 access list gas costs (pre-Glamsterdam).
	AccessListAddressCost = 2400 // per address in access list
	AccessListStorageCost = 1900 // per storage key in access list

	// Glamsterdam (EIP-8038/7981) access list gas costs.
	AccessListAddressCostGlamst = 3200 // per address (EIP-8038)
	AccessListStorageCostGlamst = 2500 // per storage key (EIP-8038)
	// TotalCostFloorPerTokenGlamst is the data-token cost multiplier for
	// access list entries under EIP-7981 (must match execution/processor.go).
	TotalCostFloorPerTokenGlamst = 16

	// TxCreateGas is the extra gas for contract creation (added to TxBase).
	TxCreateGas = 32000

	// EIP-7702 SetCode authorization gas costs (must match execution/processor.go).
	PerAuthBaseCost     = 12500 // base cost per authorization entry
	PerEmptyAccountCost = 25000 // additional cost when auth target account is empty

	// priceBumpPercent is kept for internal use (same as PriceBump).
	priceBumpPercent = PriceBump
)

// Error codes for transaction validation.
var (
	ErrAlreadyKnown           = errors.New("already known")
	ErrNonceTooLow            = errors.New("nonce too low")
	ErrNonceTooHigh           = errors.New("nonce too high")
	ErrGasLimit               = errors.New("exceeds block gas limit")
	ErrInsufficientFunds      = errors.New("insufficient funds for gas * price + value")
	ErrIntrinsicGas           = errors.New("intrinsic gas too low")
	ErrTxPoolFull             = errors.New("transaction pool is full")
	ErrNegativeValue          = errors.New("negative value")
	ErrOversizedData          = errors.New("oversized data")
	ErrUnderpriced            = errors.New("transaction underpriced")
	ErrReplacementUnderpriced = errors.New("replacement transaction underpriced")
	ErrSenderLimitExceeded    = errors.New("per-sender transaction limit exceeded")
	ErrFeeCapBelowTip         = errors.New("max fee per gas less than max priority fee per gas")
	ErrFeeCapBelowBaseFee     = errors.New("max fee per gas less than block base fee")
	ErrBlobTxMissingHashes    = errors.New("blob transaction missing versioned hashes")
	ErrBlobFeeCapBelowBaseFee = errors.New("blob fee cap less than blob base fee")
	ErrNegativeGasPrice       = errors.New("negative gas price or fee cap")
	ErrOversizedRLP           = errors.New("encoded transaction too large")
	ErrUnstakedPaymaster      = errors.New("frame tx: VERIFY target is not a staked paymaster")
)

// Config holds TxPool configuration.
type Config struct {
	MaxDependencyBytes              uint64 // Local witness-wrapper memory budget; zero selects 64 MiB.
	FrameSignerCanonicalLimit       int    // EIP-8151 local per-signer reserved share (default 64)
	FrameSignerOtherLimit           int    // separate smaller share (default 8)
	FramePriceBump                  uint64 // both Frame fee fields; zero selects 10 percent
	FrameBlobPriceBump              uint64 // optional larger blob max_fee increment
	ExperimentalFramePaymasterV1    bool   // explicit local paymaster profile
	ExperimentalFramePaymaster12041 bool   // pinned unmerged EIPs #12041 proposal
	MaxBytes                        uint64 // encoded envelopes plus blob sidecars; zero uses 512 MiB

	MaxSize           int               // Maximum number of transactions in pool
	MaxPerSender      int               // Maximum pending per sender
	MinGasPrice       *big.Int          // Minimum gas price to accept
	BlockGasLimit     uint64            // Current block gas limit
	PaymasterRegistry PaymasterApprover // optional: nil disables paymaster check (AA-1.2)
	PaymasterStrict   bool              // true = strict (default), false = off (AA-1.2)
	// AllowLocalTx enables acceptance of type-0x08 LocalTx (BB-2.2, --experimental-local-tx).
	// When false (default), LocalTx are rejected at pool entry.
	AllowLocalTx bool
	// AllowAATx enables acceptance of EIP-7701 type-0x05 AA transactions (--txpool.allow-aa).
	// Disabled by default; requires explicit opt-in.
	AllowAATx bool
	// IsPrague indicates the chain is at or past the Prague fork.
	// When true, the EIP-7623 calldata floor is applied during validation.
	IsPrague bool
	// IsOsaka enables EIP-7825 admission checks.
	IsOsaka bool
	// IsGlamsterdan indicates the chain is at or past the Glamsterdam fork (EIP-2780).
	// When true, the base tx gas cost is 4500 instead of 21000 for intrinsic validation.
	IsGlamsterdan bool
	// PriceHistoryBlocks is the number of recent blocks the gas price suggestor
	// uses to compute fee recommendations (--txpool.price-history, default 20).
	PriceHistoryBlocks int
}

// DefaultConfig returns sensible defaults for the pool.
func DefaultConfig() Config {
	return Config{
		MaxSize:            MaxPoolSize,
		MaxPerSender:       MaxPerSender,
		MinGasPrice:        big.NewInt(1), // 1 wei minimum
		BlockGasLimit:      30_000_000,
		PaymasterStrict:    true,
		AllowAATx:          false, // historical AA requires explicit opt-in
		PriceHistoryBlocks: pricing.DefaultFeeHistoryDepth,
	}
}

// StateReader provides account state for validation.
type StateReader interface {
	GetNonce(addr types.Address) uint64
	GetBalance(addr types.Address) *big.Int
}

// txLookup tracks transactions by hash for fast duplicate detection.
type txLookup struct {
	publicSince        map[types.Hash]time.Time
	mode5Wrappers      map[types.Hash]*dependency8288.VerifiedWrapper
	dependencyWrappers map[types.Hash]types.Hash
	dependencyHashes   map[types.Hash]types.Hash
	dependencySizes    map[types.Hash]uint64
	dependencyBytes    uint64
	frameDeadlines     frameExpiryQueue
	frameRootExpiries  frameExpiryQueue
	frameBuildFailures map[types.Hash]uint8
	all                map[types.Hash]*types.Transaction
	framePayers        map[types.Hash]types.Address
	frameValidations   map[types.Hash]*execution.FramePrefixValidation
	frameDependencies  map[execution.FrameDependency]map[types.Hash]struct{}
}

func newTxLookup() *txLookup {
	return &txLookup{mode5Wrappers: make(map[types.Hash]*dependency8288.VerifiedWrapper), dependencyWrappers: make(map[types.Hash]types.Hash), dependencyHashes: make(map[types.Hash]types.Hash), dependencySizes: make(map[types.Hash]uint64), frameBuildFailures: make(map[types.Hash]uint8), all: make(map[types.Hash]*types.Transaction), framePayers: make(map[types.Hash]types.Address), frameValidations: make(map[types.Hash]*execution.FramePrefixValidation), frameDependencies: make(map[execution.FrameDependency]map[types.Hash]struct{})}
}

func (l *txLookup) Get(hash types.Hash) *types.Transaction {
	return l.all[hash]
}

func (l *txLookup) Add(tx *types.Transaction) {
	l.all[tx.Hash()] = tx
	if tx.HasDependencies8504() {
		raw, err := types.EncodeDependencyWrapper8504(tx)
		if err == nil {
			hash, _ := types.DependencyWrapperHash8504(tx)
			l.dependencyWrappers[hash] = tx.Hash()
			l.dependencyHashes[tx.Hash()] = hash
			l.dependencySizes[tx.Hash()] = uint64(len(raw))
			l.dependencyBytes += uint64(len(raw))
		}
	}
}

func (l *txLookup) Remove(hash types.Hash) {
	delete(l.publicSince, hash)
	delete(l.mode5Wrappers, hash)
	if wrapper, ok := l.dependencyHashes[hash]; ok {
		delete(l.dependencyWrappers, wrapper)
		delete(l.dependencyHashes, hash)
		l.dependencyBytes -= l.dependencySizes[hash]
		delete(l.dependencySizes, hash)
	}
	l.frameDeadlines.remove(hash)
	l.frameRootExpiries.remove(hash)
	delete(l.all, hash)
	delete(l.frameBuildFailures, hash)
	delete(l.framePayers, hash)
	if validation := l.frameValidations[hash]; validation != nil {
		for dep := range validation.Dependencies {
			delete(l.frameDependencies[dep], hash)
			if len(l.frameDependencies[dep]) == 0 {
				delete(l.frameDependencies, dep)
			}
		}
	}
	delete(l.frameValidations, hash)
}

func (l *txLookup) Count() int {
	return len(l.all)
}

// txSortedList maintains a sorted list of transactions by nonce for a single sender.
type txSortedList struct {
	items []*types.Transaction
}

// Keyed Frames share no scalar ordering with ordinary account transactions.
// Keep them after the nonce-ordered ordinary sequence without aliasing its keys.
func keyedFrame8250(tx *types.Transaction) bool {
	frame, ok := tx.Inner().(*types.FrameTx8141)
	return ok && frame.HasKeyedNonces()
}
func samePoolIdentity(a, b *types.Transaction) bool {
	af, ao := a.Inner().(*types.FrameTx8141)
	bf, bo := b.Inner().(*types.FrameTx8141)
	if ao && bo {
		return af.SameReplayIdentity(bf)
	}
	return !keyedFrame8250(a) && !keyedFrame8250(b) && a.Nonce() == b.Nonce()
}
func (l *txSortedList) Add(tx *types.Transaction) {
	for i, old := range l.items {
		if samePoolIdentity(old, tx) {
			l.items[i] = tx
			return
		}
	}
	l.items = append(l.items, tx)
	sort.SliceStable(l.items, func(i, j int) bool {
		a, b := l.items[i], l.items[j]
		if keyedFrame8250(a) != keyedFrame8250(b) {
			return !keyedFrame8250(a)
		}
		return a.Nonce() < b.Nonce()
	})
}
func (l *txSortedList) RemoveTx(candidate *types.Transaction) bool {
	for i, tx := range l.items {
		if tx.Hash() == candidate.Hash() {
			l.items = append(l.items[:i], l.items[i+1:]...)
			return true
		}
	}
	return false
}
func (l *txSortedList) Remove(nonce uint64) bool {
	if tx := l.Get(nonce); tx != nil {
		return l.RemoveTx(tx)
	}
	return false
}
func (l *txSortedList) Get(nonce uint64) *types.Transaction {
	for _, tx := range l.items {
		if !keyedFrame8250(tx) && tx.Nonce() == nonce {
			return tx
		}
	}
	return nil
}
func (l *txSortedList) Replacement(candidate *types.Transaction) *types.Transaction {
	for _, tx := range l.items {
		if samePoolIdentity(tx, candidate) {
			return tx
		}
	}
	return nil
}

func (l *txSortedList) Len() int {
	return len(l.items)
}

// Ready returns transactions that are ready to execute (sequential from baseNonce).
func (l *txSortedList) Ready(baseNonce uint64) []*types.Transaction {
	var ready []*types.Transaction
	expectedNonce := baseNonce
	for _, tx := range l.items {
		if keyedFrame8250(tx) || tx.Nonce() != expectedNonce {
			break
		}
		ready = append(ready, tx)
		expectedNonce++
	}
	return ready
}

// TxPool implements a transaction pool for pending and queued transactions.
type TxPool struct {
	publicRunner   *dependency8288.Runner
	publicWake     chan struct{}
	mode5Admission chan struct{}
	mode5Active    []types.Hash                  // Sticky includable frontier, never queued transaction authority.
	stageSizes     map[*types.Transaction]uint64 // only while staging a sealed group
	mode5Persist   func([]dependency8288.StoredWrapper) error
	staging        bool // Private admission candidates cannot publish pool metrics.
	headGeneration uint64
	publicHead     *types.Hash
	stageIndex     *bundleIndex
	config         Config
	frameConfig    *config.ChainConfig
	frameTime      uint64
	frameNumber    uint64
	frameSlot      *uint64
	chainID        *big.Int
	pqForkKnown    bool
	pqActive       bool
	state          StateReader
	codeReader     FrameStateReader     // optional: enables VERIFY frame code check (AA-3.1)
	baseFee        *big.Int             // current base fee, nil if unknown
	blobBaseFee    *big.Int             // current blob base fee (EIP-4844), nil if unknown
	suggestor      *pricing.PriceBumper // gas price suggestion engine

	mu      sync.RWMutex
	pending map[types.Address]*txSortedList // processable transactions
	queue   map[types.Address]*txSortedList // future transactions
	lookup  *txLookup                       // hash -> tx
}

// New creates a new transaction pool.
func New(config Config, state StateReader) *TxPool {
	bumperCfg := pricing.DefaultBumperConfig()
	if config.PriceHistoryBlocks > 0 {
		bumperCfg.HistoryDepth = config.PriceHistoryBlocks
	}
	if config.MinGasPrice != nil {
		bumperCfg.IgnorePrice = new(big.Int).Set(config.MinGasPrice)
	}
	return &TxPool{
		config:    config,
		state:     state,
		suggestor: pricing.NewPriceBumper(bumperCfg),
		pending:   make(map[types.Address]*txSortedList),
		queue:     make(map[types.Address]*txSortedList),
		lookup:    newTxLookup(),
	}
}

// RecordBlock feeds fee data from a newly processed block into the gas price
// suggestion engine. Call this once per block so SuggestGasPrice returns
// up-to-date recommendations.
func (pool *TxPool) RecordBlock(header *types.Header, txs []*types.Transaction) {
	if header == nil {
		return
	}
	pool.mu.Lock()
	if pool.publicHead == nil || *pool.publicHead != header.Hash() {
		pool.publicHead = nil
		pool.headGeneration++
	}
	if pool.updateHeadFeesLocked(header) {
		pool.revalidateFrames8141()
	}
	pool.mu.Unlock()
	pool.suggestor.RecordBlockFromHeader(header, txs)
}

// updateHeadFeesLocked updates fee context before revalidating the new state.
// The caller holds pool.mu; Reset replaces state and fees in that same lock.
func (pool *TxPool) updateHeadFeesLocked(header *types.Header) bool {
	if header == nil {
		return false
	}
	base := new(big.Int)
	if header.BaseFee != nil {
		base.Set(header.BaseFee)
	}
	blob := big.NewInt(1)
	if header.ExcessBlobGas != nil {
		blob = gas.BlobBaseFeeForHeader(pool.frameConfig, header)
	}
	changed := pool.baseFee == nil || pool.baseFee.Cmp(base) != 0 || pool.blobBaseFee == nil || pool.blobBaseFee.Cmp(blob) != 0 || pool.config.BlockGasLimit != header.GasLimit
	if header.Time != pool.frameTime {
		changed = true
	}
	pool.frameTime = header.Time
	if header.Number != nil {
		pool.frameNumber = header.Number.Uint64()
	}
	if header.SlotNumber != nil {
		slot := *header.SlotNumber
		if pool.frameSlot == nil || *pool.frameSlot != slot {
			changed = true
		}
		pool.frameSlot = &slot
	} else {
		if pool.frameSlot != nil {
			changed = true
		}
		pool.frameSlot = nil
	}
	pool.baseFee, pool.blobBaseFee = base, blob
	pool.config.BlockGasLimit = header.GasLimit
	return changed
}

// SetForkRules updates admission rules after a canonical head change.
func (pool *TxPool) SetForkRules(cfg *config.ChainConfig, time uint64) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.setForkRulesLocked(cfg, time)
}
func (pool *TxPool) setForkRulesLocked(cfg *config.ChainConfig, time uint64) {
	pool.publicHead = nil
	pool.headGeneration++
	pool.frameConfig, pool.frameTime = cfg, time
	pool.config.IsPrague = cfg.IsPrague(time)
	pool.config.IsGlamsterdan = cfg.IsGlamsterdan(time)
	pool.config.IsOsaka = cfg.IsOsaka(time)
	pool.pqForkKnown = cfg != nil
	pool.pqActive = cfg != nil && cfg.IsMerge() && cfg.IsIPlus(time)
	pool.chainID = nil
	if cfg != nil && cfg.ChainID != nil {
		pool.chainID = new(big.Int).Set(cfg.ChainID)
	}
}

// SuggestGasPrice returns a fee suggestion for the desired speed tier.
// Valid tiers: pricing.TierUrgent, TierFast, TierStandard, TierSlow.
// Falls back to TierStandard for unknown tier names.
func (pool *TxPool) SuggestGasPrice(tier string) pricing.FeeSuggestion {
	return pool.suggestor.SuggestFee(tier)
}

// SuggestAllTiers returns fee suggestions for all four speed tiers at once.
func (pool *TxPool) SuggestAllTiers() pricing.TieredSuggestion {
	return pool.suggestor.SuggestAllTiers()
}

// SetCodeReader wires a FrameStateReader into the pool, enabling lightweight
// VERIFY frame pre-flight validation (code-existence check) per AA-3.1.
// Must be called before the pool starts accepting frame transactions.
func (pool *TxPool) SetCodeReader(r FrameStateReader) {
	pool.mu.Lock()
	pool.codeReader = r
	pool.mu.Unlock()
}

// AddLocal adds a locally-submitted transaction to the pool.
func (pool *TxPool) AddLocal(tx *types.Transaction) error {
	return pool.add(tx)
}

// AddRemote adds a remotely-received transaction to the pool.
func (pool *TxPool) AddRemote(tx *types.Transaction) error {
	return pool.add(tx)
}

func (pool *TxPool) add(tx *types.Transaction) error {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	return pool.addLocked(tx, true)
}

func (pool *TxPool) addLocked(tx *types.Transaction, recordMetrics bool) error {
	if tx == nil {
		return errors.New("nil transaction")
	}

	pool.frameConfig.BindProofTransaction(tx, pool.frameTime)
	if tx.UsesPQ8288() && !pool.frameConfig.IsPQ8288(pool.frameTime) {
		return errors.New("PQ8288 identity on historical pool")
	}
	if tx.UsesProofClaims() && !pool.frameConfig.IsProofClaims(pool.frameTime) {
		return errors.New("latest PROOF identity on historical pool")
	}
	hash := tx.Hash()
	defer func() {
		if pool.lookup.Get(hash) == nil {
			delete(pool.lookup.framePayers, hash)
		}
	}()

	txpoolLog.Debug("tx_received",
		"event", "tx_received",
		"hash", hash.Hex(),
		"txType", tx.Type(),
		"nonce", tx.Nonce(),
	)

	// Check for duplicates.
	if pool.lookup.Get(hash) != nil {
		txpoolLog.Debug("tx_duplicate",
			"event", "tx_duplicate",
			"hash", hash.Hex(),
		)
		return ErrAlreadyKnown
	}
	if frame, ok := tx.Inner().(*types.FrameTx8141); ok && frame.HasDependencyFrames8288() && pool.lookup.mode5Wrappers[hash] == nil {
		return errors.New("mode5 requires authenticated wrapper admission")
	}

	// Prospective metadata is local until every admission check succeeds.
	var validation *execution.FramePrefixValidation
	if err := pool.validateTxData(tx, true, &validation); err != nil {
		txpoolLog.Debug("tx_rejected",
			"event", "tx_rejected",
			"hash", hash.Hex(),
			"txType", tx.Type(),
			"nonce", tx.Nonce(),
			"reason", err.Error(),
		)
		return err
	}

	if tx.HasDependencies8504() {
		raw, err := types.EncodeDependencyWrapper8504(tx)
		if err != nil {
			return err
		}
		limit := pool.config.MaxDependencyBytes
		if limit == 0 {
			limit = MaxDependencyPoolBytes8504
		}
		used := pool.lookup.dependencyBytes
		frame := tx.Inner().(*types.FrameTx8141)
		for hash, pending := range pool.lookup.all {
			if old, ok := pending.Inner().(*types.FrameTx8141); ok && old.SameReplayIdentity(frame) {
				used -= pool.lookup.dependencySizes[hash]
			}
		}
		if uint64(len(raw)) > limit || used > limit-uint64(len(raw)) {
			return errors.New("dependency wrapper pool byte limit")
		}
	}

	// Determine sender (simplified - would normally recover from signature).
	from := pool.senderOf(tx)

	// Check nonce relative to state to decide pending vs queue.
	stateNonce := pool.state.GetNonce(from)
	if keyedFrame8250(tx) {
		stateNonce = tx.Nonce()
	} // selected slots already validated
	if err := corestate.ReadError(pool.state); err != nil {
		return fmt.Errorf("txpool state: %w", err)
	}

	if tx.Nonce() < stateNonce {
		txpoolLog.Debug("tx_rejected",
			"event", "tx_rejected",
			"hash", hash.Hex(),
			"reason", "nonce too low",
			"txNonce", tx.Nonce(),
			"stateNonce", stateNonce,
		)
		return ErrNonceTooLow
	}

	// Nonce gap detection: reject transactions with nonces too far ahead
	// of the current state nonce to prevent memory exhaustion attacks.
	// The low-nonce check above makes subtraction safe, including states
	// near the EIP-2681 upper bound where adding the gap would wrap.
	if tx.Nonce()-stateNonce > MaxNonceGap {
		txpoolLog.Debug("tx_rejected",
			"event", "tx_rejected",
			"hash", hash.Hex(),
			"reason", "nonce too high (gap)",
			"txNonce", tx.Nonce(),
			"stateNonce", stateNonce,
			"maxGap", MaxNonceGap,
		)
		return ErrNonceTooHigh
	}

	if !pool.fitsBytes(tx, from) {
		return ErrTxPoolFull
	}

	// Check for replace-by-fee: existing tx from same sender with same nonce.
	replaced, err := pool.checkReplacement(from, tx)
	if err != nil {
		txpoolLog.Debug("tx_rejected",
			"event", "tx_rejected",
			"hash", hash.Hex(),
			"reason", err.Error(),
			"nonce", tx.Nonce(),
		)
		return err
	}
	if replaced {
		txpoolLog.Debug("tx_replaced",
			"event", "tx_replaced",
			"hash", hash.Hex(),
			"nonce", tx.Nonce(),
		)
	}

	// Per-sender limit: count all txs from this sender across pending + queue.
	// Replacements don't increase the count, so skip the check if replacing.
	if !replaced {
		senderCount := pool.senderTxCount(from)
		if senderCount >= pool.config.MaxPerSender {
			txpoolLog.Debug("tx_rejected",
				"event", "tx_rejected",
				"hash", hash.Hex(),
				"reason", "per-sender limit",
				"senderCount", senderCount,
				"limit", pool.config.MaxPerSender,
			)
			return ErrSenderLimitExceeded
		}
	}

	// If pool is full and this isn't a replacement, try eviction.
	if !replaced && pool.lookup.Count() >= pool.config.MaxSize {
		evicted := pool.evictLowest(pool.baseFee)
		if evicted == 0 {
			txpoolLog.Debug("tx_rejected",
				"event", "tx_rejected",
				"hash", hash.Hex(),
				"reason", "pool full",
				"poolSize", pool.lookup.Count(),
			)
			return ErrTxPoolFull
		}
	}

	// Add to lookup.
	pool.lookup.Add(tx)
	if validation != nil {
		pool.lookup.installFrameValidation(hash, validation)
	}

	if tx.Nonce() == stateNonce {
		// This tx is immediately processable.
		pool.addPending(from, tx)
		txpoolLog.Debug("tx_pending",
			"event", "tx_pending",
			"hash", hash.Hex(),
			"nonce", tx.Nonce(),
			"poolSize", pool.lookup.Count(),
		)
	} else {
		// Future tx, add to queue.
		pool.addQueue(from, tx)
		txpoolLog.Debug("tx_queued",
			"event", "tx_queued",
			"hash", hash.Hex(),
			"nonce", tx.Nonce(),
			"stateNonce", stateNonce,
		)
	}

	// Promote queued txs that are now processable.
	pool.promoteQueue(from)

	if recordMetrics {
		metrics.TxPoolAdded.Inc()
		metrics.TxPoolPending.Set(int64(len(pool.pending)))
		metrics.TxPoolQueued.Set(int64(len(pool.queue)))
	}
	return nil
}

// senderTxCount returns the total number of transactions from a sender
// across both pending and queued lists.
func (pool *TxPool) senderTxCount(from types.Address) int {
	count := 0
	if list, ok := pool.pending[from]; ok {
		count += list.Len()
	}
	if list, ok := pool.queue[from]; ok {
		count += list.Len()
	}
	return count
}

// checkReplacement handles replace-by-fee logic. If an existing tx with the same
// nonce from the same sender exists, the new tx must have >= 10% higher gas price.
// Returns (true, nil) if replaced, (false, nil) if no existing tx, or
// (false, ErrReplacementUnderpriced) if the bump is insufficient.
func (pool *TxPool) checkReplacement(from types.Address, tx *types.Transaction) (bool, error) {
	// Check pending list first.
	if list, ok := pool.pending[from]; ok {
		if old := list.Replacement(tx); old != nil {
			if !pool.hasSufficientBump(old, tx) {
				return false, ErrReplacementUnderpriced
			}
			pool.lookup.Remove(old.Hash())
			return true, nil
		}
	}
	// Check queue.
	if list, ok := pool.queue[from]; ok {
		if old := list.Replacement(tx); old != nil {
			if !pool.hasSufficientBump(old, tx) {
				return false, ErrReplacementUnderpriced
			}
			pool.lookup.Remove(old.Hash())
			return true, nil
		}
	}
	return false, nil
}

// hasSufficientBump checks if newTx has >= priceBumpPercent higher
// effective gas price than oldTx. For EIP-1559 style transactions, both the
// fee cap and tip cap must individually meet the bump threshold.
func (pool *TxPool) hasSufficientBump(oldTx, newTx *types.Transaction) bool {
	oldFrame, oldCanonical := oldTx.Inner().(*types.FrameTx8141)
	newFrame, newCanonical := newTx.Inner().(*types.FrameTx8141)
	if oldCanonical || newCanonical {
		if !oldCanonical || !newCanonical || !oldFrame.SameReplayIdentity(newFrame) {
			return false
		}
		bump := pool.config.FramePriceBump
		if bump == 0 {
			bump = PriceBump
		}
		maxBump := bump
		if len(oldFrame.BlobVersionedHashes) > 0 || len(newFrame.BlobVersionedHashes) > 0 {
			maxBump = max(bump, pool.config.FrameBlobPriceBump)
		}
		return frameFeeBumpedPercent(oldFrame.Fees.MaxFee, newFrame.Fees.MaxFee, maxBump) && frameFeeBumpedPercent(oldFrame.Fees.MaxPriorityFeePerGas, newFrame.Fees.MaxPriorityFeePerGas, bump)
	}
	oldPrice := EffectiveGasPrice(oldTx, pool.baseFee)
	newPrice := EffectiveGasPrice(newTx, pool.baseFee)

	// New price must be >= old price * (100 + priceBumpPercent) / 100.
	threshold := new(big.Int).Mul(oldPrice, big.NewInt(100+priceBumpPercent))
	threshold.Div(threshold, big.NewInt(100))
	if newPrice.Cmp(threshold) < 0 {
		return false
	}

	// For EIP-1559 style transactions, also require the tip cap to meet the bump.
	// This prevents gaming where a tx with a high fee cap but low tip replaces
	// a tx with a lower fee cap but higher tip.
	if isDynamic(oldTx) && isDynamic(newTx) {
		oldTip := oldTx.GasTipCap()
		newTip := newTx.GasTipCap()
		if oldTip != nil && newTip != nil {
			tipThreshold := new(big.Int).Mul(oldTip, big.NewInt(100+priceBumpPercent))
			tipThreshold.Div(tipThreshold, big.NewInt(100))
			if newTip.Cmp(tipThreshold) < 0 {
				return false
			}
		}
	}

	return true
}

// isDynamic returns true if the transaction is an EIP-1559 style transaction
// (DynamicFeeTx, BlobTx, or SetCodeTx).
func isDynamic(tx *types.Transaction) bool {
	return tx.Type() == types.DynamicFeeTxType ||
		tx.Type() == types.BlobTxType ||
		tx.Type() == types.SetCodeTxType
}

// validateTx performs comprehensive validation of a transaction.
func (pool *TxPool) validateTx(tx *types.Transaction) error {
	return pool.validateTxData(tx, true)
}

func (pool *TxPool) validateTxData(tx *types.Transaction, fullBlob bool, validation ...**execution.FramePrefixValidation) (result error) {
	defer func() {
		if err := corestate.ReadError(pool.state); err != nil {
			result = fmt.Errorf("txpool state: %w", err)
		}
	}()

	if err := types.ValidateOrdinaryEnvelope(tx); err != nil {
		return err
	}

	// Raw ordinary envelopes must be authenticated before senderOf can cache a
	// recovered address. Generic ecrecover accepts high-S values by design.
	if tx.Type() <= types.SetCodeTxType && tx.Sender() == nil {
		chain := pool.chainID
		if chain == nil {
			chain = tx.ChainId()
		}
		if chain == nil || chain.Sign() < 0 || !chain.IsUint64() {
			return errors.New("invalid transaction chain ID")
		}
		sender, err := types.MakeSigner(chain.Uint64(), tx.Type()).Sender(tx)
		if err != nil {
			return fmt.Errorf("invalid transaction signature: %w", err)
		}
		tx.SetSender(sender)
	}
	if tx.Type() <= types.SetCodeTxType && pool.frameConfig.IsEIP8298(pool.frameTime) {
		if db, ok := pool.state.(interface{ GetCode(types.Address) []byte }); ok {
			address := pool.senderOf(tx)
			code := db.GetCode(address)
			if len(code) != 0 {
				if _, delegated := types.ParseDelegation(code); !delegated {
					return errors.New("ECDSA origin retired by regular deployed code")
				}
				for _, pending := range pool.lookup.all {
					if pool.senderOf(pending) == address && !samePoolIdentity(pending, tx) {
						return errors.New("one pending transaction per delegated origin")
					}
				}
			}
		}
	}
	if _, canonicalFrame := tx.Inner().(*types.FrameTx8141); canonicalFrame {
		v, err := pool.validateFrame8141Result(tx)
		if len(validation) > 0 {
			*validation[0] = v
		}
		return err
	}
	if tx.Type() == types.FrameTxType && !pool.frameConfig.IsLegacyFrameEnabledAt(new(big.Int).SetUint64(pool.frameNumber), pool.frameTime) {
		return errors.New("frame transactions unavailable at canonical head")
	}
	// BB-2.2: gate type-0x08 LocalTx behind --experimental-local-tx flag.
	if tx.Type() == types.LocalTxType && !pool.config.AllowLocalTx {
		return errors.New("local tx (type 0x08) not enabled; set --experimental-local-tx")
	}

	// Reject negative values.
	if tx.Value() != nil && tx.Value().Sign() < 0 {
		return ErrNegativeValue
	}

	// Gas price / fee cap must be non-negative.
	if gp := tx.GasPrice(); gp != nil && gp.Sign() < 0 {
		return ErrNegativeGasPrice
	}
	if fc := tx.GasFeeCap(); fc != nil && fc.Sign() < 0 {
		return ErrNegativeGasPrice
	}

	// Gas limit check.
	if pool.frameConfig != nil {
		if err := gas.ValidateTransactionGasForFork(pool.frameConfig, pool.frameTime, tx); err != nil {
			return err
		}
	} else if pool.config.IsOsaka {
		if err := gas.ValidateTransactionGasLimit(tx.Gas()); err != nil {
			return err
		}
	}
	if tx.Gas() > pool.config.BlockGasLimit {
		return ErrGasLimit
	}

	// EIP-3860/7954 creation input is a consensus limit, separate from
	// the local encoded-envelope policy. A 128 KiB initcode needs room
	// for the signed transaction envelope after Glamsterdam.
	maxEncodedSize := MaxTxSize
	if tx.To() == nil && tx.Type() != types.FrameTxType && tx.Type() != types.AATxType {
		shanghai := pool.config.IsPrague || pool.config.IsGlamsterdan ||
			(pool.frameConfig != nil && pool.frameConfig.IsShanghai(pool.frameTime))
		if shanghai {
			limit := vm.MaxInitCodeSize
			active7954 := pool.config.IsGlamsterdan
			if pool.frameConfig != nil && pool.frameConfig.IsMerge() {
				active7954 = pool.frameConfig.IsEIP7954(pool.frameTime)
			}
			if active7954 {
				limit = vm.MaxInitCodeSizeGlamsterdam
				maxEncodedSize = 2 * MaxTxSize
			}
			if len(tx.Data()) > limit {
				return vm.ErrMaxInitCodeSizeExceeded
			}
		}
	}
	if rlpBytes, err := tx.EncodeRLP(); err == nil && len(rlpBytes) > maxEncodedSize {
		return ErrOversizedRLP
	}

	// Data size check (max 128KB).
	if len(tx.Data()) > MaxTxSize {
		return ErrOversizedData
	}

	if pq, ok := tx.Inner().(*types.PQTransaction); ok {
		if pool.pqForkKnown && !pool.pqActive {
			return errors.New("PQ transactions require I+ fork")
		}
		if pool.chainID != nil && (pq.ChainID == nil || pq.ChainID.Cmp(pool.chainID) != 0) {
			return errors.New("PQ transaction chain ID mismatch")
		}
		if err := types.ValidatePQTransactionSignature(pq); err != nil {
			return err
		}
		tx.SetSender(types.PQPubKeyToAddress(pq.PQPublicKey))
	}

	// EIP-8141: FrameTx validation — check frame structure and minimum gas.
	if tx.Type() == types.FrameTxType {
		if tx.Gas() < types.FrameTxIntrinsicCost {
			return ErrIntrinsicGas
		}
		// Validate frame structure (count, modes, targets, blob consistency).
		frames := tx.Frames()
		if len(frames) == 0 {
			return errors.New("frame tx: must have at least one frame")
		}
		if len(frames) > types.MaxFrames {
			return errors.New("frame tx: too many frames")
		}
		for i, f := range frames {
			if f.Mode > types.ModeSender {
				return fmt.Errorf("frame tx: invalid mode %d in frame %d", f.Mode, i)
			}
		}
		// EIP-8141: VERIFY frame structural validation (PARTIAL-5).
		// Codeless VERIFY target rejection requires StateDB.GetCodeSize, which
		// is not available via the txpool's StateReader. Full VERIFY simulation
		// (checking APPROVE is called) is deferred to block processing in
		// processor.go where the EVM is available. Here we validate structure only.
		hasVerify := false
		for _, f := range frames {
			if f.Mode == types.ModeVerify {
				hasVerify = true
				break
			}
		}
		// A FrameTx with SENDER frames but no VERIFY will fail at execution time
		// (ErrFrameSenderNotApproved), but we can reject it early.
		hasSender := false
		for _, f := range frames {
			if f.Mode == types.ModeSender {
				hasSender = true
				break
			}
		}
		if hasSender && !hasVerify {
			return errors.New("frame tx: SENDER frames require at least one VERIFY frame for approval")
		}

		// AA-1.2: Paymaster registry check — reject frame txs whose VERIFY
		// target is an external address not in the staked paymaster registry.
		// Only active when PaymasterRegistry is non-nil and PaymasterStrict is set.
		if pool.config.PaymasterStrict && pool.config.PaymasterRegistry != nil {
			sender := tx.FrameSender()
			for _, f := range frames {
				if f.Mode != types.ModeVerify || f.Target == nil {
					continue
				}
				// External VERIFY target (different from sender) acts as paymaster.
				if *f.Target != sender {
					if !pool.config.PaymasterRegistry.IsApprovedPaymaster(*f.Target) {
						return ErrUnstakedPaymaster
					}
				}
			}
		}

		// AA-3.1: VERIFY frame code check — reject frame txs whose VERIFY
		// target is an EOA (has no deployed code). Requires codeReader to be set.
		if pool.codeReader != nil {
			ftx := &types.FrameTx{
				Sender: tx.FrameSender(),
				Frames: frames,
			}
			if err := frametx.SimulateVerifyFrame(ftx, pool.codeReader); err != nil {
				return err
			}
		}
	}

	// EIP-7701: AA transaction — reject if AA is not enabled on this network.
	if tx.Type() == types.AATxType {
		if !pool.config.AllowAATx {
			return errors.New("AA transactions not enabled; set --txpool.allow-aa")
		}
		if aatx, ok := tx.Inner().(*types.AATx); ok {
			uo := &eips.UserOperation{
				Sender:                        aatx.Sender,
				Nonce:                         new(big.Int).SetUint64(aatx.Nonce),
				CallData:                      aatx.SenderExecutionData,
				CallGasLimit:                  aatx.SenderExecutionGas,
				VerificationGasLimit:          aatx.SenderValidationGas,
				PaymasterVerificationGasLimit: aatx.PaymasterValidationGas,
				PaymasterPostOpGasLimit:       aatx.PaymasterPostOpGas,
				Paymaster:                     aatx.Paymaster,
				MaxFeePerGas:                  aatx.MaxFeePerGas,
				MaxPriorityFeePerGas:          aatx.MaxPriorityFeePerGas,
			}
			if err := eips.ValidateUserOp(uo); err != nil {
				return fmt.Errorf("aa: invalid user op: %w", err)
			}
			// Compute canonical UserOp hash for indexing and debug logging (EIP-7701 §3.1).
			_ = eips.UserOpHash(uo, tx.ChainId())
			// Reject if worst-case gas cost exceeds sender's current balance.
			if pool.baseFee != nil {
				maxCost := eips.MaxUserOpGasCost(uo, pool.baseFee)
				senderBal := pool.state.GetBalance(aatx.Sender)
				if senderBal.Cmp(maxCost) < 0 {
					txpoolLog.Debug("aa_tx_balance_check_failed",
						"event", "aa_tx_balance_check_failed",
						"hash", tx.Hash().Hex(),
						"sender", aatx.Sender.Hex(),
						"paymaster", addressHex(aatx.Paymaster),
						"nonce", aatx.Nonce,
						"baseFee", bigIntString(pool.baseFee),
						"senderBalance", bigIntString(senderBal),
						"requiredBalance", bigIntString(maxCost),
						"callGasLimit", aatx.SenderExecutionGas,
						"verificationGasLimit", aatx.SenderValidationGas,
						"paymasterVerificationGasLimit", aatx.PaymasterValidationGas,
						"paymasterPostOpGasLimit", aatx.PaymasterPostOpGas,
						"maxFeePerGas", bigIntString(aatx.MaxFeePerGas),
						"maxPriorityFeePerGas", bigIntString(aatx.MaxPriorityFeePerGas),
					)
					return fmt.Errorf("aa: insufficient balance for gas: have %s need %s",
						senderBal, maxCost)
				}
			}
		}
	}

	if pool.amsterdamOrdinary(tx) {
		params, err := gas.CalculateAmsterdamIntrinsic(pool.senderOf(tx), tx.To(), tx.Value(), tx.Data(), tx.AccessList(), uint64(len(tx.AuthorizationList())))
		if err != nil || params.Validate(tx.Gas()) != nil {
			return ErrIntrinsicGas
		}
	} else {
		// EIP-2930 access list gas accounting: include access list cost in intrinsic gas.
		// Use Glamsterdam costs when active to match the builder's intrinsic gas check.
		intrinsicGas := pool.intrinsicGas(tx)
		// EIP-7702: charge both base cost and empty-account cost per authorization.
		// The pool cannot recover each authority from state, so it conservatively
		// charges PerEmptyAccountCost for every entry. This matches the worst case
		// in the builder (all authorities absent from state) and prevents txs that
		// can never be mined from entering the pool.
		if tx.Type() == types.SetCodeTxType {
			authList := tx.AuthorizationList()
			intrinsicGas += uint64(len(authList)) * (PerAuthBaseCost + PerEmptyAccountCost)
		}
		if tx.Gas() < intrinsicGas {
			return ErrIntrinsicGas
		}

		// EIP-7623 / EIP-7976: enforce calldata floor gas (Prague+).
		// The block processor enforces this floor; txs that fail it are
		// silently skipped by the builder, wasting pool space. Reject them here.
		if pool.config.IsPrague && tx.Type() != types.AATxType {
			floor := CalldataFloorGas(tx.Data(), tx.To() == nil, pool.config.IsGlamsterdan, tx.AccessList())
			if tx.Gas() < floor {
				return ErrIntrinsicGas
			}
		}

	}

	// Minimum gas price check.
	if pool.config.MinGasPrice != nil {
		effectivePrice := tx.GasPrice()
		if effectivePrice != nil && effectivePrice.Cmp(pool.config.MinGasPrice) < 0 {
			return ErrUnderpriced
		}
	}

	// EIP-1559 (type 2): maxFeePerGas must be >= maxPriorityFeePerGas.
	if tx.Type() == types.DynamicFeeTxType || tx.Type() == types.BlobTxType || tx.Type() == types.SetCodeTxType {
		feeCap := tx.GasFeeCap()
		tipCap := tx.GasTipCap()
		if feeCap != nil && tipCap != nil && feeCap.Cmp(tipCap) < 0 {
			return ErrFeeCapBelowTip
		}
	}

	// EIP-1559 base fee validation: reject txs with GasFeeCap below the current base fee.
	if pool.baseFee != nil {
		feeCap := tx.GasFeeCap()
		if feeCap == nil {
			feeCap = tx.GasPrice()
		}
		if feeCap != nil && feeCap.Cmp(pool.baseFee) < 0 {
			return ErrFeeCapBelowBaseFee
		}
	}

	// Blob transaction (type 3) validation.
	if tx.Type() == types.BlobTxType {
		if len(tx.BlobHashes()) == 0 {
			return ErrBlobTxMissingHashes
		}
		if len(tx.BlobHashes()) > 6 {
			return errors.New("blob transaction exceeds six blobs")
		}
		for _, hash := range tx.BlobHashes() {
			if hash[0] != 1 {
				return errors.New("invalid blob versioned hash prefix")
			}
		}

		// EIP-4844: validate blob gas fee cap against the current blob base fee.
		if pool.blobBaseFee != nil {
			blobFeeCap := tx.BlobGasFeeCap()
			if blobFeeCap == nil || blobFeeCap.Cmp(pool.blobBaseFee) < 0 {
				return ErrBlobFeeCapBelowBaseFee
			}
		}
	}

	// Balance check: sender must have enough for value + gas * gasPrice.
	// EIP-8141: Frame transactions skip balance check — the payer is determined
	// at APPROVE time during VERIFY frame execution and may differ from sender.
	if tx.Type() == types.FrameTxType {
		return nil
	}
	payer := pool.payerOf(tx)
	balance := pool.state.GetBalance(payer)
	if balance != nil {
		cost := pool.txCost(tx)
		if balance.Cmp(cost) < 0 {
			if aatx, ok := tx.Inner().(*types.AATx); ok {
				txpoolLog.Debug("aa_tx_payer_cost_check_failed",
					"event", "aa_tx_payer_cost_check_failed",
					"hash", tx.Hash().Hex(),
					"sender", aatx.Sender.Hex(),
					"payer", payer.Hex(),
					"nonce", aatx.Nonce,
					"payerBalance", bigIntString(balance),
					"requiredCost", bigIntString(cost),
					"gas", tx.Gas(),
					"gasPrice", bigIntString(tx.GasPrice()),
					"maxFeePerGas", bigIntString(aatx.MaxFeePerGas),
					"maxPriorityFeePerGas", bigIntString(aatx.MaxPriorityFeePerGas),
					"senderValidationGas", aatx.SenderValidationGas,
					"paymasterValidationGas", aatx.PaymasterValidationGas,
					"senderExecutionGas", aatx.SenderExecutionGas,
					"paymasterPostOpGas", aatx.PaymasterPostOpGas,
				)
			}
			return ErrInsufficientFunds
		}
	}

	if tx.Type() == types.BlobTxType && fullBlob {
		return validateOrdinaryBlobSidecar(tx)
	}
	return nil
}

func (pool *TxPool) intrinsicGas(tx *types.Transaction) uint64 {
	if pool.amsterdamOrdinary(tx) {
		params, err := gas.CalculateAmsterdamIntrinsic(pool.senderOf(tx), tx.To(), tx.Value(), tx.Data(), tx.AccessList(), uint64(len(tx.AuthorizationList())))
		if err != nil {
			return ^uint64(0)
		}
		return params.Gas
	}
	if tx.Type() == types.AATxType {
		gas := types.AABaseCost
		if aatx, ok := tx.Inner().(*types.AATx); ok {
			if aatx.Deployer != nil && *aatx.Deployer != aatx.Sender {
				gas += AccessListAddressCost
			}
			if aatx.Paymaster != nil && *aatx.Paymaster != aatx.Sender {
				gas += AccessListAddressCost
			}
		}
		if pool.config.IsGlamsterdan {
			gas += AccessListGasGlamst(tx.AccessList())
		} else {
			gas += AccessListGas(tx.AccessList())
		}
		return gas
	}

	gas := IntrinsicGas(tx.Data(), tx.To() == nil, pool.config.IsGlamsterdan)
	if pool.config.IsGlamsterdan {
		gas += AccessListGasGlamst(tx.AccessList())
	} else {
		gas += AccessListGas(tx.AccessList())
	}
	return gas
}

// txCost returns the maximum cost a transaction could incur:
// gas * gasPrice + value (+ blobGas * blobFeeCap for blob txs).
func (pool *TxPool) txCost(tx *types.Transaction) *big.Int {
	gasPrice := tx.GasPrice()
	if gasPrice == nil {
		gasPrice = new(big.Int)
	}
	cost := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(tx.Gas()))
	if v := tx.Value(); v != nil {
		cost.Add(cost, v)
	}
	// For blob txs, add blob gas cost.
	if tx.Type() == types.BlobTxType {
		blobFeeCap := tx.BlobGasFeeCap()
		if blobFeeCap != nil {
			blobCost := new(big.Int).Mul(blobFeeCap, new(big.Int).SetUint64(tx.BlobGas()))
			cost.Add(cost, blobCost)
		}
	}
	return cost
}

func (pool *TxPool) payerOf(tx *types.Transaction) types.Address {
	if aatx, ok := tx.Inner().(*types.AATx); ok {
		if aatx.Paymaster != nil {
			return *aatx.Paymaster
		}
		return aatx.Sender
	}
	return pool.senderOf(tx)
}

func bigIntString(v *big.Int) string {
	if v == nil {
		return "0"
	}
	return v.String()
}

func addressHex(addr *types.Address) string {
	if addr == nil {
		return ""
	}
	return addr.Hex()
}

func (pool *TxPool) addPending(from types.Address, tx *types.Transaction) {
	list, ok := pool.pending[from]
	if !ok {
		list = &txSortedList{}
		pool.pending[from] = list
	}
	list.Add(tx)
}

func (pool *TxPool) addQueue(from types.Address, tx *types.Transaction) {
	list, ok := pool.queue[from]
	if !ok {
		list = &txSortedList{}
		pool.queue[from] = list
	}
	list.Add(tx)
}

// reconcileScalarPending restores the scalar nonce chain after removal. A
// Frame may precede ordinary transactions, whereas nonempty EIP-8250 key sets
// are independent of that chain. Inclusion may already have advanced state.
// The caller holds pool.mu.
func (pool *TxPool) reconcileScalarPending(from types.Address) {
	if list := pool.pending[from]; list != nil {
		next := pool.state.GetNonce(from)
		var demote []*types.Transaction
		for _, tx := range list.items {
			if keyedFrame8250(tx) || tx.Nonce() < next {
				continue
			}
			if tx.Nonce() != next {
				demote = append(demote, tx)
				continue
			}
			if next != ^uint64(0) {
				next++
			}
		}
		for _, tx := range demote {
			list.RemoveTx(tx)
			pool.addQueue(from, tx)
		}
		if list.Len() == 0 {
			delete(pool.pending, from)
		}
	}
	pool.promoteQueue(from)
}

// promoteQueue moves transactions from queue to pending when their nonce becomes
// sequential with the current pending nonce.
func (pool *TxPool) promoteQueue(from types.Address) {
	queueList, ok := pool.queue[from]
	if !ok || queueList.Len() == 0 {
		return
	}

	pendingList := pool.pending[from]
	var nextNonce uint64
	if pendingList != nil && pendingList.Len() > 0 {
		nextNonce = pool.state.GetNonce(from)
		for _, tx := range pendingList.items {
			if !keyedFrame8250(tx) {
				if tx.Nonce() == ^uint64(0) {
					return
				}
				nextNonce = tx.Nonce() + 1
			}
		}
	} else {
		nextNonce = pool.state.GetNonce(from)
	}

	// Move sequential txs from queue to pending.
	promoted := queueList.Ready(nextNonce)
	for _, tx := range promoted {
		pool.addPending(from, tx)
		queueList.RemoveTx(tx)
		txpoolLog.Debug("tx_promoted",
			"event", "tx_promoted",
			"hash", tx.Hash().Hex(),
			"nonce", tx.Nonce(),
		)
	}

	if queueList.Len() == 0 {
		delete(pool.queue, from)
	}
}

// Pending returns all processable transactions, grouped by sender and sorted by nonce.
func (pool *TxPool) Pending() map[types.Address][]*types.Transaction {
	pool.mu.RLock()
	defer pool.mu.RUnlock()

	result := make(map[types.Address][]*types.Transaction)
	for addr, list := range pool.pending {
		txs := make([]*types.Transaction, len(list.items))
		copy(txs, list.items)
		result[addr] = txs
	}
	return result
}

// senderGroup holds a sender's nonce-ordered pending txs and the effective
// gas price of the head (lowest-nonce) tx, used for cross-sender ordering.
type senderGroup struct {
	txs       []*types.Transaction
	headPrice *big.Int
}

// PendingFlat returns all pending transactions as a flat slice.
// Senders are ordered by the effective gas price of their lowest-nonce tx
// (descending), and each sender's txs are kept in ascending nonce order.
// This preserves per-sender nonce continuity so the block builder can
// include a full nonce sequence without gaps.
func (pool *TxPool) PendingFlat() []*types.Transaction {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.pendingFlatLocked()
}

func (pool *TxPool) pendingFlatLocked() []*types.Transaction {
	groups := make([]senderGroup, 0, len(pool.pending))
	for _, list := range pool.pending {
		if list.Len() == 0 {
			continue
		}
		txs := make([]*types.Transaction, len(list.items))
		copy(txs, list.items) // ordinary transactions remain nonce-sorted
		if keyedFrame8250(txs[len(txs)-1]) {
			keyed := txs[len(txs)-1]
			groups = append(groups, senderGroup{txs: []*types.Transaction{keyed}, headPrice: EffectiveGasPriceAt(keyed, pool.baseFee, pool.blobBaseFee)})
			txs = txs[:len(txs)-1]
			if len(txs) == 0 {
				continue
			}
		}
		groups = append(groups, senderGroup{
			txs:       txs,
			headPrice: EffectiveGasPriceAt(txs[0], pool.baseFee, pool.blobBaseFee),
		})
	}

	// Sort senders by head-tx effective gas price, highest first.
	sort.SliceStable(groups, func(i, j int) bool {
		pi := groups[i].headPrice
		pj := groups[j].headPrice
		if pi == nil {
			return false
		}
		if pj == nil {
			return true
		}
		if order := pi.Cmp(pj); order != 0 {
			return order > 0
		}
		a, b := groups[i].txs[0].Hash(), groups[j].txs[0].Hash()
		return bytes.Compare(a[:], b[:]) < 0
	})

	var all []*types.Transaction
	for _, g := range groups {
		all = append(all, g.txs...)
	}
	return all
}

// Get retrieves a transaction by hash.
func (pool *TxPool) Get(hash types.Hash) *types.Transaction {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.lookup.Get(hash)
}

// Remove removes a transaction from the pool (e.g., after inclusion in a block).
// After removal, queued transactions are promoted if their nonces become sequential.
func (pool *TxPool) Remove(hash types.Hash) {
	pool.mu.Lock()
	defer pool.mu.Unlock()

	tx := pool.lookup.Get(hash)
	if tx == nil {
		return
	}
	pool.lookup.Remove(hash)

	from := pool.senderOf(tx)
	wasPending := false

	if list, ok := pool.pending[from]; ok {
		if list.RemoveTx(tx) {
			wasPending = true
		}
		if list.Len() == 0 {
			delete(pool.pending, from)
		}
	}
	if list, ok := pool.queue[from]; ok {
		list.RemoveTx(tx)
		if list.Len() == 0 {
			delete(pool.queue, from)
		}
	}

	// Preserve processability after either inclusion or a local removal.
	if wasPending {
		pool.reconcileScalarPending(from)
	}
}

// Count returns the total number of transactions in the pool.
func (pool *TxPool) Count() int {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	return pool.lookup.Count()
}

// PendingCount returns the number of pending (processable) transactions.
func (pool *TxPool) PendingCount() int {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	count := 0
	for _, list := range pool.pending {
		count += list.Len()
	}
	return count
}

// QueuedCount returns the number of queued (future) transactions.
func (pool *TxPool) QueuedCount() int {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	count := 0
	for _, list := range pool.queue {
		count += list.Len()
	}
	return count
}

// Reset removes all transactions with nonces below the current state nonces.
// An optional head refreshes fee/gas context before Frame revalidation.
// Called after a new block is processed.
func (pool *TxPool) Reset(stateReader StateReader, heads ...*types.Header) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.publicHead = nil
	pool.headGeneration++
	pool.resetLocked(stateReader, heads...)
}

// RefreshForkchoice is shared by sync completion and Engine FCU. A public
// head binds immutable state, fees and fork rules. Refresh them atomically
// once, even if a second FCU requests a payload on the same parent.
func (pool *TxPool) RefreshForkchoice(cfg *config.ChainConfig, reader StateReader, head *types.Header) {
	if head == nil {
		pool.Reset(reader)
		return
	}
	if !cfg.IsPublic8288() {
		pool.SetForkRules(cfg, head.Time)
		pool.Reset(reader, head)
		return
	}
	hash := head.Hash()
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if pool.frameConfig == cfg && pool.publicHead != nil && *pool.publicHead == hash {
		return
	}
	pool.setForkRulesLocked(cfg, head.Time)
	pool.resetLocked(reader, head)
	if hash != (types.Hash{}) && corestate.ReadError(reader) == nil {
		pool.publicHead = &hash
	}
}

func (pool *TxPool) resetLocked(stateReader StateReader, heads ...*types.Header) {
	pool.state = stateReader
	if len(heads) > 0 {
		pool.updateHeadFeesLocked(heads[0])
		if heads[0] != nil && heads[0].Number != nil {
			pool.frameNumber = heads[0].Number.Uint64()
		}
	}
	pool.revalidateFrames8141()
	if !pool.frameConfig.IsLegacyFrameEnabledAt(new(big.Int).SetUint64(pool.frameNumber), pool.frameTime) {
		for _, lists := range []map[types.Address]*txSortedList{pool.pending, pool.queue} {
			for addr, list := range lists {
				for _, tx := range append([]*types.Transaction(nil), list.items...) {
					if _, canonical := tx.Inner().(*types.FrameTx8141); tx.Type() == types.FrameTxType && !canonical {
						list.RemoveTx(tx)
						pool.lookup.Remove(tx.Hash())
					}
				}
				if list.Len() == 0 {
					delete(lists, addr)
				}
			}
		}
	}

	var totalConfirmed, totalDemoted int
	for addr, list := range pool.pending {
		stateNonce := pool.state.GetNonce(addr)
		var toRemove []uint64
		var toQueue []*types.Transaction
		for _, tx := range list.items {
			if keyedFrame8250(tx) {
				continue
			}
			if tx.Nonce() < stateNonce {
				// Confirmed: evict from pool entirely.
				toRemove = append(toRemove, tx.Nonce())
				pool.lookup.Remove(tx.Hash())
			} else if tx.Nonce() > stateNonce {
				// Future nonce (happens after a reorg that lowered stateNonce):
				// demote back to queue so promoteQueue can re-order them correctly.
				toQueue = append(toQueue, tx)
			}
			// tx.Nonce() == stateNonce: correctly at the head of pending, keep it.
		}
		for _, n := range toRemove {
			list.Remove(n)
		}
		totalConfirmed += len(toRemove)
		for _, tx := range toQueue {
			list.RemoveTx(tx)
			pool.addQueue(addr, tx)
		}
		totalDemoted += len(toQueue)
		if list.Len() == 0 {
			delete(pool.pending, addr)
		}
	}

	txpoolLog.Debug("pool_reset",
		"event", "pool_reset",
		"confirmed", totalConfirmed,
		"reorgDemoted", totalDemoted,
		"poolSize", pool.lookup.Count(),
		"pending", len(pool.pending),
		"queued", len(pool.queue),
	)

	// Re-promote queued txs (including those just demoted from pending).
	for addr := range pool.queue {
		pool.promoteQueue(addr)
	}
}

// senderOf extracts the sender address from a transaction.
// If the sender has been cached via SetSender, returns that.
// Otherwise recovers the sender from the ECDSA signature via ecrecover.
func (pool *TxPool) senderOf(tx *types.Transaction) types.Address {
	if from := tx.Sender(); from != nil {
		return *from
	}
	if aatx, ok := tx.Inner().(*types.AATx); ok {
		tx.SetSender(aatx.Sender)
		return aatx.Sender
	}
	// EIP-8141: frame transactions embed the sender address directly.
	if tx.Type() == types.FrameTxType {
		sender := tx.FrameSender()
		tx.SetSender(sender)
		return sender
	}
	// Recover sender from signature using ecrecover.
	sigHash := tx.SigningHash()
	v, r, s := tx.RawSignatureValues()
	if r == nil || s == nil {
		return types.Address{}
	}
	// Build 65-byte signature [R || S || V].
	sig := make([]byte, 65)
	rBytes := r.Bytes()
	sBytes := s.Bytes()
	copy(sig[32-len(rBytes):32], rBytes)
	copy(sig[64-len(sBytes):64], sBytes)
	// Compute recovery ID from V.
	if v != nil {
		vVal := v.Uint64()
		switch tx.Type() {
		case types.LegacyTxType:
			// EIP-155: V = chainID*2 + 35 + recovery_id
			// Pre-EIP-155: V = 27 + recovery_id
			if vVal >= 35 {
				chainID := tx.ChainId()
				if chainID != nil && chainID.Sign() > 0 {
					vVal -= chainID.Uint64()*2 + 35
				}
			} else if vVal >= 27 {
				vVal -= 27
			}
		default:
			// Typed transactions: V is 0 or 1 directly.
		}
		sig[64] = byte(vVal)
	}
	pub, err := crypto.SigToPub(sigHash[:], sig)
	if err != nil {
		return types.Address{}
	}
	addr := crypto.PubkeyToAddress(*pub)
	tx.SetSender(addr)
	return addr
}

// EffectiveGasPrice calculates the effective gas price for a transaction
// given a base fee. For legacy transactions, this is simply GasPrice.
// For EIP-1559 transactions: min(MaxFeePerGas, BaseFee + MaxPriorityFeePerGas).
// If baseFee is nil, returns GasFeeCap (MaxFeePerGas) as the effective price.
func EffectiveGasPrice(tx *types.Transaction, baseFee *big.Int) *big.Int {
	return EffectiveGasPriceAt(tx, baseFee, big.NewInt(1))
}

// EffectiveGasPriceAt uses the total fee budget at the actual blob-fee context.
func EffectiveGasPriceAt(tx *types.Transaction, baseFee, blobFee *big.Int) *big.Int {
	if blobFee == nil {
		blobFee = big.NewInt(1)
	}
	if frame, ok := tx.Inner().(*types.FrameTx8141); ok {
		payment, err := frame.Payment(baseFee, blobFee)
		if err != nil {
			return new(big.Int)
		}
		return payment.GasPrice()
	}
	if baseFee == nil || tx.Type() == types.LegacyTxType || tx.Type() == types.AccessListTxType {
		gp := tx.GasPrice()
		if gp == nil {
			return new(big.Int)
		}
		return new(big.Int).Set(gp)
	}
	// EIP-1559 style: effective = min(feeCap, baseFee + tipCap)
	feeCap := tx.GasFeeCap()
	tipCap := tx.GasTipCap()
	if feeCap == nil {
		return new(big.Int)
	}
	if tipCap == nil {
		tipCap = new(big.Int)
	}
	// baseFee + tipCap
	effectiveTip := new(big.Int).Add(baseFee, tipCap)
	// min(feeCap, baseFee + tipCap)
	if effectiveTip.Cmp(feeCap) > 0 {
		return new(big.Int).Set(feeCap)
	}
	return effectiveTip
}

// PendingSorted returns all pending transactions sorted by effective gas price
// (descending). Higher-priced transactions come first for block building.
func (pool *TxPool) PendingSorted() []*types.Transaction {
	pool.mu.RLock()
	defer pool.mu.RUnlock()

	baseFee := pool.baseFee

	var all []*types.Transaction
	for _, list := range pool.pending {
		all = append(all, list.items...)
	}

	sort.Slice(all, func(i, j int) bool {
		pi := EffectiveGasPriceAt(all[i], baseFee, pool.blobBaseFee)
		pj := EffectiveGasPriceAt(all[j], baseFee, pool.blobBaseFee)
		return pi.Cmp(pj) > 0
	})
	return all
}

// GetBlobsByVersionedHashes returns blob sidecar data for each requested versioned
// hash. For each hash the corresponding entry is non-nil only when a pending blob
// transaction carries that versioned hash and its sidecar is still attached.
// Returns a slice parallel to hashes (nil entry = not found).
func (pool *TxPool) GetBlobsByVersionedHashes(hashes []types.Hash) []*BlobAndProof {
	pool.mu.RLock()
	defer pool.mu.RUnlock()

	// Build an index: versioned_hash -> (commitment, proof, blob).
	type entry struct {
		blob       []byte
		commitment []byte
		proof      []byte
		cellProofs bool
	}
	index := make(map[types.Hash]*entry)

	for _, list := range pool.pending {
		for _, tx := range list.items {
			if len(tx.BlobHashes()) == 0 {
				continue
			}
			sc := tx.BlobSidecar()
			if sc == nil {
				continue
			}
			for i, h := range tx.BlobHashes() {
				if i >= len(sc.Blobs) || i >= len(sc.Commitments) || i >= len(sc.Proofs) {
					break
				}
				index[h] = &entry{
					blob:       sc.Blobs[i],
					commitment: sc.Commitments[i],
					proof:      sc.Proofs[i],
					cellProofs: isCanonicalFrame8141(tx) || sc.Version == 1,
				}
			}
		}
	}
	// Also check the queue.
	for _, list := range pool.queue {
		for _, tx := range list.items {
			if len(tx.BlobHashes()) == 0 {
				continue
			}
			sc := tx.BlobSidecar()
			if sc == nil {
				continue
			}
			for i, h := range tx.BlobHashes() {
				if i >= len(sc.Blobs) || i >= len(sc.Commitments) || i >= len(sc.Proofs) {
					break
				}
				if _, found := index[h]; !found {
					index[h] = &entry{
						blob:       sc.Blobs[i],
						commitment: sc.Commitments[i],
						proof:      sc.Proofs[i],
						cellProofs: isCanonicalFrame8141(tx) || sc.Version == 1,
					}
				}
			}
		}
	}

	result := make([]*BlobAndProof, len(hashes))
	for i, h := range hashes {
		if e, ok := index[h]; ok {
			proof := e.proof
			if e.cellProofs {
				var err error
				proof, err = fullBlobProof(e.blob, e.commitment)
				if err != nil {
					continue
				}
			}
			result[i] = &BlobAndProof{
				Blob:       e.blob,
				Commitment: e.commitment,
				Proof:      proof,
			}
		}
	}
	return result
}

// BlobAndProof is a single blob with its KZG commitment and proof.
type BlobAndProof struct {
	Blob       []byte
	Commitment []byte
	Proof      []byte
}

// evictLowest applies Frame expiry/priority policy and ordinary tail eviction.
// It returns the number of evicted transactions.
func (pool *TxPool) evictLowest(baseFee *big.Int) int {
	type candidate struct {
		tx    *types.Transaction
		from  types.Address
		price *big.Int
		queue bool // whether the tx is in the queue (not pending)
	}

	var candidates []candidate

	// All Frames are candidates, including a scalar Frame preceding ordinary
	// successors. Ordinary transactions retain their scalar-tail/sole-anchor
	// policy. Removing a scalar Frame queues any resulting orphaned suffix.
	for addr, list := range pool.pending {
		var scalarTail *types.Transaction
		for _, tx := range list.items {
			if !keyedFrame8250(tx) {
				scalarTail = tx
			}
			if isCanonicalFrame8141(tx) {
				candidates = append(candidates, candidate{tx: tx, from: addr, price: EffectiveGasPriceAt(tx, baseFee, pool.blobBaseFee)})
			}
		}
		if list.Len() > 1 && scalarTail != nil && !isCanonicalFrame8141(scalarTail) {
			candidates = append(candidates, candidate{tx: scalarTail, from: addr, price: EffectiveGasPriceAt(scalarTail, baseFee, pool.blobBaseFee)})
		}
	}

	// All queued txs are eviction candidates.
	for addr, list := range pool.queue {
		for _, tx := range list.items {
			candidates = append(candidates, candidate{
				tx:    tx,
				from:  addr,
				price: EffectiveGasPriceAt(tx, baseFee, pool.blobBaseFee),
				queue: true,
			})
		}
	}

	if len(candidates) == 0 {
		return 0
	}

	// Sort by price ascending so the cheapest is first.
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		ae, be := frameExpiry(a.tx), frameExpiry(b.tx)
		if ae != be {
			return ae < be
		}
		if order := a.price.Cmp(b.price); order != 0 {
			return order < 0
		}
		ah, bh := a.tx.Hash(), b.tx.Hash()
		return bytes.Compare(ah[:], bh[:]) < 0
	})

	// Evict the cheapest.
	c := candidates[0]
	txpoolLog.Debug("tx_evicted",
		"event", "tx_evicted",
		"hash", c.tx.Hash().Hex(),
		"nonce", c.tx.Nonce(),
		"effectivePrice", c.price.String(),
		"wasQueued", c.queue,
	)
	if isCanonicalFrame8141(c.tx) {
		pool.removeFrameLocked(c.tx.Hash())
	} else if c.queue {
		pool.lookup.Remove(c.tx.Hash())
		if list, ok := pool.queue[c.from]; ok {
			list.RemoveTx(c.tx)
			if list.Len() == 0 {
				delete(pool.queue, c.from)
			}
		}
	} else {
		pool.lookup.Remove(c.tx.Hash())
		// Evicting the tail pending tx: just remove it. The remaining lower-nonce
		// txs form a valid contiguous sequence — no cascade needed.
		if list, ok := pool.pending[c.from]; ok {
			list.RemoveTx(c.tx)
			if list.Len() == 0 {
				delete(pool.pending, c.from)
			}
		}
	}
	if !pool.staging {
		metrics.TxPoolDropped.Inc()
		metrics.TxPoolPending.Set(int64(len(pool.pending)))
		metrics.TxPoolQueued.Set(int64(len(pool.queue)))
	}
	return 1
}

// SetBaseFee updates the pool's base fee and demotes pending transactions
// that can no longer afford the new base fee to the queue.
func (pool *TxPool) SetBaseFee(baseFee *big.Int) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.publicHead = nil

	txpoolLog.Debug("basefee_update",
		"event", "basefee_update",
		"newBaseFee", baseFee.String(),
	)

	pool.baseFee = new(big.Int).Set(baseFee)
	pool.revalidateFrames8141()

	// Demote pending txs whose max fee is below the new base fee.
	var totalDemoted int
	for addr, list := range pool.pending {
		var demote []*types.Transaction
		for _, tx := range list.items {
			feeCap := tx.GasFeeCap()
			if feeCap == nil {
				feeCap = tx.GasPrice()
			}
			if feeCap != nil && feeCap.Cmp(baseFee) < 0 {
				demote = append(demote, tx)
			}
		}
		for _, tx := range demote {
			list.RemoveTx(tx)
			pool.addQueue(addr, tx)
			txpoolLog.Debug("tx_demoted",
				"event", "tx_demoted",
				"hash", tx.Hash().Hex(),
				"nonce", tx.Nonce(),
				"feeCap", tx.GasFeeCap().String(),
				"newBaseFee", baseFee.String(),
			)
		}
		totalDemoted += len(demote)
		if list.Len() == 0 {
			delete(pool.pending, addr)
		}
	}
	if totalDemoted > 0 {
		txpoolLog.Debug("basefee_demoted",
			"event", "basefee_demoted",
			"count", totalDemoted,
			"newBaseFee", baseFee.String(),
		)
	}
}

// IntrinsicGas computes the intrinsic gas for a transaction (excluding access list).
// On Glamsterdam (EIP-2780) the base tx cost dropped from 21000 to 4500; for
// contract creation the cost is base + TxCreateGas. The new-account surcharge is
// NOT included here because the pool cannot inspect destination account existence.
func IntrinsicGas(data []byte, isContractCreation bool, isGlamsterdan bool) uint64 {
	var gas uint64
	if isGlamsterdan {
		gas = 4500
	} else {
		gas = 21000
	}
	if isContractCreation {
		gas += TxCreateGas // 32000 — added to base, not overriding it
	}

	if len(data) > 0 {
		var nz uint64
		for _, b := range data {
			if b != 0 {
				nz++
			}
		}
		z := uint64(len(data)) - nz
		gas += nz * 16 // non-zero byte cost
		gas += z * 4   // zero byte cost
	}
	return gas
}

// AccessListGas computes the gas cost of an EIP-2930 access list (pre-Glamsterdam).
// Each address costs 2400 gas and each storage key costs 1900 gas.
func AccessListGas(al types.AccessList) uint64 {
	if len(al) == 0 {
		return 0
	}
	var gas uint64
	for _, tuple := range al {
		gas += AccessListAddressCost
		gas += uint64(len(tuple.StorageKeys)) * AccessListStorageCost
	}
	return gas
}

// AccessListGasGlamst computes the gas cost of an access list under Glamsterdam.
// Per EIP-8038: address cost 3200, storage key cost 2500.
// Per EIP-7981: also charges TotalCostFloorPerTokenGlamst per data token
// (zero_bytes*1 + nonzero_bytes*4) for each address (20 bytes) and storage key (32 bytes).
func AccessListGasGlamst(al types.AccessList) uint64 {
	if len(al) == 0 {
		return 0
	}
	var gas, tokens uint64
	for _, tuple := range al {
		gas += AccessListAddressCostGlamst
		gas += uint64(len(tuple.StorageKeys)) * AccessListStorageCostGlamst
		// EIP-7981: data token cost for address bytes (20 bytes).
		for _, b := range tuple.Address {
			if b == 0 {
				tokens++
			} else {
				tokens += 4
			}
		}
		// EIP-7981: data token cost for each storage key (32 bytes).
		for _, key := range tuple.StorageKeys {
			for _, b := range key {
				if b == 0 {
					tokens++
				} else {
					tokens += 4
				}
			}
		}
	}
	gas += tokens * TotalCostFloorPerTokenGlamst
	return gas
}

// CalldataFloorGas computes the EIP-7623/EIP-7976 calldata floor gas for a
// transaction. The block processor enforces this floor; txs that fail it are
// silently skipped, so we reject them at pool entry.
//
// Prague/EIP-7623: floor = TxGas(21000) + tokens*10
//
//	tokens = zero_bytes*1 + nonzero_bytes*4
//
// Glamsterdam/EIP-7976: floor = TxBase(4500) + total_bytes*4*16 + accessListFloor
//
//	access list floor counts each address (20B) and key (32B) at token cost.
func CalldataFloorGas(data []byte, isCreate bool, isGlamsterdan bool, al types.AccessList) uint64 {
	const (
		pragueTxBase      = 21000 // pre-Glamsterdam base
		pragueFloorPerTok = 10    // EIP-7623
		glamstTxBase      = 4500  // Glamsterdam base
		glamstFloorPerTok = 16    // EIP-7976 / TotalCostFloorPerTokenGlamst
	)

	if isGlamsterdan {
		// EIP-7976: all bytes are worth 4 tokens each.
		tokens := uint64(len(data)) * 4
		// Access list data tokens (addr + keys, 4 tokens per byte regardless of value).
		for _, tuple := range al {
			tokens += 20 * 4 // address: 20 bytes × 4 tokens
			tokens += uint64(len(tuple.StorageKeys)) * 32 * 4
		}
		floor := glamstTxBase + tokens*glamstFloorPerTok
		return floor
	}

	// EIP-7623 Prague: tokens = zero_bytes + nonzero_bytes*4.
	var tokens uint64
	for _, b := range data {
		if b == 0 {
			tokens++
		} else {
			tokens += 4
		}
	}
	floor := pragueTxBase + tokens*pragueFloorPerTok
	return floor
}

// SetBlobBaseFee updates the pool's blob base fee (EIP-4844). Blob transactions
// with a blob fee cap below this value will be rejected during validation.
func (pool *TxPool) SetBlobBaseFee(blobBaseFee *big.Int) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	pool.publicHead = nil
	pool.blobBaseFee = new(big.Int).Set(blobBaseFee)
	pool.revalidateFrames8141()
}

func (pool *TxPool) amsterdamOrdinary(tx *types.Transaction) bool {
	return pool.frameConfig != nil && pool.frameConfig.IsMerge() && pool.frameConfig.IsAmsterdam(pool.frameTime) && tx.Type() <= types.SetCodeTxType
}
