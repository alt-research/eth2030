package node

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	coreblock "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/types"
	syncbeacon "github.com/eth2030/eth2030/sync/beacon"
)

// This helper answers readiness only. Empty-block lifecycle tests need no
// signature/proof work; all crypto actions fail unavailable, never VALID.
// Genuine worker acceptance lives in the isolated native module/live campaign.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--serve-one" {
		request, err := pq8288.ReadRequest(os.Stdin)
		if err != nil {
			os.Exit(2)
		}
		status := "unavailable"
		if request.Action == "ready" {
			status = "ready"
		}
		if err := json.NewEncoder(os.Stdout).Encode(pq8288.Response{Version: pq8288.ProtocolVersion, LeanVMRevision: pq8288.LeanVMRevision, Status: status}); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestPrivatePQ8288ProductionCoordinatorAdoptsWithoutBogotaListView(t *testing.T) {
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	chainConfig := genesis["config"].(map[string]any)
	chainConfig["terminalTotalDifficulty"], chainConfig["hogotaTime"], chainConfig["glamsterdanTime"], chainConfig["amsterdamTime"] = 0, 0, 0, 0
	chainConfig["proof12714Time"], chainConfig["proof12714Revision"], chainConfig["proof12714Verifiers"] = 0, types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
	chainConfig["pq8288"] = map[string]any{"profile": types.PQ8288GenesisRevision, "time": 0}
	wire, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	cfg := makeTestConfig(t)
	cfg.MaxPeers = 0
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	if err := os.WriteFile(cfg.GenesisPath, wire, 0600); err != nil {
		t.Fatal(err)
	}
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(binary)
	cfg.PQ8288Worker, cfg.PQ8288WorkerSHA256 = path, hex.EncodeToString(digest[:])
	n := newTestNode(t, &cfg)
	bc := n.Blockchain()
	builder := coreblock.NewBlockBuilder(bc.Config(), bc, nil)
	builder.SetState(bc.State().Dup())
	builder.SetPQ8288Runner(bc.PQ8288Runner())
	beacon := types.Hash{31: 1}
	block, _, err := builder.BuildBlock(bc.Genesis().Header(), &coreblock.BuildBlockAttributes{Timestamp: 12, GasLimit: 30000000, BeaconRoot: &beacon, Withdrawals: []*types.Withdrawal{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := bc.InsertSyncedBlock(block); err != nil {
		t.Fatal(err)
	}
	view, err := bc.ReadBogotaPayload(block.Hash())
	if err != nil || view != nil {
		t.Fatal("fixture unexpectedly supplied a FOCIL verdict", err)
	}
	if err := n.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: block.Hash(), Safe: bc.Genesis().Hash(), Finalized: bc.Genesis().Hash()}); err != nil {
		t.Fatal("private V4 coordinator demanded an unselected FOCIL view", err)
	}
	if bc.CurrentBlock().Hash() != block.Hash() {
		t.Fatal("production coordinator did not adopt private payload")
	}
}
