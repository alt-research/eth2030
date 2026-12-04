package txpool

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

func TestLatestAdoptionPoolMutableHelpersAndImmutableProxies(t *testing.T) {
	pool, db, cfg := dependencyPool8504()
	zero := uint64(0)
	cfg.AmsterdamTime, cfg.GlamsterdanTime, cfg.EIP8298Time, cfg.EIP8298DeferredTime = &zero, &zero, &zero, &zero
	cfg.EIP8298Revision = config.DeferredAdoptionRevision
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	pool.SetForkRules(cfg, 100)
	proxy := types.Address{18: 0xaa, 19: 1}
	db.SetCode(proxy, []byte{byte(vm.STOP), byte(vm.DELEGATECALL)})
	var first *types.Transaction
	for i := 0; i < MaxProxyDependents8298+1; i++ {
		sender := types.Address{19: byte(i + 0xa0)}
		db.AddBalance(sender, big.NewInt(100000000))
		code := append([]byte{byte(vm.PUSH20)}, proxy[:]...)
		code = append(code, byte(vm.EXTCODEHASH), byte(vm.POP), 0x60, 3, 0x5f, 0x5f, byte(vm.APPROVE))
		db.SetCode(sender, code)
		tx := types.NewTransaction(&types.FrameTx8141{ChainID: big.NewInt(1337), Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: []types.Frame8141{{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}})
		if i == 0 {
			first = tx
		}
		if err := pool.AddRemote(tx); err != nil {
			t.Fatal("latest own-code restriction must not impose the historical proxy quota", i, err)
		}
	}
	db.SetCode(proxy, []byte{byte(vm.STOP), byte(vm.SETCODEFROM)})
	pool.Reset(db, &types.Header{Time: 101, Number: big.NewInt(1), GasLimit: 30000000, BaseFee: big.NewInt(1)})
	if pool.Count() != 0 {
		t.Fatal("mutable helper retained validation dependents")
	}
	db.SetCode(proxy, []byte{byte(vm.PUSH1), byte(vm.SETCODEFROM), byte(vm.STOP)})
	if err := pool.AddRemote(first); err != nil {
		t.Fatal("PUSH immediate made helper mutable", err)
	}
	pool.Remove(first.Hash())
	db.SetCode(proxy, []byte{byte(vm.STOP), byte(vm.DELEGATECALL)})
	pool.Reset(db, &types.Header{Time: 100, Number: big.NewInt(0), GasLimit: 30000000, BaseFee: big.NewInt(1)})
	if err := pool.AddRemote(first); err != nil {
		t.Fatal("reorg did not restore immutable helper", err)
	}
}
