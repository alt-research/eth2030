package vm

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestPrivateXMSSLocalFailureSurvivesCaughtCallAndOverrideMap(t *testing.T) {
	caller, contract := types.Address{19: 0xaa}, types.Address{19: 0xbb}
	for _, override := range []bool{false, true} {
		evm, db := newEIP2929EVM(caller, contract)
		evm.SetForkRules(ForkRules{IsPQ8288: true})
		origin := evm
		if override {
			origin, _ = newEIP2929EVM(caller, contract)
			origin.SetForkRules(ForkRules{IsPQ8288: true})
		}
		precompiles, err := origin.ConfigurePQRequestXMSS(nil)
		if err != nil {
			t.Fatal(err)
		}
		evm.SetPrecompiles(precompiles)
		// Store before a nested STATICCALL, discard its success and try to
		// continue. Nil worker deliberately exercises a genuine local failure.
		code := []byte{0x60, 1, 0x5f, 0x55, 0x5f, 0x5f, 0x61, 0x09, 0xa4, 0x5f, 0x61, 0x81, 0xa4, 0x61, 0xff, 0xff, 0xfa, 0x50, 0x00}
		db.SetCode(contract, code)
		_, _, err = evm.Call(caller, contract, nil, 500000, new(big.Int))
		if !errors.Is(err, pq8288.ErrUnavailable) || !errors.Is(evm.LocalFailure(), pq8288.ErrUnavailable) {
			t.Fatalf("caught local failure: %v / %v", err, evm.LocalFailure())
		}
		if db.GetState(contract, types.Hash{}) != (types.Hash{}) {
			t.Fatal("caught verification failure retained state")
		}
		if override && origin.LocalFailure() != nil {
			t.Fatal("override retained the other EVM's failure journal")
		}
	}
}

func TestPrivateXMSSMalformedInputAndUnderfundedCallDoNotRequireBackend(t *testing.T) {
	evm, _ := newEIP2929EVM(types.Address{19: 1}, types.Address{19: 2})
	p := pqRequestXMSS{evm: evm}
	output, err := p.Run(make([]byte, 2467))
	if err != nil || len(output) != 32 || new(big.Int).SetBytes(output).Sign() != 0 || evm.LocalFailure() != nil {
		t.Fatal(output, err)
	}
	if _, _, err := runPrecompile(p, make([]byte, 2468), PQRequestXMSSGas-1); !errors.Is(err, ErrOutOfGas) || evm.LocalFailure() != nil {
		t.Fatal("unfunded verification started native work", err)
	}
}
