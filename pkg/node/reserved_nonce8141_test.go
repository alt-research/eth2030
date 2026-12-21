package node

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
)

func TestReservedNonceKeys8141GenesisLoaderAndPersistedRestartAuthority(t *testing.T) {
	var input map[string]any
	if err := json.Unmarshal(minimalGenesisJSON(1337), &input); err != nil {
		t.Fatal(err)
	}
	forks := input["config"].(map[string]any)
	forks["amsterdamTime"], forks["glamsterdanTime"] = 0, 0
	forks["hogotaTime"], forks["proof12714Time"], forks["eip8141ReservedNonceKeysTime"] = 0, 0, 0
	forks["proof12714Revision"], forks["proof12714Verifiers"] = types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
	wire, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.DataDir = t.TempDir()
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	if err := os.WriteFile(cfg.GenesisPath, wire, 0600); err != nil {
		t.Fatal(err)
	}
	genesis, err := loadGenesisFile(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	c := genesis.Config
	if !c.IsEIP8141ReservedNonceKeys(0) || c.IsEIP8250(0) || !c.FrameExtensions(0).ReservedNonceKeys8141 {
		t.Fatal("genesis lost independent reserved wire authority")
	}
	db := configRecoveryDB(t, 1, 12)
	if err := writePersistedChainConfig(db, c); err != nil {
		t.Fatal(err)
	}
	before, err := db.Get(persistedChainConfigKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkPersistedChainConfig(db, c); err != nil {
		t.Fatal("same-rule restart rejected", err)
	}
	for _, name := range []string{"removed", "postponed", "keyed-enabled"} {
		t.Run(name, func(t *testing.T) {
			changed := *c
			switch name {
			case "removed":
				changed.EIP8141ReservedNonceKeysTime = nil
			case "postponed":
				future := uint64(100)
				changed.EIP8141ReservedNonceKeysTime = &future
			case "keyed-enabled":
				zero := uint64(0)
				changed.EIP8250Time = &zero
			}
			if err := checkPersistedChainConfig(db, &changed); err == nil {
				t.Fatal("restart silently changed executed consensus rules")
			}
			after, err := db.Get(persistedChainConfigKey)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("rejected restart overwrote persisted authority", err)
			}
		})
	}
}
