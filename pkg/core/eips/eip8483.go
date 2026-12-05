package eips

import (
	"bytes"
	_ "embed"
	"errors"

	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

// Exact EIP-8483 edba685d7f bytecode. Verification runs inside the EVM;
// no native verifier or registration admission shortcut replaces this code.
//
//go:embed contracts/eip8483-edba685d/validator_runtime.bin
var pqValidatorRuntime []byte

//go:embed contracts/eip8483-edba685d/validator_init.bin
var pqValidatorInit []byte

//go:embed contracts/eip8483-edba685d/builder_runtime.bin
var pqBuilderRuntime []byte

//go:embed contracts/eip8483-edba685d/builder_init.bin
var pqBuilderInit []byte

func PQValidatorRegistrationRuntime() []byte  { return bytes.Clone(pqValidatorRuntime) }
func PQValidatorRegistrationInitCode() []byte { return bytes.Clone(pqValidatorInit) }
func PQBuilderRegistrationRuntime() []byte    { return bytes.Clone(pqBuilderRuntime) }
func PQBuilderRegistrationInitCode() []byte   { return bytes.Clone(pqBuilderInit) }

// ApplyPQRegistrationGenesis allocates contracts only for an explicitly owned
// genesis. Addresses are network parameters, not finalized Ethereum addresses.
// Existing allocations, including deliberately empty accounts, are preserved.
// Never call this while importing state or activating a fork.
func ApplyPQRegistrationGenesis(db state.StateDB, validator, builder types.Address) error {
	if validator.IsZero() || builder.IsZero() || validator == builder {
		return errors.New("PQ registration requires two distinct nonzero devnet addresses")
	}
	excess := types.Hash{}
	for i := range excess {
		excess[i] = 255
	}
	excess[31] = 254
	for _, item := range []struct {
		address types.Address
		code    []byte
	}{
		{validator, pqValidatorRuntime}, {builder, pqBuilderRuntime},
	} {
		if db.Exist(item.address) {
			continue
		}
		db.CreateAccount(item.address)
		db.SetNonce(item.address, 1)
		db.SetCode(item.address, bytes.Clone(item.code))
		db.SetState(item.address, types.Hash{}, excess)
	}
	return nil
}
