package pqrequests

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"

	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

//go:embed contracts/runtimes.json
var pqRequestRuntimes []byte

//go:embed contracts/runtimes022.json
var nativePQRequestRuntimes []byte

// PQGenesisRequestRuntime returns owned, compiler-frozen private EVM bytecode.
func PQGenesisRequestRuntime(kind byte) []byte {
	return requestRuntime(pqRequestRuntimes, kind)
}

// NativePQGenesisRequestRuntime returns owned SDK0.22-only private runtime bytes.
func NativePQGenesisRequestRuntime(kind byte) []byte {
	return requestRuntime(nativePQRequestRuntimes, kind)
}

func requestRuntime(runtimes []byte, kind byte) []byte {
	role := map[byte]string{7: "validator", 8: "builder", 9: "exit"}[kind]
	if role == "" {
		return nil
	}
	var artifact struct {
		Contracts map[string]struct{ Runtime string }
	}
	if err := json.Unmarshal(runtimes, &artifact); err != nil {
		panic(err)
	}
	code, err := hex.DecodeString(artifact.Contracts[role].Runtime)
	if err != nil || len(code) == 0 {
		panic("invalid frozen private PQ request bytecode")
	}
	return code
}

// PQGenesisOwnershipMessage is a private domain, not an upstream signing rule.
// The contract address separates validator/builder/exit roles; chain ID and all
// emitted record bytes (including withdrawal credentials/VRF root) are bound.
func PQGenesisOwnershipMessage(chainID *big.Int, address types.Address, record []byte) (types.Hash, error) {
	return ownershipMessage(chainID, address, record, "eth2030 private pq8288 request ownership v1")
}

// NativePQGenesisOwnershipMessage isolates SDK0.22, chain, role and the full binding.
func NativePQGenesisOwnershipMessage(chainID *big.Int, address types.Address, record []byte) (types.Hash, error) {
	return ownershipMessage(chainID, address, record, "eth2030 private pq780d3d1f request ownership sdk022 v1")
}

func ownershipMessage(chainID *big.Int, address types.Address, record []byte, domainLabel string) (types.Hash, error) {
	addresses := types.PQGenesisRequestAddresses()
	sizes := [3]int{96, 64, 32}
	valid := false
	for i, a := range addresses {
		if a == address && len(record) == sizes[i] {
			valid = true
		}
	}
	if !valid || chainID == nil || chainID.Sign() <= 0 || chainID.BitLen() > 256 {
		return types.Hash{}, errors.New("invalid private PQ ownership statement")
	}
	domain := gethcrypto.Keccak256([]byte(domainLabel))
	input := make([]byte, 96+len(record))
	copy(input, domain)
	chainID.FillBytes(input[32:64])
	copy(input[76:96], address[:])
	copy(input[96:], record)
	return types.Hash(gethcrypto.Keccak256Hash(input)), nil
}

// ApplyPQGenesisRequests explicitly constructs an owned fresh genesis. It is
// never invoked during block import or a fork transition; imported allocations
// and state roots are authoritative. Queues start active with excess zero.
func ApplyPQGenesisRequests(db state.StateDB) {
	applyGenesisRequests(db, PQGenesisRequestRuntime)
}

// ApplyNativePQGenesisRequests constructs an explicit unused native genesis only.
// It is never a fork-time or block-import repair operation.
func ApplyNativePQGenesisRequests(db state.StateDB) {
	applyGenesisRequests(db, NativePQGenesisRequestRuntime)
}

func applyGenesisRequests(db state.StateDB, runtime func(byte) []byte) {
	for i, address := range types.PQGenesisRequestAddresses() {
		balance := db.GetBalance(address)
		db.CreateAccount(address)
		db.AddBalance(address, balance)
		db.SetNonce(address, 1)
		db.SetCode(address, runtime(byte(7+i)))
	}
}
