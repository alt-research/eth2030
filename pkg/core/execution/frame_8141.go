package execution

import (
	"errors"
	"fmt"
	"math/big"

	corconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/framepay"
	"github.com/eth2030/eth2030/core/frameproof"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

// applyFrame8141 is shared by payload construction, import and historical replay.
func applyFrame8141(config *corconfig.ChainConfig, getHash vm.GetHashFunc, db state.StateDB,
	header *types.Header, transaction *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker, tracing ...vm.Config,
) (_ *types.Receipt, _ uint64, err error) {
	return executeFrame8141(config, getHash, db, header, transaction, gp, tracker, nil, false, nil, tracing...)
}

// ValidateFrame8141Prefix retains the address-only interface for existing callers.
func ValidateFrame8141Prefix(config *corconfig.ChainConfig, db state.StateDB, header *types.Header, tx *types.Transaction, blobBaseFee *big.Int) (types.Address, error) {
	result, err := ValidateFrame8141Dependencies(config, db, header, tx, blobBaseFee, false)
	if err != nil {
		return types.Address{}, err
	}
	return result.Payer, nil
}

// ValidateFrame8141Dependencies validates on an independent snapshot. The local
// paymaster candidate is opt-in and is never identified as upstream bytecode.
func ValidateFrame8141Dependencies(config *corconfig.ChainConfig, db state.StateDB, header *types.Header, tx *types.Transaction, blobBaseFee *big.Int, experimentalPaymasterV1 bool) (*FramePrefixValidation, error) {
	profile, _ := framepay.SelectProfile(experimentalPaymasterV1, false)
	return ValidateFrame8141DependenciesWithPaymaster(config, db, header, tx, blobBaseFee, profile)
}

// ValidateFrame8141DependenciesWithPaymaster pins an explicitly selected local
// PAY runtime profile. Consensus always executes the actual deployed code.
func ValidateFrame8141DependenciesWithPaymaster(config *corconfig.ChainConfig, db state.StateDB, header *types.Header, tx *types.Transaction, blobBaseFee *big.Int, paymasterProfile framepay.Profile, coverage ...*dependency8288.Verified) (*FramePrefixValidation, error) {
	return ValidateFrame8141DependenciesWithContext(config, db, header, tx, blobBaseFee, paymasterProfile, FrameValidationContext{}, coverage...)
}

// FrameValidationContext binds prefix simulation to its actual ancestry and
// local verifier lifecycle. Zero preserves the historical public-pool behavior.
type FrameValidationContext struct {
	GetHash  vm.GetHashFunc
	VMConfig vm.Config
	// InclusionPrefix uses real consensus environment, not public-pool trace
	// restrictions. It requires the explicit native IL genesis profile.
	InclusionPrefix bool
}

// ErrFrameInclusionNeedsBody preserves local-unavailable semantics for callers
// that can only check a prefix. Native IL eligibility may resolve it by checking
// the entire transaction on a disposable state, under the same verifier deadline.
var ErrFrameInclusionNeedsBody = fmt.Errorf("%w: post-payment VERIFY requires body-dependent validity", dependency8288.ErrUnavailable)

// ValidateFrame8141DependenciesWithContext validates only the prefix on an
// isolated snapshot. It never runs EXEC to decide whether an IL omission is owed.
func ValidateFrame8141DependenciesWithContext(config *corconfig.ChainConfig, db state.StateDB, header *types.Header, tx *types.Transaction, blobBaseFee *big.Int, paymasterProfile framepay.Profile, executionContext FrameValidationContext, coverage ...*dependency8288.Verified) (_ *FramePrefixValidation, err error) {
	if executionContext.InclusionPrefix && (config == nil || header == nil || !config.IsNativePQInclusionLists(header.Time)) {
		return nil, errors.New("native IL prefix outside selected profile")
	}
	if header == nil {
		return nil, errors.New("missing Frame header")
	}
	config.BindProofTransaction(tx, header.Time)
	if tx.UsesPQ8288() && !config.IsPQ8288(header.Time) {
		return nil, errors.New("PQ8288 identity on another genesis profile")
	}
	if tx.UsesProofClaims() && !config.IsProofClaims(header.Time) {
		return nil, errors.New("latest PROOF identity on historical profile")
	}
	if !paymasterProfile.Valid() {
		return nil, errors.New("invalid Frame paymaster profile")
	}
	frame, ok := tx.Inner().(*types.FrameTx8141)
	if !ok || header == nil {
		return nil, errors.New("not a canonical Frame validation context")
	}
	if p := frame.ProofProfile12714(); p != nil {
		if config == nil || !config.IsProof12714(header.Time) {
			return nil, errors.New("PROOF profile is not selected")
		}
		if err := config.Validate(); err != nil {
			return nil, err
		}
		if paymasterProfile != framepay.NoPaymaster && paymasterProfile != framepay.Proof12714 && paymasterProfile != framepay.ProofClaims {
			return nil, errors.New("historical paymaster recognition is incompatible with PROOF")
		}
		if config.Proof12714Verifiers.Secp256k1 == framepay.ProofSecp12714 || config.IsProofClaims(header.Time) {
			paymasterProfile = framepay.Proof12714
			if config.IsProofClaims(header.Time) {
				paymasterProfile = framepay.ProofClaims
			}
		}
		if err := PreflightFrameProtocolClaims(config, tx, header.Time, executionContext.VMConfig.Dependency8288Runner); err != nil {
			return nil, err
		}
	}
	if err := frameproof.VerifyTransaction(tx, config.FrameExtensions(header.Time), true); err != nil {
		return nil, err
	}
	if !executionContext.InclusionPrefix {
		if _, err := frame.ValidationPrefix8141WithExtensions(header.Time, config.FrameExtensions(header.Time)); err != nil {
			return nil, err
		}
	}
	var scratch state.StateDB
	if snap, ok := db.(*state.SnapStateDB); ok && !executionContext.InclusionPrefix && frame.IsPublic8288() && executionContext.VMConfig.Dependency8288Runner.StreamingPublic() {
		scratch = snap.FramePrefixCopy()
	} else {
		scratch = db.Dup()
	}
	copied := &frameReadSet{StateDB: scratch, sender: frame.Sender, reads: make(map[FrameDependency]struct{})}
	defer func() {
		if readErr := errors.Join(state.ReadError(copied), state.ReadError(db)); readErr != nil {
			err = readErr
		}
	}()
	copied.SetTxContext(tx.Hash(), 0)
	for _, f := range frame.Frames {
		target := frame.Sender
		if f.Target != nil {
			target = *f.Target
		}
		if !executionContext.InclusionPrefix && f.Mode == types.ModeVerify && f.Flags == types.FrameApprovePayment && paymasterProfile.Matches(copied.GetCode(target)) {
			if (paymasterProfile == framepay.Proof12714 || paymasterProfile == framepay.ProofClaims) && !paymasterProfile.HelperMatches(copied.GetCode(paymasterProfile.HelperAddress())) {
				return nil, errors.New("PROOF paymaster helper runtime mismatch")
			}

			if err := paymasterProfile.ValidatePayUsage(f); err != nil {
				return nil, err
			}
		}
	}
	// Check exact code and complete age/storage predicates even when a malicious
	// runtime would return without executing SLOTNUM or SLOAD.
	for _, f := range frame.Frames {
		if executionContext.InclusionPrefix || !f.IsRecentRootVerifier() {
			continue
		}
		if header.SlotNumber == nil || string(copied.GetCode(types.RecentRootAddress)) != string(types.RecentRootCode) {
			return nil, errors.New("recent-root verifier requires exact runtime and slot")
		}
		refs, _ := types.DecodeRecentRootReferences(f.Data)
		for _, ref := range refs {
			if !ref.IsRecent(*header.SlotNumber) || copied.GetState(types.RecentRootAddress, ref.StorageKey()) != ref.EntryHash() {
				return nil, errors.New("recent-root dependency is not valid")
			}
		}
	}
	recoveries := make(map[FrameSignerRecovery8151]struct{})
	canonicalHash := tx.SigningHash()
	tracing := vm.Config{OnFrameRecovery8151: func(address types.Address, digest types.Hash, paymaster types.Address, pay bool) {
		if address == frame.Sender {
			return
		}
		if !pay {
			paymaster = types.Address{}
		}
		recoveries[FrameSignerRecovery8151{Address: address, Canonical: digest == canonicalHash, Pay: pay, Paymaster: paymaster}] = struct{}{}
	}, FramePaymasterProfile: paymasterProfile,
		OnFrameLegacyNonceRead: func(addr types.Address) { copied.record(addr, FrameNonceDependency, types.Hash{}) }}
	tracing.Context = executionContext.VMConfig.Context
	tracing.Dependency8288Runner = executionContext.VMConfig.Dependency8288Runner
	tracing.PQ8288Runner = executionContext.VMConfig.PQ8288Runner
	if len(coverage) > 0 {
		tracing.Dependency8288Verified = coverage[0]
	}
	receipt, _, err := executeFrame8141PrefixPolicy(config, executionContext.GetHash, copied, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit), nil, nil, true, !executionContext.InclusionPrefix, blobBaseFee, tracing)
	if err != nil {
		return nil, err
	}
	if err := copied.checkPublicBalances(frame.Sender, receipt.Payer); !executionContext.InclusionPrefix && err != nil {
		return nil, err
	}
	if paymasterProfile.Matches(copied.GetCode(receipt.Payer)) {
		// The proposed layout explicitly tracks all four slots, including
		// pending rotation. Values in the result are taken from the pre-state.
		for slot := byte(0); slot < 4; slot++ {
			copied.GetState(receipt.Payer, types.Hash{31: slot})
		}
	}
	result := &FramePrefixValidation{Payer: receipt.Payer, Dependencies: make(map[FrameDependency]string, len(copied.reads))}
	for recovery := range recoveries {
		result.SignerRecoveries = append(result.SignerRecoveries, recovery)
	}
	for dep := range copied.reads {
		result.Dependencies[dep] = dep.Value(db)
	}
	if err := errors.Join(state.ReadError(copied), state.ReadError(db)); err != nil {
		return nil, err
	}
	return result, nil
}

func executeFrame8141(config *corconfig.ChainConfig, getHash vm.GetHashFunc, db state.StateDB,
	header *types.Header, transaction *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker,
	profile *types.FrameTx8250Delta, prefixOnly bool, blobBaseFee *big.Int, tracing ...vm.Config,
) (*types.Receipt, uint64, error) {
	return executeFrame8141PrefixPolicy(config, getHash, db, header, transaction, gp, tracker, profile, prefixOnly, prefixOnly, blobBaseFee, tracing...)
}

func executeFrame8141PrefixPolicy(config *corconfig.ChainConfig, getHash vm.GetHashFunc, db state.StateDB,
	header *types.Header, transaction *types.Transaction, gp *gaspool.GasPool, tracker vm.BALTracker,
	profile *types.FrameTx8250Delta, prefixOnly, publicPrefix bool, blobBaseFee *big.Int, tracing ...vm.Config,
) (_ *types.Receipt, _ uint64, err error) {
	config.BindProofTransaction(transaction, header.Time)
	if transaction.UsesPQ8288() && !config.IsPQ8288(header.Time) {
		return nil, 0, errors.New("PQ8288 identity on another genesis profile")
	}
	if transaction.UsesProofClaims() && !config.IsProofClaims(header.Time) {
		return nil, 0, errors.New("latest PROOF identity on historical profile")
	}
	tx := transaction.Inner().(*types.FrameTx8141)
	// A selected fork alone does not establish dependency validity. This check
	// runs before reservation, nonce/balance reads or any execution effects.
	if tx.HasDependencyFrames8288() && (len(tracing) == 0 || !tracing[0].Dependency8288Verified.AuthorizesFrame(tx)) {
		return nil, 0, errors.New("mode5 execution requires exact verified dependency coverage")
	}
	prepared, err := prepareFrame8141(config, db, header, tx, profile, blobBaseFee)
	if err != nil {
		return nil, 0, err
	}
	profile = prepared.profile
	legacyNonce, budget, payment, blobFee := prepared.legacyNonce, prepared.budget, prepared.payment, prepared.blobFee
	if err := gp.ReserveFrame(budget.ExecutionReservation, budget.StateReservation); err != nil {
		return nil, 0, err
	}
	txSnapshot := db.Snapshot()
	defer func() {
		if err != nil {
			db.RevertToSnapshot(txSnapshot)
			gp.RefundFrame(budget.ExecutionReservation, budget.StateReservation)
		}
	}()
	if original, ok := db.(interface{ FinalizePreState() }); ok {
		original.FinalizePreState()
	}
	txHash := transaction.Hash()
	if profile != nil {
		txHash, err = profile.Hash()
		if err != nil {
			return nil, 0, err
		}
	}
	transaction.SetSender(tx.Sender)
	db.ClearAccessList()
	db.ClearTransientStorage()
	refundBefore := db.GetRefund()
	db.AddAddressToAccessList(tx.Sender)
	db.AddAddressToAccessList(header.Coinbase)
	blockCtx := vm.BlockContext{
		GetHash: getHash, BlockNumber: header.Number, Time: header.Time,
		Coinbase: header.Coinbase, GasLimit: header.GasLimit, BaseFee: header.BaseFee,
		PrevRandao: header.MixDigest, BlobBaseFee: blobFee,
	}
	if header.SlotNumber != nil {
		blockCtx.SlotNumber = *header.SlotNumber
	}
	vmConfig := vm.Config{}
	if len(tracing) > 0 {
		vmConfig = tracing[0]
	}
	if profile := tx.ProofProfile12714(); profile != nil {
		for index := range profile.Frames {
			if profile.IsStripped8288(index) && (!config.IsPQ8288(header.Time) || !vmConfig.PQ8288Verified.MatchesCommitments(header)) {
				return nil, 0, errors.New("stripped proof requires verified matching block commitments")
			}
		}
	}

	if config.IsEIP7906(header.Time) {
		journal := newAssertionState7906(db, txHash)
		db, vmConfig.FrameAssertionTrace = journal, journal.index
	}
	evm := vm.NewEVMWithState(blockCtx, vm.TxContext{
		GasPrice: payment.GasPrice(), BlobHashes: tx.BlobVersionedHashes,
	}, vmConfig, db)
	precompiles, err := ConfigureBlockEVM(config, header, evm)
	if err != nil {
		return nil, 0, err
	}
	for address := range precompiles {
		db.AddAddressToAccessList(address)
	}
	if tracker != nil {
		evm.SetBALTracker(tracker, 0)
	}
	ctx := evm.SetFrameTransaction(tx, payment)
	ctx.NonceProfile, ctx.LegacyNonce = profile, legacyNonce
	ctx.PublicValidation = publicPrefix
	prefixEnd := -1
	if prefixOnly && publicPrefix {
		if profile != nil {
			prefixEnd, err = profile.ValidationPrefix8250WithExtensions(header.Time, config.FrameExtensions(header.Time))
		} else {
			prefixEnd, err = tx.ValidationPrefix8141WithExtensions(header.Time, config.FrameExtensions(header.Time))
		}
		if err != nil {
			return nil, 0, err
		}
	}
	bodySnapshot, bodyStart := -1, 0
	batchSnapshot, batchStart := -1, 0
	var batchExecution []types.FrameGasLimits
	for i := 0; i < len(tx.Frames); i++ {
		frame := tx.Frames[i]
		if frame.Mode == types.ModeSender && !ctx.Approved {
			return nil, 0, errors.New("EIP-8141 sender frame requires execution approval")
		}
		if batchSnapshot < 0 && frame.Flags&types.FrameAtomicBatch != 0 {
			batchStart = i
			batchSnapshot = evm.StateDB.Snapshot()
			batchExecution = nil
		}
		logStart := len(db.GetLogs(txHash))
		db.ClearTransientStorage()
		left, frameErr := evm.RunFrame8141(i)
		if err := evm.LocalFailure(); err != nil {
			return nil, 0, err
		}
		result := types.FrameResult8141{Status: types.ReceiptStatusSuccessful,
			GasUsed: types.FrameGasLimits{Execution: frame.Limits.Execution - left,
				State: ctx.Results[i].GasUsed.State},
		}
		if frameErr != nil {
			result.Status = types.ReceiptStatusFailed
			if frame.Mode == types.ModeVerify || tx.IsPublic8288() && frame.Mode == types.ModeDependency8288 || (tx.ProofProfile12714() != nil && frame.Mode == tx.ProofMode12714()) || (prefixOnly && publicPrefix) {
				return nil, 0, fmt.Errorf("EIP-8141 verify frame %d: %w", i, frameErr)
			}
		} else {
			result.Logs = append([]*types.Log(nil), db.GetLogs(txHash)[logStart:]...)
		}
		if publicPrefix {
			if err := evm.FrameValidationError8141(); err != nil {
				return nil, 0, err
			}
			if frame.Mode == types.ModeVerify && frame.Flags != 0 && ctx.Scopes[i] != frame.Flags {
				return nil, 0, errors.New("Frame prefix did not approve its exact scope")
			}
		}
		ctx.Results[i] = result
		if config.IsEIP7906(header.Time) && tx.IsAssertionFrame7906(i) && frameErr != nil {
			if bodySnapshot < 0 {
				return nil, 0, errors.New("ASSERT failed before payment approval")
			}
			retained := append([]types.FrameResult8141(nil), ctx.Results...)
			evm.StateDB.RevertToSnapshot(bodySnapshot)
			for j := bodyStart; j <= i; j++ {
				ctx.Results[j] = types.FrameResult8141{Status: retained[j].Status, GasUsed: types.FrameGasLimits{Execution: retained[j].GasUsed.Execution}}
			}
			for j := i + 1; j < len(tx.Frames); j++ {
				ctx.Results[j] = types.FrameResult8141{Status: types.FrameStatusSkipped}
			}
			break
		}
		if batchSnapshot >= 0 {
			batchExecution = append(batchExecution, result.GasUsed)
			if frameErr != nil {
				evm.StateDB.RevertToSnapshot(batchSnapshot)
				for j, gas := range batchExecution {
					status := types.ReceiptStatusSuccessful
					if batchStart+j == i {
						status = types.ReceiptStatusFailed
					}
					ctx.Results[batchStart+j] = types.FrameResult8141{Status: status,
						GasUsed: types.FrameGasLimits{Execution: gas.Execution}}
				}
				for i < len(tx.Frames)-1 && tx.Frames[i].Flags&types.FrameAtomicBatch != 0 {
					i++
					ctx.Results[i] = types.FrameResult8141{Status: types.FrameStatusSkipped}
				}
				batchSnapshot = -1
			} else if frame.Flags&types.FrameAtomicBatch == 0 {
				batchSnapshot = -1
			}
		}
		if bodySnapshot < 0 && ctx.Payer != nil && config.IsEIP7906(header.Time) {
			bodyStart, bodySnapshot = i+1, evm.StateDB.Snapshot()
		}
		if ctx.Payer == nil {
			bodySnapshot = -1
		}
		// Latest8141 defines the consensus prefix dynamically: the first
		// completed frame leaving payer set ends it. Earlier DEFAULT/SENDER
		// effects (including their ordinary revert/atomic semantics) belong to
		// that prefix. Public-pool grammar remains its separate stricter policy.
		if prefixOnly && (publicPrefix && i == prefixEnd || !publicPrefix && ctx.Payer != nil) {
			if !publicPrefix {
				for _, later := range tx.Frames[i+1:] {
					if later.Mode == types.ModeVerify {
						// A body VERIFY can invalidate the entire transaction and
						// depend on earlier body effects. Prefix validity alone
						// cannot establish this shape's omission eligibility.
						return nil, 0, ErrFrameInclusionNeedsBody
					}
				}
			}
			if publicPrefix && tx.ValidationDeployIndex8141() >= 0 && db.GetCodeSize(tx.Sender) == 0 {
				return nil, 0, errors.New("Frame deploy did not install sender code")
			}
			payer, err := evm.CheckFrameApproval8141()
			if err != nil {
				return nil, 0, err
			}
			return &types.Receipt{Payer: payer}, 0, nil
		}
	}
	payer, err := evm.CheckFrameApproval8141()
	if err != nil {
		return nil, 0, err
	}
	var executionGas, stateGas uint64
	for _, frame := range ctx.Results {
		executionGas += frame.GasUsed.Execution
		stateGas += frame.GasUsed.State
	}
	beforeRefund := budget.Intrinsic + executionGas + stateGas
	refund := min(db.GetRefund()-refundBefore, beforeRefund/5)
	used := max(beforeRefund-refund, budget.CalldataFloor+stateGas)
	settlement, err := payment.Settle(used)
	if err != nil {
		return nil, 0, err
	}
	evm.StateDB.AddBalance(payer, settlement.Refund)
	evm.StateDB.AddBalance(header.Coinbase, settlement.Tip)
	evm.FinalizeSelfDestructs()
	db.Finalise(config.IsEIP158(header.Number))
	evm.FlushFrameBAL8141()
	blockExecution := max(beforeRefund-stateGas, budget.CalldataFloor)
	gp.RefundFrame(budget.ExecutionReservation-blockExecution, budget.StateReservation-stateGas)
	receipt := types.NewReceipt(types.ReceiptStatusSuccessful, used)
	receipt.Type, receipt.TxHash = types.FrameTxType, txHash
	receipt.GasUsed, receipt.BlockGasUsed = used, blockExecution
	receipt.Payer, receipt.FrameResults8141 = payer, ctx.Results
	receipt.EffectiveGasPrice = payment.GasPrice()
	receipt.BlobGasUsed = uint64(len(tx.BlobVersionedHashes)) * 131072
	if receipt.BlobGasUsed != 0 {
		receipt.BlobGasPrice = blobFee
	}
	receipt.Logs = db.GetLogs(txHash)
	receipt.Bloom = types.LogsBloom(receipt.Logs)
	return receipt, used, nil
}

// ReplayFrame8141 executes authenticated raw Frames using consensus semantics.
// The caller owns the disposable state and any bounded observers/tracers.
func ReplayFrame8141(config *corconfig.ChainConfig, getHash vm.GetHashFunc, db state.StateDB, header *types.Header, tx *types.Transaction, blobBaseFee *big.Int, tracing vm.Config) (*types.Receipt, uint64, error) {
	if _, ok := tx.Inner().(*types.FrameTx8141); !ok {
		return nil, 0, errors.New("canonical Frame required")
	}
	config.BindProofTransaction(tx, header.Time)
	db.SetTxContext(tx.Hash(), 0)
	return executeFrame8141(config, getHash, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit), nil, nil, false, blobBaseFee, tracing)
}
