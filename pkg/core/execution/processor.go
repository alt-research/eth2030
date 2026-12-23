package execution

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/eth2030/eth2030/bal"
	corconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/frameproof"
	"github.com/eth2030/eth2030/core/gas"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	"github.com/eth2030/eth2030/log"
	"github.com/eth2030/eth2030/metrics"
	"github.com/eth2030/eth2030/rlp"
	"github.com/eth2030/eth2030/trie"
)

var execLog = log.Default().Module("eth/execution")

// balTrackerOrNil converts a typed *bal.AccessTracker to the vm.BALTracker
// interface. When t is nil it returns a true nil interface, preventing the
// classic Go typed-nil-interface pitfall that would make a nil check pass
// while the underlying pointer is nil.
func balTrackerOrNil(t *bal.AccessTracker) vm.BALTracker {
	if t == nil {
		return nil
	}
	return t
}

type AAPostExecutionInfo struct {
	Sender      types.Address
	NonceBefore uint64
	NonceAfter  uint64
}

func txSenderHex(tx *types.Transaction) string {
	if sender := tx.Sender(); sender != nil {
		return sender.Hex()
	}
	return ""
}

// ApplyAAPostExecution mirrors the successful AA post-execution state mutation
// used during block replay so block building and verification compute the same root.
// Per EIP-7701, the SCA validates its own nonce during the validation phase.
// After successful execution, the protocol increments the nonce (same as legacy txs).
func ApplyAAPostExecution(statedb state.StateDB, tx *types.Transaction, receipt *types.Receipt, usedGas uint64, paymasterValidator eips.PaymasterValidator) *AAPostExecutionInfo {
	if tx.Type() != types.AATxType || receipt.Status != types.ReceiptStatusSuccessful {
		return nil
	}
	aatx, ok := tx.Inner().(*types.AATx)
	if !ok {
		return nil
	}
	nonceBefore := statedb.GetNonce(aatx.Sender)
	// Increment nonce after successful AA transaction execution.
	// The SCA validates nonce during validation phase, but the protocol
	// increments it post-execution (same semantics as legacy transactions).
	statedb.SetNonce(aatx.Sender, nonceBefore+1)
	info := &AAPostExecutionInfo{
		Sender:      aatx.Sender,
		NonceBefore: nonceBefore,
		NonceAfter:  statedb.GetNonce(aatx.Sender),
	}
	if paymasterValidator != nil {
		uo := buildAAUserOp(aatx)
		_ = paymasterValidator.PostOp(uo, nil, usedGas, statedb)
	}
	return info
}

// logAccountStateChanges logs balance and nonce changes for key accounts involved in a transaction.
// This is used for debugging state root mismatches and consensus issues.
func logAccountStateChanges(statedb state.StateDB, tx *types.Transaction, preBalances map[types.Address]*big.Int, preNonces map[types.Address]uint64, blockNum uint64, txIndex int) {
	if len(preBalances) == 0 && len(preNonces) == 0 {
		return
	}
	for addr, preBal := range preBalances {
		postBal := statedb.GetBalance(addr)
		preNonce := preNonces[addr]
		postNonce := statedb.GetNonce(addr)
		if preBal.Cmp(postBal) != 0 || preNonce != postNonce {
			execLog.Debug("tx_account_state_change",
				"event", "tx_account_state_change",
				"blockNum", blockNum,
				"txIndex", txIndex,
				"txHash", tx.Hash().Hex(),
				"address", addr.Hex(),
				"preBalance", preBal.String(),
				"postBalance", postBal.String(),
				"balanceDelta", new(big.Int).Sub(postBal, preBal).String(),
				"preNonce", preNonce,
				"postNonce", postNonce,
				"nonceDelta", int64(postNonce)-int64(preNonce),
			)
		}
	}
}

const (
	// TxGas is the base gas cost of a transaction (21000).
	TxGas uint64 = 21000
	// TxDataZeroGas is the gas cost per zero byte of transaction data.
	TxDataZeroGas uint64 = 4
	// TxDataNonZeroGas is the gas cost per non-zero byte of transaction data.
	TxDataNonZeroGas uint64 = 16
	// TxCreateGas is the extra gas for contract creation transactions.
	TxCreateGas uint64 = 32000

	// EIP-7702: per-authorization base gas cost charged for every entry
	// in the authorization list, regardless of whether the target account
	// is empty or not.
	PerAuthBaseCost uint64 = 12500

	// EIP-7702: additional gas charged per authorization entry that targets
	// an account that does not yet exist in the state trie (empty account).
	PerEmptyAccountCost uint64 = 25000
)

var (
	ErrNonceTooLow         = errors.New("nonce too low")
	ErrNonceTooHigh        = errors.New("nonce too high")
	ErrInsufficientBalance = errors.New("insufficient balance for transfer")
	ErrGasLimitExceeded    = errors.New("gas limit exceeded")
	ErrIntrinsicGasTooLow  = errors.New("intrinsic gas too low")
	ErrContractCreation    = errors.New("contract creation failed")
	ErrContractCall        = errors.New("contract call failed")
	// ErrBALFeasibilityViolated is returned when a block generates too many BAL
	// items relative to gas consumed (EIP-7928 §early-rejection, every 8 txs).
	ErrBALFeasibilityViolated = errors.New("BAL feasibility check failed: items × ITEM_COST > gasUsed")
)

// StateProcessor processes blocks by applying transactions sequentially.
type StateProcessor struct {
	dependency8288Runner dependency8288.NativeBackend
	pq8288Runner         *pq8288.Runner
	ctx                  context.Context
	config               *corconfig.ChainConfig
	getHash              vm.GetHashFunc
	slasher              corconfig.PaymasterSlasher // optional: slashes paymasters on bad settlement (AA-1.3)
	paymasterValidator   eips.PaymasterValidator    // optional: validates AA paymaster willingness (EIP-7701)
}

// NewStateProcessor creates a new state processor.
func NewStateProcessor(config *corconfig.ChainConfig) *StateProcessor {
	return &StateProcessor{config: config}
}

// WithPQ8288Runner binds the source-pinned bounded native worker at node startup.
// Nil remains fail-closed whenever a nonempty aggregate must be verified.
func (p *StateProcessor) WithPQ8288Runner(runner *pq8288.Runner) StateProcessor {
	clone := *p
	clone.pq8288Runner = runner
	return clone
}

func (p *StateProcessor) WithDependency8288Runner(runner dependency8288.NativeBackend) StateProcessor {
	clone := *p
	clone.dependency8288Runner = runner
	return clone
}

// WithContext owns cancellation only for this processor copy, such as historical replay.
func (p *StateProcessor) WithContext(ctx context.Context) StateProcessor {
	clone := *p
	clone.ctx = ctx
	return clone
}

func (p *StateProcessor) contextError() error {
	if p.ctx != nil {
		return p.ctx.Err()
	}
	return nil
}

// SetGetHash sets the block hash lookup function for the BLOCKHASH opcode.
func (p *StateProcessor) SetGetHash(fn vm.GetHashFunc) {
	p.getHash = fn
}

// WithGetHash sets the ancestry of an execution without mutating the shared processor.
func (p *StateProcessor) WithGetHash(fn vm.GetHashFunc) StateProcessor {
	processor := *p
	processor.getHash = fn
	return processor
}

// SetSlasher wires a corconfig.PaymasterSlasher into the processor. When set, the
// processor will call SlashOnBadSettlement whenever a frame tx paymaster
// fails to cover gas after execution (AA-1.3).
func (p *StateProcessor) SetSlasher(s corconfig.PaymasterSlasher) {
	p.slasher = s
}

// SetPaymasterValidator wires an eips.PaymasterValidator into the processor.
// When set, PostOp is called on the validator after each successful AA tx (EIP-7701).
func (p *StateProcessor) SetPaymasterValidator(v eips.PaymasterValidator) {
	p.paymasterValidator = v
}

// PrepareBlockState activates the experimental overlay and runs conversion
// before system calls and user transactions.
func PrepareBlockState(config *corconfig.ChainConfig, time uint64, current state.StateDB) (state.StateDB, error) {
	if config == nil || config.BinaryOverlayTime == nil || time < *config.BinaryOverlayTime {
		return current, nil
	}
	if config.BinaryConversionTime != nil && (*config.BinaryConversionTime < *config.BinaryOverlayTime || config.BinaryConversionStride <= 0) {
		return nil, state.ErrBinaryConversionStride
	}
	overlay, ok := current.(*state.BinaryOverlayState)
	if ok {
		overlay = overlay.Dup().(*state.BinaryOverlayState)
	} else {
		memory, ok := current.(*state.MemoryStateDB)
		if !ok {
			return nil, state.ErrBinaryOverlayState
		}
		var err error
		overlay, err = state.NewBinaryOverlayState(memory)
		if err != nil {
			return nil, err
		}
	}
	if config.BinaryConversionTime != nil && time >= *config.BinaryConversionTime {
		if err := overlay.Convert(config.BinaryConversionStride); err != nil {
			return nil, err
		}
	}
	return overlay, nil
}

// FinalizeOverlayState folds EVM writes into the binary root for this block.
func FinalizeOverlayState(current state.StateDB) error {
	if overlay, ok := current.(*state.BinaryOverlayState); ok {
		_, err := overlay.Commit()
		return err
	}
	return nil
}

// Process executes all transactions in a block sequentially and returns the receipts.
func (p *StateProcessor) Process(block *types.Block, statedb state.StateDB) ([]*types.Receipt, error) {
	result, err := p.ProcessWithBAL(block, statedb)
	if err != nil {
		return nil, err
	}
	return result.Receipts, nil
}

// ProcessWithBAL executes all transactions in a block and returns the receipts
// along with the computed Block Access List (EIP-7928). The BAL is populated
// only when the Amsterdam fork is active; otherwise it is nil.
func (p *StateProcessor) ProcessWithBAL(block *types.Block, statedb state.StateDB) (*ProcessResult, error) {
	return p.processWithBAL(block, statedb, true)
}

// ProcessTransactionsWithBAL reconstructs EIP-7805's state immediately after
// the last transaction, including pre-execution systems. It excludes EIP-4895
// withdrawals and post-execution request calls. Its BAL is a prefix, not a
// whole-block commitment, and Requests is unset. Use only with a validated block.
func (p *StateProcessor) ProcessTransactionsWithBAL(block *types.Block, statedb state.StateDB) (*ProcessResult, error) {
	return p.processWithBAL(block, statedb, false)
}

func (p *StateProcessor) processWithBAL(block *types.Block, statedb state.StateDB, finalize bool) (*ProcessResult, error) {
	if p.ctx != nil {
		state.SetReadContext(statedb, p.ctx)
	}
	if err := p.contextError(); err != nil {
		return nil, err
	}
	var (
		receipts []*types.Receipt
		gasPool  = new(gaspool.GasPool).AddGas(block.GasLimit())
		header   = block.Header()
	)

	execLog.Debug("block_process_start",
		"event", "block_process_start",
		"hash", block.Hash().Hex(),
		"num", block.NumberU64(),
		"txCount", len(block.Transactions()),
		"gasLimit", header.GasLimit,
		"baseFee", header.BaseFee,
		"timestamp", header.Time,
	)

	if err := frameproof.VerifyBlock(block, p.config.IsEIP8504(header.Time), p.config.FrameExtensions(header.Time)); err != nil {
		return nil, err
	}

	var aggregate *pq8288.Verified
	var dependencies *dependency8288.Verified
	if p.config.IsDependency8288(header.Time) {
		ctx := p.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		var err error
		var proofStart time.Time
		if p.config.IsPublic8288() {
			proofStart = time.Now()
		}
		dependencies, err = dependency8288.VerifyBlock(ctx, p.dependency8288Runner, block, p.config.FrameExtensions(header.Time))
		if err != nil {
			return nil, err
		}
		if !proofStart.IsZero() {
			elapsed := time.Since(proofStart)
			slog.Info("P0 dependency verification timing", "blockNumber", block.NumberU64(),
				"blockHash", block.Hash(), "dependency_us", elapsed.Microseconds())
		}
	} else if p.config.IsPQ8288(header.Time) || header.DependencyProofHash != nil || header.BlockDepsHash != nil {
		ctx := p.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		verified, err := pq8288.VerifyBlock(ctx, p.pq8288Runner, block, p.config.IsPQ8288(header.Time))
		if err != nil {
			return nil, err
		}
		aggregate = verified
	}

	// Determine if BAL tracking is active for this block.
	balActive := p.config != nil && p.config.IsAmsterdam(header.Time)

	var blockBAL *bal.BlockAccessList
	if balActive {
		blockBAL = bal.NewBlockAccessList()
	}

	// --- Pre-execution system contracts (AccessIndex 0) ---
	// Capture old slot values BEFORE system calls modify state, then record
	// the changes into a pre-execution tracker.
	var preTracker *bal.AccessTracker
	if balActive {
		preTracker = bal.NewTracker()
	}

	if err := ApplyPreExecutionSystems(p.config, p.getHash, statedb, header, preTracker, EVMOverrides{Context: p.ctx, PQ8288Runner: p.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(p.dependency8288Runner)}); err != nil {
		if cancelled := p.contextError(); cancelled != nil {
			return nil, cancelled
		}
		return nil, err
	}

	// Merge pre-execution system contract accesses into the block BAL.
	if balActive {
		preBAL := preTracker.Build(0) // AccessIndex 0 for pre-execution
		for _, entry := range preBAL.Entries {
			blockBAL.AddEntry(entry)
		}
	}

	var cumulativeGasUsed uint64
	var cumulativeBlockGasUsed uint64
	var cumulativeCalldataGasUsed uint64
	amsterdamActive := p.config != nil && p.config.IsAmsterdam(header.Time)
	glamsterdamActive := p.config != nil && p.config.IsGlamsterdan(header.Time)

	// EIP-7706: compute calldata gas limit for this block.
	calldataGasActive := glamsterdamActive && header.CalldataExcessGas != nil
	var calldataGasLimit uint64
	if calldataGasActive {
		calldataGasLimit = gas.CalcCalldataGasLimit(header.GasLimit)
	}

	for i, tx := range block.Transactions() {
		if err := p.contextError(); err != nil {
			return nil, err
		}
		p.config.BindProofTransaction(tx, header.Time)
		statedb.SetTxContext(tx.Hash(), i)

		// Log TX execution start with key fields for traceability.
		txFrom := tx.Sender()
		fromHex := ""
		if txFrom != nil {
			fromHex = txFrom.Hex()
		}
		toHex := ""
		if tx.To() != nil {
			toHex = tx.To().Hex()
		}
		execLog.Debug("tx_exec_start",
			"event", "tx_exec_start",
			"blockNum", block.NumberU64(),
			"txIndex", i,
			"txHash", tx.Hash().Hex(),
			"txType", tx.Type(),
			"from", fromHex,
			"to", toHex,
			"nonce", tx.Nonce(),
			"gas", tx.Gas(),
			"value", tx.Value(),
		)

		// EIP-7928: create per-transaction BAL tracker and inject into EVM.
		// The tracker is created BEFORE execution so opcodes record state
		// accesses (storage reads, storage changes, address touches) during
		// EVM interpretation.
		var (
			preBalances map[types.Address]*big.Int
			preNonces   map[types.Address]uint64
		)
		var tracker *bal.AccessTracker
		if balActive {
			tracker = bal.NewTracker()
			preBalances, preNonces = capturePreState(p.config, statedb, tx, header.Coinbase)
		}

		// EIP-7701: pre-execution AA validation and gas estimation for AA txs.
		// Native AA is activated at the Amsterdam fork (part of Glamsterdam).
		if balActive && tx.Type() == types.AATxType {
			if aatx, ok := tx.Inner().(*types.AATx); ok {
				uo := buildAAUserOp(aatx)
				// ValidateUserOpState checks balance, nonce, and paymaster allowance.
				if err := eips.ValidateUserOpState(uo, statedb, header.BaseFee); err != nil {
					execLog.Warn("tx_aa_state_invalid",
						"event", "tx_aa_state_invalid",
						"blockNum", block.NumberU64(),
						"txIndex", i,
						"txHash", tx.Hash().Hex(),
						"error", err,
					)
					return nil, fmt.Errorf("aa: state validation failed tx %d: %w", i, err)
				}
				// EstimateUserOpGas provides recommended gas limits for observability.
				_, _, _ = eips.EstimateUserOpGas(uo, statedb, header.BaseFee)
			}
		}

		receipt, usedGas, err := applyTransactionFull(p.config, p.getHash, statedb, header, tx, gasPool, balTrackerOrNil(tracker), p.slasher, vm.Config{Context: p.ctx, PQ8288Verified: aggregate, PQ8288Runner: p.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(p.dependency8288Runner), Dependency8288Verified: dependencies})
		if cancelled := p.contextError(); cancelled != nil {
			return nil, cancelled
		}
		if err != nil {
			fromHex = txSenderHex(tx)
			execLog.Error("tx_evm_error",
				"event", "tx_evm_error",
				"blockNum", block.NumberU64(),
				"txIndex", i,
				"txHash", tx.Hash().Hex(),
				"from", fromHex,
				"nonce", tx.Nonce(),
				"error", err,
			)
			return nil, fmt.Errorf("could not apply tx %d [%v]: %w", i, tx, err)
		}

		// Log execution outcome: TX_EXECUTED (success) or TX_REVERTED (EVM revert).
		fromHex = txSenderHex(tx)
		txType := tx.Type()
		if receipt.Status == types.ReceiptStatusSuccessful {
			contractHex := ""
			if receipt.ContractAddress != (types.Address{}) {
				contractHex = receipt.ContractAddress.Hex()
			}
			execLog.Debug("tx_executed",
				"event", "tx_executed",
				"blockNum", block.NumberU64(),
				"txIndex", i,
				"txHash", tx.Hash().Hex(),
				"txType", txType,
				"from", fromHex,
				"to", toHex,
				"nonce", tx.Nonce(),
				"gasUsed", usedGas,
				"blockGasUsed", receipt.BlockGasUsed,
				"logCount", len(receipt.Logs),
				"contractCreated", contractHex,
			)
		} else {
			execLog.Debug("tx_reverted",
				"event", "tx_reverted",
				"blockNum", block.NumberU64(),
				"txIndex", i,
				"txHash", tx.Hash().Hex(),
				"txType", txType,
				"from", fromHex,
				"to", toHex,
				"nonce", tx.Nonce(),
				"gasUsed", usedGas,
				"blockGasUsed", receipt.BlockGasUsed,
			)
		}

		// EIP-7701: post-execution AA lifecycle hooks for successful AA txs.
		// The nonce increment MUST happen for all AA transactions, regardless of
		// Amsterdam/BAL status. Paymaster PostOp is only called when Amsterdam is active.
		aaInfo := ApplyAAPostExecution(statedb, tx, receipt, usedGas, p.paymasterValidator)
		if balActive && aaInfo != nil {
			execLog.Debug("tx_aa_post_exec",
				"event", "tx_aa_post_exec",
				"blockNum", block.NumberU64(),
				"txIndex", i,
				"txHash", tx.Hash().Hex(),
				"sender", aaInfo.Sender.Hex(),
				"nonceBefore", aaInfo.NonceBefore,
				"nonceAfter", aaInfo.NonceAfter,
				"gasUsed", usedGas,
			)
		}

		metrics.EVMExecutions.Inc()
		metrics.EVMGasUsed.Add(int64(usedGas))
		cumulativeBlockGasUsed += receipt.BlockGasUsed
		if receipt.BlockGasUsed > receipt.GasUsed {
			execLog.Debug("tx_gas_accounting_split",
				"event", "tx_gas_accounting_split",
				"blockNum", block.NumberU64(),
				"txIndex", i,
				"txHash", tx.Hash().Hex(),
				"txType", tx.Type(),
				"gasUsed", receipt.GasUsed,
				"blockGasUsed", receipt.BlockGasUsed,
				"delta", receipt.BlockGasUsed-receipt.GasUsed,
				"amsterdamActive", amsterdamActive,
				"glamsterdamActive", glamsterdamActive,
			)
		}

		// Debug log for account state changes (helps debug consensus issues).
		if balActive {
			logAccountStateChanges(statedb, tx, preBalances, preNonces, block.NumberU64(), i)
		}

		// Track cumulative gas across all transactions in the block.
		cumulativeGasUsed += usedGas
		receipt.CumulativeGasUsed = cumulativeGasUsed

		// EIP-7706: track calldata gas and enforce the per-block limit.
		if calldataGasActive {
			txCalldataGas := tx.CalldataGas()
			if cumulativeCalldataGasUsed+txCalldataGas > calldataGasLimit {
				execLog.Warn("calldata_gas_exceeded",
					"event", "calldata_gas_exceeded",
					"blockNum", block.NumberU64(),
					"txIndex", i,
					"txHash", tx.Hash().Hex(),
					"cumulative", cumulativeCalldataGasUsed,
					"txCalldataGas", txCalldataGas,
					"limit", calldataGasLimit,
				)
				return nil, fmt.Errorf("calldata gas limit exceeded: used %d + tx %d > limit %d",
					cumulativeCalldataGasUsed, txCalldataGas, calldataGasLimit)
			}
			cumulativeCalldataGasUsed += txCalldataGas
		}
		receipt.TransactionIndex = uint(i)
		receipt.BlockHash = block.Hash()
		receipt.BlockNumber = new(big.Int).Set(header.Number)

		// Set log context fields (BlockNumber, BlockHash, Index).
		setLogContext(receipt, header, block.Hash())

		receipts = append(receipts, receipt)

		// After successful tx, merge opcode-level accesses + balance/nonce diffs.
		if balActive {
			populateTracker(tracker, statedb, preBalances, preNonces)
			txBAL := tracker.Build(uint64(i + 1)) // AccessIndex 1..n for transactions
			for _, entry := range txBAL.Entries {
				blockBAL.AddEntry(entry)
			}

			// EIP-7928 §early-rejection: every 8 txs verify that BAL items
			// generated so far do not exceed gas consumed / ITEM_COST.
			// This catches adversarial blocks that produce dense BAL cheaply.
			if (i+1)%8 == 0 && cumulativeGasUsed > 0 {
				if uint64(blockBAL.Len())*bal.BALItemCost > cumulativeGasUsed {
					return nil, fmt.Errorf("%w: items=%d × 2000=%d > gasUsed=%d (after tx %d)",
						ErrBALFeasibilityViolated, blockBAL.Len(),
						uint64(blockBAL.Len())*bal.BALItemCost, cumulativeGasUsed, i)
				}
			}
		}
	}

	// Assign global log indices across all receipts so that each log
	// in the block has a unique, sequential Index value.
	var logIndex uint
	for _, receipt := range receipts {
		for _, log := range receipt.Logs {
			log.Index = logIndex
			logIndex++
		}
	}

	var requests types.Requests
	if finalize {
		var err error
		requests, err = FinalizeBlockExecution(p.config, p.getHash, statedb, header, block.Withdrawals(), receipts, blockBAL, EVMOverrides{Context: p.ctx, PQ8288Runner: p.pq8288Runner, Dependency8288Runner: dependency8288.LocalXMSSRunner(p.dependency8288Runner)})
		if cancelled := p.contextError(); cancelled != nil {
			return nil, cancelled
		}
		if err != nil {
			return nil, err
		}
	} else if blockBAL != nil {
		blockBAL.Sort()
	}

	execLog.Debug("block_process_done",
		"event", "block_process_done",
		"hash", block.Hash().Hex(),
		"num", block.NumberU64(),
		"txCount", len(block.Transactions()),
		"gasUsed", cumulativeGasUsed,
		"blockGasUsed", cumulativeBlockGasUsed,
		"amsterdamActive", amsterdamActive,
		"glamsterdamActive", glamsterdamActive,
		"receiptCount", len(receipts),
		"balEntries", func() int {
			if blockBAL != nil {
				return blockBAL.Len()
			}
			return 0
		}(),
	)

	if err := state.ReadError(statedb); err != nil {
		return nil, err
	}
	return &ProcessResult{
		Receipts:        receipts,
		Requests:        requests,
		BlockAccessList: blockBAL,
	}, nil
}

func cacheTransactionSender(cfg *corconfig.ChainConfig, tx *types.Transaction) error {
	if tx.Sender() != nil {
		return nil
	}
	switch inner := tx.Inner().(type) {
	case *types.AATx:
		tx.SetSender(inner.Sender)
	case *types.FrameTx:
		tx.SetSender(inner.Sender)
	case *types.FrameTx8141:
		tx.SetSender(inner.Sender)
	case *types.PQTransaction:
		tx.SetSender(types.PQPubKeyToAddress(inner.PQPublicKey))
	default:
		if cfg != nil && cfg.ChainID != nil {
			addr, err := types.MakeSigner(cfg.ChainID.Uint64(), tx.Type()).Sender(tx)
			if err != nil {
				// Never swallow signer errors: an unrecoverable sender would
				// silently execute as address(0).
				return err
			}
			tx.SetSender(addr)
		}
	}
	return nil
}

// capturePreState captures balance and nonce values for addresses involved
// in a transaction before it is applied. This allows computing the delta
// for the BAL after the transaction completes.
func capturePreState(cfg *corconfig.ChainConfig, statedb state.StateDB, tx *types.Transaction, coinbase types.Address) (map[types.Address]*big.Int, map[types.Address]uint64) {
	balances := make(map[types.Address]*big.Int)
	nonces := make(map[types.Address]uint64)

	// Resolve wire-decoded transactions before recording the pre-state.
	_ = cacheTransactionSender(cfg, tx)
	if sender := tx.Sender(); sender != nil {
		balances[*sender] = new(big.Int).Set(statedb.GetBalance(*sender))
		nonces[*sender] = statedb.GetNonce(*sender)
	}

	// Recipient.
	if to := tx.To(); to != nil {
		balances[*to] = new(big.Int).Set(statedb.GetBalance(*to))
		nonces[*to] = statedb.GetNonce(*to)
	}

	balances[coinbase] = new(big.Int).Set(statedb.GetBalance(coinbase))
	return balances, nonces
}

// populateTracker records balance and nonce changes into the BAL tracker
// by comparing pre-tx state snapshots with post-tx state.
func populateTracker(tracker *bal.AccessTracker, statedb state.StateDB, preBalances map[types.Address]*big.Int, preNonces map[types.Address]uint64) {
	for addr, preBal := range preBalances {
		// Baseline capture is bookkeeping, not a protocol state access.
		// Runtime hooks record loaded addresses; net changes also retain them.
		postBal := statedb.GetBalance(addr)
		if preBal.Cmp(postBal) != 0 {
			tracker.RecordBalanceChange(addr, preBal, postBal)
		}
	}
	for addr, preNonce := range preNonces {
		postNonce := statedb.GetNonce(addr)
		if preNonce != postNonce {
			tracker.RecordNonceChange(addr, preNonce, postNonce)
		}
	}
}

// ProcessResult holds the output of block processing: receipts, EIP-7685 requests,
// and the Block Access List (EIP-7928) when the Amsterdam fork is active.
type ProcessResult struct {
	Receipts        []*types.Receipt
	Requests        types.Requests
	BlockAccessList *bal.BlockAccessList
}

// ProcessWithdrawals applies EIP-4895 beacon chain withdrawals to the state.
// Each withdrawal credits the specified address with the withdrawal amount.
// The amount field is denominated in Gwei and is converted to Wei (1 Gwei = 1e9 Wei).
// Withdrawals do not consume gas and are applied after all transactions.
// A nil or empty withdrawals slice is a no-op.
func ProcessWithdrawals(statedb state.StateDB, withdrawals []*types.Withdrawal) {
	for _, w := range withdrawals {
		if w == nil {
			continue
		}
		// Convert Gwei to Wei: amount_wei = amount_gwei * 1e9.
		amount := new(big.Int).SetUint64(w.Amount)
		amount.Mul(amount, big.NewInt(1_000_000_000))
		statedb.AddBalance(w.Address, amount)
		// EIP-4895 applies EIP-161 after each withdrawal, including zero
		// amounts. A later withdrawal can resurrect a freshly empty account
		// and must not retain its former storage.
		if statedb.Empty(w.Address) {
			statedb.Finalise(true)
		}
	}
}

// CalcWithdrawalsHash computes the withdrawals root hash from a slice of
// withdrawals. Each withdrawal is RLP-encoded as [index, validatorIndex,
// address, amount] and inserted into a Merkle Patricia Trie keyed by its
// position index. Returns EmptyRootHash for nil or empty withdrawals.
func CalcWithdrawalsHash(withdrawals []*types.Withdrawal) types.Hash {
	return calcWithdrawalsRoot(withdrawals)
}

// calcWithdrawalsRoot computes the withdrawals root using a Merkle Patricia Trie.
func calcWithdrawalsRoot(ws []*types.Withdrawal) types.Hash {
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

// ValidatePQDraftSchedule checks the active profile at its start and whenever
// the configured precompile set changes. It can run without execution state.
func ValidatePQDraftSchedule(config *corconfig.ChainConfig) error {
	if config == nil || config.PQDraft == nil || config.PQDraft.Time == nil {
		return nil
	}
	pq := config.PQDraft
	for _, time := range []*uint64{pq.Time, config.PragueTime, config.GlamsterdanTime, config.IPlusTime, config.LegacyNativeBLSUntil} {
		if time == nil || *time < *pq.Time {
			continue
		}
		rules := config.Rules(new(big.Int), config.IsMerge(), *time)
		base := vm.SelectPrecompiles(vm.ForkRules{
			IsOsaka: rules.IsOsaka, IsPrague: rules.IsPrague, IsGlamsterdan: rules.IsGlamsterdan,
			IsIPlus: rules.IsIPlus, LegacyNativeBLS: rules.LegacyNativeBLS,
		})
		if err := vm.ValidatePQDraftAddresses(base, pq.SigRecover, pq.MLDSA, pq.MLDSAETH, pqDraftReservedAddresses(config)...); err != nil {
			return fmt.Errorf("PQ draft at timestamp %d: %w", *time, err)
		}
	}
	return nil
}

func pqDraftReservedAddresses(config *corconfig.ChainConfig) []types.Address {
	addresses := []types.Address{
		eips.FactoryAddress, eips.BeaconRootAddress, eips.HistoryStorageAddress,
		types.WithdrawalRequestAddress, types.ConsolidationRequestAddress,
		types.SystemAddress, types.DepositContractAddress, config.DepositContractAddress,
	}
	if p := config.PQRegistration; p != nil {
		addresses = append(addresses, p.ValidatorAddress, p.BuilderAddress)
	}
	return addresses
}

// ConfigureBlockEVM installs the same fork rules for execution and simulation.
func ConfigureBlockEVM(config *corconfig.ChainConfig, header *types.Header, evm *vm.EVM) (map[types.Address]vm.PrecompiledContract, error) {
	if header.SlotNumber != nil {
		evm.Context.SlotNumber = *header.SlotNumber
	}
	// Select the correct jump table based on fork rules.
	var precompileAddrs map[types.Address]vm.PrecompiledContract
	if config != nil {
		if config.ChainID != nil {
			evm.Context.ChainID = new(big.Int).Set(config.ChainID)
		}
		rules := config.Rules(header.Number, config.IsMerge(), header.Time)
		forkRules := vm.ForkRules{
			IsEIP8298:         config.IsEIP8298(header.Time),
			IsEIP7906:         config.IsEIP7906(header.Time),
			IsEIP8504:         config.IsEIP8504(header.Time),
			IsProof12714:      config.IsProof12714(header.Time),
			IsProofClaims:     config.IsProofClaims(header.Time),
			IsPQ8288:          config.IsPQ8288(header.Time),
			IsDependency8288:  config.IsDependency8288(header.Time),
			IsPublic8288:      config.IsPublic8288(),
			IsEIP8298Deferred: config.IsEIP8298Deferred(header.Time),
			IsEIP8298Latest:   config.IsLatestAdoption(header.Time),
			IsHogota:          rules.IsHogota,
			IsEIP8151:         config.IsEIP8151(header.Time),
			IsGlamsterdan:     rules.IsGlamsterdan,
			IsLegacyFrames:    config.IsLegacyFrameEnabledAt(header.Number, header.Time),
			IsAmsterdam:       rules.IsAmsterdam,
			IsPrague:          rules.IsPrague,
			IsOsaka:           rules.IsOsaka,
			IsCancun:          rules.IsCancun,
			IsShanghai:        rules.IsShanghai,
			IsMerge:           rules.IsMerge,
			IsLondon:          rules.IsLondon,
			IsBerlin:          rules.IsBerlin,
			IsIstanbul:        rules.IsIstanbul,
			IsConstantinople:  rules.IsConstantinople,
			IsByzantium:       rules.IsByzantium,
			IsHomestead:       rules.IsHomestead,
			IsEIP158:          rules.IsEIP158,
			IsEIP7708:         rules.IsEIP7708,
			IsEIP7954:         rules.IsEIP7954,
			IsIPlus:           rules.IsIPlus,
			LegacyNativeBLS:   rules.LegacyNativeBLS,
		}
		evm.SetJumpTable(vm.SelectJumpTable(forkRules))
		precompileAddrs = vm.SelectPrecompiles(forkRules)
		evm.SetForkRules(forkRules)
		if forkRules.IsEIP8298 {
			var systems []types.Address
			if rules.IsCancun {
				systems = append(systems, eips.BeaconRootAddress)
			}
			if rules.IsPrague {
				systems = append(systems, eips.HistoryStorageAddress, types.WithdrawalRequestAddress, types.ConsolidationRequestAddress)
			}
			if rules.IsAmsterdam {
				systems = append(systems, types.BuilderDepositRequestAddress, types.BuilderExitRequestAddress)
			}
			if config.IsPQRegistration(header.Time) {
				systems = append(systems, config.PQRegistration.ValidatorAddress, config.PQRegistration.BuilderAddress)
			}
			if config.IsPQRequests(header.Time) {
				addresses := types.PQGenesisRequestAddresses()
				systems = append(systems, addresses[:]...)
			}
			evm.SetSystemContracts8298(systems)
		}
		if pq := config.PQDraft; pq != nil && pq.Time != nil && header.Time >= *pq.Time {
			if !rules.IsBerlin {
				return nil, errors.New("PQ draft activation requires Berlin account access accounting")
			}
			var err error
			precompileAddrs, err = evm.PQDraftPrecompiles(
				precompileAddrs, pq.SigRecover, pq.MLDSA, pq.MLDSAETH,
				pqDraftReservedAddresses(config)...,
			)
			if err != nil {
				return nil, err
			}
		}
		if forkRules.IsProof12714 {
			if err := config.Validate(); err != nil {
				return nil, err
			}
			v := config.Proof12714Verifiers
			var err error
			precompileAddrs, err = evm.ConfigureProof12714(precompileAddrs, proof12714.Verifiers{Secp256k1: v.Secp256k1, P256: v.P256, LeanSPHINCS: v.LeanSPHINCS})
			if err != nil {
				return nil, err
			}
		}
		if config.PQRegistration != nil {
			if err := config.ValidatePQRegistration(); err != nil {
				return nil, err
			}
			for _, address := range []types.Address{config.PQRegistration.ValidatorAddress, config.PQRegistration.BuilderAddress} {
				if _, exists := precompileAddrs[address]; exists {
					return nil, fmt.Errorf("PQ registration address %s overlaps an active precompile", address.Hex())
				}
			}
		}
		if config.IsPQRequests(header.Time) {
			var err error
			precompileAddrs, err = evm.ConfigurePQRequestXMSS(precompileAddrs, config.IsNativePQRequests(header.Time))
			if err != nil {
				return nil, err
			}
		}
		evm.SetPrecompiles(precompileAddrs)
	}

	return precompileAddrs, nil
}

// ProcessWithRequests exposes the execution outputs including EIP-7685 requests.
func (p *StateProcessor) ProcessWithRequests(block *types.Block, statedb state.StateDB) (*ProcessResult, error) {
	return p.ProcessWithBAL(block, statedb)
}

// ApplyTransaction applies a single transaction to the state and returns a receipt.
// It is a convenience wrapper that calls applyTransaction with no GetHash function.
func ApplyTransaction(config *corconfig.ChainConfig, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool) (*types.Receipt, uint64, error) {
	return applyTransaction(config, nil, statedb, header, tx, gp)
}

// ApplyTransactionWithBAL applies a single transaction to the state with
// EIP-7928 BAL tracking enabled. The provided tracker is injected into the
// EVM so opcodes record state accesses during execution.
func ApplyTransactionWithBAL(config *corconfig.ChainConfig, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker) (*types.Receipt, uint64, error) {
	return applyTransactionWithBAL(config, nil, statedb, header, tx, gp, tracker)
}

// ApplyTransactionWithBALGetHash is like ApplyTransactionWithBAL but also
// accepts a GetHash function for the BLOCKHASH opcode. The block builder
// should use this variant so that BLOCKHASH returns correct values, matching
// the verifier.
func ApplyTransactionWithBALGetHash(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker) (*types.Receipt, uint64, error) {
	return applyTransactionWithBAL(config, getHash, statedb, header, tx, gp, tracker)
}

// ApplyTransactionWithBALContext preserves consensus rules and BAL hooks while
// allowing a local builder to cancel EVM work. Cancellation is never a validity
// verdict and must abort the build rather than excuse an IL omission.
func ApplyTransactionWithBALContext(ctx context.Context, config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker, runners ...*pq8288.Runner) (*types.Receipt, uint64, error) {
	var runner *pq8288.Runner
	if len(runners) != 0 {
		runner = runners[0]
	}
	return applyTransactionInternal(config, getHash, statedb, header, tx, gp, tracker, nil, vm.Config{Context: ctx, PQ8288Runner: runner})
}

func ApplyTransactionWithDependency8288(ctx context.Context, config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker, runner *pq8288.Runner, coverage *dependency8288.Verified, nativeRunners ...*dependency8288.Runner) (*types.Receipt, uint64, error) {
	var native *dependency8288.Runner
	if len(nativeRunners) != 0 {
		native = nativeRunners[0]
	}
	return applyTransactionInternal(config, getHash, statedb, header, tx, gp, tracker, nil, vm.Config{Context: ctx, PQ8288Runner: runner, Dependency8288Runner: native, Dependency8288Verified: coverage})
}

// applyTransaction is the internal implementation that accepts an optional GetHash function.
func applyTransaction(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool) (*types.Receipt, uint64, error) {
	return applyTransactionInternal(config, getHash, statedb, header, tx, gp, nil, nil)
}

// applyTransactionWithBAL is like applyTransaction but injects the BAL tracker
// into the EVM so that opcodes record state accesses for EIP-7928.
func applyTransactionWithBAL(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker) (*types.Receipt, uint64, error) {
	return applyTransactionInternal(config, getHash, statedb, header, tx, gp, tracker, nil)
}

// applyTransactionFull is like applyTransactionWithBAL but also accepts a
// corconfig.PaymasterSlasher for EIP-8141 paymaster slashing (AA-1.3).
func applyTransactionFull(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker, slasher corconfig.PaymasterSlasher, tracing ...vm.Config) (*types.Receipt, uint64, error) {
	return applyTransactionInternal(config, getHash, statedb, header, tx, gp, tracker, slasher, tracing...)
}

// applyTransactionInternal is the shared implementation for all applyTransaction
// variants. tracker enables EIP-7928 BAL recording; slasher enables EIP-8141
// paymaster slashing on bad gas settlement.
func applyTransactionInternal(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker, slasher corconfig.PaymasterSlasher, tracing ...vm.Config) (*types.Receipt, uint64, error) {
	if _, canonicalFrame := tx.Inner().(*types.FrameTx8141); canonicalFrame {
		return applyFrame8141(config, getHash, statedb, header, tx, gp, tracker, tracing...)
	}
	if tx.Type() == types.FrameTxType && !config.IsLegacyFrameEnabledAt(header.Number, header.Time) {
		return nil, 0, errors.New("frame transactions unavailable: historical envelope requires an explicit legacy profile")
	}
	// EIP-2200 original storage is scoped to this transaction, not to the
	// last disk/block commit. Builders and staged sync may execute many txs
	// without a Commit between them.
	if state, ok := statedb.(interface{ FinalizePreState() }); ok {
		state.FinalizePreState()
	}
	defer statedb.Finalise(config.IsEIP158(header.Number))
	// Enforce I+ fork guard for PQ transactions.
	rules := config.Rules(header.Number, config.IsMerge(), header.Time)
	if pq, ok := tx.Inner().(*types.PQTransaction); ok {
		if !rules.IsIPlus {
			return nil, 0, fmt.Errorf("PQ transactions require I+ fork")
		}
		if config.ChainID == nil || pq.ChainID == nil || pq.ChainID.Cmp(config.ChainID) != 0 {
			return nil, 0, errors.New("PQ transaction chain ID mismatch")
		}
		if err := types.ValidatePQTransactionSignature(pq); err != nil {
			return nil, 0, err
		}
		tx.SetSender(types.PQPubKeyToAddress(pq.PQPublicKey))
	}

	if tx.Type() <= types.SetCodeTxType {
		_, r, scalar := tx.RawSignatureValues()
		signed := r != nil && r.Sign() != 0 || scalar != nil && scalar.Sign() != 0 || tx.Sender() == nil
		if signed {
			active := true
			switch tx.Type() {
			case types.AccessListTxType:
				active = rules.IsBerlin
			case types.DynamicFeeTxType:
				active = rules.IsLondon
			case types.BlobTxType:
				active = rules.IsCancun
			case types.SetCodeTxType:
				active = rules.IsPrague
			}
			if !active {
				return nil, 0, fmt.Errorf("transaction type %d is not active", tx.Type())
			}
			if tx.Type() == types.LegacyTxType && !rules.IsEIP155 {
				v, _, _ := tx.RawSignatureValues()
				if v != nil && v.Cmp(big.NewInt(35)) >= 0 {
					return nil, 0, errors.New("protected legacy transaction before EIP-155")
				}
			}
		}
	}
	if err := types.ValidateOrdinaryEnvelope(tx); err != nil {
		return nil, 0, err
	}
	// EIP-2718 envelope allowlist: experimental/ungated types must never
	// execute from an untrusted block body.
	if config != nil {
		if err := config.ValidateBlockTransactionType(tx, header.Number, header.Time); err != nil {
			return nil, 0, err
		}
	}
	if tx.Sender() == nil && tx.Type() == types.LegacyTxType && !config.IsHomestead(header.Number) {
		v, r, scalar := tx.RawSignatureValues()
		if v == nil || !v.IsUint64() || (v.Uint64() != 27 && v.Uint64() != 28) {
			return nil, 0, errors.New("invalid pre-Homestead legacy signature")
		}
		sender, err := types.RecoverPlain(tx.SigningHash(), r, scalar, byte(v.Uint64()-27))
		if err != nil {
			return nil, 0, err
		}
		tx.SetSender(sender)
	}
	if err := cacheTransactionSender(config, tx); err != nil {
		return nil, 0, err
	}
	msg := corconfig.TransactionToMessage(tx)
	// AA-1.3: wire slasher so applyMessage can slash paymasters on bad settlement.
	msg.Slasher = slasher

	preexistingFromWarm := statedb.AddressInAccessList(msg.From)
	preexistingToWarm := false
	if msg.To != nil {
		preexistingToWarm = statedb.AddressInAccessList(*msg.To)
	}
	preexistingCoinbaseWarm := statedb.AddressInAccessList(header.Coinbase)
	preexistingWarmSlots := 0
	for _, tuple := range msg.AccessList {
		for _, key := range tuple.StorageKeys {
			if _, warm := statedb.SlotInAccessList(tuple.Address, key); warm {
				preexistingWarmSlots++
			}
		}
	}
	if preexistingFromWarm || preexistingToWarm || preexistingCoinbaseWarm || preexistingWarmSlots > 0 {
		toHex := ""
		if msg.To != nil {
			toHex = msg.To.Hex()
		}
		execLog.Debug("tx_access_list_reset",
			"event", "tx_access_list_reset",
			"blockNum", header.Number.Uint64(),
			"txHash", tx.Hash().Hex(),
			"txType", tx.Type(),
			"from", msg.From.Hex(),
			"to", toHex,
			"fromWarm", preexistingFromWarm,
			"toWarm", preexistingToWarm,
			"coinbaseWarm", preexistingCoinbaseWarm,
			"warmSlots", preexistingWarmSlots,
		)
	}
	statedb.ClearAccessList()

	snapshot := statedb.Snapshot()

	options := messageOptions{}
	if len(tracing) > 0 {
		options.vmConfig = tracing[0]
	}
	gasBefore := *gp
	result, err := applyMessageWithOptions(config, getHash, statedb, header, &msg, gp, options, tracker)
	if err != nil {
		statedb.RevertToSnapshot(snapshot)
		if errors.Is(err, pq8288.ErrUnavailable) {
			*gp = gasBefore
		}
		return nil, 0, err
	}

	if options.vmConfig.Tracer != nil {
		options.vmConfig.Tracer.CaptureEnd(result.ReturnData, result.UsedGas, result.Err)
	}

	// Create receipt. CumulativeGasUsed is set to this transaction's gas
	// usage as a placeholder; the caller (Process/ProcessWithBAL) is
	// responsible for accumulating it across all transactions in the block.
	var receiptStatus uint64
	if result.Failed() {
		receiptStatus = types.ReceiptStatusFailed
	} else {
		receiptStatus = types.ReceiptStatusSuccessful
	}

	receipt := types.NewReceipt(receiptStatus, result.UsedGas)
	receipt.TxHash = tx.Hash()
	receipt.GasUsed = result.UsedGas
	receipt.EffectiveGasPrice = msgEffectiveGasPrice(&msg, header.BaseFee)
	receipt.Type = tx.Type()

	// Set contract address for contract creation transactions.
	if msg.To == nil {
		// RPC creation addresses identify the attempted CREATE even on failure.
		receipt.ContractAddress = vm.CreateAddressFromNonce(msg.From, msg.Nonce)
	}

	// Set EIP-4844 blob gas fields.
	if blobGas := tx.BlobGas(); blobGas > 0 {
		receipt.BlobGasUsed = blobGas
		if header.ExcessBlobGas != nil {
			receipt.BlobGasPrice = gas.BlobBaseFeeForHeader(config, header)
		}
	}

	// Set EIP-7706 calldata gas fields.
	if calldataGas := tx.CalldataGas(); calldataGas > 0 && header.CalldataExcessGas != nil {
		receipt.CalldataGasUsed = calldataGas
		receipt.CalldataGasPrice = gas.CalcCalldataBaseFeeFromHeader(header)
	}

	// GAP-2.2: propagate DimStorage gas to receipt for block-level cap enforcement.
	receipt.DimStorageGas = result.DimStorageGas

	// EIP-7778: propagate BlockGasUsed for block gas limit validation.
	// This is the pre-refund gas used, which should match header.GasUsed.
	receipt.BlockGasUsed = result.BlockGasUsed
	receipt.StateGasUsed = result.StateGasUsed

	// EIP-8141: record the gas payer and per-frame results for frame
	// transactions per the receipt format [cumulative_gas_used, payer,
	// [frame_receipt, ...]].
	if result.Payer != (types.Address{}) || len(result.FrameResults) > 0 {
		receipt.Payer = result.Payer
		receipt.FrameResults = result.FrameResults
	}

	// Collect logs from state and compute bloom filter.
	receipt.Logs = statedb.GetLogs(tx.Hash())
	receipt.Bloom = types.LogsBloom(receipt.Logs)

	return receipt, result.UsedGas, nil
}

// setLogContext populates block-level context fields on each log in the
// receipt: BlockNumber, BlockHash, and the global Index (log position within
// the block). The TxHash and TxIndex are already set by StateDB.AddLog.
func setLogContext(receipt *types.Receipt, header *types.Header, blockHash types.Hash) {
	for _, log := range receipt.Logs {
		log.BlockNumber = header.Number.Uint64()
		log.BlockHash = blockHash
	}
}

// intrinsicGas computes the base gas cost of a transaction before EVM execution.
// For EIP-7702 SetCode transactions, authCount is the number of authorization
// entries. Per EIP-7702, each authorization is charged PER_EMPTY_ACCOUNT_COST
// (25000) upfront; refunds are handled during authorization processing.
func intrinsicGas(data []byte, isCreate, isShanghai bool, authCount uint64) uint64 {
	g := TxGas
	if isCreate {
		g += TxCreateGas
	}
	for _, b := range data {
		if b == 0 {
			g += TxDataZeroGas
		} else {
			g += TxDataNonZeroGas
		}
	}
	// EIP-3860: init code word gas for contract creations (Shanghai+).
	if isCreate && isShanghai {
		words := (uint64(len(data)) + 31) / 32
		g += words * vm.InitCodeWordGas
	}
	// EIP-7702: per-authorization gas cost.
	// Per the spec, charge PER_EMPTY_ACCOUNT_COST (25000) for each authorization
	// upfront. Refunds are added during authorization processing if the
	// authority account already exists.
	g += authCount * PerEmptyAccountCost
	return g
}

// EIP-7623: calldata gas cost floor constants.
// These define a higher floor cost for calldata to incentivize blob usage.
const (
	// TotalCostFloorPerToken is the floor gas cost per non-zero calldata byte
	// under EIP-7623. The actual gas charged is max(standard_cost, floor_cost).
	TotalCostFloorPerToken uint64 = 10

	// StandardTokenCost is the standard EIP-2028 calldata cost for non-zero bytes.
	StandardTokenCost uint64 = 16

	// FloorTokenCost is the EIP-7623 floor cost applied after execution.
	// floorDataGas = tokens * TOTAL_COST_FLOOR_PER_TOKEN
	// where tokens = zero_bytes * 1 + nonzero_bytes * 4
	FloorTokenCost uint64 = 10
)

// EIP-7976: Glamsterdam calldata floor cost increase.
// STANDARD_TOKEN_COST stays at 4 (unchanged per non-zero byte in standard path).
// TOTAL_COST_FLOOR_PER_TOKEN increases from 10 to 16.
// floor_tokens = (zero_bytes + nonzero_bytes) * 4 (all bytes weighted equally).
const (
	TotalCostFloorPerTokenGlamst uint64 = 16
)

// calldataFloorGas computes the EIP-7623 calldata floor gas cost.
// tokens = zero_bytes * 1 + nonzero_bytes * 4
// floor_gas = 21000 + tokens * TOTAL_COST_FLOOR_PER_TOKEN
func calldataFloorGas(data []byte, isCreate bool) uint64 {
	var tokens uint64
	for _, b := range data {
		if b == 0 {
			tokens += 1
		} else {
			tokens += 4
		}
	}
	return TxGas + tokens*TotalCostFloorPerToken
}

// calldataFloorGasGlamst computes the EIP-7976 calldata floor gas cost for Glamsterdam.
// Per EIP-7976: floor_tokens = (zero_bytes + nonzero_bytes) * 4
// floor_gas = TX_BASE_COST + floor_tokens * TOTAL_COST_FLOOR_PER_TOKEN
// The TX_BASE_COST is the Glamsterdam value from EIP-2780.
func calldataFloorGasGlamst(data []byte, accessList types.AccessList, isCreate bool) uint64 {
	// EIP-7976: floor tokens = (zero + nonzero) * 4 = total_bytes * 4
	calldataFloorTokens := uint64(len(data)) * 4

	// EIP-7981: include access list tokens in the floor calculation.
	accessListTokens := accessListDataTokens(accessList)

	totalTokens := calldataFloorTokens + accessListTokens
	return vm.TxBaseGlamsterdam + totalTokens*TotalCostFloorPerTokenGlamst
}

// calldataTokens computes calldata tokens for the standard path.
// tokens = zero_bytes * 1 + nonzero_bytes * 4
func calldataTokens(data []byte) uint64 {
	var tokens uint64
	for _, b := range data {
		if b == 0 {
			tokens++
		} else {
			tokens += 4
		}
	}
	return tokens
}

// accessListDataTokens computes data tokens for access list entries per EIP-7981.
// tokens = zero_bytes + nonzero_bytes * 4 for all addresses and storage keys.
func accessListDataTokens(accessList types.AccessList) uint64 {
	var zero, nonzero uint64
	for _, tuple := range accessList {
		// Count bytes in address (20 bytes).
		for _, b := range tuple.Address {
			if b == 0 {
				zero++
			} else {
				nonzero++
			}
		}
		// Count bytes in each storage key (32 bytes).
		for _, key := range tuple.StorageKeys {
			for _, b := range key {
				if b == 0 {
					zero++
				} else {
					nonzero++
				}
			}
		}
	}
	return zero + nonzero*4
}

// accessListGas computes the gas cost for an EIP-2930 access list.
// Per EIP-2930: 2400 gas per address, 1900 gas per storage key.
func accessListGas(accessList types.AccessList) uint64 {
	var g uint64
	for _, tuple := range accessList {
		g += 2400                                  // TxAccessListAddressGas
		g += uint64(len(tuple.StorageKeys)) * 1900 // TxAccessListStorageKeyGas
	}
	return g
}

// accessListGasGlamst computes gas cost for access lists under Glamsterdam.
// EIP-8038: increased per-entry costs.
// EIP-7981: adds data token cost (TOTAL_COST_FLOOR_PER_TOKEN * tokens).
func accessListGasGlamst(accessList types.AccessList) uint64 {
	var g uint64
	for _, tuple := range accessList {
		g += vm.AccessListAddressGlamst
		g += uint64(len(tuple.StorageKeys)) * vm.AccessListStorageGlamst
	}
	// EIP-7981: charge data cost on access list.
	tokens := accessListDataTokens(accessList)
	g += tokens * TotalCostFloorPerTokenGlamst
	return g
}

// intrinsicGasGlamst computes intrinsic gas for Glamsterdam per EIP-2780.
// TX_BASE_COST = 4500. Calldata pricing unchanged. Access list uses Glamsterdam costs.
// GAS_NEW_ACCOUNT surcharge when value > 0 to non-existent non-precompile non-create.
func intrinsicGasGlamst(data []byte, isCreate bool, hasValue bool, toExists bool, authCount uint64) uint64 {
	g := vm.TxBaseGlamsterdam
	if isCreate {
		g += TxCreateGas
	}
	// Standard calldata pricing (unchanged by EIP-2780).
	for _, b := range data {
		if b == 0 {
			g += TxDataZeroGas
		} else {
			g += TxDataNonZeroGas
		}
	}
	// EIP-2780: new-account surcharge for value transfers to non-existent accounts.
	if !isCreate && hasValue && !toExists {
		g += vm.GasNewAccount
	}
	// EIP-7702: per-authorization gas cost.
	// Per the spec, charge PER_EMPTY_ACCOUNT_COST (25000) for each authorization
	// upfront. Refunds are added during authorization processing if the
	// authority account already exists.
	g += authCount * PerEmptyAccountCost
	return g
}

// applyMessage executes a transaction message against the state.
// An optional BALTracker can be provided for EIP-7928 state access tracking;
// when non-nil, the tracker is injected into the EVM so opcodes record
// storage reads, storage changes, and address touches during execution.
func applyMessage(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, msg *corconfig.Message, gp *gaspool.GasPool, balTracker ...vm.BALTracker) (*ExecutionResult, error) {
	return applyMessageWithOptions(config, getHash, statedb, header, msg, gp, messageOptions{}, balTracker...)
}

func applyMessageWithOptions(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, msg *corconfig.Message, gp *gaspool.GasPool, options messageOptions, balTracker ...vm.BALTracker) (*ExecutionResult, error) {
	observer, observing := options.vmConfig.Tracer.(vm.TransactionLogger)
	if !observing {
		return executeMessage(config, getHash, statedb, header, msg, gp, options, balTracker...)
	}
	amsterdam := config != nil && config.IsMerge() && config.IsAmsterdam(header.Time)
	reservoir := uint64(0)
	if amsterdam && !options.uncapped && msg.GasLimit > vm.AmsterdamMaxExecutionGas {
		reservoir = msg.GasLimit - vm.AmsterdamMaxExecutionGas
	}
	observer.CaptureTransactionStart(vm.TraceTransaction{From: msg.From, To: msg.To, Value: msg.Value, Input: msg.Data, Gas: msg.GasLimit, Amsterdam: amsterdam, Reservoir: reservoir})
	oldLogs := len(statedb.GetLogs(msg.TxHash))
	result, err := executeMessage(config, getHash, statedb, header, msg, gp, options, balTracker...)
	if err == nil {
		observer.CaptureTransactionEnd(vm.TraceGasUsage{UsedGas: result.UsedGas, RegularGasUsed: result.BlockGasUsed, StateGasUsed: result.StateGasUsed, GasRefund: result.GasRefund, Amsterdam: amsterdam}, result.ReturnData, result.Err, len(statedb.GetLogs(msg.TxHash))-oldLogs)
	}
	return result, err
}

func executeMessage(config *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, msg *corconfig.Message, gp *gaspool.GasPool, options messageOptions, balTracker ...vm.BALTracker) (*ExecutionResult, error) {

	if options.simulation && !options.validation {
		copy := *msg
		copy.Nonce = statedb.GetNonce(copy.From)
		msg = &copy
	}
	if msg.Value == nil {
		copy := *msg
		copy.Value = new(big.Int)
		msg = &copy
	}

	// EIP-3860/7954: oversized creation input invalidates the transaction,
	// before fees, nonce or the block gas pool are changed.
	if msg.To == nil && msg.TxType != types.FrameTxType && msg.TxType != types.AATxType && config != nil && config.IsShanghai(header.Time) {
		limit := vm.MaxInitCodeSize
		if config.Rules(header.Number, config.IsMerge(), header.Time).IsEIP7954 {
			limit = vm.MaxInitCodeSizeGlamsterdam
		}
		if len(msg.Data) > limit {
			return nil, fmt.Errorf("%w: size %d, limit %d", vm.ErrMaxInitCodeSizeExceeded, len(msg.Data), limit)
		}
	}

	if len(balTracker) > 0 {
		if tracker, ok := balTracker[0].(*bal.AccessTracker); ok {
			tracker.SeedAccount(msg.From, statedb.GetBalance(msg.From), statedb.GetNonce(msg.From))
			tracker.SeedAccount(header.Coinbase, statedb.GetBalance(header.Coinbase), statedb.GetNonce(header.Coinbase))
			if msg.To != nil {
				tracker.SeedAccount(*msg.To, statedb.GetBalance(*msg.To), statedb.GetNonce(*msg.To))
			}
			defer tracker.Reconcile(statedb)
		}
	}

	// Refunds (EIP-2200/3529) and transient storage (EIP-1153) belong to
	// this transaction, even when the live state is reused without a commit.
	statedb.SubRefund(statedb.GetRefund())
	statedb.ClearTransientStorage()

	// Create EVM
	blockCtx := vm.BlockContext{
		GetHash:     getHash,
		BlockNumber: header.Number,
		Time:        header.Time,
		Coinbase:    header.Coinbase,
		GasLimit:    header.GasLimit,
		BaseFee:     header.BaseFee,
		PrevRandao:  header.MixDigest,
		BlobBaseFee: gas.BlobBaseFeeForHeader(config, header),
	}
	txCtx := vm.TxContext{
		Origin:     msg.From,
		GasPrice:   msg.GasPrice,
		BlobHashes: msg.BlobHashes,
	}
	evm := vm.NewEVMWithState(blockCtx, txCtx, options.vmConfig, statedb)

	precompileAddrs, err := ConfigureBlockEVM(config, header, evm)
	if err != nil {
		return nil, err
	}

	options.overrides.apply(evm)

	if msg.TxType <= types.SetCodeTxType && msg.Nonce == ^uint64(0) && (!options.simulation || options.validation) {
		return nil, types.ErrNonceMax
	}
	if msg.TxType == types.SetCodeTxType {
		if msg.To == nil {
			return nil, types.ErrSetCodeTxCreate
		}
		if len(msg.AuthList) == 0 {
			return nil, types.ErrEmptyAuthorizations
		}
	}
	// Validate blob obligations before consuming execution gas or changing state.
	blobCost, blobMaxCost := new(big.Int), new(big.Int)
	if msg.TxType == types.BlobTxType {
		if !config.IsCancun(header.Time) || header.ExcessBlobGas == nil {
			return nil, fmt.Errorf("blob transaction requires Cancun blob fields")
		}
		if msg.To == nil || len(msg.BlobHashes) == 0 || uint64(len(msg.BlobHashes)) > gas.MaxBlobsPerTransaction(config, header.Time) {
			return nil, fmt.Errorf("invalid blob transaction recipient or count")
		}
		for _, hash := range msg.BlobHashes {
			if hash[0] != gas.BlobTxHashVersion {
				return nil, fmt.Errorf("invalid blob versioned hash")
			}
		}
		if msg.BlobGasFeeCap == nil || msg.BlobGasFeeCap.Sign() < 0 || msg.BlobGasFeeCap.BitLen() > 256 || msg.BlobGasFeeCap.Cmp(evm.Context.BlobBaseFee) < 0 {
			return nil, fmt.Errorf("blob fee cap below active blob base fee or invalid")
		}
		blobGas := new(big.Int).SetUint64(uint64(len(msg.BlobHashes)) * gas.GasPerBlob)
		blobCost.Mul(blobGas, evm.Context.BlobBaseFee)
		blobMaxCost.Mul(blobGas, msg.BlobGasFeeCap)
	}

	if config != nil && config.IsMerge() && config.IsAmsterdam(header.Time) && msg.TxType <= types.SetCodeTxType {
		return applyAmsterdamMessage(config, statedb, header, msg, gp, evm, precompileAddrs, blobCost, blobMaxCost, options, balTracker)
	}
	// Validate and consume gas from the pool
	if err := gp.SubGas(msg.GasLimit); err != nil {
		return nil, err
	}

	// Validate nonce
	stateNonce := statedb.GetNonce(msg.From)
	if msg.Nonce < stateNonce {
		gp.AddGas(msg.GasLimit)
		return nil, fmt.Errorf("%w: address %v, tx nonce: %d, state nonce: %d", ErrNonceTooLow, msg.From, msg.Nonce, stateNonce)
	}
	if msg.Nonce > stateNonce {
		gp.AddGas(msg.GasLimit)
		return nil, fmt.Errorf("%w: address %v, tx nonce: %d, state nonce: %d", ErrNonceTooHigh, msg.From, msg.Nonce, stateNonce)
	}

	// EIP-3607: Reject transactions from senders with deployed code.
	// Only EOAs (externally owned accounts) can originate transactions.
	// Exception: accounts with EIP-7702 delegation designators (0xef0100 prefix)
	// are allowed to send transactions since they are still EOAs that have
	// delegated their code execution.
	// EIP-8141: Frame transactions allow smart contract senders (the whole point
	// of account abstraction via VERIFY/APPROVE).
	if !options.simulation && msg.TxType != types.FrameTxType {
		if codeHash := statedb.GetCodeHash(msg.From); codeHash != (types.Hash{}) && codeHash != types.EmptyCodeHash {
			// Check if the sender has EIP-7702 delegated code, which is allowed.
			if code := statedb.GetCode(msg.From); !types.HasDelegationPrefix(code) {
				gp.AddGas(msg.GasLimit)
				return nil, fmt.Errorf("sender not an EOA: address %v, codehash: %v", msg.From, codeHash)
			}
		}
	}

	// EIP-1559 (London+): validate gas fee caps for ALL transaction types.
	// For legacy/access-list txs, GasFeeCap and GasTipCap both equal GasPrice,
	// so the tip > cap check always passes, but the baseFee check still applies.
	isEIP1559Tx := msg.TxType >= types.DynamicFeeTxType
	if header.BaseFee != nil && header.BaseFee.Sign() > 0 {
		if msg.GasFeeCap != nil && msg.GasTipCap != nil {
			// Reject if MaxPriorityFeePerGas > MaxFeePerGas.
			if msg.GasFeeCap.Cmp(msg.GasTipCap) < 0 {
				gp.AddGas(msg.GasLimit)
				return nil, fmt.Errorf("max priority fee per gas higher than max fee per gas: tip %s, cap %s", msg.GasTipCap, msg.GasFeeCap)
			}
			// Reject if MaxFeePerGas < BaseFee (applies to all tx types under London).
			if msg.GasFeeCap.Cmp(header.BaseFee) < 0 && !(options.simulation && !options.validation && msg.GasFeeCap.Sign() == 0 && msg.GasTipCap.Sign() == 0) {
				gp.AddGas(msg.GasLimit)
				return nil, fmt.Errorf("max fee per gas less than block base fee: fee %s, baseFee %s", msg.GasFeeCap, header.BaseFee)
			}
		}
	}

	// Calculate effective gas price per EIP-1559.
	gasPrice := msgEffectiveGasPrice(msg, header.BaseFee)
	gasCost := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(msg.GasLimit))

	// EIP-7706: compute calldata gas cost separately.
	var calldataGasCost *big.Int
	if config != nil && config.IsGlamsterdan(header.Time) && header.CalldataExcessGas != nil && options.chargeCalldata(msg) {
		calldataBaseFee := gas.CalcCalldataBaseFeeFromHeader(header)
		calldataGas := types.CalldataTokenGas(msg.Data)
		calldataGasCost = gas.CalldataGasCost(calldataGas, calldataBaseFee)
	} else {
		calldataGasCost = new(big.Int)
	}

	// Balance check: use GasFeeCap (max possible cost) for EIP-1559 txs,
	// effectiveGasPrice for legacy txs. This matches go-ethereum's buyGas.
	balanceGasCost := gasCost
	if isEIP1559Tx && msg.GasFeeCap != nil {
		balanceGasCost = new(big.Int).Mul(msg.GasFeeCap, new(big.Int).SetUint64(msg.GasLimit))
	}
	totalCost := new(big.Int).Add(msg.Value, balanceGasCost)
	totalCost.Add(totalCost, calldataGasCost)
	totalCost.Add(totalCost, blobMaxCost)

	// EIP-8141: Frame transactions collect fees after APPROVE opcode, not upfront.
	// Skip balance check and gas deduction — the payer is determined at runtime
	// via the APPROVE opcode and may differ from the sender.
	if msg.TxType != types.FrameTxType {
		balance := statedb.GetBalance(msg.From)
		if balance.Cmp(totalCost) < 0 {
			gp.AddGas(msg.GasLimit)
			return nil, fmt.Errorf("%w: address %v have %v want %v", ErrInsufficientBalance, msg.From, balance, totalCost)
		}

		// Deduct gas cost + calldata gas cost from sender
		deduction := new(big.Int).Add(gasCost, calldataGasCost)
		deduction.Add(deduction, blobCost)
		statedb.SubBalance(msg.From, deduction)
	}

	isCreate := msg.To == nil

	// Increment nonce (for contract creation, EVM.Create handles it).
	// EIP-8141: FrameTx nonce is incremented after frame execution, not before.
	// EIP-7701: AA transactions manage their own nonce through the SCA's validation
	// and execution phases. The protocol does not increment nonce for AA transactions.
	if !isCreate && msg.TxType != types.FrameTxType && msg.TxType != types.AATxType {
		statedb.SetNonce(msg.From, msg.Nonce+1)
	}

	// EIP-7702: count authorizations for intrinsic gas calculation.
	// Per the spec, we charge PER_EMPTY_ACCOUNT_COST (25000) for each authorization
	// upfront, then refund PER_EMPTY_ACCOUNT_COST - PER_AUTH_BASE_COST (12500)
	// for each authorization that targets an existing account.
	var authCount uint64
	var existingAuths []types.Address // track existing authorities for refund
	if msg.TxType == types.SetCodeTxType && len(msg.AuthList) > 0 {
		authCount = uint64(len(msg.AuthList))
		for i := range msg.AuthList {
			authority, err := eips.RecoverAuthority(&msg.AuthList[i])
			if err != nil {
				continue
			}
			// Track if authority already exists (for refund during authorization processing)
			if statedb.Exist(authority) && !statedb.Empty(authority) {
				existingAuths = append(existingAuths, authority)
			}
		}
	}

	// Compute intrinsic gas (includes access list costs per EIP-2930
	// and EIP-7702 authorization costs).
	isGlamsterdan := config != nil && config.IsGlamsterdan(header.Time)
	var igas uint64
	if isGlamsterdan {
		// EIP-2780: reduced intrinsic gas (4500 base).
		hasValue := msg.Value != nil && msg.Value.Sign() > 0
		toExists := msg.To != nil && statedb.Exist(*msg.To)
		igas = intrinsicGasGlamst(msg.Data, isCreate, hasValue, toExists, authCount)
		// EIP-7981/8038: Glamsterdam access list gas.
		igas += accessListGasGlamst(msg.AccessList)
	} else {
		isShanghaiForIgas := config != nil && config.IsMerge() && config.IsShanghai(header.Time)
		igas = intrinsicGas(msg.Data, isCreate, isShanghaiForIgas, authCount)
		igas += accessListGas(msg.AccessList)
	}

	// EIP-7623/7976: the gas limit must cover both intrinsic gas and the
	// calldata floor. Only the intrinsic cost is deducted before execution.
	requiredGas := igas
	// This prevents post-execution floor adjustment from exceeding gas limit.
	if config != nil && config.IsPrague(header.Time) {
		var floor uint64
		if isGlamsterdan {
			// EIP-7976: increased calldata floor + EIP-7981: access list floor
			floor = calldataFloorGasGlamst(msg.Data, msg.AccessList, isCreate)
		} else {
			floor = calldataFloorGas(msg.Data, isCreate)
		}
		requiredGas = max(igas, floor)
	}

	if requiredGas > msg.GasLimit {
		// Intrinsic gas exceeds gas limit — return as error (matching go-ethereum).
		gp.AddGas(msg.GasLimit)
		return nil, fmt.Errorf("intrinsic gas too low: have %d, want %d", msg.GasLimit, requiredGas)
	}

	gasLeft := msg.GasLimit - igas

	// EIP-7928: inject BAL tracker so opcodes record state accesses.
	if len(balTracker) > 0 && balTracker[0] != nil {
		evm.SetBALTracker(balTracker[0], 0)
	}

	// GAP-2.1: attach per-dimension gas tracker under Glamsterdam so that
	// SSTORE state-creation premiums are routed to DimStorage.
	var dimUsage *vm.TxDimGasUsage
	if isGlamsterdan {
		dimUsage = &vm.TxDimGasUsage{}
		evm.SetDimGasUsage(dimUsage)
	}

	// GAP-1.2/1.3: seed the state-creation gas reservoir from execution gas.
	// Under Glamsterdam, a fraction of gasLeft is reserved for SSTORE/CREATE
	// state-creation ops; the reservoir is forwarded to sub-calls intact.
	if isGlamsterdan {
		_, reservoir := vm.InitReservoir(gasLeft, vm.DefaultReservoirConfig())
		evm.SetInitialReservoir(reservoir)
	}

	evm.TxContext.GasPrice = gasPrice

	// Pre-warm EIP-2930 access list: mark sender, destination, coinbase, and precompiles as warm.
	statedb.AddAddressToAccessList(msg.From)
	if msg.To != nil {
		statedb.AddAddressToAccessList(*msg.To)
	}
	statedb.AddAddressToAccessList(header.Coinbase)
	// Warm all active precompile addresses per EIP-2929.
	for addr := range precompileAddrs {
		statedb.AddAddressToAccessList(addr)
	}
	for _, tuple := range msg.AccessList {
		statedb.AddAddressToAccessList(tuple.Address)
		for _, key := range tuple.StorageKeys {
			statedb.AddSlotToAccessList(tuple.Address, key)
		}
	}

	// EIP-7702: process authorization list for SetCode (type 0x04) transactions.
	// Per the spec, authorizations are processed before main EVM execution.
	// The authorization list sets delegation code on signer accounts.
	if msg.TxType == types.SetCodeTxType && len(msg.AuthList) > 0 {
		var chainID *big.Int
		if config != nil && config.ChainID != nil {
			chainID = config.ChainID
		}
		if err := eips.ProcessAuthorizations(statedb, msg.AuthList, chainID); err != nil {
			return nil, fmt.Errorf("processing EIP-7702 authorizations: %w", err)
		}
	}

	// EIP-7702 warms the final transaction destination's delegation target
	// after processing all authorizations. Reentrant code sees that access.
	if msg.To != nil && config.IsPrague(header.Time) {
		if target, delegated := types.ParseDelegation(statedb.GetCode(*msg.To)); delegated {
			statedb.AddAddressToAccessList(target)
		}
	}

	var (
		execErr      error
		returnData   []byte
		gasRemaining uint64
		contractAddr types.Address

		// EIP-8141: frame gas payer and per-frame outcomes, surfaced on the
		// execution result and receipt.
		framePayer   types.Address
		frameResults []types.FrameResult
	)

	// EIP-8141: frame transaction execution context (set when executing a FrameTx).
	var frameCtx *eips.FrameExecutionContext

	if msg.TxType == types.FrameTxType && len(msg.Frames) > 0 {
		// EIP-8141: execute as frame transaction.
		frameTx := &types.FrameTx{
			Nonce:  new(big.Int).SetUint64(msg.Nonce),
			Sender: msg.FrameSender,
			Frames: msg.Frames,
		}
		if msg.GasFeeCap != nil {
			frameTx.MaxFeePerGas = new(big.Int).Set(msg.GasFeeCap)
		}
		if msg.GasTipCap != nil {
			frameTx.MaxPriorityFeePerGas = new(big.Int).Set(msg.GasTipCap)
		}

		// Set up the EVM FrameContext for TXPARAM* and APPROVE opcodes.
		evm.FrameCtx = &vm.FrameContext{
			Sender:         msg.FrameSender,
			Nonce:          new(big.Int).SetUint64(msg.Nonce),
			TxType:         uint64(types.FrameTxType),
			MaxPriorityFee: msg.GasTipCap,
			MaxFee:         msg.GasFeeCap,
			MaxCost:        eips.MaxFrameTxCost(frameTx),
			BlobCount:      uint64(len(msg.BlobHashes)),
			SigHash:        types.ComputeFrameSigHash(frameTx),
		}
		// Populate vm.Frame entries for TXPARAM introspection.
		vmFrames := make([]vm.Frame, len(msg.Frames))
		for i, f := range msg.Frames {
			var target types.Address
			if f.Target != nil {
				target = *f.Target
			} else {
				target = msg.FrameSender
			}
			vmFrames[i] = vm.Frame{
				Mode:     uint64(f.Mode),
				Target:   target,
				GasLimit: f.GasLimit,
				Data:     f.Data,
			}
		}
		evm.FrameCtx.Frames = vmFrames

		stateNonceForFrame := statedb.GetNonce(msg.FrameSender)

		callFn := func(caller, target types.Address, frameGasLimit uint64, data []byte, mode uint8, frameIndex int) (uint64, uint64, []*types.Log, bool, uint8, error) {
			// EIP-8141: clear transient storage between frames for isolation.
			if frameIndex > 0 {
				statedb.ClearTransientStorage()
			}

			// Update the current frame index in the EVM context.
			evm.FrameCtx.CurrentFrameIndex = uint64(frameIndex)

			// Reset per-frame APPROVE tracking before each frame call.
			if evm.FrameCtx != nil {
				evm.FrameCtx.ApproveCalledThisFrame = false
			}

			// Cap frame gas to remaining gas.
			availGas := gasLeft
			for j := 0; j < frameIndex; j++ {
				if j < len(msg.Frames) {
					availGas -= msg.Frames[j].GasLimit
				}
			}
			if frameGasLimit > availGas {
				frameGasLimit = availGas
			}

			// EIP-8141: VERIFY frames use StaticCall to prevent state modifications (GAP-2).
			var remainGas uint64
			var callErr error
			if mode == types.ModeVerify {
				_, remainGas, callErr = evm.StaticCall(caller, target, data, frameGasLimit)
			} else {
				_, remainGas, callErr = evm.Call(caller, target, data, frameGasLimit, new(big.Int))
			}
			status := uint64(types.ReceiptStatusSuccessful)
			if callErr != nil {
				status = uint64(types.ReceiptStatusFailed)
			}

			// Check if APPROVE was called during this frame using explicit tracking
			// fields set by opApprove. This correctly distinguishes APPROVE(2) from
			// separate APPROVE(0)+APPROVE(1) calls.
			approved := false
			var approveScope uint8
			if evm.FrameCtx != nil && evm.FrameCtx.ApproveCalledThisFrame {
				approved = true
				approveScope = evm.FrameCtx.LastApproveScope
			}

			// Update frame status in vm context for TXPARAM(0x15) introspection.
			if frameIndex < len(evm.FrameCtx.Frames) {
				evm.FrameCtx.Frames[frameIndex].Status = status
			}

			gasUsed := frameGasLimit - remainGas
			// Collect logs emitted during this frame using the actual tx hash
			// so they match the key set by SetTxContext.
			logs := statedb.GetLogs(msg.TxHash)
			return status, gasUsed, logs, approved, approveScope, callErr
		}

		var frameErr error
		frameCtx, frameErr = eips.ExecuteFrameTx(frameTx, stateNonceForFrame, callFn)
		if frameErr != nil {
			execErr = frameErr
			gasRemaining = 0
		} else {
			// Calculate remaining gas after all frame execution.
			var totalFrameGasUsed uint64
			for _, fr := range frameCtx.FrameResults {
				totalFrameGasUsed += fr.GasUsed
			}
			if totalFrameGasUsed >= gasLeft {
				gasRemaining = 0
			} else {
				gasRemaining = gasLeft - totalFrameGasUsed
			}

			// EIP-8141: increment nonce after successful frame execution with sender approval.
			if frameCtx.SenderApproved {
				statedb.SetNonce(msg.FrameSender, msg.Nonce+1)
			}
			framePayer = frameCtx.Payer
			frameResults = frameCtx.FrameResults

			// EIP-8141: collect the total gas cost from the payer. Frame txs
			// are never pre-charged; the APPROVE(1)/(2) balance check in the
			// VM gates the approval, and the gas cost is collected here.
			// Unused gas is refunded to the payer further below.
			gasCostTransfer := new(big.Int).Add(gasCost, calldataGasCost)
			if frameCtx.PayerApproved && frameCtx.Payer != (types.Address{}) {
				statedb.SubBalance(frameCtx.Payer, gasCostTransfer)
				// AA-1.3: if the payer's balance went negative, they failed to cover
				// gas — slash the paymaster.
				if msg.Slasher != nil {
					if b := statedb.GetBalance(frameCtx.Payer); b.Sign() < 0 {
						_ = msg.Slasher.SlashOnBadSettlement(frameCtx.Payer)
					}
				}
			}
		}
	} else if isCreate {
		// Contract creation: run EVM Create
		var ret []byte
		ret, contractAddr, gasRemaining, execErr = evm.Create(msg.From, msg.Data, gasLeft, msg.Value)
		returnData = ret
	} else {
		// Call (handles precompiles, contracts, and simple value transfers).
		// evm.Call performs value transfer, precompile dispatch, and code
		// execution internally, matching go-ethereum's behavior.
		returnData, gasRemaining, execErr = evm.Call(msg.From, *msg.To, msg.Data, gasLeft, msg.Value)
	}

	if err := evm.LocalFailure(); err != nil {
		return nil, err
	}
	// Calculate gas used = intrinsic + (gasLeft - gasRemaining)
	gasUsed := igas + (gasLeft - gasRemaining)

	// EIP-7778: block gas accounting uses pre-refund gas.
	gasUsedBeforeRefund := gasUsed

	// Apply refund (EIP-3529: max refund = gasUsed / 5)
	// Under Glamsterdam, SSTORE no longer issues refunds (EIP-7778, handled
	// by opSstoreGlamst), but other refund sources still apply to user gas.
	rawRefund := statedb.GetRefund()
	refund := rawRefund
	maxRefund := gasUsed / 5
	if refund > maxRefund {
		refund = maxRefund
	}
	gasUsed -= refund

	// EIP-7623/7976: apply calldata floor gas (Prague+).
	// The floor cost ensures a minimum gas charge for transactions with
	// significant calldata, incentivizing blob usage over calldata.
	if config != nil && config.IsPrague(header.Time) {
		var floor uint64
		if isGlamsterdan {
			// EIP-7976/7981: Glamsterdam calldata/access-list floor.
			floor = calldataFloorGasGlamst(msg.Data, msg.AccessList, isCreate)
		} else {
			floor = calldataFloorGas(msg.Data, isCreate)
		}
		if floor > gasUsed {
			gasUsed = floor
		}
		// EIP-7778: block accounting also uses the floor if higher.
		if floor > gasUsedBeforeRefund {
			gasUsedBeforeRefund = floor
		}
	}

	// Refund remaining gas — to payer if a sponsored frame tx, otherwise to sender (GAP-1).
	remainingGas := msg.GasLimit - gasUsed
	if remainingGas > 0 {
		refundAmount := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(remainingGas))
		refundRecipient := msg.From
		if frameCtx != nil && frameCtx.Payer != (types.Address{}) && frameCtx.Payer != msg.From {
			refundRecipient = frameCtx.Payer
		}
		statedb.AddBalance(refundRecipient, refundAmount)
	}

	// Return unused gas to the pool.
	// EIP-7778: under Glamsterdam, block gas pool uses pre-refund gas
	// to prevent block gas limit circumvention via refund exploitation.
	if isGlamsterdan {
		blockRemainingGas := msg.GasLimit - gasUsedBeforeRefund
		gp.AddGas(blockRemainingGas)
	} else {
		gp.AddGas(remainingGas)
	}

	// Pay tip to coinbase (EIP-1559: effective_tip * gasUsed goes to block producer).
	if header.BaseFee != nil && header.BaseFee.Sign() > 0 {
		tip := new(big.Int).Sub(gasPrice, header.BaseFee)
		if tip.Sign() > 0 {
			tipPayment := new(big.Int).Mul(tip, new(big.Int).SetUint64(gasUsed))
			statedb.AddBalance(header.Coinbase, tipPayment)
		}

	} else {
		// Pre-EIP-1559: all gas payment goes to coinbase.
		coinbasePayment := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasUsed))
		statedb.AddBalance(header.Coinbase, coinbasePayment)
	}

	// EIP-8246 must run after late transaction fee credits.
	evm.FinalizeSelfDestructs()

	// GAP-2.2: capture DimStorage gas used by this transaction.
	var dimStorageGas uint64
	if dimUsage != nil {
		dimStorageGas = dimUsage.DimStorage
	}

	if err := state.ReadError(statedb); err != nil {
		return nil, err
	}
	return &ExecutionResult{
		UsedGas:         gasUsed,
		MaxUsedGas:      gasUsedBeforeRefund,
		GasRefund:       refund,
		BlockGasUsed:    gasUsedBeforeRefund,
		DimStorageGas:   dimStorageGas,
		Err:             execErr,
		ReturnData:      returnData,
		ContractAddress: contractAddr,
		Payer:           framePayer,
		FrameResults:    frameResults,
	}, nil
}

// msgEffectiveGasPrice computes the actual gas price paid per EIP-1559.
// For legacy txs, it returns GasPrice directly.
// For EIP-1559 txs, it returns min(GasFeeCap, BaseFee + GasTipCap).
func msgEffectiveGasPrice(msg *corconfig.Message, baseFee *big.Int) *big.Int {
	if msg.GasFeeCap != nil && baseFee != nil {
		// EIP-1559 transaction
		tip := msg.GasTipCap
		if tip == nil {
			tip = new(big.Int)
		}
		effectivePrice := new(big.Int).Add(baseFee, tip)
		if effectivePrice.Cmp(msg.GasFeeCap) > 0 {
			effectivePrice = new(big.Int).Set(msg.GasFeeCap)
		}
		return effectivePrice
	}
	// Legacy transaction
	if msg.GasPrice != nil {
		return new(big.Int).Set(msg.GasPrice)
	}
	return new(big.Int)
}

// calcBlobBaseFee computes the blob base fee from the excess blob gas.
// Per EIP-4844: blob_base_fee = MIN_BLOB_BASE_FEE * e^(excess_blob_gas / BLOB_BASE_FEE_UPDATE_FRACTION)
// We use the fake exponential approximation from the EIP.
func calcBlobBaseFee(excessBlobGas uint64) *big.Int {
	return fakeExponential(big.NewInt(1), new(big.Int).SetUint64(excessBlobGas), big.NewInt(3338477))
}

// fakeExponential approximates factor * e^(numerator / denominator) using Taylor expansion.
func fakeExponential(factor, numerator, denominator *big.Int) *big.Int {
	i := big.NewInt(1)
	output := new(big.Int)
	accum := new(big.Int).Mul(factor, denominator)
	for accum.Sign() > 0 {
		output.Add(output, accum)
		accum.Mul(accum, numerator)
		accum.Div(accum, new(big.Int).Mul(denominator, i))
		i.Add(i, big.NewInt(1))
	}
	return output.Div(output, denominator)
}

// --- Exported helpers for callers inside core/ ---

// CalldataFloorGas computes the EIP-7623 calldata floor gas (pre-Glamsterdam).
func CalldataFloorGas(data []byte, isCreate bool) uint64 {
	return calldataFloorGas(data, isCreate)
}

// CalldataFloorGasGlamst computes the EIP-7976 calldata floor gas (Glamsterdam+).
func CalldataFloorGasGlamst(data []byte, accessList types.AccessList, isCreate bool) uint64 {
	return calldataFloorGasGlamst(data, accessList, isCreate)
}

// CapturePreState captures balance and nonce values for a transaction's addresses.
func CapturePreState(cfg *corconfig.ChainConfig, statedb state.StateDB, tx *types.Transaction, coinbase types.Address) (map[types.Address]*big.Int, map[types.Address]uint64) {
	return capturePreState(cfg, statedb, tx, coinbase)
}

// BalTrackerOrNil converts a *bal.AccessTracker to vm.BALTracker safely.
func BalTrackerOrNil(t *bal.AccessTracker) vm.BALTracker {
	return balTrackerOrNil(t)
}

// PopulateTracker records balance and nonce changes into the BAL tracker.
func PopulateTracker(tracker *bal.AccessTracker, statedb state.StateDB, preBalances map[types.Address]*big.Int, preNonces map[types.Address]uint64) {
	populateTracker(tracker, statedb, preBalances, preNonces)
}

// CalcBlobBaseFee computes the blob base fee from the excess blob gas.
func CalcBlobBaseFee(excessBlobGas uint64) *big.Int {
	return calcBlobBaseFee(excessBlobGas)
}

// ApplyTransactionInternal is an exported version of applyTransaction for
// callers within the core/ package that need the internal signature.
func ApplyTransactionInternal(cfg *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, tx *types.Transaction, gp *gaspool.GasPool) (*types.Receipt, uint64, error) {
	return applyTransaction(cfg, getHash, statedb, header, tx, gp)
}

// IntrinsicGasGlamst is an exported version of intrinsicGasGlamst for tests.
func IntrinsicGasGlamst(data []byte, isCreate bool, hasValue bool, toExists bool, authCount uint64) uint64 {
	return intrinsicGasGlamst(data, isCreate, hasValue, toExists, authCount)
}

// IntrinsicGas is an exported version of intrinsicGas for tests.
func IntrinsicGas(data []byte, isCreate, isShanghai bool, authCount uint64) uint64 {
	return intrinsicGas(data, isCreate, isShanghai, authCount)
}

// CalldataTokens is an exported version of calldataTokens for tests.
func CalldataTokens(data []byte) uint64 {
	return calldataTokens(data)
}

// AccessListDataTokens is an exported version of accessListDataTokens for tests.
func AccessListDataTokens(accessList types.AccessList) uint64 {
	return accessListDataTokens(accessList)
}

// AccessListGasGlamst is an exported version of accessListGasGlamst for tests.
func AccessListGasGlamst(accessList types.AccessList) uint64 {
	return accessListGasGlamst(accessList)
}

// ApplyMessage is an exported version of applyMessage for tests.
func ApplyMessage(cfg *corconfig.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, msg *corconfig.Message, gp *gaspool.GasPool, balTrackers ...vm.BALTracker) (*ExecutionResult, error) {
	return applyMessage(cfg, getHash, statedb, header, msg, gp, balTrackers...)
}

// ValidateBAL is an exported version of validateBAL for tests.
func ValidateBAL(header *types.Header, accessList *bal.BlockAccessList) error {
	return validateBAL(header, accessList)
}

// buildAAUserOp constructs an eips.UserOperation from the on-chain AATx fields.
// Used for pre/post-execution EIP-7701 validation hooks.
func buildAAUserOp(aatx *types.AATx) *eips.UserOperation {
	return &eips.UserOperation{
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
}
