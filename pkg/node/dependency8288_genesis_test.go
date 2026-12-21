package node

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func mode5GenesisJSON(t *testing.T) ([]byte, *config.ChainConfig, types.Address) {
	t.Helper()
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	c := *config.TestConfigHogota
	c.ChainID = big.NewInt(1337)
	zero := uint64(0)
	c.Proof12714Time, c.EIP8250Time, c.EIP7906Time = &zero, &zero, &zero
	c.Proof12714Revision = types.LatestProofClaimsRevision
	c.Proof12714Verifiers = config.ProofClaimsVerifiers()
	c.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &zero, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex)}
	genesis["config"] = &c
	genesis["baseFeePerGas"] = "0x1"
	sender := types.Address{18: 0x81, 19: 1}
	alloc := genesis["alloc"].(map[string]any)
	// Deliberately permissionless fixture: tests own native coverage, storage
	// and replay independently of the production PQ wallet's authority checks.
	alloc[sender.Hex()] = map[string]any{"balance": "1000000000000000000", "nonce": "0x1", "code": "0x60035f5faa"}
	alloc[types.NonceManager8250.Hex()] = map[string]any{"balance": "0", "nonce": "0x1", "code": "0x" + hex.EncodeToString(types.NonceManagerCode8250)}
	raw, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	return raw, &c, sender
}
func TestDependency8288GenesisJSONPreservesIndependentAuthority(t *testing.T) {
	raw, _, _ := mode5GenesisJSON(t)
	cfg := makeTestConfig(t)
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	if err := os.WriteFile(cfg.GenesisPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	g, err := loadGenesisFile(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Config.IsDependency8288(0) || g.Config.IsPQ8288(0) || g.Config.Dependency8288.VerifyingKey != types.HexToHash(dependency8288.VerificationKeyHex) {
		t.Fatal("JSON loader silently dropped mode5/SDK/VK authority")
	}
}
