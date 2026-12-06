package pqrequests

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestFrozenPQOwnershipDomainAndContractRoleBinding(t *testing.T) {
	var manifest struct {
		OwnershipDomain string `json:"ownership_domain"`
	}
	if err := json.Unmarshal(pqRequestRuntimes, &manifest); err != nil {
		t.Fatal(err)
	}
	domain := gethcrypto.Keccak256([]byte("eth2030 private pq8288 request ownership v1"))
	if manifest.OwnershipDomain != hex.EncodeToString(domain) {
		t.Fatal("frozen compiler domain differs from signing API")
	}
	for role, address := range types.PQGenesisRequestAddresses() {
		record := make([]byte, [3]int{96, 64, 32}[role])
		record[0] = 1
		message, err := PQGenesisOwnershipMessage(big.NewInt(1337), address, record)
		if err != nil {
			t.Fatal(err)
		}
		// Independently concatenate the constant-width words; no ABI encoding.
		statement := append([]byte{}, domain...)
		statement = append(statement, make([]byte, 30)...)
		statement = append(statement, 5, 57)
		statement = append(statement, make([]byte, 12)...)
		statement = append(statement, address[:]...)
		statement = append(statement, record...)
		if message != types.Hash(gethcrypto.Keccak256Hash(statement)) {
			t.Fatal("ownership message differs from explicit wire concatenation")
		}
		code := PQGenesisRequestRuntime(byte(role + 7))
		code[0] ^= 1
		if code[0] == PQGenesisRequestRuntime(byte(role + 7))[0] {
			t.Fatal("runtime caller mutated embedded code")
		}
	}
}
