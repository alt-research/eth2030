package config

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/types"
)

// PQGenesisRequestContractAlloc is explicit construction input, never an import
// or fork-time patch to state. Callers merge it before publishing genesis.
func PQGenesisRequestContractAlloc() GenesisAlloc {
	return pqGenesisRequestAlloc(pqrequests.PQGenesisRequestRuntime)
}

// NativePQGenesisRequestContractAlloc selects separately frozen SDK0.22 request code.
func NativePQGenesisRequestContractAlloc() GenesisAlloc {
	return pqGenesisRequestAlloc(pqrequests.NativePQGenesisRequestRuntime)
}

func pqGenesisRequestAlloc(runtime func(byte) []byte) GenesisAlloc {
	alloc := make(GenesisAlloc)
	for i, address := range types.PQGenesisRequestAddresses() {
		alloc[address] = GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: runtime(byte(i + 7))}
	}
	return alloc
}

func (g *Genesis) ValidatePQGenesisRequests() error {
	if g == nil || g.Config == nil || !g.Config.IsPQRequests(g.Timestamp) {
		return nil
	}
	expectedAlloc := PQGenesisRequestContractAlloc()
	if g.Config.IsNativePQRequests(g.Timestamp) {
		expectedAlloc = NativePQGenesisRequestContractAlloc()
	}
	for address, expected := range expectedAlloc {
		account, exists := g.Alloc[address]
		if !exists || account.Nonce != 1 || !bytes.Equal(account.Code, expected.Code) {
			return fmt.Errorf("private PQ genesis requires exact request code and nonce at %s", address.Hex())
		}
		for _, value := range account.Storage {
			if value != (types.Hash{}) {
				return fmt.Errorf("private PQ genesis request queue must be empty at %s", address.Hex())
			}
		}
	}
	if len(g.Alloc[types.PQGenesisXMSSVerifierAddress()].Code) != 0 {
		return fmt.Errorf("private PQ XMSS precompile cannot contain genesis code")
	}
	return nil
}
