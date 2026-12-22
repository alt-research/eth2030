package node

import (
	"encoding/json"
	"math/big"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// Exercise the same RPC backend that New wires into HTTP, rather than
// constructing a second backend after the Engine has started.
func TestRPCForkchoiceBlockBodies(t *testing.T) {
	key, err := gethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	forks := genesis["config"].(map[string]any)
	forks["amsterdamTime"], forks["osakaTime"], forks["terminalTotalDifficulty"] = 0, 0, 0
	sender := gethcrypto.PubkeyToAddress(key.PublicKey)
	genesis["alloc"].(map[string]any)[sender.Hex()] = map[string]string{"balance": "100000000000000000000"}
	raw, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	cfg := makeTestConfig(t)
	cfg.EngineAuthToken = "forkchoice-block-tags"
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	if err := os.WriteFile(cfg.GenesisPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	open := func() (*Node, track4RPC) {
		n := newTestNode(t, &cfg)
		httpServer := httptest.NewServer(n.rpcServer.Handler())
		t.Cleanup(httpServer.Close)
		return n, track4RPC{url: httpServer.URL}
	}
	n, client := open()
	for _, tag := range []string{"safe", "finalized"} {
		var result any
		client.call(t, "eth_getBlockByNumber", &result, tag, false)
		if result != nil {
			t.Fatalf("unset %s returned a block", tag)
		}
	}

	build := func(parent *types.Block, timestamp uint64) *types.Block {
		t.Helper()
		tx, err := gethtypes.SignTx(gethtypes.NewTransaction(parent.NumberU64(), common.Address{18: 1}, new(big.Int).SetUint64(timestamp), 21000, big.NewInt(2_000_000_000), nil), gethtypes.LatestSignerForChainID(big.NewInt(1337)), key)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := tx.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		native, err := types.DecodeTxRLP(raw)
		if err != nil {
			t.Fatal(err)
		}
		builder := block.NewBlockBuilder(n.blockchain.Config(), n.blockchain, snap2FixturePool{[]*types.Transaction{native}})
		child, _, err := builder.BuildBlock(parent.Header(), &block.BuildBlockAttributes{Timestamp: timestamp, GasLimit: 30_000_000, BeaconRoot: &types.Hash{1}, SlotNumber: &timestamp})
		if err != nil {
			t.Fatal(err)
		}
		if len(child.Transactions()) != 1 {
			t.Fatal("missing signed transaction")
		}
		if err := n.blockchain.InsertSyncedBlock(child); err != nil {
			t.Fatal(err)
		}
		return child
	}
	engine := track4NodeRPC(t, n, cfg.EngineAuthToken)
	selectHead := func(head, safe, final *types.Block) {
		t.Helper()
		var fc payload.ForkchoiceUpdatedResult
		engine.call(t, "engine_forkchoiceUpdatedV4", &fc, payload.ForkchoiceStateV1{HeadBlockHash: head.Hash(), SafeBlockHash: safe.Hash(), FinalizedBlockHash: final.Hash()}, nil)
		if fc.PayloadStatus.Status != "VALID" {
			t.Fatal(fc)
		}
	}
	check := func(tag string, want *types.Block) {
		t.Helper()
		tx := want.Transactions()[0].Hash().Hex()
		for _, full := range []bool{false, true} {
			var tagged, numbered, hashed map[string]any
			client.call(t, "eth_getBlockByNumber", &tagged, tag, full)
			client.call(t, "eth_getBlockByNumber", &numbered, hexutil.EncodeUint64(want.NumberU64()), full)
			client.call(t, "eth_getBlockByHash", &hashed, want.Hash().Hex(), full)
			txs, _ := tagged["transactions"].([]any)
			if tagged["hash"] != want.Hash().Hex() || len(txs) != 1 || !reflect.DeepEqual(tagged, numbered) || !reflect.DeepEqual(tagged, hashed) {
				t.Fatalf("%s full=%v hash=%v transactions=%d, want same body as height and hash %s", tag, full, tagged["hash"], len(txs), want.Hash())
			}
			if full {
				object, ok := txs[0].(map[string]any)
				if !ok || object["hash"] != tx || object["blockHash"] != want.Hash().Hex() {
					t.Fatalf("%s full tx: %v", tag, object)
				}
			} else if txs[0] != tx {
				t.Fatalf("%s tx hash: %v", tag, txs[0])
			}
		}
		var receipts []struct {
			TransactionHash string
			BlockHash       string
		}
		client.call(t, "eth_getBlockReceipts", &receipts, tag)
		if len(receipts) != 1 || receipts[0].TransactionHash != tx || receipts[0].BlockHash != want.Hash().Hex() {
			t.Fatalf("%s receipts=%v", tag, receipts)
		}
		var count string
		client.call(t, "eth_getBlockTransactionCountByNumber", &count, tag)
		var indexed map[string]any
		client.call(t, "eth_getTransactionByBlockNumberAndIndex", &indexed, tag, "0x0")
		if count != "0x1" || indexed["hash"] != tx {
			t.Fatalf("%s count=%s indexed=%v", tag, count, indexed)
		}
	}
	first := build(n.blockchain.Genesis(), 12)
	selectHead(first, first, first)
	a := build(first, 24)
	b := build(first, 36)
	selectHead(a, a, first)
	check("safe", a)
	check("finalized", first)
	selectHead(b, b, first)
	check("safe", b)
	check("finalized", first)
	if err := n.Stop(); err != nil {
		t.Fatal(err)
	}
	n, client = open()
	// Only finality is durable. Until the next FCU, safe starts at finalized.
	check("finalized", first)
	check("safe", first)
	engine = track4NodeRPC(t, n, cfg.EngineAuthToken)
	selectHead(b, b, first)
	check("safe", b)
}
