package execution

import (
	"fmt"
	"testing"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/types"
	gethcommon "github.com/ethereum/go-ethereum/common"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestLatestAdoptionProtocolCallsShareCreationAndDeletionScope(t *testing.T) {
	for _, post := range []bool{false, true} {
		for _, deleted := range []bool{false, true} {
			t.Run(fmt.Sprintf("post-%t-deleted-%t", post, deleted), func(t *testing.T) {
				_, db, cfg, h := proofFixture12714(t)
				cfg.Proof12714Time, cfg.Proof12714Verifiers = nil, nil
				zero := uint64(0)
				cfg.EIP8298Time, cfg.EIP8298DeferredTime, cfg.EIP8298Revision = &zero, &zero, config.DeferredAdoptionRevision
				first, second := eips.BeaconRootAddress, eips.HistoryStorageAddress
				if post {
					first, second = types.WithdrawalRequestAddress, types.ConsolidationRequestAddress
				}
				child := types.Address(gethcrypto.CreateAddress(gethcommon.Address(first), 0))
				template, observer := types.Address{19: 0x81}, types.Address{19: 0x82}
				db.SetCode(template, []byte{0})
				init := []byte{0x60, 1, 0x5f, 0xf3} // Install one STOP byte.
				if deleted {
					init = append([]byte{0x73}, template[:]...)
					init = append(init, 0xa7, 0x50, 0x73)
					init = append(init, first[:]...)
					init = append(init, 0xff)
				}
				factory := []byte{0x60, byte(len(init)), 0x61, 0, 0, 0x5f, 0x39, 0x60, byte(len(init)), 0x5f, 0x5f, 0xf0, 0x50, 0}
				factory[3], factory[4] = byte(len(factory)>>8), byte(len(factory))
				db.SetCode(first, append(factory, init...))
				// The second protocol call must still see code before deletion,
				// but may not adopt from a source created by the first call.
				observe := append([]byte{0x73}, child[:]...)
				observe = append(observe, 0x3b, 0x60, 1, 0x55, 0x73)
				observe = append(observe, child[:]...)
				observe = append(observe, 0xa7, 0x5f, 0x55, 0)
				db.SetCode(observer, observe)
				db.SetState(observer, types.Hash{}, types.Hash{31: 7})
				call := []byte{0x5f, 0x5f, 0x5f, 0x5f, 0x5f, 0x73}
				call = append(call, observer[:]...)
				call = append(call, 0x62, 0x0f, 0x42, 0x40, 0xf1, 0x50, 0)
				db.SetCode(second, call)
				tracker := bal.NewTracker()
				if post {
					db.SetCode(types.BuilderDepositRequestAddress, []byte{0})
					db.SetCode(types.BuilderExitRequestAddress, []byte{0})
					if _, err := collectRequests(cfg, nil, db, h, nil, tracker); err != nil {
						t.Fatal(err)
					}
				} else {
					h.ParentBeaconRoot = new(types.Hash)
					if err := ApplyPreExecutionSystems(cfg, nil, db, h, tracker); err != nil {
						t.Fatal(err)
					}
				}
				if db.GetState(observer, types.Hash{}) != (types.Hash{}) || db.GetState(observer, types.Hash{31: 1}) != (types.Hash{31: 1}) || string(db.GetCode(observer)) != string(observe) {
					t.Fatal("system calls split creation scope or finalized deletion before the group ended")
				}
				if db.Exist(child) == deleted {
					t.Fatal("wrong final deletion boundary", deleted)
				}
				if deleted {
					for _, entry := range tracker.Build(0).Entries {
						if entry.Address == child && entry.CodeChange != nil {
							t.Fatal("deleted account retained BAL code change")
						}
					}
				}
			})
		}
	}
}

func TestLatestAdoptionProtocolCallsPreserveTransactionGasState(t *testing.T) {
	_, db, cfg, h := proofFixture12714(t)
	cfg.Proof12714Time, cfg.Proof12714Verifiers = nil, nil
	zero := uint64(0)
	cfg.EIP8298Time, cfg.EIP8298DeferredTime, cfg.EIP8298Revision = &zero, &zero, config.DeferredAdoptionRevision
	address := types.Address{19: 0x83}
	db.SetCode(address, []byte{0x5f, 0x35, 0x5f, 0x55, 0})
	db.SetState(address, types.Hash{}, types.Hash{31: 1})
	db.FinalizePreState()
	evm, err := newSystemEVM(cfg, nil, db, h)
	if err != nil {
		t.Fatal(err)
	}
	defer finishSystemCallGroup(evm, db, nil)
	for _, value := range []byte{2, 1} {
		input := types.Hash{31: value}
		if _, err := executeSystemCallScoped(evm, db, address, input[:], nil, false); err != nil {
			t.Fatal(err)
		}
	}
	if db.GetState(address, types.Hash{}) != (types.Hash{31: 1}) || db.GetCommittedState(address, types.Hash{}) != (types.Hash{31: 1}) || db.GetRefund() != 10000 {
		t.Fatal("same-index calls reset transaction-start storage or refund state", db.GetCommittedState(address, types.Hash{}), db.GetRefund())
	}
}
