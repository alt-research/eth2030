//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os/exec"
	"strings"
	"testing"
	"time"

	coreblock "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
)

// The Python confirmation state machine used by keyed devnet acceptance talks
// to two real native HTTP backends. Fork choice is driven by this harness;
// its EL-only finality evidence cannot qualify independent CL/devnet finality.
func TestPQHTTPReorgRollbackAndExactReinclusion(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, initial, cfg, _, app := freshExecution(t, b)
	wire := pqGenesisWire(t, p, initial, cfg, app)
	var pairs []*pqNodeFixture
	for range 2 {
		nc := pqNodeConfig(t, wire)
		pair := openPQNode(t, &nc)
		pairs = append(pairs, pair)
		t.Cleanup(func() { pair.close(t) })
	}
	raw, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewFrameTransaction12714(p)
	genesis := pairs[0].node.Blockchain().Genesis()
	build := func(parent *types.Block, timestamp, slot uint64, pending bool) *types.Block {
		t.Helper()
		bc := pairs[0].node.Blockchain()
		state, err := bc.StateAtBlock(parent)
		if err != nil {
			t.Fatal(err)
		}
		var pool coreblock.TxPoolReader
		if pending {
			pool = pqPoolReader{pairs[0].node.TxPool()}
		}
		builder := coreblock.NewBlockBuilder(bc.Config(), bc, pool)
		builder.SetState(state)
		beacon := types.Hash{}
		block, _, err := builder.BuildBlock(parent.Header(), &coreblock.BuildBlockAttributes{Timestamp: timestamp,
			SlotNumber: &slot, GasLimit: 10000000, BeaconRoot: &beacon, Withdrawals: []*types.Withdrawal{}})
		if err != nil {
			t.Fatal(err)
		}
		return block
	}
	selectBlock := func(block *types.Block, final types.Hash) {
		t.Helper()
		for _, pair := range pairs {
			bc := pair.node.Blockchain()
			if err := bc.InsertSyncedBlock(block); err != nil {
				t.Fatal(err)
			}
			status, err := pair.engine.ForkchoiceUpdated(payload.ForkchoiceStateV1{HeadBlockHash: block.Hash(), FinalizedBlockHash: final}, nil)
			if err != nil || status.PayloadStatus.Status != "VALID" || bc.CurrentBlock().Hash() != block.Hash() {
				t.Fatalf("native fork choice did not select fixture block: %+v %v", status, err)
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, "python3", "../../../../tools/hegota/pq_reorg_driver.py",
		"--rpc", pairs[0].rpc.url, "--rpc", pairs[1].rpc.url,
		"--raw", "0x"+hex.EncodeToString(raw), "--transaction", tx.Hash().Hex())
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	t.Cleanup(func() {
		cancel()
		if !waited {
			_ = command.Wait()
		}
	})
	rows := make(chan map[string]json.RawMessage, 64)
	go func() {
		defer close(rows)
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 4096), 1<<20)
		for scanner.Scan() {
			var row map[string]json.RawMessage
			if json.Unmarshal(scanner.Bytes(), &row) != nil {
				return
			}
			select {
			case rows <- row:
			case <-ctx.Done():
				return
			}
		}
	}()
	waitPool := func() {
		t.Helper()
		for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			if pairs[0].node.TxPool().Get(tx.Hash()) != nil && pairs[1].node.TxPool().Get(tx.Hash()) != nil {
				return
			}
		}
		t.Fatal("confirmation driver did not submit the exact transaction to both pools")
	}
	waitPool()
	a := build(genesis, 6, 1, true)
	selectBlock(a, genesis.Hash())
	seen := map[int]bool{}
	for len(seen) != 2 {
		select {
		case row, ok := <-rows:
			if !ok {
				t.Fatal("driver exited before provisional inclusion observations")
			}
			var event struct {
				Event     string
				Peer      int
				BlockHash string `json:"block_hash"`
			}
			if json.Unmarshal(row["data"], &event) == nil && event.Event == "included" && event.BlockHash == a.Hash().Hex() {
				seen[event.Peer] = true
			}
		case <-ctx.Done():
			t.Fatal("driver did not observe the provisional PQ block")
		}
	}
	// A valid competing block removes the PQ transaction before finality.
	alternate := build(genesis, 12, 2, false)
	selectBlock(alternate, genesis.Hash())
	t.Run("rollback-both-native-states", func(t *testing.T) {
		for _, pair := range pairs {
			state := pair.node.Blockchain().State()
			if state.GetNonce(p.Sender) != 0 || state.GetBalance(p.Sender).Cmp(initial.GetBalance(p.Sender)) != 0 || state.GetState(app, types.Hash{}) != (types.Hash{}) || state.GetRoot() != alternate.Root() {
				t.Fatal("short reorg retained nonce, payment or application effects")
			}
			var receipt map[string]any
			if err := pair.rpc.call("eth_getTransactionReceipt", &receipt, tx.Hash().Hex()); err != nil || receipt != nil {
				t.Fatal("orphan PQ receipt remained canonical", err)
			}
		}
	})
	waitPool()
	t.Run("same-witness-after-resubmission", func(t *testing.T) {
		for _, pair := range pairs {
			stored := pair.node.TxPool().Get(tx.Hash())
			encoded, err := stored.EncodeRLP()
			if err != nil || !bytes.Equal(encoded, raw) {
				t.Fatal("recovery changed nonce, signing hash or raw PQ witness", err)
			}
		}
	})
	c := build(alternate, 18, 3, true)
	t.Run("invalid-witness-still-rejected-after-reorg", func(t *testing.T) {
		bad, err := types.DecodeProof12714(raw)
		if err != nil {
			t.Fatal(err)
		}
		bad.Frames[0].Data[700] ^= 1
		body := *c.Body()
		body.Transactions = []*types.Transaction{types.NewFrameTransaction12714(bad)}
		header := c.Header()
		header.TxHash = coreblock.DeriveTxsRoot(body.Transactions)
		invalid := types.NewBlock(header, &body)
		for _, pair := range pairs {
			bc := pair.node.Blockchain()
			err := bc.InsertSyncedBlock(invalid)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "proof") || bc.CurrentBlock().Hash() != alternate.Hash() || bc.State().GetRoot() != alternate.Root() {
				t.Fatal("reorg let invalid PQ proof enter canonical execution", err)
			}
		}
	})
	selectBlock(c, c.Hash())
	var complete map[string]json.RawMessage
	for row := range rows {
		if string(row["kind"]) == `"complete"` {
			complete = row
		}
	}
	processErr := command.Wait()
	waited = true
	if processErr != nil || complete == nil {
		t.Fatalf("real HTTP recovery driver failed: %v %s", processErr, stderr.String())
	}
	var proof struct {
		Events []struct {
			Event     string
			Peer      int
			BlockHash string `json:"block_hash"`
		}
		Finality struct{ Scope string }
	}
	if err := json.Unmarshal(complete["confirmation"], &proof); err != nil || proof.Finality.Scope != "native-el-harness-only" {
		t.Fatal("wrong reorg test confirmation scope", err)
	}
	for peer := range pairs {
		orphaned, resubmitted, finalized := false, false, false
		for _, event := range proof.Events {
			if event.Peer != peer {
				continue
			}
			orphaned = orphaned || event.Event == "orphaned" && event.BlockHash == a.Hash().Hex()
			resubmitted = resubmitted || event.Event == "resubmitted"
			finalized = finalized || event.Event == "finalized" && event.BlockHash == c.Hash().Hex()
		}
		if !orphaned || !resubmitted || !finalized {
			t.Fatal("missing actual orphan, resubmission or final inclusion")
		}
		state := pairs[peer].node.Blockchain().State()
		if state.GetNonce(p.Sender) != 1 || state.GetState(app, types.Hash{}) != (types.Hash{31: 7}) || state.GetBalance(p.Sender).Cmp(initial.GetBalance(p.Sender)) >= 0 {
			t.Fatal("PQ re-inclusion did not authorize and charge exactly once")
		}
		receipts := pairs[peer].node.Blockchain().GetReceipts(c.Hash())
		if len(receipts) != 1 || receipts[0].EffectiveGasPrice == nil {
			t.Fatal("re-included PQ receipt lost settlement")
		}
		paid := new(big.Int).Sub(initial.GetBalance(p.Sender), state.GetBalance(p.Sender))
		expected := new(big.Int).Mul(new(big.Int).SetUint64(receipts[0].GasUsed), receipts[0].EffectiveGasPrice)
		if paid.Cmp(expected) != 0 || receipts[0].FrameResults8141[0].GasUsed.Execution != 13300 {
			t.Fatal("orphan proof charge survived rollback or re-inclusion was undercharged")
		}
		var receipt map[string]any
		if err := pairs[peer].rpc.call("eth_getTransactionReceipt", &receipt, tx.Hash().Hex()); err != nil || receipt["blockHash"] != c.Hash().Hex() {
			t.Fatal("re-included receipt did not replace the orphan", err)
		}
		before := state.GetRoot()
		var ignored types.Hash
		if err := pairs[peer].rpc.call("eth_sendRawTransaction", &ignored, "0x"+hex.EncodeToString(raw)); err == nil || state.GetRoot() != before {
			t.Fatal("finalized PQ transaction replayed")
		}
		_, _ = pairs[peer].engine.ForkchoiceUpdated(payload.ForkchoiceStateV1{HeadBlockHash: alternate.Hash(), FinalizedBlockHash: genesis.Hash()}, nil)
		if pairs[peer].node.Blockchain().CurrentBlock().Hash() != c.Hash() || pairs[peer].node.Blockchain().State().GetRoot() != before {
			t.Fatal("stale fork choice rewound finalized PQ effects")
		}
	}
}
