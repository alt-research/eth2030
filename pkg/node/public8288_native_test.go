//go:build public8288_native

package node

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
	syncbeacon "github.com/eth2030/eth2030/sync/beacon"
	"github.com/eth2030/eth2030/txpool"
	"github.com/ethereum/go-ethereum/rlp"
)

type publicNodePool struct {
	*txpool.TxPool
	id types.Hash
}

func (p publicNodePool) Pending() []*types.Transaction { return []*types.Transaction{p.Get(p.id)} }

func TestP2NativeNodeRPC(t *testing.T) {
	cfg := makeTestConfig(t)
	cfg.MaxPeers = 4
	cfg.EngineAuthToken = "P2-test"
	cfg.ExperimentalPublic8288 = true
	cfg.Public8288Package, cfg.Public8288Socket = os.Getenv("P1_PACKAGE"), os.Getenv("P1_SOCKET")
	cfg.Public8288Backend, cfg.Public8288Generation = "metal", 1
	cfg.Public8288Region = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	g := publicGenesis(t)
	c := g["config"].(*config.ChainConfig)
	c.ChainID = big.NewInt(8288001)
	var vectors struct {
		Cases []struct {
			Name, Wire string
			Deps       []string
		}
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("..", "research", "public8288", "fixtures", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if e := json.Unmarshal(read("vectors.json"), &vectors); e != nil {
		t.Fatal(e)
	}
	var raw []byte
	var rows, sigs [][]byte
	for _, v := range vectors.Cases {
		if v.Name != "mixed" {
			continue
		}
		raw, _ = hex.DecodeString(v.Wire)
		for _, d := range v.Deps {
			row, _ := hex.DecodeString(d)
			rows = append(rows, row)
			for b := read("records.bin"); len(b) > 0; b = b[5718:] {
				if bytes.Equal(row[22:], b[:68]) {
					sigs = append(sigs, b[72:5718])
					break
				}
			}
		}
	}
	tx, e := types.DecodeTxRLP(raw)
	if e != nil {
		t.Fatal(e)
	}
	c.BindProofTransaction(tx, 0)
	f := tx.Inner().(*types.FrameTx8141)
	// Fixture only. The separate execution test exercises both claim lookups.
	g["alloc"].(map[string]any)[f.Sender.Hex()] = map[string]any{"nonce": "0x5", "balance": "10000000000000000000", "code": "0x60035f5faa"}
	genesis, e := json.Marshal(g)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(cfg.GenesisPath, genesis, 0600); e != nil {
		t.Fatal(e)
	}
	n := newTestNode(t, &cfg)
	if n.mode5Network != nil || !n.dependency8288Runner.IsPublic() {
		t.Fatal("legacy transport or worker")
	}
	if e = n.Start(); e != nil {
		t.Fatal(e)
	}
	peerCfg := cfg
	peerCfg.DataDir = t.TempDir()
	peer := newTestNode(t, &peerCfg)
	if e = peer.Start(); e != nil {
		t.Fatal(e)
	}
	connectSyncNodes(t, n, peer)
	client := track4NodeRPC(t, n, cfg.EngineAuthToken)
	body, e := rlp.EncodeToBytes([]any{[][]byte{raw}, uint8(0), []any{rows, sigs}})
	if e != nil {
		t.Fatal(e)
	}
	var ids []types.Hash
	client.call(t, "eth_sendDependencyWrapper8288", &ids, "0x"+hex.EncodeToString(body))
	if len(ids) != 1 || ids[0] != tx.Hash() || n.txPool.Count() != 1 {
		t.Fatal("RPC result", ids)
	}
	until := time.Now().Add(15 * time.Second)
	for peer.txPool.Get(tx.Hash()) == nil && time.Now().Before(until) {
		time.Sleep(20 * time.Millisecond)
	}
	if peer.txPool.Get(tx.Hash()) == nil {
		t.Fatal("p0dep wrapper lost")
	}
	if e = peer.Stop(); e != nil {
		t.Fatal(e)
	}
	if e = n.Stop(); e != nil {
		t.Fatal(e)
	}
	restored := newTestNode(t, &cfg)
	if restored.txPool.Get(tx.Hash()) == nil {
		t.Fatal("journal recovery")
	}
	b := block.NewBlockBuilder(c, restored.blockchain, publicNodePool{restored.txPool, tx.Hash()})
	b.SetDependency8288Runner(restored.dependency8288Runner)
	b.SetState(restored.blockchain.State().Dup())
	slot := uint64(1)
	bc := restored.blockchain
	built, receipts, e := b.BuildBlock(bc.Genesis().Header(), &block.BuildBlockAttributes{Timestamp: 12, SlotNumber: &slot, BeaconRoot: &types.Hash{}, GasLimit: bc.Genesis().GasLimit()})
	if e != nil || len(receipts) != 1 {
		t.Fatal("node build", e, len(receipts))
	}
	emptyBuilder := block.NewBlockBuilder(c, bc, nil)
	emptyBuilder.SetDependency8288Runner(restored.dependency8288Runner)
	emptyBuilder.SetState(bc.State().Dup())
	other, _, e := emptyBuilder.BuildBlock(bc.Genesis().Header(), &block.BuildBlockAttributes{Timestamp: 13, SlotNumber: &slot, BeaconRoot: &types.Hash{}, GasLimit: bc.Genesis().GasLimit()})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = bc.InsertSyncedBlockWithResult(built); e != nil {
		t.Fatal("import", e)
	}
	if e = restored.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: built.Hash()}); e != nil {
		t.Fatal(e)
	}
	if restored.txPool.Get(tx.Hash()) != nil {
		t.Fatal("mined transaction remains pending")
	}
	if _, e = bc.InsertSyncedBlockWithResult(other); e != nil {
		t.Fatal(e)
	}
	if e = restored.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: other.Hash()}); e != nil {
		t.Fatal(e)
	}
	if bc.CurrentBlock().Hash() != other.Hash() || bc.State().GetRoot() != other.Root() {
		t.Fatal("empty branch not canonical")
	}
	if restored.txPool.Get(tx.Hash()) == nil {
		t.Fatal("orphan lost during reorg")
	}
	if e = restored.Stop(); e != nil {
		t.Fatal(e)
	}
	reopened := newTestNode(t, &cfg)
	if reopened.blockchain.CurrentBlock().Hash() != other.Hash() {
		t.Fatal("reorg restart")
	}
	if reopened.txPool.Get(tx.Hash()) == nil {
		t.Fatal("orphan lost during journal replay")
	}
	if e = reopened.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: built.Hash()}); e != nil {
		t.Fatal(e)
	}
	if reopened.txPool.Get(tx.Hash()) != nil {
		t.Fatal("orphan retained after canonical return")
	}
	head := reopened.blockchain.CurrentBlock()
	proof, available := head.DependencyProof8288()
	if !available || len(proof) == 0 || head.Hash() != built.Hash() || len(head.Transactions()) != 1 || head.Transactions()[0].Hash() != tx.Hash() {
		t.Fatal("persisted P0 head", head.Hash(), built.Hash(), available, len(proof))
	}
	if e = reopened.Start(); e != nil {
		t.Fatal(e)
	}
	peerCfg.DataDir = t.TempDir()
	cold := newTestNode(t, &peerCfg)
	if e = cold.Start(); e != nil {
		t.Fatal(e)
	}
	connectSyncNodes(t, reopened, cold)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for _, want := range []*types.Block{other, built} {
		got, e := cold.ethHandler.FetchBlock(ctx, want.Hash())
		if e != nil {
			t.Fatal("P0 history", e)
		}
		bytesGot, ok := got.DependencyProof8288()
		bytesWant, _ := want.DependencyProof8288()
		if !ok || !bytes.Equal(bytesGot, bytesWant) {
			t.Fatal("proof history changed")
		}
		if _, e = cold.blockchain.InsertSyncedBlockWithResult(got); e != nil {
			t.Fatal("P0 reexecution", e)
		}
		if e = cold.blockchain.ApplyForkchoice(got.Hash(), types.Hash{}, types.Hash{}); e != nil {
			t.Fatal(e)
		}
		if cold.blockchain.State().GetRoot() != want.Root() {
			t.Fatal("cold root mismatch")
		}
	}
}
