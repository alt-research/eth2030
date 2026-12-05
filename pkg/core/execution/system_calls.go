package execution

import (
	"math/big"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/gas"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

const systemExecutionGas = 30_000_000

// EIP-8037's fixed 16-slot margin uses the selected 1530 CPSB and 64-byte slot.
// The reservoir is separate from the execution budget and never debits a block.
const systemStateGas = 16 * 64 * 1530

func newSystemEVM(cfg *config.ChainConfig, getHash vm.GetHashFunc, db state.StateDB, h *types.Header, overrides ...EVMOverrides) (*vm.EVM, error) {
	context := vm.BlockContext{GetHash: getHash, BlockNumber: h.Number, Time: h.Time, Coinbase: h.Coinbase, GasLimit: h.GasLimit, BaseFee: h.BaseFee, PrevRandao: h.MixDigest, BlobBaseFee: gas.BlobBaseFeeForHeader(cfg, h)}
	evm := vm.NewEVMWithState(context, vm.TxContext{Origin: types.SystemAddress, GasPrice: new(big.Int)}, vm.Config{}, db)
	if _, err := ConfigureBlockEVM(cfg, h, evm); err != nil {
		return nil, err
	}
	for _, override := range overrides {
		override.apply(evm)
	}
	if cfg != nil && cfg.IsMerge() && cfg.IsAmsterdam(h.Time) {
		evm.SetInitialReservoir(systemStateGas)
	}
	return evm, nil
}
func executeSystemCall(evm *vm.EVM, db state.StateDB, address types.Address, input []byte, tracker *bal.AccessTracker) ([]byte, error) {
	return executeSystemCallScoped(evm, db, address, input, tracker, true)
}

// Latest adoption shares creation/deletion and last-write origin journals for
// protocol calls at one BAL index. Only the pending-code flush is per call.
func startSystemCallGroup(db state.StateDB) {
	db.ClearAccessList()
	db.ClearTransientStorage()
	db.SubRefund(db.GetRefund())
	if original, ok := db.(interface{ FinalizePreState() }); ok {
		original.FinalizePreState()
	}
}

func finishSystemCallGroup(evm *vm.EVM, db state.StateDB, tracker *bal.AccessTracker) {
	evm.FinalizeSelfDestructs()
	db.Finalise(evm.GetForkRules().IsEIP158)
	if tracker != nil {
		tracker.Reconcile(db)
	}
	db.ClearAccessList()
	db.ClearTransientStorage()
	db.SubRefund(db.GetRefund())
}

func executeSystemCallScoped(evm *vm.EVM, db state.StateDB, address types.Address, input []byte, tracker *bal.AccessTracker, standalone bool) ([]byte, error) {
	if standalone {
		startSystemCallGroup(db)
	} else {
		db.ClearTransientStorage()
	}
	if evm.GetForkRules().IsEIP8298Latest {
		evm.SetInitialReservoir(systemStateGas)
	}
	db.SetTxContext(types.Hash{}, 0)
	db.AddAddressToAccessList(address)
	if tracker != nil {
		tracker.RecordAddressTouch(address)
		evm.SetBALTracker(tracker, 0)
	}
	output, _, err := evm.Call(types.SystemAddress, address, input, systemExecutionGas, new(big.Int))
	if local := evm.LocalFailure(); local != nil {
		return nil, local
	}
	if standalone {
		finishSystemCallGroup(evm, db, tracker)
	} else {
		db.ClearTransientStorage()
	}
	return output, err
}

// ApplyPreExecutionSystems is shared by construction and import. It executes
// actual code, so absent or custom allocations cannot be silently replaced by
// the mainnet direct-storage optimization. Neither operation runs at genesis.
func ApplyPreExecutionSystems(cfg *config.ChainConfig, getHash vm.GetHashFunc, db state.StateDB, h *types.Header, tracker *bal.AccessTracker, overrides ...EVMOverrides) error {
	if cfg == nil || h.Number == nil || h.Number.Sign() == 0 {
		return nil
	}
	type operation struct {
		address types.Address
		input   []byte
	}
	var operations []operation
	if cfg.IsCancun(h.Time) && h.ParentBeaconRoot != nil {
		operations = append(operations, operation{eips.BeaconRootAddress, h.ParentBeaconRoot.Bytes()})
	}
	if cfg.IsPrague(h.Time) {
		operations = append(operations, operation{eips.HistoryStorageAddress, h.ParentHash.Bytes()})
	}
	var group *vm.EVM
	if cfg.IsLatestAdoption(h.Time) && len(operations) != 0 {
		var err error
		group, err = newSystemEVM(cfg, getHash, db, h, overrides...)
		if err != nil {
			return err
		}
		startSystemCallGroup(db)
		defer finishSystemCallGroup(group, db, tracker)
	}
	for _, operation := range operations {
		evm := group
		if evm == nil {
			var err error
			evm, err = newSystemEVM(cfg, getHash, db, h, overrides...)
			if err != nil {
				return err
			}
		}
		_, _ = executeSystemCallScoped(evm, db, operation.address, operation.input, tracker, group == nil)
	}
	return nil
}
