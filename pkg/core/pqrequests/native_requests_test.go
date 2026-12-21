package pqrequests

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestNativePQRequestDomainBindsSDKFamilyChainRoleAndEveryRecordByte(t *testing.T) {
	var manifest struct {
		OwnershipDomain string `json:"ownership_domain"`
	}
	if err := json.Unmarshal(nativePQRequestRuntimes, &manifest); err != nil {
		t.Fatal(err)
	}
	domain := gethcrypto.Keccak256([]byte("eth2030 private pq780d3d1f request ownership sdk022 v1"))
	if manifest.OwnershipDomain != hex.EncodeToString(domain) {
		t.Fatal("native frozen domain differs")
	}
	for role, address := range types.PQGenesisRequestAddresses() {
		record := make([]byte, [3]int{96, 64, 32}[role])
		for i := range record {
			record[i] = byte(i + 1)
		}
		message, err := NativePQGenesisOwnershipMessage(big.NewInt(1337), address, record)
		if err != nil {
			t.Fatal(err)
		}
		wire := append([]byte{}, domain...)
		wire = append(wire, make([]byte, 30)...)
		wire = append(wire, 5, 57)
		wire = append(wire, make([]byte, 12)...)
		wire = append(wire, address[:]...)
		wire = append(wire, record...)
		if message != types.Hash(gethcrypto.Keccak256Hash(wire)) {
			t.Fatal("native ownership concatenation differs")
		}
		old, err := PQGenesisOwnershipMessage(big.NewInt(1337), address, record)
		if err != nil || old == message {
			t.Fatal("old/new private domains not separated", err)
		}
		chain, err := NativePQGenesisOwnershipMessage(big.NewInt(1338), address, record)
		if err != nil || chain == message {
			t.Fatal("chain not bound", err)
		}
		for i := range record {
			record[i] ^= 1
			changed, err := NativePQGenesisOwnershipMessage(big.NewInt(1337), address, record)
			if err != nil || changed == message {
				t.Fatal("record byte not bound", i, err)
			}
			record[i] ^= 1
		}
		code := NativePQGenesisRequestRuntime(byte(role + 7))
		if bytes.Equal(code, PQGenesisRequestRuntime(byte(role+7))) {
			t.Fatal("native runtime aliases old code")
		}
		code[0] ^= 1
		if code[0] == NativePQGenesisRequestRuntime(byte(role + 7))[0] {
			t.Fatal("native runtime not owned")
		}
	}
}
