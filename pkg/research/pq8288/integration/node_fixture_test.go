//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/node"
	"github.com/eth2030/eth2030/node/backend"
	"github.com/eth2030/eth2030/rpc"
)

func pqGenesisWire(t *testing.T, p *types.FrameProof12714, initial state.StateDB, cfg *config.ChainConfig, app types.Address, extra ...types.Address) []byte {
	t.Helper()
	genesis := map[string]any{
		"config": cfg, "gasLimit": "0x989680", "difficulty": "0x0", "baseFeePerGas": "0x1",
		"alloc": map[string]any{
			p.Sender.Hex(): map[string]any{"balance": initial.GetBalance(p.Sender).String(), "code": "0x" + hex.EncodeToString(initial.GetCode(p.Sender)), "storage": map[string]string{(types.Hash{}).Hex(): initial.GetState(p.Sender, types.Hash{}).Hex()}},
			app.Hex():      map[string]any{"balance": "0", "code": "0x" + hex.EncodeToString(initial.GetCode(app))},
		},
	}
	// Allocate the profile's real request contracts before committing genesis;
	// using STOP placeholders here would hide system-call integration failures.
	alloc := genesis["alloc"].(map[string]any)
	if cfg.IsPQRequests(0) {
		for address, account := range config.PQGenesisRequestContractAlloc() {
			alloc[address.Hex()] = map[string]any{"balance": "0", "nonce": account.Nonce, "code": "0x" + hex.EncodeToString(account.Code)}
		}
	}
	for _, address := range extra {
		alloc[address.Hex()] = map[string]any{"balance": initial.GetBalance(address).String(), "code": "0x" + hex.EncodeToString(initial.GetCode(address))}
	}
	for address, account := range config.ExecutionRequestContractAlloc() {
		storage := make(map[string]string)
		for key, value := range account.Storage {
			storage[key.Hex()] = value.Hex()
		}
		alloc[address.Hex()] = map[string]any{"balance": account.Balance.String(), "nonce": account.Nonce, "code": "0x" + hex.EncodeToString(account.Code), "storage": storage}
	}
	alloc[types.BuilderDepositRequestAddress.Hex()] = map[string]any{"balance": "0", "nonce": 1, "code": "0x" + hex.EncodeToString(eips.BuilderDepositRuntime())}
	inhibitor := types.Hash{}
	for i := range inhibitor {
		inhibitor[i] = 255
	}
	alloc[types.BuilderExitRequestAddress.Hex()] = map[string]any{"balance": "0", "nonce": 1, "code": "0x" + hex.EncodeToString(eips.BuilderExitRuntime()), "storage": map[string]string{(types.Hash{}).Hex(): inhibitor.Hex()}}
	wire, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	return wire
}

func pqNodeConfig(t *testing.T, wire []byte) node.Config {
	t.Helper()
	nc := node.DefaultConfig()
	nc.DataDir, nc.SyncMode, nc.MaxPeers = t.TempDir(), "full", 0
	nc.NetworkID = 1337
	nc.CacheBlockSize, nc.CacheReceiptSize, nc.CacheStateSize = 1, 1, 1
	nc.GenesisPath = filepath.Join(nc.DataDir, "genesis.json")
	if err := os.WriteFile(nc.GenesisPath, wire, 0600); err != nil {
		t.Fatal(err)
	}
	return nc
}

type pqNodeFixture struct {
	node   *node.Node
	engine *backend.EngineBackend
	server *httptest.Server
	rpc    pqHTTP
}

func openPQNode(t *testing.T, cfg *node.Config) *pqNodeFixture {
	t.Helper()
	n, err := node.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	engine := backend.NewEngineBackend(pqNodeDeps{n})
	api := rpc.NewServer(backend.NewRPCBackend(pqNodeDeps{n}, engine))
	api.SetAllowedModules(cfg.HTTPModules)
	server := httptest.NewServer(api.Handler())
	return &pqNodeFixture{node: n, engine: engine, server: server, rpc: pqHTTP{server.URL}}
}

func (f *pqNodeFixture) close(t *testing.T) {
	t.Helper()
	f.server.Close()
	f.engine.Close()
	if err := f.node.Stop(); err != nil {
		t.Error(err)
	}
}
