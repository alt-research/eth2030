package block

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/frameproof"
	"github.com/eth2030/eth2030/core/gas"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	"github.com/eth2030/eth2030/rlp"
	"github.com/eth2030/eth2030/trie"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// EIP-4844 blob gas errors for block building.
var (
	ErrBlobGasLimitExceeded = errors.New("blob gas limit exceeded for block")
	ErrInvalidBlobHash      = errors.New("blob hash has invalid version byte")
)

// TxPoolReader is an interface for reading pending transactions from a pool.
type TxPoolReader interface {
	Pending() []*types.Transaction
}

// BuildBlockAttributes holds the payload attributes for building a new block.
type BuildBlockAttributes struct {
	Timestamp    uint64
	FeeRecipient types.Address
	Random       types.Hash
	Withdrawals  []*types.Withdrawal
	BeaconRoot   *types.Hash
	GasLimit     uint64
	SlotNumber   *uint64

	// InclusionListTxs contains RLP-encoded transactions from inclusion lists
	// that MUST be included in this block (EIP-7547/7805 FOCIL).
	// Candidates are retried when later IL/pool transactions change eligibility.
	InclusionListTxs [][]byte
	// Native IL proof material selected by the authenticated CL/FOCIL adapter.
	// It never turns an unauthenticated list into a mandatory obligation.
	DependencyInclusions []*dependency8288.VerifiedInclusion
}

// BlockBuilder constructs new blocks from pending transactions.
type BlockBuilder struct {
	dependency8288Runner dependency8288.NativeBackend
	pq8288Runner         *pq8288.Runner
	config               *config.ChainConfig
	chain                BlockchainReader
	txPool               TxPoolReader
	state                state.StateDB
}

// NewBlockBuilder creates a new block builder.
// If chain is nil, a standalone builder is created (for backward compatibility).
func NewBlockBuilder(config *config.ChainConfig, chain BlockchainReader, pool TxPoolReader) *BlockBuilder {
	return &BlockBuilder{
		config: config,
		chain:  chain,
		txPool: pool,
	}
}

// sortedTxLists separates and sorts pending transactions into regular and blob
// transaction lists, each ordered by effective gas price descending.
func sortedTxLists(pending []*types.Transaction, baseFee *big.Int) (regular, blobs []*types.Transaction) {
	return sortedTxListsAt(pending, baseFee, big.NewInt(1))
}
func sortedTxListsAt(pending []*types.Transaction, baseFee, blobFee *big.Int) (regular, blobs []*types.Transaction) {
	for _, tx := range pending {
		if len(tx.BlobHashes()) > 0 {
			blobs = append(blobs, tx)
		} else {
			regular = append(regular, tx)
		}
	}
	regular = orderTransactionsAt(regular, baseFee, blobFee)
	blobs = orderTransactionsAt(blobs, baseFee, blobFee)
	return regular, blobs
}

// validateBlobHashes checks that every versioned hash starts with 0x01.
func validateBlobHashes(hashes []types.Hash) error {
	for i, h := range hashes {
		if h[0] != gas.BlobTxHashVersion {
			return fmt.Errorf("%w: hash %d version 0x%02x, want 0x%02x",
				ErrInvalidBlobHash, i, h[0], gas.BlobTxHashVersion)
		}
	}
	return nil
}

// calldataFloorDelta computes the additional gas to charge under EIP-7623
// when the calldata floor exceeds the standard gas used by a transaction.
// Returns 0 when no additional charge is needed.
func calldataFloorDelta(tx *types.Transaction, standardGasUsed uint64) uint64 {
	isCreate := tx.To() == nil
	floor := execution.CalldataFloorGas(tx.Data(), isCreate)
	if floor > standardGasUsed {
		return floor - standardGasUsed
	}
	return 0
}

func logBuilderAAPostExecution(header *types.Header, tx *types.Transaction, txIndex int, usedGas uint64, aaInfo *execution.AAPostExecutionInfo, legacy bool) {
	if aaInfo == nil {
		return
	}
	event := "builder_aa_post_exec"
	if legacy {
		event = "builder_aa_post_exec_legacy"
	}
	slog.Debug(event,
		"event", event,
		"blockNum", header.Number.Uint64(),
		"txIndex", txIndex,
		"txHash", tx.Hash().Hex(),
		"sender", aaInfo.Sender.Hex(),
		"nonceBefore", aaInfo.NonceBefore,
		"nonceAfter", aaInfo.NonceAfter,
		"gasUsed", usedGas,
	)
}

// BuildBlock constructs a new block using payload attributes.
// It selects transactions from the txpool, orders them by effective gas price
// (descending), and applies them until the block gas limit is reached.
// Blob transactions (EIP-4844) are tracked separately with blob gas limits.
// After all transactions are applied, withdrawals are processed (EIP-4895),
// requests are accumulated (EIP-7685), and the state root is computed.
func (b *BlockBuilder) BuildBlock(parent *types.Header, attrs *BuildBlockAttributes) (*types.Block, []*types.Receipt, error) {
	block, result, err := b.BuildBlockWithResult(parent, attrs)
	if err != nil {
		return nil, nil, err
	}
	return block, result.Receipts, nil
}

// BuildBlockWithResult returns the receipts, requests, and BAL from the build.
func (b *BlockBuilder) BuildBlockWithResult(parent *types.Header, attrs *BuildBlockAttributes) (*types.Block, *execution.ProcessResult, error) {
	return b.BuildBlockWithResultContext(context.Background(), parent, attrs)
}

func (b *BlockBuilder) BuildBlockWithResultContext(ctx context.Context, parent *types.Header, attrs *BuildBlockAttributes) (*types.Block, *execution.ProcessResult, error) {
	// Never shorten mandatory inclusion processing or change the legacy path.
	if attrs != nil && len(attrs.InclusionListTxs) == 0 && b.config != nil && b.config.IsPublic8288() && dependency8288.LocalXMSSRunner(b.dependency8288Runner).ScheduledPublic() {
		minimum := time.Second
		if dependency8288.LocalXMSSRunner(b.dependency8288Runner).EconomicPublic() {
			minimum = 250 * time.Millisecond
		}
		return scheduledBuild(ctx, time.Unix(int64(attrs.Timestamp), 0), minimum, func(attempt context.Context, skip bool) (*types.Block, *execution.ProcessResult, error) {
			return b.buildAttempt(attempt, parent, attrs, true, skip)
		})
	}
	return b.buildAttempt(ctx, parent, attrs, false, false)
}

func (b *BlockBuilder) buildAttempt(ctx context.Context, parent *types.Header, attrs *BuildBlockAttributes, scheduled, skip bool) (*types.Block, *execution.ProcessResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if parent == nil || attrs == nil {
		return nil, nil, fmt.Errorf("missing build context")
	}
	ilSources, inclusionErr := b.prepareDependencyInclusions(attrs)
	if inclusionErr != nil {
		return nil, nil, inclusionErr
	}
	getHash := b.getHashFnForParent(parent)
	// Determine gas limit: use attributes if provided, otherwise derive from parent.
	gasLimit := attrs.GasLimit
	if gasLimit == 0 {
		gasLimit = calcGasLimit(parent.GasLimit, parent.GasUsed)
	}

	header := &types.Header{
		ParentHash: parent.Hash(),
		Number:     new(big.Int).Add(parent.Number, big.NewInt(1)),
		GasLimit:   gasLimit,
		Time:       attrs.Timestamp,
		Coinbase:   attrs.FeeRecipient,
		Difficulty: new(big.Int), // always 0 post-merge
		MixDigest:  attrs.Random,
		BaseFee:    gas.CalcBaseFee(parent),
		UncleHash:  EmptyUncleHash,
	}

	if b.config != nil && b.config.IsAmsterdam(attrs.Timestamp) {
		header.SlotNumber = attrs.SlotNumber
		// The low-level constructor defaults an omitted slot to uint64 zero.
		// Engine callers validate and provide the authoritative CL slot.
		if header.SlotNumber == nil {
			slot := uint64(0)
			header.SlotNumber = &slot
		}
	}

	if attrs.BeaconRoot != nil {
		header.ParentBeaconRoot = attrs.BeaconRoot
	}

	// EIP-4844: compute blob gas fields when Cancun is active.
	cancunActive := b.config != nil && b.config.IsCancun(header.Time)
	var blobGasUsed uint64
	var excessBlobGas uint64
	if cancunActive {
		var blobErr error
		excessBlobGas, blobErr = gas.CalcExcessBlobGasForHeader(parent, b.config, header.Time)
		if blobErr != nil {
			return nil, nil, blobErr
		}
		header.ExcessBlobGas = &excessBlobGas
		header.BlobGasUsed = &blobGasUsed // updated later
	}

	// EIP-7706: compute calldata gas fields when Glamsterdan is active.
	glamActive := b.config != nil && b.config.IsGlamsterdan(header.Time)
	// GAP-2.2: track DimStorage gas used at block level; enforced per-tx below.
	var blockDimStorageUsed uint64
	var calldataGasUsed uint64
	if glamActive {
		var pCalldataExcess, pCalldataUsed uint64
		if parent.CalldataExcessGas != nil {
			pCalldataExcess = *parent.CalldataExcessGas
		}
		if parent.CalldataGasUsed != nil {
			pCalldataUsed = *parent.CalldataGasUsed
		}
		calldataExcessGas := gas.CalcCalldataExcessGas(pCalldataExcess, pCalldataUsed, parent.GasLimit)
		header.CalldataExcessGas = &calldataExcessGas
		header.CalldataGasUsed = &calldataGasUsed // updated later
	}

	// Get state at parent block.
	statedb := b.state
	if statedb == nil && b.chain != nil {
		parentBlock := b.chain.GetBlock(parent.Hash())
		if parentBlock == nil {
			// Try genesis.
			if parent.Hash() == b.chain.Genesis().Hash() {
				parentBlock = b.chain.Genesis()
			}
		}
		if parentBlock != nil {
			var err error
			statedb, err = b.chain.StateAtBlock(parentBlock)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	if statedb == nil {
		if b.chain != nil && b.config != nil && b.config.BinaryOverlayTime != nil {
			return nil, nil, fmt.Errorf("binary overlay parent %s: %w", parent.Hash(), ErrUnknownParent)
		}
		// Fallback: create an empty state (useful for testing).
		statedb = state.NewMemoryStateDB()
	}

	statedb, err := execution.PrepareBlockState(b.config, header.Time, statedb)
	if err != nil {
		return nil, nil, err
	}

	buildSnapshot := statedb.Snapshot()
	completed := false
	defer func() {
		if !completed {
			statedb.RevertToSnapshot(buildSnapshot)
		}
	}()
	gp := new(gaspool.GasPool).AddGas(header.GasLimit)

	// Determine if BAL tracking is active for this block.
	balActive := b.config != nil && b.config.IsAmsterdam(header.Time)
	var blockBAL *bal.BlockAccessList
	if balActive {
		blockBAL = bal.NewBlockAccessList()
	}

	// --- Pre-execution system contracts (AccessIndex 0) ---
	var preTracker *bal.AccessTracker
	if balActive {
		preTracker = bal.NewTracker()
	}

	pragueActive := b.config != nil && b.config.IsPrague(header.Time)
	if err := execution.ApplyPreExecutionSystems(b.config, getHash, statedb, header, preTracker, execution.EVMOverrides{Context: ctx, PQ8288Runner: b.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(b.dependency8288Runner)}); err != nil {
		return nil, nil, err
	}

	// Merge pre-execution system contract accesses into the block BAL.
	if balActive {
		preBAL := preTracker.Build(0) // AccessIndex 0 for pre-execution
		for _, entry := range preBAL.Entries {
			blockBAL.AddEntry(entry)
		}
	}

	var (
		txs      []*types.Transaction
		receipts []*types.Receipt
		gasUsed  uint64
	)

	txIndex := 0

	// A single execution loop serves IL and pool candidates. Sender-indexed
	// retries close funding/nonce cascades without duplicating execution paths.
	byteBudget, err := newBuilderRLPBudget(b.config, header, attrs)
	if err != nil {
		return nil, nil, err
	}

	// Collect pending transactions from pool.
	var pendingTxs []*types.Transaction
	if b.txPool != nil {
		pendingTxs = b.txPool.Pending()
	}

	// Check blob availability before ordering executable sender heads.
	// Blob txs are only included when they carry sidecar data (blobs + KZG
	// commitments + proofs). Without a sidecar the CL would see blob versioned
	// hashes in the payload but receive an empty BlobsBundle — causing rejection.
	regularTxs, blobTxs := sortedTxListsAt(pendingTxs, header.BaseFee, gas.BlobBaseFeeForHeader(b.config, header))
	var validBlobTxs []*types.Transaction
	for _, tx := range blobTxs {
		if types.HasFullBlobSidecar(tx) {
			validBlobTxs = append(validBlobTxs, tx)
		}
	}
	allSorted := orderBuilderTransactions(append(regularTxs, validBlobTxs...), header.BaseFee, gas.BlobBaseFeeForHeader(b.config, header))

	if scheduled {
		allSorted = limitPublicCandidates(ctx, dependency8288.LocalXMSSRunner(b.dependency8288Runner), b.txPool, allSorted, header.Time, header.GasLimit, skip)
	}

	// Partition transactions into non-conflicting groups for parallel execution
	// observability (gigagas parallel path, M+ roadmap). The groups are not yet
	// executed in parallel — the partition informs future scheduling decisions.
	if len(allSorted) > 0 && slog.Default().Enabled(ctx, slog.LevelDebug) {
		depGraph := execution.NewDependencyGraph(allSorted, nil)
		txGroups := depGraph.Partition(4) // up to 4 parallel groups
		slog.Debug("tx dependency partition",
			"txs", len(allSorted),
			"groups", len(txGroups),
			"conflicts", depGraph.ConflictCount(),
		)
		_ = txGroups // groups available for future parallel dispatch
	}

	// ReceiptGenerator tracks enhanced receipt metadata (bloom, cumulative gas,
	// receipt trie root) alongside the inline receipt accumulator below.
	recGen := execution.NewReceiptGenerator(execution.DefaultReceiptGeneratorConfig())

	// A burst can persist a full journal between each pair of pool locks.
	// Snapshot only homogeneous public candidates, retaining the real state,
	// per-transaction execution checks and the final live membership check.
	executor := b
	if scheduled && !skip && len(allSorted) > 0 && len(attrs.InclusionListTxs) == 0 && dependency8288.LocalXMSSRunner(b.dependency8288Runner).StreamingPublic() {
		if source, ok := b.txPool.(interface{ PublicExecutionView() (TxPoolReader, func()) }); ok {
			public := true
			for _, tx := range allSorted {
				f, ok := tx.Inner().(*types.FrameTx8141)
				if !ok || !f.IsPublic8288() || !f.HasDependencyFrames8288() {
					public = false
					break
				}
			}
			if public {
				candidate := *b
				view, flush := source.PublicExecutionView()
				defer flush()
				candidate.txPool = view
				executor = &candidate
			}
		}
	}
	queue := newInclusionQueue(attrs.InclusionListTxs, allSorted, b.txPool, b.dependencyInclusionPolicy(header.Time, ilSources))
	for candidate, ok := queue.next(); ok; candidate, ok = queue.next() {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		tx := candidate.tx
		if frame, canonical := tx.Inner().(*types.FrameTx8141); canonical && execution.ValidateFrameContext8141(b.config, header, frame) != nil {
			continue
		}
		// Check if transaction meets base fee requirement.
		if header.BaseFee != nil && tx.GasFeeCap() != nil {
			if tx.GasFeeCap().Cmp(header.BaseFee) < 0 {
				continue
			}
		}

		// Skip if not enough gas left for this tx.
		if !fitsTransaction(b.config, header.Time, gp, tx) || exceedsTxGasCap(b.config, header.Time, tx) {
			continue
		}

		// EIP-4844: validate blob transactions and enforce blob gas limit.
		if len(tx.BlobHashes()) > 0 && cancunActive {
			txBlobGas := tx.BlobGas()
			if txBlobGas > gas.MaxBlobsForBlock(b.config, header.Time)*gas.GasPerBlob-blobGasUsed {
				continue // would exceed block blob gas limit
			}
			// Validate versioned hashes.
			if err := validateBlobHashes(tx.BlobHashes()); err != nil {
				continue
			}
			// Validate blob fee cap against current blob base fee.
			blobBaseFee := gas.BlobBaseFeeForHeader(b.config, header)
			if _, canonical := tx.Inner().(*types.FrameTx8141); !canonical && (tx.BlobGasFeeCap() == nil || tx.BlobGasFeeCap().Cmp(blobBaseFee) < 0) {
				continue
			}
		}

		// Public-pool candidates get the exact candidate state/slot context.
		// Inclusion-list/private transactions use the independent consensus path.
		if policy, ok := executor.txPool.(interface {
			ValidateFrameForBuild(*types.Transaction, state.StateDB, *types.Header) error
			FrameBuildResult(types.Hash, bool)
		}); ok && !candidate.inclusion {
			if _, canonical := tx.Inner().(*types.FrameTx8141); canonical {
				err := policy.ValidateFrameForBuild(tx, statedb, header)
				policy.FrameBuildResult(tx.Hash(), err == nil)
				if err != nil {
					continue
				}
			}
		}
		if tx.HasDependencies8504() {
			preconditionErr := execution.ValidateFramePreconditions8141(b.config, statedb, header, tx.Inner().(*types.FrameTx8141), gp)
			if err := state.ReadError(statedb); err != nil {
				return nil, nil, err
			}
			if preconditionErr != nil {
				queue.block(candidate)
				continue
			}
			if candidate.inclusion && len(tx.DependencyWitnesses8504()) == 0 {
				return nil, nil, fmt.Errorf("IL dependency witness unavailable; omitted EIP-8504 witness composition is unspecified")
			}
			if err := frameproof.VerifyTransaction(tx, b.config.FrameExtensions(header.Time), false); err != nil {
				continue
			}
		}
		// Set tx context so logs are keyed correctly.
		statedb.SetTxContext(tx.Hash(), txIndex)

		// EIP-7928: create per-transaction BAL tracker before execution.
		var (
			preBalances map[types.Address]*big.Int
			preNonces   map[types.Address]uint64
		)
		var tracker *bal.AccessTracker
		if balActive {
			tracker = bal.NewTracker()
			preBalances, preNonces = execution.CapturePreState(b.config, statedb, tx, header.Coinbase)
		}

		// Try to apply the transaction.
		snap := statedb.Snapshot()
		gpBefore := *gp
		receipt, used, err := executor.applyCandidate(ctx, getHash, statedb, header, tx, gp, execution.BalTrackerOrNil(tracker), ilSources)
		if err != nil {
			// Transaction failed: revert and skip it.
			statedb.RevertToSnapshot(snap)
			*gp = gpBefore
			if errors.Is(err, pq8288.ErrUnavailable) || errors.Is(err, dependency8288.ErrUnavailable) {
				return nil, nil, err
			}
			if contextErr := ctx.Err(); contextErr != nil {
				return nil, nil, contextErr
			}
			if readErr := state.ReadError(statedb); readErr != nil {
				return nil, nil, readErr
			}
			queue.block(candidate)
			slog.Debug("builder: skipped tx", "hash", tx.Hash(), "err", err)
			continue
		}

		// A valid IL blob cannot be silently dropped because its data is
		// unavailable, or published with an empty builder blob bundle.
		if len(tx.BlobHashes()) > 0 && !types.HasFullBlobSidecar(tx) {
			statedb.RevertToSnapshot(snap)
			*gp = gpBefore
			if candidate.inclusion {
				return nil, nil, fmt.Errorf("valid IL blob sidecar unavailable")
			}
			continue
		}
		// GAP-2.2: enforce per-block DimStorage gas cap at Glamsterdam+.
		if glamActive && !vm.CheckDimStorageCap(blockDimStorageUsed, receipt.DimStorageGas) {
			statedb.RevertToSnapshot(snap)
			// Restore the exact amount debited from the pool (EIP-7778 uses
			// pre-refund gas for pool accounting, which may differ from used).
			*gp = gpBefore
			continue
		}
		nextBlob := blobGasUsed
		if cancunActive {
			nextBlob += tx.BlobGas()
		}
		fitsBytes, sizeErr := byteBudget.appendWithPools(txs, tx, gp, header.GasLimit, nextBlob)
		if sizeErr != nil {
			return nil, nil, sizeErr
		}
		if !fitsBytes {
			statedb.RevertToSnapshot(snap)
			*gp = gpBefore
			continue
		}
		blockDimStorageUsed += receipt.DimStorageGas
		// EIP-7701: nonce increment must happen for all AA txs regardless of BAL status.
		aaInfo := execution.ApplyAAPostExecution(statedb, tx, receipt, used, nil)
		if balActive {
			logBuilderAAPostExecution(header, tx, txIndex, used, aaInfo, false)
		}

		txs = append(txs, tx)
		receipts = append(receipts, receipt)
		// EIP-7778: Under Glamsterdam, header.GasUsed uses pre-refund gas (BlockGasUsed).
		if (glamActive || balActive) && receipt.BlockGasUsed > 0 {
			gasUsed += receipt.BlockGasUsed
		} else {
			gasUsed += used
		}
		slog.Debug("builder: included tx",
			"event", "builder_tx_gas",
			"blockNum", header.Number.Uint64(),
			"txIndex", txIndex,
			"txHash", tx.Hash().Hex(),
			"gasUsed", used,
			"blockGasUsed", receipt.BlockGasUsed,
			"glamActive", glamActive,
		)

		// Feed the ReceiptGenerator with per-tx outcome for enhanced bloom and
		// receipt-trie-root computation (used for cross-validation).
		outcome := &execution.TxExecutionOutcome{
			GasUsed:          used,
			Failed:           receipt.Status == types.ReceiptStatusFailed,
			Logs:             receipt.Logs,
			ContractAddress:  receipt.ContractAddress,
			BlobGasUsed:      receipt.BlobGasUsed,
			BlobGasPrice:     receipt.BlobGasPrice,
			CalldataGasUsed:  receipt.CalldataGasUsed,
			CalldataGasPrice: receipt.CalldataGasPrice,
			TxHash:           tx.Hash(),
			TxType:           tx.Type(),
		}
		if header.BaseFee != nil && tx.GasFeeCap() != nil {
			outcome.EffectiveGasPrice = new(big.Int).Add(
				header.BaseFee,
				new(big.Int).Sub(tx.GasFeeCap(), header.BaseFee),
			)
			if outcome.EffectiveGasPrice.Cmp(tx.GasFeeCap()) > 0 {
				outcome.EffectiveGasPrice = new(big.Int).Set(tx.GasFeeCap())
			}
		}
		recGen.GenerateReceipt(outcome, uint(txIndex))

		// Track blob gas for EIP-4844 blob transactions.
		if len(tx.BlobHashes()) > 0 && cancunActive {
			blobGasUsed += tx.BlobGas()
		}

		// Record state changes in the BAL.
		if balActive {
			execution.PopulateTracker(tracker, statedb, preBalances, preNonces)
			txBAL := tracker.Build(uint64(txIndex + 1))
			for _, entry := range txBAL.Entries {
				blockBAL.AddEntry(entry)
			}
			candidate.included = true
			queue.wake(statedb, txBAL)
		} else {
			candidate.included = true
			queue.wake(statedb, nil)
		}

		txIndex++
	}

	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	header.GasUsed = types.BlockGasTotal(receipts, b.config != nil && (b.config.IsGlamsterdan(header.Time) || b.config.IsAmsterdam(header.Time)))

	// EIP-4844: set blob gas used in header.
	if cancunActive {
		header.BlobGasUsed = &blobGasUsed
	}

	// EIP-7706: compute and set calldata gas used in header (scalar + 3D vector).
	if glamActive {
		for _, tx := range txs {
			calldataGasUsed += tx.CalldataGas()
		}
		header.CalldataGasUsed = &calldataGasUsed
		// Populate the 3D gas vector for calldata dimension (dim index 2).
		calldataGasLimit := gas.CalcCalldataGasLimit(header.GasLimit)
		calldataExcessGas := uint64(0)
		if header.CalldataExcessGas != nil {
			calldataExcessGas = *header.CalldataExcessGas
		}
		gasLimits := [3]uint64{header.GasLimit, 0, calldataGasLimit}
		gasUsed3D := [3]uint64{header.GasUsed, 0, calldataGasUsed}
		excessGas := [3]uint64{0, 0, calldataExcessGas}
		header.GasLimitVec = &gasLimits
		header.GasUsedVec = &gasUsed3D
		header.ExcessGasVec = &excessGas
	}

	// Finalize ReceiptGenerator: compute the aggregate bloom and receipt trie root.
	// The block hash is not yet known, so use a zero placeholder hash.
	recGen.FinalizeBlock(types.Hash{}, header.Number.Uint64())
	// Use the generator's bloom for cross-validation with types.CreateBloom.
	_ = recGen.BlockBloom()
	_ = recGen.ComputeReceiptTrieRoot()

	// Compute block-level bloom filter from all receipts.
	header.Bloom = types.CreateBloom(receipts)

	// Set CumulativeGasUsed on each receipt (running total, not individual).
	// Receipt RLP encoding includes CumulativeGasUsed, so this must match
	// what ProcessWithBAL produces during re-execution.
	var cumGas uint64
	for _, r := range receipts {
		cumGas += r.GasUsed
		r.CumulativeGasUsed = cumGas
	}

	// Compute transaction and receipt roots.
	header.TxHash = deriveTxsRoot(txs)
	header.ReceiptHash = deriveReceiptsRoot(receipts)

	// Post-Shanghai blocks include an empty withdrawals list when necessary.
	withdrawals := attrs.Withdrawals
	if b.config != nil && b.config.IsShanghai(header.Time) {
		if withdrawals == nil {
			withdrawals = []*types.Withdrawal{}
		}
		hash := deriveWithdrawalsRoot(withdrawals)
		header.WithdrawalsHash = &hash
	}
	body := &types.Body{Transactions: txs, Withdrawals: withdrawals}

	requests, err := execution.FinalizeBlockExecution(b.config, getHash, statedb, header, withdrawals, receipts, blockBAL, execution.EVMOverrides{Context: ctx, PQ8288Runner: b.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(b.dependency8288Runner)})
	if err != nil {
		return nil, nil, err
	}
	if pragueActive {
		hash := types.ComputeRequestsHash(requests)
		header.RequestsHash = &hash
	}
	if err := execution.FinalizeOverlayState(statedb); err != nil {
		return nil, nil, err
	}
	header.Root = statedb.GetRoot()
	if err := state.ReadError(statedb); err != nil {
		return nil, nil, err
	}

	// Set Block Access List hash (EIP-7928) when Amsterdam is active.
	// Sort entries into lexicographic order before hashing (EIP-7928 §ordering).
	if balActive && blockBAL != nil {
		blockBAL.Sort()
		h := blockBAL.Hash()
		header.BlockAccessListHash = &h

		// Score block parallelism for observability.
		analyzer := bal.NewAdvancedConflictAnalyzer(bal.NewBALConflictDetector(bal.StrategySerialize))
		score := analyzer.ScoreParallelism(blockBAL)
		slog.Debug("block parallelism score", "score", score.Score, "clusters", score.ClusterCount)
	}

	if b.config.IsEIP8504(header.Time) {
		witnesses, err := frameproof.Collect(txs)
		if err != nil {
			return nil, nil, err
		}
		body.DependencyWitnesses = witnesses
		hash := types.DependencyWitnessesHash8504(witnesses)
		header.DependencyWitnessesHash = &hash
	}
	block, err := b.finalizePQ8288(ctx, header, body, ilSources)
	if err != nil {
		return nil, nil, err
	}
	if err := validateRLPBlockSize(b.config, block); err != nil {
		return nil, nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	completed = true
	return block, &execution.ProcessResult{Receipts: receipts, Requests: requests, BlockAccessList: blockBAL}, nil
}

func exceedsTxGasCap(cfg *config.ChainConfig, timestamp uint64, tx *types.Transaction) bool {
	return gas.ValidateTransactionGasForFork(cfg, timestamp, tx) != nil
}

// BuildBlockLegacy constructs a new block using the legacy interface (for backward
// compatibility with existing tests). Transactions are provided directly.
func (b *BlockBuilder) BuildBlockLegacy(parent *types.Header, txsByPrice []*types.Transaction, timestamp uint64, coinbase types.Address, extra []byte) (*types.Block, []*types.Receipt, error) {
	getHash := b.getHashFnForParent(parent)
	gasLimit := calcGasLimit(parent.GasLimit, parent.GasUsed)

	header := &types.Header{
		ParentHash: parent.Hash(),
		Number:     new(big.Int).Add(parent.Number, big.NewInt(1)),
		GasLimit:   gasLimit,
		Time:       timestamp,
		Coinbase:   coinbase,
		Difficulty: new(big.Int),
		Extra:      extra,
		BaseFee:    gas.CalcBaseFee(parent),
		UncleHash:  EmptyUncleHash,
	}

	// Use provided state or create empty.
	statedb := b.state
	if statedb == nil {
		statedb = state.NewMemoryStateDB()
	}

	statedb, err := execution.PrepareBlockState(b.config, header.Time, statedb)
	if err != nil {
		return nil, nil, err
	}

	gp := new(gaspool.GasPool).AddGas(header.GasLimit)

	// Determine if BAL tracking is active for this block.
	balActive := b.config != nil && b.config.IsAmsterdam(header.Time)
	var blockBAL *bal.BlockAccessList
	if balActive {
		blockBAL = bal.NewBlockAccessList()
	}

	// --- Pre-execution system contracts (AccessIndex 0) ---
	var preTrackerLegacy *bal.AccessTracker
	if balActive {
		preTrackerLegacy = bal.NewTracker()
	}

	if err := execution.ApplyPreExecutionSystems(b.config, getHash, statedb, header, preTrackerLegacy, execution.EVMOverrides{PQ8288Runner: b.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(b.dependency8288Runner)}); err != nil {
		return nil, nil, err
	}

	// Merge pre-execution system contract accesses into the block BAL.
	if balActive {
		preBAL := preTrackerLegacy.Build(0)
		for _, entry := range preBAL.Entries {
			blockBAL.AddEntry(entry)
		}
	}

	// Check if EIP-4844 is active.
	cancunActive := b.config != nil && b.config.IsCancun(header.Time)
	var blobGasUsed uint64
	if cancunActive {
		excessBlobGas, blobErr := gas.CalcExcessBlobGasForHeader(parent, b.config, header.Time)
		if blobErr != nil {
			return nil, nil, blobErr
		}
		header.ExcessBlobGas = &excessBlobGas
		header.BlobGasUsed = &blobGasUsed
	}

	// EIP-7706: compute calldata gas fields when Glamsterdan is active.
	glamActiveLegacy := b.config != nil && b.config.IsGlamsterdan(header.Time)
	// GAP-2.2: per-block DimStorage gas cap tracking (same cap as BuildBlock).
	var blockDimStorageUsedLegacy uint64
	var calldataGasUsedLegacy uint64
	if glamActiveLegacy {
		var pCalldataExcess, pCalldataUsed uint64
		if parent.CalldataExcessGas != nil {
			pCalldataExcess = *parent.CalldataExcessGas
		}
		if parent.CalldataGasUsed != nil {
			pCalldataUsed = *parent.CalldataGasUsed
		}
		calldataExcessGas := gas.CalcCalldataExcessGas(pCalldataExcess, pCalldataUsed, parent.GasLimit)
		header.CalldataExcessGas = &calldataExcessGas
		header.CalldataGasUsed = &calldataGasUsedLegacy
	}

	var (
		txs      []*types.Transaction
		receipts []*types.Receipt
		gasUsed  uint64
	)

	// Apply the local class preference among executable sender heads.
	allSorted := orderBuilderTransactions(txsByPrice, header.BaseFee, gas.BlobBaseFeeForHeader(b.config, header))

	snapshot := statedb.Snapshot()

	txIndex := 0
	for _, tx := range allSorted {
		// Check if transaction meets base fee requirement.
		if header.BaseFee != nil && tx.GasFeeCap() != nil {
			if tx.GasFeeCap().Cmp(header.BaseFee) < 0 {
				continue
			}
		}

		// Skip if not enough gas left for this tx.
		if !fitsTransaction(b.config, header.Time, gp, tx) || exceedsTxGasCap(b.config, header.Time, tx) {
			continue
		}

		// EIP-4844: enforce blob gas limit.
		if len(tx.BlobHashes()) > 0 && cancunActive {
			txBlobGas := tx.BlobGas()
			if txBlobGas > gas.MaxBlobsForBlock(b.config, header.Time)*gas.GasPerBlob-blobGasUsed {
				continue
			}
			if err := validateBlobHashes(tx.BlobHashes()); err != nil {
				continue
			}
		}

		if tx.HasDependencies8504() {
			if err := frameproof.VerifyTransaction(tx, b.config.FrameExtensions(header.Time), false); err != nil {
				continue
			}
		}
		// Set tx context so logs are keyed correctly.
		statedb.SetTxContext(tx.Hash(), txIndex)

		// EIP-7928: create per-transaction BAL tracker before execution.
		var (
			preBalances map[types.Address]*big.Int
			preNonces   map[types.Address]uint64
		)
		var tracker *bal.AccessTracker
		if balActive {
			tracker = bal.NewTracker()
			preBalances, preNonces = execution.CapturePreState(b.config, statedb, tx, header.Coinbase)
		}

		// Try to apply the transaction.
		snap := statedb.Snapshot()
		gpBefore := *gp
		receipt, used, err := b.applyCandidate(context.Background(), getHash, statedb, header, tx, gp, execution.BalTrackerOrNil(tracker))
		if err != nil {
			// Transaction failed: revert and skip it.
			statedb.RevertToSnapshot(snap)
			if errors.Is(err, pq8288.ErrUnavailable) || errors.Is(err, dependency8288.ErrUnavailable) {
				*gp = gpBefore
				return nil, nil, err
			}
			slog.Debug("builder: skipped tx (legacy)", "hash", tx.Hash(), "err", err)
			continue
		}

		// GAP-2.2: enforce per-block DimStorage gas cap at Glamsterdam+.
		if glamActiveLegacy && !vm.CheckDimStorageCap(blockDimStorageUsedLegacy, receipt.DimStorageGas) {
			statedb.RevertToSnapshot(snap)
			*gp = gpBefore
			continue
		}
		blockDimStorageUsedLegacy += receipt.DimStorageGas
		// EIP-7701: nonce increment must happen for all AA txs regardless of BAL status.
		aaInfo := execution.ApplyAAPostExecution(statedb, tx, receipt, used, nil)
		if balActive {
			logBuilderAAPostExecution(header, tx, txIndex, used, aaInfo, true)
		}

		txs = append(txs, tx)
		receipts = append(receipts, receipt)
		// EIP-7778: Under Glamsterdam, header.GasUsed uses pre-refund gas (BlockGasUsed).
		if glamActiveLegacy && receipt.BlockGasUsed > 0 {
			gasUsed += receipt.BlockGasUsed
		} else {
			gasUsed += used
		}

		// Track blob gas.
		if len(tx.BlobHashes()) > 0 && cancunActive {
			blobGasUsed += tx.BlobGas()
		}

		// Record state changes in the BAL.
		if balActive {
			execution.PopulateTracker(tracker, statedb, preBalances, preNonces)
			txBAL := tracker.Build(uint64(txIndex + 1))
			for _, entry := range txBAL.Entries {
				blockBAL.AddEntry(entry)
			}
		}

		txIndex++
	}

	header.GasUsed = types.BlockGasTotal(receipts, b.config != nil && (b.config.IsGlamsterdan(header.Time) || b.config.IsAmsterdam(header.Time)))
	if cancunActive {
		header.BlobGasUsed = &blobGasUsed
	}

	// EIP-7706: compute and set calldata gas used in header.
	if glamActiveLegacy {
		for _, tx := range txs {
			calldataGasUsedLegacy += tx.CalldataGas()
		}
		header.CalldataGasUsed = &calldataGasUsedLegacy
	}

	// Compute block-level bloom filter from all receipts.
	header.Bloom = types.CreateBloom(receipts)

	// If no transactions were included, revert to the parent state.
	if len(txs) == 0 {
		statedb.RevertToSnapshot(snapshot)
	}

	// Set CumulativeGasUsed on each receipt (running total).
	var cumGasLegacy uint64
	for _, r := range receipts {
		cumGasLegacy += r.GasUsed
		r.CumulativeGasUsed = cumGasLegacy
	}

	// Compute transaction and receipt roots.
	header.TxHash = deriveTxsRoot(txs)
	header.ReceiptHash = deriveReceiptsRoot(receipts)

	requests, err := execution.FinalizeBlockExecution(b.config, getHash, statedb, header, nil, receipts, blockBAL, execution.EVMOverrides{PQ8288Runner: b.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(b.dependency8288Runner)})
	if err != nil {
		return nil, nil, err
	}
	if b.config != nil && b.config.IsPrague(header.Time) {
		hash := types.ComputeRequestsHash(requests)
		header.RequestsHash = &hash
	}
	if err := execution.FinalizeOverlayState(statedb); err != nil {
		return nil, nil, err
	}
	header.Root = statedb.GetRoot()
	if err := state.ReadError(statedb); err != nil {
		return nil, nil, err
	}

	// Set Block Access List hash (EIP-7928) when Amsterdam is active.
	// Sort entries into lexicographic order before hashing (EIP-7928 §ordering).
	if balActive && blockBAL != nil {
		blockBAL.Sort()
		h := blockBAL.Hash()
		header.BlockAccessListHash = &h
	}

	body := &types.Body{
		Transactions: txs,
	}
	// Post-Shanghai blocks must include withdrawals (even if empty).
	shanghaiActive := b.config != nil && b.config.IsShanghai(header.Time)
	if shanghaiActive {
		body.Withdrawals = []*types.Withdrawal{}
		emptyWHash := deriveWithdrawalsRoot(body.Withdrawals)
		header.WithdrawalsHash = &emptyWHash
	}

	if b.config.IsEIP8504(header.Time) {
		witnesses, err := frameproof.Collect(txs)
		if err != nil {
			return nil, nil, err
		}
		body.DependencyWitnesses = witnesses
		hash := types.DependencyWitnessesHash8504(witnesses)
		header.DependencyWitnessesHash = &hash
	}
	block, err := b.finalizePQ8288(context.Background(), header, body)
	if err != nil {
		return nil, nil, err
	}
	if err := validateRLPBlockSize(b.config, block); err != nil {
		return nil, nil, err
	}
	return block, receipts, nil
}

// SetState sets the state database for standalone builder usage (testing).
func (b *BlockBuilder) SetState(statedb state.StateDB) {
	b.state = statedb
}

// getHashFn returns the BLOCKHASH lookup function from the chain, or nil if
// the builder was created without a chain (standalone/test mode).
func (b *BlockBuilder) getHashFn(parent *types.Header) func(uint64) types.Hash {
	if b.chain == nil {
		return nil
	}
	if b.config != nil && b.config.BinaryOverlayTime != nil {
		return AncestorHashFn(parent.Hash(), parent.Number.Uint64(), func(hash types.Hash, _ uint64) *types.Header {
			if block := b.chain.GetBlock(hash); block != nil {
				return block.Header()
			}
			return nil
		})
	}
	return b.chain.GetHashFn()
}

// EffectiveGasPrice returns the effective gas price for a transaction
// considering the base fee (EIP-1559). Exported for use in tests.
func EffectiveGasPrice(tx *types.Transaction, baseFee *big.Int) *big.Int {
	return effectiveGasPrice(tx, baseFee)
}

// ValidateBlobHashes checks that every versioned hash starts with 0x01.
// Exported for use in tests.
func ValidateBlobHashes(hashes []types.Hash) error {
	return validateBlobHashes(hashes)
}

// CalldataFloorDelta computes the additional gas to charge under EIP-7623.
// Exported for use in tests.
func CalldataFloorDelta(tx *types.Transaction, standardGasUsed uint64) uint64 {
	return calldataFloorDelta(tx, standardGasUsed)
}

// SortedTxLists separates and sorts transactions into regular and blob lists.
// Exported for use in tests.
func SortedTxLists(pending []*types.Transaction, baseFee *big.Int) (regular, blobs []*types.Transaction) {
	return sortedTxLists(pending, baseFee)
}

// effectiveGasPrice returns the effective gas price for a transaction
// considering the base fee (EIP-1559).
func effectiveGasPrice(tx *types.Transaction, baseFee *big.Int) *big.Int {
	return effectiveGasPriceAt(tx, baseFee, big.NewInt(1))
}
func effectiveGasPriceAt(tx *types.Transaction, baseFee, blobFee *big.Int) *big.Int {
	if frame, ok := tx.Inner().(*types.FrameTx8141); ok {
		payment, err := frame.Payment(baseFee, blobFee)
		if err != nil {
			return new(big.Int)
		}
		return payment.GasPrice()
	}
	if baseFee == nil || tx.GasFeeCap() == nil || tx.GasTipCap() == nil {
		return tx.GasPrice()
	}
	// effectiveGasPrice = min(gasFeeCap, baseFee + gasTipCap)
	effectiveTip := new(big.Int).Add(baseFee, tx.GasTipCap())
	if effectiveTip.Cmp(tx.GasFeeCap()) > 0 {
		return new(big.Int).Set(tx.GasFeeCap())
	}
	return effectiveTip
}

// calcGasLimit calculates the gas limit for the next block.
// Per EIP-1559, the gas limit can change by at most 1/1024 per block.
func calcGasLimit(parentGasLimit, parentGasUsed uint64) uint64 {
	// Target gas usage is 50% of the limit.
	target := parentGasLimit / 2
	delta := parentGasLimit / 1024

	if parentGasUsed > target {
		// Increase gas limit.
		newLimit := parentGasLimit + delta
		if newLimit > parentGasLimit+delta {
			return parentGasLimit + delta
		}
		return newLimit
	} else if parentGasUsed < target {
		// Decrease gas limit (but not below minimum).
		if delta > parentGasLimit {
			return MinGasLimit
		}
		newLimit := parentGasLimit - delta
		if newLimit < MinGasLimit {
			return MinGasLimit
		}
		return newLimit
	}
	return parentGasLimit
}

// DeriveTxsRoot is the exported version of deriveTxsRoot.
func DeriveTxsRoot(txs []*types.Transaction) types.Hash { return deriveTxsRoot(txs) }

// DeriveReceiptsRoot is the exported version of deriveReceiptsRoot.
func DeriveReceiptsRoot(receipts []*types.Receipt) types.Hash { return deriveReceiptsRoot(receipts) }

// DeriveWithdrawalsRoot is the exported version of deriveWithdrawalsRoot.
func DeriveWithdrawalsRoot(ws []*types.Withdrawal) types.Hash { return deriveWithdrawalsRoot(ws) }

// deriveTxsRoot computes the transactions root using a Merkle Patricia Trie.
// Key: RLP(index), Value: RLP-encoded transaction.
func deriveTxsRoot(txs []*types.Transaction) types.Hash {
	if len(txs) == 0 {
		return types.EmptyRootHash
	}
	t := trie.New()
	for i, tx := range txs {
		key, _ := rlp.EncodeToBytes(uint64(i))
		val, err := tx.EncodeRLP()
		if err != nil {
			continue
		}
		t.Put(key, val)
	}
	return t.Hash()
}

// deriveReceiptsRoot computes the receipts root using a Merkle Patricia Trie.
// Key: RLP(index), Value: RLP-encoded receipt.
func deriveReceiptsRoot(receipts []*types.Receipt) types.Hash {
	if len(receipts) == 0 {
		return types.EmptyRootHash
	}
	t := trie.New()
	for i, receipt := range receipts {
		key, _ := rlp.EncodeToBytes(uint64(i))
		val, err := receipt.EncodeRLP()
		if err != nil {
			continue
		}
		t.Put(key, val)
	}
	return t.Hash()
}

// deriveWithdrawalsRoot computes the withdrawals root using a Merkle Patricia Trie.
func deriveWithdrawalsRoot(ws []*types.Withdrawal) types.Hash {
	if len(ws) == 0 {
		return types.EmptyRootHash
	}
	t := trie.New()
	for i, w := range ws {
		key, _ := rlp.EncodeToBytes(uint64(i))
		// RLP-encode withdrawal as [index, validatorIndex, address, amount].
		val, _ := rlp.EncodeToBytes([]interface{}{w.Index, w.ValidatorIndex, w.Address, w.Amount})
		t.Put(key, val)
	}
	return t.Hash()
}

// CalcGasLimit calculates the gas limit for the next block. Exported for tests.
func CalcGasLimit(parentGasLimit, parentGasUsed uint64) uint64 {
	return calcGasLimit(parentGasLimit, parentGasUsed)
}

// Suppress unused import.
var _ = calldataFloorDelta

func (b *BlockBuilder) getHashFnForParent(parent *types.Header) func(uint64) types.Hash {
	if chain, ok := b.chain.(interface {
		BranchHashFn(*types.Header) func(uint64) types.Hash
	}); ok {
		return chain.BranchHashFn(parent)
	}
	return b.getHashFn(parent)
}

func fitsTransaction(cfg *config.ChainConfig, timestamp uint64, gp *gaspool.GasPool, tx *types.Transaction) bool {
	if frame, ok := tx.Inner().(*types.FrameTx8141); ok {
		budget, err := frame.GasBudget()
		return err == nil && gp.FitsFrame(budget.ExecutionReservation, budget.StateReservation)
	}
	if cfg != nil && cfg.IsMerge() && cfg.IsAmsterdam(timestamp) && tx.Type() <= types.SetCodeTxType {
		return gp.FitsFrame(min(tx.Gas(), vm.AmsterdamMaxExecutionGas), tx.Gas())
	}
	return gp.Gas() >= tx.Gas()
}

// SetPQ8288Runner is startup-only; the node owns and closes its pinned runner.
func (b *BlockBuilder) SetPQ8288Runner(runner *pq8288.Runner) { b.pq8288Runner = runner }
func (b *BlockBuilder) SetDependency8288Runner(runner dependency8288.NativeBackend) {
	b.dependency8288Runner = runner
}

func (b *BlockBuilder) applyCandidate(ctx context.Context, getHash vm.GetHashFunc, db state.StateDB, h *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker, il ...*dependencyInclusionBuild) (*types.Receipt, uint64, error) {
	if !b.config.IsDependency8288(h.Time) {
		return execution.ApplyTransactionWithBALContext(ctx, b.config, getHash, db, h, tx, gp, tracker, b.pq8288Runner)
	}
	var coverage *dependency8288.Verified
	if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() {
		if len(il) > 0 {
			coverage = il[0].forFrame(f)
		}
		provider, ok := b.txPool.(interface {
			Dependency8288Coverage(types.Hash) *dependency8288.Verified
		})
		if coverage == nil && !ok {
			return nil, 0, dependency8288.ErrUnavailable
		}
		if coverage == nil {
			coverage = provider.Dependency8288Coverage(tx.Hash())
		}
		if !coverage.AuthorizesFrame(f) {
			return nil, 0, dependency8288.ErrUnavailable
		}
	}
	return execution.ApplyTransactionWithDependency8288(ctx, b.config, getHash, db, h, tx, gp, tracker, b.pq8288Runner, coverage, dependency8288.LocalXMSSRunner(b.dependency8288Runner))
}

// Execute complete proofs first, then aggregate the final selected set. Private
// identity, intrinsic gas and authorization are invariant; only trie bytes and
// the two dependency commitments change. This avoids guessing future selections.
func (b *BlockBuilder) finalizePQ8288(ctx context.Context, header *types.Header, body *types.Body, il ...*dependencyInclusionBuild) (*types.Block, error) {
	if b.config.IsDependency8288(header.Time) {
		var sources *dependencyInclusionBuild
		if len(il) > 0 {
			sources = il[0]
		}
		var ids []types.Hash
		for _, tx := range body.Transactions {
			if f, ok := tx.Inner().(*types.FrameTx8141); ok && f.HasDependencyFrames8288() {
				if sources.forFrame(f) == nil {
					ids = append(ids, tx.Hash())
				}
			}
		}
		if b.config.IsPublic8288() {
			started := time.Now()
			var inputs []*dependency8288.VerifiedWrapper
			if len(ids) > 0 {
				provider, ok := b.txPool.(interface {
					Public8288Inputs([]types.Hash) ([]*dependency8288.VerifiedWrapper, error)
				})
				if !ok {
					return nil, dependency8288.ErrUnavailable
				}
				var e error
				inputs, e = provider.Public8288Inputs(ids)
				if e != nil {
					return nil, e
				}
			}
			ext := b.config.FrameExtensions(header.Time)
			selected := time.Now()
			proof, e := dependency8288.LocalXMSSRunner(b.dependency8288Runner).AggregatePublic(ctx, body.Transactions, ext, inputs)
			if e != nil {
				return nil, e
			}
			aggregated := time.Now()
			result, e := dependency8288.AttachPayloadProof(types.NewBlock(header, body), proof, ext)
			if e != nil {
				return nil, e
			}
			attached := time.Now()
			if _, e = dependency8288.VerifyBlock(ctx, b.dependency8288Runner, result, ext); e != nil {
				return nil, e
			}
			if len(proof) > 0 {
				finished := time.Now()
				dependency8288.LocalXMSSRunner(b.dependency8288Runner).ObservePublicBuild(body.Transactions, proof, ext)
				slog.Info("P0 builder timing", "number", header.Number, "proof_sha256", fmt.Sprintf("%x", sha256.Sum256(proof)),
					"inputs_us", selected.Sub(started).Microseconds(), "aggregate_us", aggregated.Sub(selected).Microseconds(),
					"attach_us", attached.Sub(aggregated).Microseconds(), "block_verify_us", finished.Sub(attached).Microseconds(),
					"total_us", finished.Sub(started).Microseconds())
			}
			return result, nil
		}
		var children []dependency8288.Artifact
		var direct []dependency8288.Signature
		if sources != nil {
			children = append(children, sources.children...)
		}
		if len(ids) > 0 {
			provider, ok := b.txPool.(interface {
				Dependency8288Inputs([]types.Hash) ([]dependency8288.Artifact, []dependency8288.Signature, error)
			})
			if !ok {
				return nil, dependency8288.ErrUnavailable
			}
			var err error
			var pooled []dependency8288.Artifact
			pooled, direct, err = provider.Dependency8288Inputs(ids)
			if err != nil {
				return nil, err
			}
			children = append(children, pooled...)
		}
		proof, err := dependency8288.AggregateSelected(ctx, b.dependency8288Runner, body.Transactions, b.config.FrameExtensions(header.Time), children, direct)
		if err != nil {
			return nil, err
		}
		block, err := dependency8288.AttachPayloadProof(types.NewBlock(header, body), proof, b.config.FrameExtensions(header.Time))
		if err != nil {
			return nil, err
		}
		if _, err = dependency8288.VerifyBlock(ctx, b.dependency8288Runner, block, b.config.FrameExtensions(header.Time)); err != nil {
			return nil, err
		}
		return block, nil
	}
	if !b.config.IsPQ8288(header.Time) {
		return types.NewBlock(header, body), nil
	}
	transactions, proof, err := pq8288.AggregateTransactions(ctx, b.pq8288Runner, body.Transactions)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !errors.Is(err, pq8288.ErrUnavailable) {
			return nil, err
		}
		// Proving is optional. Retained complete witnesses remain independently valid;
		// no aggregate-only input can silently use this fallback.
		for _, tx := range body.Transactions {
			if f, ok := tx.Inner().(*types.FrameTx8141); ok {
				if p := f.ProofProfile12714(); p != nil {
					for i := range p.Frames {
						if p.IsStripped8288(i) {
							return nil, err
						}
					}
				}
			}
		}
		slog.Warn("PQ8288 prover unavailable; retaining complete inline proofs", "error", err)
		transactions = body.Transactions
		proof = []byte{}
	}
	body.Transactions = transactions
	header.TxHash = deriveTxsRoot(transactions)
	deps, err := pq8288.BlockDependencies(transactions)
	if err != nil {
		return nil, err
	}
	depsHash, err := types.DependenciesHash8288(deps)
	if err != nil {
		return nil, err
	}
	proofHash := types.Hash(gethcrypto.Keccak256Hash(proof))
	header.DependencyProofHash = &proofHash
	header.BlockDepsHash = &depsHash
	block, err := types.NewBlock(header, body).WithDependencyProof8288(proof)
	if err != nil {
		return nil, err
	}
	if _, err := pq8288.VerifyBlock(ctx, b.pq8288Runner, block, true); err != nil {
		return nil, err
	}
	return block, nil
}
