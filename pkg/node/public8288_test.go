package node

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func publicGenesis(t *testing.T) map[string]any {
	t.Helper()
	var g map[string]any
	if e := json.Unmarshal(builderRequestGenesisJSON(8288002), &g); e != nil {
		t.Fatal(e)
	}
	delete(g["alloc"].(map[string]any), "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266")
	c := *config.TestConfigHogota
	c.ChainID = big.NewInt(8288002)
	z := uint64(0)
	c.Proof12714Time, c.EIP8141ReservedNonceKeysTime = &z, &z
	c.Proof12714Revision = types.Public8288Revision
	c.Proof12714Verifiers = config.ProofClaimsVerifiers()
	c.Dependency8288 = &config.Dependency8288Config{Profile: dep.PublicProfile, Time: &z, SDKRevision: dep.PublicSDK, ProofProtocol: 6, VerifyingKey: types.HexToHash(dep.PublicVK)}
	g["config"], g["extraData"], g["baseFeePerGas"] = &c, "0x"+hex.EncodeToString([]byte(dep.PublicProfile)), "0x1"
	return g
}
func TestPublic8288GenesisGate(t *testing.T) {
	cfg := makeTestConfig(t)
	cfg.NetworkID = 8288002
	cfg.GenesisPath = filepath.Join("..", "research", "public8288", "genesis.json")
	raw, err := json.MarshalIndent(publicGenesis(t), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(cfg.GenesisPath)
	if err != nil || string(actual) != string(raw)+"\n" {
		t.Fatal("independent genesis mismatch", err)
	}
	spec, err := loadGenesisFile(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	g := spec.SetupGenesisBlock(state.NewMemoryStateDB())
	if g.Hash() != types.HexToHash("129efa49ce85590b5f37906b3e60c95167fff760c084123e79ac09b1758d5158") {
		t.Fatal("changed genesis", g.Hash())
	}
	if !spec.Config.IsPublic8288() || checkPublic8288(&cfg, spec.Config, g) == nil {
		t.Fatal("missing flag accepted")
	}
	cfg.ExperimentalPublic8288 = true
	scheduled := cfg
	scheduled.Public8288Scheduled = true
	if checkPublic8288(&scheduled, spec.Config, g) == nil || checkPublic8288(&Config{Public8288Scheduled: true}, config.TestConfigHogota, g) == nil {
		t.Fatal("unguarded recursive scheduling")
	}
	economic := cfg
	economic.Public8288Economic = true
	economic.Public8288Session = "liv3"
	if checkPublic8288(&economic, spec.Config, g) == nil || checkPublic8288(&Config{Public8288Economic: true}, config.TestConfigHogota, g) == nil {
		t.Fatal("economic selection enabled without scheduling or genesis")
	}
	economic.Public8288Scheduled = true
	if err := checkPublic8288(&economic, spec.Config, g); err != nil {
		t.Fatal(err)
	}
	paired := economic
	paired.Public8288Backend = "cuda"
	paired.Public8288Socket = "/tmp/primary"
	paired.Public8288PairSocket = "/tmp/secondary"
	paired.Public8288PairDir = t.TempDir()
	if err := checkPublic8288(&paired, spec.Config, g); err != nil {
		t.Fatal(err)
	}
	paired.Public8288PairLowCapacity = true
	if err := checkPublic8288(&paired, spec.Config, g); err != nil {
		t.Fatal(err)
	}
	economic.Public8288PairLowCapacity = true
	if checkPublic8288(&economic, spec.Config, g) == nil || checkPublic8288(&Config{Public8288PairLowCapacity: true}, config.TestConfigHogota, g) == nil {
		t.Fatal("tenant cap without independent paired runner")
	}
	for n := 0; n < 6; n++ {
		bad := paired
		switch n {
		case 0:
			bad.Public8288Economic = false
		case 1:
			bad.Public8288PairSocket = ""
		case 2:
			bad.Public8288PairDir = ""
		case 3:
			bad.Public8288Backend = "cpu"
		case 4:
			bad.Public8288PairSocket = "/tmp/x/../primary"
		case 5:
			bad.Public8288Session = ""
		}
		if checkPublic8288(&bad, spec.Config, g) == nil {
			t.Fatal("unguarded paired preparation", n)
		}
	}
	if checkPublic8288(&Config{Public8288PairDir: t.TempDir()}, config.TestConfigHogota, g) == nil {
		t.Fatal("pair on default chain")
	}
	scheduled.Public8288Session = "liv3"
	if err := checkPublic8288(&scheduled, spec.Config, g); err != nil {
		t.Fatal(err)
	}

	if err = checkPublic8288(&cfg, spec.Config, g); err != nil {
		t.Fatal(err)
	}
	if checkPublic8288(&cfg, config.TestConfigHogota, g) == nil {
		t.Fatal("flag on default chain")
	}
	for _, mode := range []string{"pip3", "liv3", "auto", "PIP3"} {
		cfg.Public8288Session = mode
		if ok := checkPublic8288(&cfg, spec.Config, g) == nil; ok != (mode == "liv3" || mode == "pip3") {
			t.Fatal(mode)
		}
		if checkPublic8288(&Config{Public8288Session: mode}, config.TestConfigHogota, g) == nil {
			t.Fatal("session flag on default chain")
		}
	}
	cfg.Public8288FreshPipeline = true
	for _, mode := range []string{"", "liv3", "pip3"} {
		cfg.Public8288Session = mode
		if ok := checkPublic8288(&cfg, spec.Config, g) == nil; ok != (mode == "pip3") {
			t.Fatal(mode)
		}
	}
	if checkPublic8288(&Config{Public8288FreshPipeline: true}, config.TestConfigHogota, g) == nil {
		t.Fatal("control on legacy chain")
	}
	cfg.Public8288FreshPipeline = false
	cfg.Public8288Session = ""
	cfg.Dependency8288Worker = "sdk022"
	if checkPublic8288(&cfg, spec.Config, g) == nil {
		t.Fatal("mixed workers")
	}
	cfg.Dependency8288Worker = ""
	h := g.Header()
	h.Extra = nil
	if checkPublic8288(&cfg, spec.Config, g.WithHeader(h)) == nil {
		t.Fatal("missing genesis marker")
	}
}
