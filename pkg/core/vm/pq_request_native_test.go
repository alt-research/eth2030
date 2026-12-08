package vm

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestNativePQRequestShapeFamilyAndLocalFailureSurviveOverride(t *testing.T) {
	caller, contract := types.Address{19: 0xaa}, types.Address{19: 0xbb}
	for _, override := range []bool{false, true} {
		evm, db := newEIP2929EVM(caller, contract)
		evm.SetForkRules(ForkRules{IsDependency8288: true})
		origin := evm
		if override {
			origin, _ = newEIP2929EVM(caller, contract)
			origin.SetForkRules(ForkRules{IsDependency8288: true})
		}
		precompiles, err := origin.ConfigurePQRequestXMSS(nil, true)
		if err != nil {
			t.Fatal(err)
		}
		evm.SetPrecompiles(precompiles)
		for _, width := range []int{0, 1619, 1621, 2468} {
			output, _, err := evm.StaticCall(caller, PQRequestXMSSAddress, make([]byte, width), PQRequestXMSSGas)
			if err != nil || len(output) != 32 || new(big.Int).SetBytes(output).Sign() != 0 || evm.LocalFailure() != nil {
				t.Fatal("wrong family or malformed input reached backend", width, err)
			}
		}
		if _, _, err := evm.StaticCall(caller, PQRequestXMSSAddress, make([]byte, 1620), PQRequestXMSSGas-1); !errors.Is(err, ErrOutOfGas) || evm.LocalFailure() != nil {
			t.Fatal("underfunded native crypto started", err)
		}
		// Store before a caught STATICCALL using the native1620-byte wire.
		db.SetCode(contract, []byte{0x60, 1, 0x5f, 0x55, 0x5f, 0x5f, 0x61, 0x06, 0x54, 0x5f, 0x61, 0x81, 0xa4, 0x61, 0xff, 0xff, 0xfa, 0x50, 0x00})
		_, _, err = evm.Call(caller, contract, nil, 500000, new(big.Int))
		if !errors.Is(err, dependency8288.ErrUnavailable) || !errors.Is(evm.LocalFailure(), dependency8288.ErrUnavailable) || errors.Is(err, pq8288.ErrUnavailable) {
			t.Fatal("native failure family/context lost", err, evm.LocalFailure())
		}
		if db.GetState(contract, types.Hash{}) != (types.Hash{}) {
			t.Fatal("caught native verifier failure retained state")
		}
		if override && origin.LocalFailure() != nil {
			t.Fatal("native failure journal attached to original EVM")
		}
	}
	evm, _ := newEIP2929EVM(caller, contract)
	evm.SetForkRules(ForkRules{IsPQ8288: true})
	if _, err := evm.ConfigurePQRequestXMSS(nil, true); err == nil {
		t.Fatal("native verifier enabled in legacy family")
	}
}
