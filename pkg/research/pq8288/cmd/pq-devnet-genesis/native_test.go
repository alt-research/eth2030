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
