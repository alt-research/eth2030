package execution

import (
	"fmt"
	"math/big"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

// FinalizeBlockExecution applies withdrawals and collects EIP-7685 requests
// on the block's working state. Builders and replayers share this transition.
func FinalizeBlockExecution(cfg *config.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, withdrawals []*types.Withdrawal, receipts []*types.Receipt, blockBAL *bal.BlockAccessList, overrides ...EVMOverrides) (types.Requests, error) {
	snapshot := statedb.Snapshot()
	var tracker *bal.AccessTracker
	if blockBAL != nil {
		tracker = bal.NewTracker()
	}
	if cfg != nil && cfg.IsShanghai(header.Time) {
		var before map[types.Address]*big.Int
		if tracker != nil {
			before = make(map[types.Address]*big.Int)
			for _, withdrawal := range withdrawals {
				if withdrawal != nil && before[withdrawal.Address] == nil {
					before[withdrawal.Address] = new(big.Int).Set(statedb.GetBalance(withdrawal.Address))
				}
			}
		}
		ProcessWithdrawals(statedb, withdrawals)
		for address, balance := range before {
			tracker.RecordAddressTouch(address)
			if after := statedb.GetBalance(address); after.Cmp(balance) != 0 {
				tracker.RecordBalanceChange(address, balance, after)
			}
		}
	}

	requests, err := collectRequests(cfg, getHash, statedb, header, receipts, tracker, overrides...)
	if err != nil {
		statedb.RevertToSnapshot(snapshot)
		return nil, err
	}
	if blockBAL != nil {
		for _, entry := range tracker.Build(uint64(len(receipts) + 1)).Entries {
			blockBAL.AddEntry(entry)
		}
		blockBAL.Sort()
	}
	return requests, nil
}

// ProcessRequests collects EIP-6110 events and drains the active request queues.
// Use FinalizeBlockExecution when processing a whole block.
func ProcessRequests(cfg *config.ChainConfig, statedb state.StateDB, header *types.Header, receipts ...*types.Receipt) (types.Requests, error) {
	snapshot := statedb.Snapshot()
	requests, err := collectRequests(cfg, nil, statedb, header, receipts, nil)
	if err != nil {
		statedb.RevertToSnapshot(snapshot)
	}
	return requests, err
}

func collectRequests(cfg *config.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, receipts []*types.Receipt, tracker *bal.AccessTracker, overrides ...EVMOverrides) (types.Requests, error) {
	if cfg == nil || !cfg.IsPrague(header.Time) {
		return nil, nil
	}

	if err := cfg.ValidatePQRegistration(); err != nil {
		return nil, err
	}

	depositAddress := cfg.DepositContractAddress
	if depositAddress.IsZero() {
		depositAddress = types.DepositContractAddress
	}
	deposits, err := types.DepositRequestData(receipts, depositAddress)
	if err != nil {
		return nil, fmt.Errorf("deposit requests: %w", err)
	}
	var requests types.Requests
	if len(deposits) != 0 {
		requests = append(requests, types.NewRequest(types.DepositRequestType, deposits))
	}

	type requestQueue struct {
		address  types.Address
		kind     byte
		required bool
	}
	queues := []requestQueue{
		{types.WithdrawalRequestAddress, types.WithdrawalRequestType, false},
		{types.ConsolidationRequestAddress, types.ConsolidationRequestType, false},
	}
	if cfg.IsAmsterdam(header.Time) {
		queues = append(queues,
			requestQueue{types.BuilderDepositRequestAddress, types.BuilderDepositRequestType, true},
			requestQueue{types.BuilderExitRequestAddress, types.BuilderExitRequestType, true},
		)
	}
	if cfg.IsPQRegistration(header.Time) {
		validatorKind, builderKind, err := cfg.PQRegistration.RequestTypes()
		if err != nil {
			return nil, err
		}
		queues = append(queues,
			requestQueue{cfg.PQRegistration.ValidatorAddress, validatorKind, true},
			requestQueue{cfg.PQRegistration.BuilderAddress, builderKind, true},
		)
	}
	if cfg.IsPQRequests(header.Time) {
		for i, address := range types.PQGenesisRequestAddresses() {
			queues = append(queues, requestQueue{address, byte(7 + i), true})
		}
	}
	var group *vm.EVM
	if cfg.IsLatestAdoption(header.Time) {
		group, err = newSystemEVM(cfg, getHash, statedb, header, overrides...)
		if err != nil {
			return nil, err
		}
		startSystemCallGroup(statedb)
		defer finishSystemCallGroup(group, statedb, tracker)
	}
	for _, queue := range queues {
		if statedb.GetCodeSize(queue.address) == 0 {
			if queue.required || cfg.RequireRequestPredeploys {
				return nil, fmt.Errorf("request type %d: no code at %s", queue.kind, queue.address.Hex())
			}
			continue
		}
		var data []byte
		if group != nil {
			data, err = executeSystemCallScoped(group, statedb, queue.address, nil, tracker, false)
		} else {
			data, err = callRequestQueue(cfg, getHash, statedb, header, queue.address, tracker, overrides...)
		}
		if err != nil {
			return nil, fmt.Errorf("request type %d system call: %w", queue.kind, err)
		}
		// EIP-7685 transports opaque request_data. The predeploy bounds its
		// normal drain rate; SSZ record/count admission belongs to the CL.
		// A successful system call is not an EL failure because custom code
		// returns data outside those CL limits.
		if len(data) != 0 {
			requests = append(requests, types.NewRequest(queue.kind, data))
		}
	}
	return requests, nil
}

func callRequestQueue(cfg *config.ChainConfig, getHash vm.GetHashFunc, statedb state.StateDB, header *types.Header, address types.Address, tracker *bal.AccessTracker, overrides ...EVMOverrides) ([]byte, error) {
	evm, err := newSystemEVM(cfg, getHash, statedb, header, overrides...)
	if err != nil {
		return nil, err
	}
	return executeSystemCall(evm, statedb, address, nil, tracker)
}
