package backend

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gas"
	"github.com/eth2030/eth2030/core/mev"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/engine/forkchoice"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/engine/vhash"
	"github.com/eth2030/eth2030/txpool"
)

// pendingPayload stores a built payload for later retrieval.
type pendingPayload struct {
	cancel   context.CancelFunc
	block    *types.Block
	receipts []*types.Receipt
	result   *execution.ProcessResult
	slot     uint64
	err      error
	done     chan struct{}
}

const defaultMaxPayloads = 32
const blobCacheMaxSize = 256

var errInclusionListStorageUnsupported = errors.New("inclusion list storage not wired in node backend")

// EngineBackend adapts NodeDeps to the engine.Backend interface.
type EngineBackend struct {
	buildContext context.Context
	cancelBuilds context.CancelFunc
	buildTimeout time.Duration
	node         NodeDeps

	mu           sync.Mutex
	payloads     map[payload.PayloadID]*pendingPayload
	payloadOrder []payload.PayloadID
	maxPayloads  int
	builder      *block.BlockBuilder
	buildMu      sync.Mutex

	fcMu             sync.RWMutex
	safeHash         types.Hash
	finalizedHash    types.Hash
	inclusionResults map[types.Hash]bool
	inclusionOrder   []types.Hash

	workMu          sync.Mutex
	closed          bool
	workers         sync.WaitGroup
	fcuMu           sync.Mutex
	bogotaMu        sync.Mutex
	bogotaFinalized uint64
	ilEntropy       io.Reader
	ilEntropyMu     sync.Mutex

	blobCache   map[types.Hash]*payload.BlobAndProofV2
	blobCacheMu sync.RWMutex
}

// txPoolReader wraps txpool.TxPool for the block builder.
type txPoolReader struct {
	pool      *txpool.TxPool
	mevConfig *mev.MEVProtectionConfig
}

func (r *txPoolReader) Pending() []*types.Transaction {
	return r.pool.PendingFlat()
}

// Get supplies an already authenticated local witness wrapper when a canonical
// IL envelope also exists in the pool. Witnesses never alter IL identity.
func (r *txPoolReader) Get(hash types.Hash) *types.Transaction { return r.pool.Get(hash) }

func (r *txPoolReader) ValidateFrameForBuild(tx *types.Transaction, db state.StateDB, header *types.Header) error {
	return r.pool.ValidateFrameForBuild(tx, db, header)
}
func (r *txPoolReader) FrameBuildResult(hash types.Hash, approved bool) {
	r.pool.FrameBuildResult(hash, approved)
}
func (r *txPoolReader) Dependency8288Coverage(id types.Hash) *dependency8288.Verified {
	return r.pool.Dependency8288Coverage(id)
}
func (r *txPoolReader) Dependency8288Inputs(ids []types.Hash) ([]dependency8288.Artifact, []dependency8288.Signature, error) {
	return r.pool.Dependency8288Inputs(ids)
}

// NewEngineBackend creates and starts the engine backend.
func NewEngineBackend(node NodeDeps) *EngineBackend {
	buildContext, cancelBuilds := context.WithCancel(context.Background())
	pool := &txPoolReader{pool: node.TxPool(), mevConfig: node.MEVConfig()}
	builder := block.NewBlockBuilder(node.Blockchain().Config(), node.Blockchain(), pool)
	builder.SetPQ8288Runner(node.Blockchain().PQ8288Runner())
	builder.SetDependency8288Runner(node.Blockchain().Dependency8288Runner())
	maxPayloads := node.Config().CacheEnginePayloads
	if maxPayloads <= 0 {
		maxPayloads = defaultMaxPayloads
	}
	timeout := node.Config().EngineTimeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	} else if timeout > 2*time.Minute {
		timeout = 2 * time.Minute
	}
	b := &EngineBackend{
		buildContext: buildContext, cancelBuilds: cancelBuilds, buildTimeout: timeout,
		node:             node,
		payloads:         make(map[payload.PayloadID]*pendingPayload),
		maxPayloads:      maxPayloads,
		builder:          builder,
		blobCache:        make(map[types.Hash]*payload.BlobAndProofV2),
		inclusionResults: make(map[types.Hash]bool),
		ilEntropy:        rand.Reader,
	}
	return b
}

func (b *EngineBackend) beginWork() error {
	b.workMu.Lock()
	defer b.workMu.Unlock()
	if b.closed {
		return fmt.Errorf("engine backend closed")
	}
	b.workers.Add(1)
	return nil
}
func (b *EngineBackend) launch(fn func()) bool {
	if b.beginWork() != nil {
		return false
	}
	go func() { defer b.workers.Done(); fn() }()
	return true
}
func (b *EngineBackend) Close() {
	b.workMu.Lock()
	b.closed = true
	if b.cancelBuilds != nil {
		b.cancelBuilds()
	}
	b.workMu.Unlock()
	b.workers.Wait()
}

// GetHeadHash returns the current head block hash.
func (b *EngineBackend) GetHeadHash() types.Hash {
	if blk := b.node.Blockchain().CurrentBlock(); blk != nil {
		return blk.Hash()
	}
	return types.Hash{}
}

// GetSafeHash returns the current safe block hash.
func (b *EngineBackend) GetSafeHash() types.Hash {
	if blk := b.node.Blockchain().CurrentSafeBlock(); blk != nil {
		return blk.Hash()
	}
	b.fcMu.RLock()
	defer b.fcMu.RUnlock()
	return b.safeHash
}

// GetFinalizedHash returns the current finalized block hash.
func (b *EngineBackend) GetFinalizedHash() types.Hash {
	bc := b.node.Blockchain()
	if bc == nil {
		slog.Warn("GetFinalizedHash: blockchain is nil")
		return types.Hash{}
	}
	if blk := bc.CurrentFinalBlock(); blk != nil {
		slog.Debug("GetFinalizedHash: returning from CurrentFinalBlock",
			"blockHash", blk.Hash(),
			"blockNum", blk.NumberU64(),
		)
		return blk.Hash()
	}
	b.fcMu.RLock()
	hash := b.finalizedHash
	b.fcMu.RUnlock()
	if hash == (types.Hash{}) {
		slog.Warn("GetFinalizedHash: no finalized block found",
			"currentHead", bc.CurrentBlock().NumberU64(),
		)
	} else {
		slog.Debug("GetFinalizedHash: returning from internal finalizedHash",
			"hash", hash,
		)
	}
	return hash
}

// GetHeadTimestamp returns the timestamp of the current head block.
func (b *EngineBackend) GetHeadTimestamp() uint64 {
	if blk := b.node.Blockchain().CurrentBlock(); blk != nil {
		return blk.Time()
	}
	return 0
}

// GetBlockTimestamp returns the timestamp of the block with the given hash.
func (b *EngineBackend) GetBlockTimestamp(hash types.Hash) uint64 {
	if blk := b.node.Blockchain().GetBlock(hash); blk != nil {
		return blk.Time()
	}
	return 0
}

// IsCancun returns true if the given timestamp falls within the Cancun fork.
func (b *EngineBackend) IsCancun(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsCancun(timestamp)
}

// IsPrague returns true if the given timestamp falls within the Prague fork.
func (b *EngineBackend) IsPrague(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsPrague(timestamp)
}

// IsOsaka reports whether Osaka rules are active at the payload timestamp.
func (b *EngineBackend) IsOsaka(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsOsaka(timestamp)
}

// IsAmsterdam returns true if the given timestamp falls within the Amsterdam fork.
func (b *EngineBackend) IsAmsterdam(timestamp uint64) bool {
	return b.node.Blockchain().Config().IsAmsterdam(timestamp)
}

// ProcessBlock validates and executes a new payload from the consensus layer.
func (b *EngineBackend) ProcessBlock(
	p *payload.ExecutionPayloadV3,
	expectedBlobVersionedHashes []types.Hash,
	parentBeaconBlockRoot types.Hash,
) (payload.PayloadStatusV1, error) {
	if len(expectedBlobVersionedHashes) > 0 {
		if err := vhash.VerifyAllBlobVersionBytes(expectedBlobVersionedHashes); err != nil {
			slog.Warn("engine_newPayload: invalid blob versioned hash version byte", "err", err)
			return payload.PayloadStatusV1{
				Status:          engine.StatusInvalid,
				ValidationError: ptrString(err.Error()),
			}, nil
		}
	}
	return b.processBlockInternal(p, parentBeaconBlockRoot, nil, nil, nil, nil)
}

// ProcessBlockV4 validates and executes a Prague payload with execution requests.
func (b *EngineBackend) ProcessBlockV4(
	p *payload.ExecutionPayloadV3,
	expectedBlobVersionedHashes []types.Hash,
	parentBeaconBlockRoot types.Hash,
	executionRequests [][]byte,
) (payload.PayloadStatusV1, error) {
	if err := types.ValidateExecutionRequestsWire(executionRequests); err != nil {
		return payload.PayloadStatusV1{}, engine.ErrInvalidParams
	}
	rHash := types.ComputeWireRequestsHash(executionRequests)
	return b.processBlockInternal(p, parentBeaconBlockRoot, &rHash, nil, nil, nil)
}

// ProcessBlockV5 validates and executes a new Amsterdam payload with BAL.
func (b *EngineBackend) ProcessBlockV5(
	p *payload.ExecutionPayloadV5,
	expectedBlobVersionedHashes []types.Hash,
	parentBeaconBlockRoot types.Hash,
	executionRequests [][]byte,
) (payload.PayloadStatusV1, error) {
	return b.processBlockV5(p, parentBeaconBlockRoot, executionRequests, nil)
}

func (b *EngineBackend) processBlockV5(
	p *payload.ExecutionPayloadV5,
	parentBeaconBlockRoot types.Hash,
	executionRequests [][]byte,
	stage func(*types.Block) (bool, error),
) (payload.PayloadStatusV1, error) {
	if err := types.ValidateExecutionRequestsWire(executionRequests); err != nil {
		return payload.PayloadStatusV1{}, engine.ErrInvalidParams
	}
	rHash := types.ComputeWireRequestsHash(executionRequests)
	balHash, err := payload.DecodeBlockAccessList(p.BlockAccessList)
	if err != nil {
		message := err.Error()
		return payload.PayloadStatusV1{Status: engine.StatusInvalid, ValidationError: &message}, nil
	}
	var slotNumber *uint64
	if p.SlotNumber != "" {
		slot, err := strconv.ParseUint(strings.TrimPrefix(p.SlotNumber, "0x"), 16, 64)
		if !strings.HasPrefix(p.SlotNumber, "0x") || err != nil || fmt.Sprintf("0x%x", slot) != strings.ToLower(p.SlotNumber) {
			return payload.PayloadStatusV1{}, engine.ErrInvalidParams
		}
		slotNumber = &slot
	}
	return b.processBlockInternal(&p.ExecutionPayloadV3, parentBeaconBlockRoot, &rHash, &balHash, slotNumber, stage)
}

func (b *EngineBackend) processBlockInternal(
	p *payload.ExecutionPayloadV3,
	parentBeaconBlockRoot types.Hash,
	requestsHash *types.Hash,
	balHash *types.Hash,
	slotNumber *uint64,
	stage func(*types.Block) (bool, error),
) (payload.PayloadStatusV1, error) {
	if err := b.beginWork(); err != nil {
		return payload.PayloadStatusV1{}, err
	}
	defer b.workers.Done()
	bc := b.node.Blockchain()
	if p == nil {
		return payload.PayloadStatusV1{}, engine.ErrInvalidParams
	}
	tracePublic := bc.Config().IsPublic8288()
	var started, inserting, inserted time.Time
	if tracePublic {
		started = time.Now()
	}
	if err := bc.CheckStorage(); err != nil {
		return payload.PayloadStatusV1{}, err
	}

	slog.Debug("engine_newPayload",
		"blockNumber", p.BlockNumber,
		"blockHash", p.BlockHash,
		"parentHash", p.ParentHash,
		"timestamp", p.Timestamp,
		"txCount", len(p.Transactions),
	)

	// Decode transactions from raw bytes.
	var txs []*types.Transaction
	for _, raw := range p.Transactions {
		tx, err := types.DecodeBlockTransaction(raw)
		if err != nil {
			return payload.PayloadStatusV1{
				Status:          engine.StatusInvalid,
				ValidationError: ptrString(err.Error()),
			}, nil
		}
		b.node.Blockchain().Config().BindProofTransaction(tx, p.Timestamp)
		txs = append(txs, tx)
	}

	// Decode withdrawals.
	var withdrawals []*types.Withdrawal
	if p.Withdrawals != nil {
		withdrawals = make([]*types.Withdrawal, 0, len(p.Withdrawals))
		for _, w := range p.Withdrawals {
			withdrawals = append(withdrawals, &types.Withdrawal{
				Index:          w.Index,
				ValidatorIndex: w.ValidatorIndex,
				Address:        w.Address,
				Amount:         w.Amount,
			})
		}
	}

	// Reconstruct the header.
	blobGasUsed := p.BlobGasUsed
	excessBlobGas := p.ExcessBlobGas
	header := &types.Header{
		ParentHash:  p.ParentHash,
		UncleHash:   types.EmptyUncleHash,
		Coinbase:    p.FeeRecipient,
		Root:        p.StateRoot,
		ReceiptHash: p.ReceiptsRoot,
		Bloom:       p.LogsBloom,
		Difficulty:  new(big.Int),
		Number:      new(big.Int).SetUint64(p.BlockNumber),
		GasLimit:    p.GasLimit,
		GasUsed:     p.GasUsed,
		Time:        p.Timestamp,
		Extra:       p.ExtraData,
		BaseFee:     p.BaseFeePerGas,
		MixDigest:   p.PrevRandao,
		TxHash:      block.DeriveTxsRoot(txs),
	}

	// EIP-4788: set ParentBeaconRoot when provided (Cancun+).
	if bc.Config().IsCancun(p.Timestamp) {
		header.BlobGasUsed = &blobGasUsed
		header.ExcessBlobGas = &excessBlobGas
		header.ParentBeaconRoot = &parentBeaconBlockRoot
	}

	// EIP-4895: compute WithdrawalsHash.
	if p.Withdrawals != nil {
		ws := withdrawals
		if ws == nil {
			ws = []*types.Withdrawal{}
		}
		wHash := block.DeriveWithdrawalsRoot(ws)
		header.WithdrawalsHash = &wHash
	}

	// EIP-7685: set RequestsHash for Prague blocks.
	if requestsHash != nil {
		header.RequestsHash = requestsHash
	}

	// EIP-7706: reconstruct CalldataExcessGas/CalldataGasUsed.
	if bc.Config().IsGlamsterdan(p.Timestamp) {
		parentBlock := bc.GetBlock(p.ParentHash)
		if parentBlock == nil && types.EIP7706HashFields {
			return payload.PayloadStatusV1{Status: engine.StatusSyncing}, nil
		}
		if parentBlock != nil {
			ph := parentBlock.Header()
			var pCalldataExcess, pCalldataUsed uint64
			if ph.CalldataExcessGas != nil {
				pCalldataExcess = *ph.CalldataExcessGas
			}
			if ph.CalldataGasUsed != nil {
				pCalldataUsed = *ph.CalldataGasUsed
			}
			calldataExcessGas := gas.CalcCalldataExcessGas(pCalldataExcess, pCalldataUsed, ph.GasLimit)
			header.CalldataExcessGas = &calldataExcessGas
			var calldataGasUsed uint64
			for _, tx := range txs {
				calldataGasUsed += tx.CalldataGas()
			}
			header.CalldataGasUsed = &calldataGasUsed
		}
	}

	header.BlockAccessListHash = balHash
	header.SlotNumber = slotNumber
	if p.DependencyWitnesses != nil {
		hash := types.DependencyWitnessesHash8504(p.DependencyWitnesses)
		header.DependencyWitnessesHash = &hash
	}
	block := types.NewBlock(header, &types.Body{Transactions: txs, Withdrawals: withdrawals, DependencyWitnesses: p.DependencyWitnesses})

	var err error
	if bc.Config().IsDependency8288(p.Timestamp) {
		block, err = dependency8288.AttachPayloadProof(block, p.DependencyProof, bc.Config().FrameExtensions(p.Timestamp))
	} else {
		block, err = pq8288.AttachPayloadProof(block, p.DependencyProof, bc.Config().IsPQ8288(p.Timestamp))
	}
	if err != nil {
		if errors.Is(err, dependency8288.ErrUnavailable) {
			return payload.PayloadStatusV1{Status: engine.StatusSyncing}, nil
		}
		message := err.Error()
		return payload.PayloadStatusV1{Status: engine.StatusInvalid, ValidationError: &message}, nil
	}
	if block.Hash() != p.BlockHash {
		message := "payload block hash does not match reconstructed header"
		return payload.PayloadStatusV1{Status: engine.StatusInvalid, ValidationError: &message}, nil
	}

	// Check if parent is known.
	slog.Debug("engine_newPayload: step2 checking parent",
		"blockNumber", p.BlockNumber,
		"parentHash", p.ParentHash,
	)
	if !bc.HasValidatedBlock(p.ParentHash) {
		slog.Debug("engine_newPayload: parent unknown, returning SYNCING",
			"parentHash", p.ParentHash,
		)
		return payload.PayloadStatusV1{Status: engine.StatusSyncing}, nil
	}

	if stage != nil && !bc.HasValidatedBlock(block.Hash()) && p.ParentHash != b.GetHeadHash() {
		deferred, err := stage(block)
		if err != nil {
			return payload.PayloadStatusV1{}, err
		}
		if deferred {
			return payload.PayloadStatusV1{Status: engine.StatusAccepted}, nil
		}
	}

	// Insert the block.
	slog.Debug("engine_newPayload: step3 calling InsertBlock",
		"blockNumber", p.BlockNumber,
		"blockHash", p.BlockHash,
	)
	if tracePublic {
		inserting = time.Now()
	}
	if err := bc.InsertSyncedBlock(block); err != nil {
		if errors.Is(err, chain.ErrStateNotFound) || errors.Is(err, pq8288.ErrUnavailable) || errors.Is(err, dependency8288.ErrUnavailable) {
			return payload.PayloadStatusV1{Status: engine.StatusSyncing}, nil
		}
		if errors.Is(err, chain.ErrStorageFailure) {
			return payload.PayloadStatusV1{}, err
		}
		slog.Warn("engine_newPayload: insert failed", "err", err)
		latestValid := p.ParentHash
		message := err.Error()
		return payload.PayloadStatusV1{
			Status:          engine.StatusInvalid,
			LatestValidHash: &latestValid,
			ValidationError: &message,
		}, nil
	}

	if tracePublic {
		inserted = time.Now()
	}

	// Cache blobs for engine_getBlobsV2.
	b.cacheBlobsFromBlock(block)

	// Register in forkchoice state manager.
	b.registerBlockInFCState(p)

	blockHash := block.Hash()
	if tracePublic {
		slog.Info("engine_newPayload: accepted", "blockNumber", p.BlockNumber, "blockHash", blockHash,
			"reconstruct_us", inserting.Sub(started).Microseconds(),
			"insert_us", inserted.Sub(inserting).Microseconds(),
			"register_us", time.Since(inserted).Microseconds())
	} else {
		slog.Info("engine_newPayload: accepted", "blockNumber", p.BlockNumber, "blockHash", blockHash)
	}
	return payload.PayloadStatusV1{
		Status:          engine.StatusValid,
		LatestValidHash: &blockHash,
	}, nil
}

// registerBlockInFCState adds the block to forkchoice state manager.
func (b *EngineBackend) registerBlockInFCState(p *payload.ExecutionPayloadV3) {
	if mgr := b.node.FCStateManager(); mgr != nil {
		bi := &forkchoice.BlockInfo{
			Hash:       p.BlockHash,
			ParentHash: p.ParentHash,
			Number:     p.BlockNumber,
			Slot:       p.BlockNumber,
		}
		mgr.AddBlock(bi)
	}
}

// cacheBlobsFromBlock caches blobs from a block for later retrieval.
// Limits cache size to blobCacheMaxSize to prevent unbounded memory growth.
func (b *EngineBackend) cacheBlobsFromBlock(blk *types.Block) {
	if blk == nil {
		return
	}
	txs := blk.Transactions()
	if len(txs) == 0 {
		return
	}

	b.blobCacheMu.Lock()
	defer b.blobCacheMu.Unlock()

	// Count new blobs to be added.
	newBlobs := 0
	for _, tx := range txs {
		sidecar := tx.BlobSidecar()
		_, frame := tx.Inner().(*types.FrameTx8141)
		if sidecar != nil && (sidecar.Version == 1 || frame) {
			newBlobs += len(tx.BlobHashes())
		}
	}

	// If cache would exceed limit, evict oldest entries (simple FIFO via random eviction).
	if len(b.blobCache)+newBlobs > blobCacheMaxSize {
		evictCount := (len(b.blobCache) + newBlobs) - blobCacheMaxSize/2
		if evictCount > 0 {
			for hash := range b.blobCache {
				delete(b.blobCache, hash)
				evictCount--
				if evictCount <= 0 {
					break
				}
			}
			slog.Debug("cacheBlobsFromBlock: evicted old entries",
				"remaining", len(b.blobCache),
				"newBlobs", newBlobs,
			)
		}
	}

	for _, tx := range txs {
		sidecar := tx.BlobSidecar()
		_, frame := tx.Inner().(*types.FrameTx8141)
		if sidecar == nil || (sidecar.Version != 1 && !frame) {
			continue
		}
		blobHashes := tx.BlobHashes()
		for i, hash := range blobHashes {
			if i < len(sidecar.Blobs) && len(sidecar.Blobs[i]) > 0 {
				if len(sidecar.Proofs) < (i+1)*128 {
					continue
				}
				b.blobCache[hash] = copyBlobCellProofs(sidecar.Blobs[i], sidecar.Proofs[i*128:(i+1)*128])
			}
		}
	}
}

// GetInclusionList generates an inclusion list from the mempool.
// Implements InclusionListBackend for EIP-7805 (FOCIL).
// Selects up to 8 KiB of EIP-2718 transaction bytes, excluding block/SSZ
// framing and external pooled witnesses (EIP-7805 PR #12702).
func (b *EngineBackend) GetInclusionList() *types.InclusionList {
	pool := b.node.TxPool()
	if pool == nil {
		return &types.InclusionList{Transactions: [][]byte{}}
	}

	var seed [32]byte
	b.ilEntropyMu.Lock()
	entropy := b.ilEntropy
	if entropy == nil {
		entropy = rand.Reader
	}
	_, err := io.ReadFull(entropy, seed[:])
	b.ilEntropyMu.Unlock()
	if err != nil {
		slog.Error("cannot select a diverse local inclusion list", "error", err)
		return &types.InclusionList{Transactions: [][]byte{}}
	}
	selected, totalSize := eips.SelectDiverseTransactionsForInclusionList(pool.PendingFlat(), eips.MaxBytesPerInclusionList, seed)

	slog.Debug("getInclusionList", "tx_count", len(selected), "total_bytes", totalSize)

	return &types.InclusionList{Transactions: selected}
}

// ProcessInclusionList validates and stores an inclusion list.
// Implements InclusionListBackend for EIP-7805 (FOCIL).
func (b *EngineBackend) ProcessInclusionList(il *types.InclusionList) error {
	// Basic validation: non-empty transactions.
	if len(il.Transactions) == 0 {
		return nil
	}

	// Log the received inclusion list.
	slog.Debug("processInclusionList", "slot", il.Slot, "validator_index", il.ValidatorIndex, "tx_count", len(il.Transactions))

	// The node backend does not yet wire incoming inclusion lists into a real
	// store or block-building path, so reject them instead of falsely
	// acknowledging successful processing.
	return errInclusionListStorageUnsupported
}

func ptrString(s string) *string { return &s }

func (r *txPoolReader) Public8288Inputs(ids []types.Hash) ([]*dependency8288.VerifiedWrapper, error) {
	return r.pool.Public8288Inputs(ids)
}

func (r *txPoolReader) Public8288TimedInputs(ids []types.Hash) ([]*dependency8288.VerifiedWrapper, map[types.Hash]time.Duration, error) {
	return r.pool.Public8288TimedInputs(ids)
}

// Only validation and witness coverage are served by this candidate-local
// view. Pending, inclusion lists and final lookup keep using the live pool.
type publicExecutionReader struct {
	*txPoolReader
	view   *txpool.TxPool
	record func(types.Hash, bool)
}

func (r *txPoolReader) PublicExecutionView() (block.TxPoolReader, func()) {
	view, record, flush := r.pool.PublicBuildView()
	return &publicExecutionReader{r, view, record}, flush
}
func (r *publicExecutionReader) ValidateFrameForBuild(tx *types.Transaction, db state.StateDB, h *types.Header) error {
	return r.view.ValidateFrameForBuild(tx, db, h)
}
func (r *publicExecutionReader) FrameBuildResult(hash types.Hash, approved bool) {
	r.record(hash, approved)
}
func (r *publicExecutionReader) Dependency8288Coverage(id types.Hash) *dependency8288.Verified {
	return r.view.Dependency8288Coverage(id)
}
