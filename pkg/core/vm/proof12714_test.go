package vm

import (
	proof "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"testing"
)

func TestProof12714PureCallsAndAccessIsolation(t *testing.T) {
	for _, target := range []byte{4, 0x91} {
		for _, stateCode := range []bool{false, true} {
			db := state.NewMemoryStateDB()
			a := types.Address{19: 0x90}
			db.SetCode(a, []byte{0x5f, 0x5f, 0x5f, 0x5f, 0x60, target, 0x61, 0x20, 0x00, 0xfa, 0x50, 0x00})
			if stateCode {
				db.SetCode(types.Address{19: 4}, types.AddressToDelegation(types.Address{19: 0x92}))
			}
			db.AddAddressToAccessList(a)
			evm := NewEVMWithState(BlockContext{}, TxContext{}, Config{}, db)
			rules := ForkRules{IsProof12714: true, IsPrague: true, IsCancun: true, IsShanghai: true, IsAmsterdam: true}
			evm.SetJumpTable(SelectJumpTable(rules))
			evm.SetForkRules(rules)
			pre, err := evm.ConfigureProof12714(SelectPrecompiles(rules), proof.Verifiers{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: types.HexToAddress("0x1003")})
			if err != nil {
				t.Fatal(err)
			}
			evm.SetPrecompiles(pre)
			p := &types.FrameProof12714{Frames: []types.Frame8141{{Mode: 4, Target: &a, Data: append([]byte{1}, make([]byte, 63)...), Limits: types.FrameGasLimits{Execution: 10000}}}}
			native := types.NewFrameTransaction12714(p).Inner().(*types.FrameTx8141)
			evm.SetFrameTransaction(native, nil)
			root := db.GetRoot()
			left, err := evm.RunFrame8141(0)
			if (err == nil) != (target == 4) {
				t.Fatalf("target=%x code=%v err=%v", target, stateCode, err)
			}
			if left != 0 || db.GetRoot() != root || !db.AddressInAccessList(a) || db.AddressInAccessList(types.Address{19: target}) {
				t.Fatal("proof altered persistent state or ambient access set")
			}
		}
	}
	// Each builtin charges its fixed cost on success and all forwarded gas on failure.
	for _, scheme := range []proof.Scheme{proof.Secp256k1, proof.P256, proof.LeanSPHINCS} {
		p := proofVerifier12714{scheme}
		cost := p.RequiredGas(nil)
		_, left, err := runPrecompile(p, []byte{0}, cost+100)
		if err == nil || left != 0 {
			t.Fatal("builtin failure refunded gas")
		}
	}
}
