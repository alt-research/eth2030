package eips

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"os"
	"regexp"
	"testing"
)

func TestPQRegistrationExactDraftBytecode(t *testing.T) {
	var manifest struct {
		Files map[string]struct {
			SHA256 string `json:"sha256"`
			Bytes  int    `json:"bytes"`
		} `json:"files"`
	}
	data, err := os.ReadFile("contracts/eip8483-edba685d/MANIFEST.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	for name, code := range map[string][]byte{"validator_runtime.bin": PQValidatorRegistrationRuntime(), "validator_init.bin": PQValidatorRegistrationInitCode(), "builder_runtime.bin": PQBuilderRegistrationRuntime(), "builder_init.bin": PQBuilderRegistrationInitCode()} {
		expected := manifest.Files[name]
		if len(code) != expected.Bytes || fmt.Sprintf("%x", sha256.Sum256(code)) != expected.SHA256 {
			t.Fatalf("source bytecode changed: %s", name)
		}
	}
	// Returned buffers cannot mutate code used by another genesis or block.
	code := PQValidatorRegistrationRuntime()
	code[0] ^= 255
	if code[0] == PQValidatorRegistrationRuntime()[0] {
		t.Fatal("embedded bytecode is mutable")
	}
}
func TestPQRegistrationOwnedGenesisPreservesExistingAllocations(t *testing.T) {
	db := state.NewMemoryStateDB()
	validator := types.HexToAddress("0x8483000000000000000000000000000000000001")
	builder := types.HexToAddress("0x8483000000000000000000000000000000000002")
	db.CreateAccount(builder)
	db.SetNonce(builder, 9)
	db.SetCode(builder, []byte{0xfe})
	if err := ApplyPQRegistrationGenesis(db, validator, builder); err != nil {
		t.Fatal(err)
	}
	if db.GetNonce(builder) != 9 || len(db.GetCode(builder)) != 1 || db.GetCode(builder)[0] != 0xfe {
		t.Fatal("existing allocation overwritten")
	}
	if db.GetNonce(validator) != 1 || len(db.GetCode(validator)) != 1629 {
		t.Fatal("owned validator allocation missing")
	}
	excess := db.GetState(validator, types.Hash{})
	for i, b := range excess {
		expected := byte(255)
		if i == 31 {
			expected = 254
		}
		if b != expected {
			t.Fatal("constructor prefork fee sentinel changed")
		}
	}
	before := db.GetRoot()
	if err := ApplyPQRegistrationGenesis(db, validator, validator); err == nil || db.GetRoot() != before {
		t.Fatal("invalid allocation mutated state")
	}
	if err := ApplyPQRegistrationGenesis(db, validator, builder); err != nil || db.GetRoot() != before {
		t.Fatal("repeated setup changed allocations")
	}
}

func TestPQRegistrationBytecodeMatchesUnmodifiedSource(t *testing.T) {
	source, err := os.ReadFile("contracts/eip8483-edba685d/source.md")
	if err != nil {
		t.Fatal(err)
	}
	const sourceSHA256 = "a3fce0187e0b7c3f3ef92b5071b6d8b74435830d25378ae5702f26cebd0e17e7"
	if fmt.Sprintf("%x", sha256.Sum256(source)) != sourceSHA256 {
		t.Fatal("pinned EIP source changed")
	}
	blocks := regexp.MustCompile("(?s)```\\s*\\n0x([0-9a-fA-F]+)\\s*\\n```").FindAllSubmatch(source, -1)
	codes := [][]byte{PQValidatorRegistrationRuntime(), PQValidatorRegistrationInitCode(), PQBuilderRegistrationRuntime(), PQBuilderRegistrationInitCode()}
	if len(blocks) != len(codes) {
		t.Fatalf("official code block count %d", len(blocks))
	}
	for i, block := range blocks {
		expected, err := hex.DecodeString(string(block[1]))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(codes[i], expected) {
			t.Fatalf("embedded contract %d differs from official source", i)
		}
	}
}

func TestPQRegistrationGenesisPreservesEmptyAccount(t *testing.T) {
	db := state.NewMemoryStateDB()
	validator := types.HexToAddress("0x8483000000000000000000000000000000000001")
	builder := types.HexToAddress("0x8483000000000000000000000000000000000002")
	db.CreateAccount(validator)
	if err := ApplyPQRegistrationGenesis(db, validator, builder); err != nil {
		t.Fatal(err)
	}
	if db.GetNonce(validator) != 0 || db.GetCodeSize(validator) != 0 || db.GetState(validator, types.Hash{}) != (types.Hash{}) {
		t.Fatal("existing empty allocation overwritten")
	}
}
