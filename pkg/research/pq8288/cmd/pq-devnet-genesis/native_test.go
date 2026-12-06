//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	"github.com/eth2030/eth2030/node"
)

func TestFreshPublicBootstrapMatchesActualNodeGenesisAndExecutesPQRequests(t *testing.T) {
	root := t.TempDir()
	public := filepath.Join(root, "public.json")
	// Public placeholder validator material is sufficient here: actual key/VRF
	// generation is independently tested by pq-genesis-keys and the live campaign.
	if err := os.WriteFile(public, []byte(`{"chain_id":1337,"never_signed":true,"validators":[{"pubkey":"0x01"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "bootstrap")
	if err := generate(options{output: out, keys: public, genesisTime: 1800000000}); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(root, "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", binary, "./cmd/pq8288-worker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("real worker build: %v: %s", err, output)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	cfg := node.DefaultConfig()
	cfg.DataDir = filepath.Join(root, "node")
	cfg.MaxPeers = 0
	cfg.GenesisPath = filepath.Join(out, "el-genesis.json")
	cfg.PQ8288Worker = binary
	cfg.PQ8288WorkerSHA256 = hex.EncodeToString(digest[:])
	n, err := node.New(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer n.Stop()
	var receipt struct {
		GenesisHash types.Hash `json:"genesis_hash"`
	}
	encoded, err := os.ReadFile(filepath.Join(out, "receipt.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &receipt); err != nil {
		t.Fatal(err)
	}
	bc := n.Blockchain()
	if bc.CurrentBlock().Hash() != receipt.GenesisHash {
		t.Fatal("bootstrap advertised a different actual EL genesis hash")
	}
	var transaction struct {
		Raw              string
		ID               types.Hash
		Sender, App      types.Address
		ExpectedRequests [][]byte `json:"expected_requests"`
	}
	encoded, err = os.ReadFile(filepath.Join(out, "transaction.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &transaction); err != nil {
		t.Fatal(err)
	}
	wire, err := hex.DecodeString(transaction.Raw[2:])
	if err != nil {
		t.Fatal(err)
	}
	tx, err := types.DecodeBlockTransaction(wire)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	if tx.Hash() != transaction.ID {
		t.Fatal("public stable transaction ID differs")
	}
	db := bc.State().Dup()
	h := bc.CurrentBlock().Header()
	h.Number = big.NewInt(1)
	h.Time = 6
	db.SetTxContext(tx.Hash(), 0)
	r, _, err := execution.ApplyTransactionWithVMConfig(bc.Config(), nil, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit), vm.Config{PQ8288Runner: bc.PQ8288Runner()})
	if err != nil || r.Status != types.ReceiptStatusSuccessful || db.GetNonce(transaction.Sender) != 1 || db.GetState(transaction.App, types.Hash{}) != (types.Hash{31: 7}) {
		t.Fatal("bootstrap PQ transaction failed real execution", err)
	}
	requests, err := execution.ProcessRequests(bc.Config(), db, h, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 3 {
		t.Fatal("bootstrap omitted signed request families")
	}
	for i, request := range requests {
		if !bytes.Equal(request.Encode(), transaction.ExpectedRequests[i]) {
			t.Fatal("bootstrap request record differs from actual execution")
		}
	}
	if err := generate(options{output: out, keys: public, genesisTime: 1800000000}); err == nil {
		t.Fatal("bootstrap output overwritten")
	}
}

func TestWorkloadUsesConsecutivePQNoncesWithoutReusingRequestSignatures(t *testing.T) {
	testWorkload(t, false, 1)
}

func TestEligibleExitWorkloadHasOwnedGenesisKeyAndDelayedExit(t *testing.T) {
	testWorkload(t, true, 1)
}

func TestIndependentPQWalletsAuthorizeParallelCurrentNonces(t *testing.T) {
	testWorkload(t, false, 3)
}

func testWorkload(t *testing.T, eligibleExit bool, wallets uint64) {
	t.Helper()
	root := t.TempDir()
	public := filepath.Join(root, "public.json")
	if err := os.WriteFile(public, []byte(`{"chain_id":1337,"never_signed":true,"validators":[{"pubkey":"0x01"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "bootstrap")
	if err := generate(options{output: out, keys: public, genesisTime: 1800000000, transactions: 3, eligibleExit: eligibleExit, wallets: wallets}); err != nil {
		t.Fatal(err)
	}
	var workload []struct {
		Raw         string
		ID          types.Hash
		Sender, App types.Address
	}
	encoded, err := os.ReadFile(filepath.Join(out, "transactions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &workload); err != nil || len(workload) != 3 {
		t.Fatal("complete pre-signed workload missing", err)
	}
	var exitPublic types.Hash
	if eligibleExit {
		var input struct {
			Validators []struct{ Pubkey string }
		}
		encoded, err := os.ReadFile(filepath.Join(out, "cl-input.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(encoded, &input); err != nil || len(input.Validators) != 2 {
			t.Fatal("exit-only genesis validator missing", err)
		}
		pubkey, err := hex.DecodeString(input.Validators[1].Pubkey[2:])
		if err != nil || len(pubkey) != 32 {
			t.Fatal("invalid exit-only genesis key", err)
		}
		copy(exitPublic[:], pubkey)
	}
	worker := filepath.Join(root, "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", worker, "./cmd/pq8288-worker")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("real worker build: %v: %s", err, output)
	}
	workerBytes, err := os.ReadFile(worker)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(workerBytes)
	cfg := node.DefaultConfig()
	cfg.DataDir, cfg.MaxPeers = filepath.Join(root, "node"), 0
	cfg.GenesisPath = filepath.Join(out, "el-genesis.json")
	cfg.PQ8288Worker, cfg.PQ8288WorkerSHA256 = worker, hex.EncodeToString(digest[:])
	n, err := node.New(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer n.Stop()
	bc := n.Blockchain()
	db := bc.State().Dup()
	h := bc.CurrentBlock().Header()
	h.Number, h.Time = big.NewInt(1), 6
	seen := map[types.Hash]bool{}
	var last *types.FrameProof12714
	for index, item := range workload {
		wire, err := hex.DecodeString(item.Raw[2:])
		if err != nil {
			t.Fatal(err)
		}
		last, err = types.DecodeProof12714(wire)
		if err != nil || last.Nonce != uint64(index)/wallets {
			t.Fatal("workload nonce mismatch", err)
		}
		tx := types.NewFrameTransaction12714(last)
		if err := tx.BindPQ8288(); err != nil || tx.Hash() != item.ID || seen[item.ID] {
			t.Fatal("workload identity mismatch", err)
		}
		seen[item.ID] = true
		db.SetTxContext(tx.Hash(), index)
		r, _, err := execution.ApplyTransactionWithVMConfig(bc.Config(), nil, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit), vm.Config{PQ8288Runner: bc.PQ8288Runner()})
		if err != nil || r.Status != types.ReceiptStatusSuccessful || db.GetNonce(item.Sender) != uint64(index)/wallets+1 || db.GetState(item.App, types.Hash{}) != (types.Hash{31: 7}) {
			t.Fatal("genuine PQ workload failed native execution", index, err)
		}
		requests, err := execution.ProcessRequests(bc.Config(), db, h, r)
		want := 0
		if index == 0 {
			want = 3
			if eligibleExit {
				want = 2
			}
		} else if eligibleExit && index == len(workload)-1 {
			want = 1
		}
		if err != nil || len(requests) != want {
			t.Fatal("one-time XMSS request signatures repeated or omitted", index, err)
		}
		if eligibleExit && index == len(workload)-1 && !bytes.Equal(requests[0].Encode(), append([]byte{9}, exitPublic[:]...)) {
			t.Fatal("delayed authenticated exit does not name its actual genesis validator")
		}
	}
	last.Nonce++
	invalid := types.NewFrameTransaction12714(last)
	if err := invalid.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	db.SetTxContext(invalid.Hash(), len(workload))
	r, _, err := execution.ApplyTransactionWithVMConfig(bc.Config(), nil, db, h, invalid, new(gaspool.GasPool).AddGas(h.GasLimit), vm.Config{PQ8288Runner: bc.PQ8288Runner()})
	if err == nil && r.Status == types.ReceiptStatusSuccessful {
		t.Fatal("a signature reused at a different nonce was accepted")
	}
	tooLarge := filepath.Join(root, "too-large")
	if err := generate(options{output: tooLarge, keys: public, transactions: 257}); err == nil {
		t.Fatal("unbounded workload accepted")
	}
	if _, err := os.Stat(tooLarge); !os.IsNotExist(err) {
		t.Fatal("invalid workload created an output directory")
	}
	if err := generate(options{output: tooLarge, keys: public, transactions: 1, eligibleExit: true}); err == nil {
		t.Fatal("eligible exit was not separated from initial registration")
	}
}
