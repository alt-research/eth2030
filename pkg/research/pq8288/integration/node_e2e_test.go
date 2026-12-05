//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	coreblock "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/mev"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/node"
	"github.com/eth2030/eth2030/node/backend"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
	"github.com/eth2030/eth2030/proofs"
	"github.com/eth2030/eth2030/txpool"
)

// The production node supplies the real chain, durable database and txpool.
// Optional propagation/proving services are absent in this HTTP/chain fixture;
// no verifier, pool, execution, storage or RPC method is mocked.
type pqNodeDeps struct{ *node.Node }

func (d pqNodeDeps) Config() *backend.Config {
	return &backend.Config{EngineTimeout: d.Node.Config().EngineTimeout}
}
func (d pqNodeDeps) GasOracle() backend.GasOracleDeps               { return nil }
func (d pqNodeDeps) MEVConfig() *mev.MEVProtectionConfig            { return nil }
func (d pqNodeDeps) FCStateManager() backend.FCStateManagerDeps     { return nil }
func (d pqNodeDeps) StarkFrameProver() proofs.ValidationFrameProver { return nil }
func (d pqNodeDeps) EthHandler() backend.EthHandlerDeps             { return nil }
func (d pqNodeDeps) TxJournal() backend.TxJournalDeps               { return nil }
func (d pqNodeDeps) P2PServer() backend.P2PServerDeps               { return nil }

type pqHTTP struct{ url string }

type pqPoolReader struct{ *txpool.TxPool }

func (p pqPoolReader) Pending() []*types.Transaction { return p.PendingFlat() }

func (r pqHTTP) call(method string, out any, params ...any) error {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return err
	}
	res, err := (&http.Client{Timeout: 75 * time.Second}).Post(r.url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP status %d", res.StatusCode)
	}
	var result struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int
			Message string
		} `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&result); err != nil {
		return err
	}
	if result.Error != nil {
		return fmt.Errorf("RPC %d: %s", result.Error.Code, result.Error.Message)
	}
	return json.Unmarshal(result.Result, out)
}

// This is an end-to-end HTTP -> real pool -> builder -> importer -> disk ->
// restarted node test of the explicitly selected 9c7074e0 profile. The builder
// is driven by this harness, not an independent CL or a new 8288 network.
func TestPQHistoricalNodeHTTPBuildImportRestart(t *testing.T)  { pqNodeHTTPBuildImportRestart(t, false) }
func TestProofClaimsPQNodeHTTPBuildImportRestart(t *testing.T) { pqNodeHTTPBuildImportRestart(t, true) }
func TestLatestAdoptionPQNodeHTTPBuildImportRestart(t *testing.T) {
	pqNodeHTTPBuildImportRestart(t, true, true)
}
func TestProofClaimsMode3PQNodeHTTPBuildImportRestart(t *testing.T) {
	pqNodeHTTPBuildImportRestart(t, true, false, true)
}
func TestProofClaimsMode3AdoptionPQNodeHTTPBuildImportRestart(t *testing.T) {
	pqNodeHTTPBuildImportRestart(t, true, true, true)
}
func pqNodeHTTPBuildImportRestart(t *testing.T, latest bool, adoption ...bool) {
	useMode3 := len(adoption) > 1 && adoption[1]
	useAdoption := len(adoption) != 0 && adoption[0]
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, initial, cfg, _, app := freshExecution(t, b)
	if latest {
		cfg.Proof12714Revision = types.ProofClaimsRevision
		if useMode3 {
			cfg.Proof12714Revision = types.LatestProofClaimsRevision
			p, err = p.WithProofClaimsRevision(cfg.Proof12714Revision)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[0].Mode = p.ProofMode()
		}
		cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
		p.Frames[0].Target = &cfg.Proof12714Verifiers.LeanSPHINCS
		signed := resignExecution(t, b, p, executionSeed)
		initial.SetCode(p.Sender, latestPQWallet(cfg.Proof12714Verifiers.LeanSPHINCS))
		initial.SetState(p.Sender, types.Hash{}, types.Hash(signed.Claim.Key))
	}
	var extra []types.Address
	var adoptedWallet []byte
	if useAdoption {
		zero := uint64(0)
		cfg.EIP8298Time, cfg.EIP8298DeferredTime, cfg.EIP8298Revision = &zero, &zero, config.DeferredAdoptionRevision
		template := types.Address{18: 0x91}
		extra = append(extra, template)
		adoptedWallet = append(latestPQWallet(cfg.Proof12714Verifiers.LeanSPHINCS), 0)
		initial.SetCode(template, adoptedWallet)
		initial.SetCode(p.Sender, latestPQAdoptingWallet(cfg.Proof12714Verifiers.LeanSPHINCS, template))
		body := append([]types.Frame8141(nil), p.Frames[2:]...)
		p.Frames = append(p.Frames[:2], types.Frame8141{Mode: types.ModeSender, Limits: types.FrameGasLimits{Execution: 30000}})
		p.Frames = append(p.Frames, body...)
		resignExecution(t, b, p, executionSeed)
	}
	wire := pqGenesisWire(t, p, initial, cfg, app, extra...)
	nc := pqNodeConfig(t, wire)
	var current *node.Node
	var fixture *pqNodeFixture
	open := func() pqHTTP {
		t.Helper()
		fixture = openPQNode(t, &nc)
		current = fixture.node
		return fixture.rpc
	}
	closeNode := func() {
		t.Helper()
		if fixture != nil {
			fixture.close(t)
			fixture = nil
			current = nil
		}
	}
	t.Cleanup(closeNode)
	client := open()
	if current.Blockchain().Config().IsProofClaims(0) != latest {
		t.Fatal("node selected wrong PROOF revision")
	}
	if !current.Blockchain().Config().IsProof12714(0) || current.Blockchain().Config().IsLatestAdoption(0) != useAdoption || (current.Blockchain().Config().EIP8298DeferredTime != nil) != useAdoption || current.Blockchain().Config().EIP8504Time != nil {
		t.Fatal("wrong private profile or an unselected companion activated")
	}
	raw, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewFrameTransaction12714(p)
	if latest {
		tx.BindProofClaims()
	}
	for _, name := range []string{"mutated-signature", "valid-foreign-key"} {
		t.Run(name, func(t *testing.T) {
			bad, err := decodePQNodeProof(t, raw, cfg.Proof12714Revision)
			if err != nil {
				t.Fatal(err)
			}
			if name == "valid-foreign-key" {
				resignExecution(t, b, bad, [32]byte{0x66})
			} else {
				bad.Frames[0].Data[700] ^= 1
			}
			badRaw, err := bad.Encode()
			if err != nil {
				t.Fatal(err)
			}
			root := current.Blockchain().State().GetRoot()
			var hash types.Hash
			if err := client.call("eth_sendRawTransaction", &hash, "0x"+hex.EncodeToString(badRaw)); err == nil {
				t.Fatal("HTTP accepted invalid PQ account authorization")
			}
			if current.TxPool().Get(types.NewFrameTransaction12714(bad).Hash()) != nil || current.Blockchain().State().GetRoot() != root {
				t.Fatal("failed HTTP authorization leaked pool or state effects")
			}
		})
	}
	var hash types.Hash
	if err := client.call("eth_sendRawTransaction", &hash, "0x"+hex.EncodeToString(raw)); err != nil || hash != tx.Hash() || current.TxPool().Get(hash) == nil {
		t.Fatalf("HTTP/pool did not admit the real PQ transaction: %s %v", hash, err)
	}
	beacon, slot := types.Hash{}, uint64(1)
	attrs := &coreblock.BuildBlockAttributes{Timestamp: 6, GasLimit: 10000000, SlotNumber: &slot, BeaconRoot: &beacon, Withdrawals: []*types.Withdrawal{}}
	bc := current.Blockchain()
	preBuildRoot := bc.State().GetRoot()
	builder := coreblock.NewBlockBuilder(bc.Config(), bc, pqPoolReader{current.TxPool()})
	builder.SetState(bc.State())
	blk, receipts, err := builder.BuildBlock(bc.CurrentBlock().Header(), attrs)
	if err != nil || len(receipts) != 1 || len(blk.Transactions()) != 1 || blk.Transactions()[0].Hash() != tx.Hash() {
		t.Fatalf("builder omitted real PQ pool work: receipts=%d err=%v", len(receipts), err)
	}
	if bc.State().GetRoot() != preBuildRoot {
		t.Fatal("building a PQ payload mutated canonical state before import")
	}
	t.Run("invalid-proof-import", func(t *testing.T) {
		bad, err := decodePQNodeProof(t, raw, cfg.Proof12714Revision)
		if err != nil {
			t.Fatal(err)
		}
		bad.Frames[0].Data[700] ^= 1
		body := *blk.Body()
		body.Transactions = []*types.Transaction{types.NewFrameTransaction12714(bad)}
		header := blk.Header()
		// Recompute the transaction root so rejection must reach execution,
		// rather than being a shallow transaction-root mismatch.
		header.TxHash = coreblock.DeriveTxsRoot(body.Transactions)
		candidate := types.NewBlock(header, &body)
		head := bc.CurrentBlock().Hash()
		err = bc.InsertBlock(candidate)
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "proof") {
			t.Fatalf("import did not reach native proof rejection: %v", err)
		}
		if bc.State().GetRoot() != preBuildRoot || bc.CurrentBlock().Hash() != head || bc.HasValidatedBlock(candidate.Hash()) {
			t.Fatal("invalid PQ block was published or changed canonical execution")
		}
	})
	if err := bc.InsertBlock(blk); err != nil {
		t.Fatal(err)
	}
	if err := bc.ApplyForkchoice(blk.Hash(), blk.Hash(), blk.Hash()); err != nil {
		t.Fatal(err)
	}
	if bc.State().GetNonce(p.Sender) != 1 || bc.State().GetState(app, types.Hash{}) != (types.Hash{31: 7}) || receipts[0].FrameResults8141[0].GasUsed.Execution != 13300 {
		t.Fatal("PQ import lost authorization, body execution or proof accounting")
	}
	readback := func() (map[string]any, map[string]any) {
		t.Helper()
		if useAdoption {
			var code string
			if err := client.call("eth_getCode", &code, p.Sender.Hex(), "latest"); err != nil || code != "0x"+hex.EncodeToString(adoptedWallet) {
				t.Fatal("adopted PQ wallet code missing", code, err)
			}
			if !current.Blockchain().Config().IsLatestAdoption(0) {
				t.Fatal("adoption revision lost")
			}
		}
		var txResult, receiptResult map[string]any
		if err := client.call("eth_getTransactionByHash", &txResult, hash.Hex()); err != nil {
			t.Fatal(err)
		}
		if err := client.call("eth_getTransactionReceipt", &receiptResult, hash.Hex()); err != nil {
			t.Fatal(err)
		}
		if txResult["hash"] != hash.Hex() || txResult["blockHash"] != blk.Hash().Hex() || receiptResult["payer"] != p.Sender.Hex() || receiptResult["transactionHash"] != hash.Hex() {
			t.Fatalf("incomplete historical PQ RPC readback: tx=%v receipt=%v", txResult, receiptResult)
		}
		return txResult, receiptResult
	}
	wantTx, wantReceipt := readback()
	wantRoot, wantBalance := bc.State().GetRoot(), bc.State().GetBalance(p.Sender)
	closeNode()
	client = open()
	bc = current.Blockchain()
	if bc.CurrentBlock().Hash() != blk.Hash() || bc.State().GetRoot() != wantRoot || bc.State().GetBalance(p.Sender).Cmp(wantBalance) != 0 || bc.State().GetNonce(p.Sender) != 1 || bc.State().GetState(app, types.Hash{}) != (types.Hash{31: 7}) {
		t.Fatal("disk restart changed PQ canonical execution history")
	}
	gotTx, gotReceipt := readback()
	if !reflect.DeepEqual(gotTx, wantTx) || !reflect.DeepEqual(gotReceipt, wantReceipt) {
		t.Fatal("restart changed complete PQ transaction or receipt RPC fields")
	}
	if err := client.call("eth_sendRawTransaction", &hash, "0x"+hex.EncodeToString(raw)); err == nil || bc.State().GetRoot() != wantRoot {
		t.Fatal("restarted node admitted replayed PQ transaction")
	}
	if useAdoption {
		t.Run("adopted-wallet-authorizes-after-restart", func(t *testing.T) {
			next, err := decodePQNodeProof(t, raw, cfg.Proof12714Revision)
			if err != nil {
				t.Fatal(err)
			}
			next.Nonce = 1
			next.Frames = append(next.Frames[:2], next.Frames[3:]...)
			resignExecution(t, b, next, executionSeed)
			nextRaw, err := next.Encode()
			if err != nil {
				t.Fatal(err)
			}
			var nextHash types.Hash
			if err := client.call("eth_sendRawTransaction", &nextHash, "0x"+hex.EncodeToString(nextRaw)); err != nil {
				t.Fatal("adopted wallet rejected its PQ authority", err)
			}
			attrs.Timestamp, slot = 12, 2
			builder := coreblock.NewBlockBuilder(bc.Config(), bc, pqPoolReader{current.TxPool()})
			builder.SetState(bc.State())
			nextBlock, nextReceipts, err := builder.BuildBlock(bc.CurrentBlock().Header(), attrs)
			if err != nil || len(nextReceipts) != 1 {
				t.Fatal("adopted PQ wallet was not built", err)
			}
			if err := bc.InsertBlock(nextBlock); err != nil {
				t.Fatal(err)
			}
			if err := bc.ApplyForkchoice(nextBlock.Hash(), nextBlock.Hash(), nextBlock.Hash()); err != nil {
				t.Fatal(err)
			}
			if bc.State().GetNonce(p.Sender) != 2 || nextReceipts[0].TxHash != nextHash {
				t.Fatal("adopted wallet did not retain PQ authority")
			}
		})
	}
}

func decodePQNodeProof(t *testing.T, raw []byte, revision string) (*types.FrameProof12714, error) {
	t.Helper()
	if types.IsProofClaimsRevision(revision) {
		return types.DecodeProofClaimsAtRevision(raw, revision)
	}
	return types.DecodeProof12714(raw)
}
