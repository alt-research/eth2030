//go:build dependency8288_native

package node

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	coreblock "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/txpool"
)

type nativeNodeMode5Pool struct{ *txpool.TxPool }

func (p nativeNodeMode5Pool) Pending() []*types.Transaction {
	return p.TxPool.PendingFlat()
}

func TestNativeMode5NodeRPCAndDurableAggregateOnlyRecovery(t *testing.T) {
	nativeMode5NodeRPCAndDurableRecovery(t, "serve-one")
}

func TestNativeFramedMode5NodeRPCAndDurableAggregateOnlyRecovery(t *testing.T) {
	nativeMode5NodeRPCAndDurableRecovery(t, "framed-v1")
}

func nativeMode5NodeRPCAndDurableRecovery(t *testing.T, transport string) {
	directory, binary := os.Getenv("DEPENDENCY8288_FIXTURES"), os.Getenv("DEPENDENCY8288_WORKER")
	if directory == "" || binary == "" {
		t.Fatal("native qualification inputs are mandatory")
	}
	var artifact dependency8288.Artifact
	raw, err := os.ReadFile(filepath.Join(directory, "direct.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &artifact); err != nil || len(artifact.Claims) != 1 {
		t.Fatal(err)
	}
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(executable)
	genesis, chainConfig, sender := mode5GenesisJSON(t)
	cfg := makeTestConfig(t)
	cfg.MaxPeers = 0
	cfg.EngineAuthToken = "mode5-node-native-test"
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	cfg.Dependency8288Worker, cfg.Dependency8288WorkerSHA256 = binary, hex.EncodeToString(sum[:])
	cfg.Dependency8288WorkerTransport = transport
	// Use a separately owned service worker. Node verification and replay keep
	// their own immutable worker even when proving is configured remotely.
	constructor := dependency8288.NewRunner
	if transport == "framed-v1" {
		constructor = dependency8288.NewPersistentRunner
	}
	serviceWorker, err := constructor(binary, hex.EncodeToString(sum[:]), [32]byte(chainConfig.Dependency8288.VerifyingKey), 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(serviceWorker.Close)
	const serviceToken = "4444444444444444444444444444444444444444444444444444444444444444"
	handler, err := dependency8288.NewProverService(serviceWorker, serviceToken, 1)
	if err != nil {
		t.Fatal(err)
	}
	service := httptest.NewServer(handler)
	t.Cleanup(service.Close)
	cfg.Dependency8288ProverURL = service.URL
	cfg.Dependency8288ProverToken = filepath.Join(cfg.DataDir, "mode5-prover.token")
	if err = os.WriteFile(cfg.Dependency8288ProverToken, []byte(serviceToken), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(cfg.GenesisPath, genesis, 0600); err != nil {
		t.Fatal(err)
	}
	n := newTestNode(t, &cfg)
	client := track4NodeRPC(t, n, cfg.EngineAuthToken)
	claim := artifact.Claims[0]
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: chainConfig.ChainID, NonceKeys: []*big.Int{big.NewInt(42)}, NonceSeq: 0, Sender: sender, Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000, State: types.KeyedNonceFirstUseStateGas8250}}}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
	chainConfig.BindProofTransaction(tx, 0)
	wire, _ := tx.EncodeRLP()
	wrapper, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Mode: 1, Dependencies: []types.FrameDependency8288{dep}, Proof: artifact.Proof})
	if err != nil {
		t.Fatal(err)
	}
	var ids []types.Hash
	client.call(t, "eth_sendDependencyWrapper8288", &ids, "0x"+hex.EncodeToString(wrapper))
	if len(ids) != 1 || ids[0] != tx.Hash() || n.txPool.Count() != 1 {
		t.Fatal("real wrapper RPC did not admit exact transaction")
	}
	if n.blockchain.State().GetState(types.NonceManager8250, types.NonceSlot8250(sender, big.NewInt(42))) != (types.Hash{}) {
		t.Fatal("public-prefix simulation consumed the live keyed nonce")
	}
	t.Run("actual-RLPx-scheduled-wrapper-and-reference-recovery", func(t *testing.T) {
		if err := n.Start(); err != nil {
			t.Fatal(err)
		}
		otherCfg := cfg
		otherCfg.DataDir = t.TempDir()
		otherCfg.GenesisPath = filepath.Join(otherCfg.DataDir, "genesis.json")
		if err := os.WriteFile(otherCfg.GenesisPath, genesis, 0600); err != nil {
			t.Fatal(err)
		}
		observer := newTestNode(t, &otherCfg)
		if err := observer.Start(); err != nil {
			t.Fatal(err)
		}
		connectSyncNodes(t, n, observer)
		wait := func(condition func() bool, failure string) {
			t.Helper()
			until := time.Now().Add(30 * time.Second)
			for time.Now().Before(until) {
				if condition() {
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Fatal(failure)
		}
		wait(func() bool { return observer.txPool.Get(tx.Hash()) != nil }, "scheduled native wrapper did not cross actual RLPx")
		var outbound *mode5Peer
		wait(func() bool {
			n.mode5Network.mu.Lock()
			defer n.mode5Network.mu.Unlock()
			for _, p := range n.mode5Network.peers {
				outbound = p
				return true
			}
			return false
		}, "independent capability did not negotiate")
		wait(func() bool { outbound.mu.Lock(); defer outbound.mu.Unlock(); return outbound.known[tx.Hash()] }, "successful wrapper send did not mark known")
		// The receiver can resolve a queued reference just before removal, then
		// re-admit the already verified wrapper after removal. Hold the miss
		// through that one in-flight admission. The peer processes announcements
		// serially, so the next unresolved reference must trigger recovery.
		var roundID types.Hash
		evictions := 0
		wait(func() bool {
			outbound.mu.Lock()
			defer outbound.mu.Unlock()
			if len(outbound.sent) != 1 || !outbound.known[tx.Hash()] {
				t.Fatal("expected the original single-transaction round")
			}
			if evictions == 0 {
				roundID = outbound.sent[0].id
				if outbound.served[roundID] {
					t.Fatal("unexpected recovery before eviction")
				}
			}
			if outbound.sent[0].id != roundID {
				t.Fatal("reference round changed during recovery")
			}
			// The sender records the request under this lock before sending
			// the full response. Never evict the recovered transaction.
			if outbound.served[roundID] {
				return true
			}
			if observer.txPool.Get(tx.Hash()) != nil {
				if evictions == 2 {
					t.Fatal("repeated readmission without a recovery request")
				}
				observer.txPool.Remove(tx.Hash())
				evictions++
			}
			return false
		}, "missing hash reference did not request a correlated full wrapper")
		wait(func() bool { return observer.txPool.Get(tx.Hash()) != nil }, "full wrapper recovery lost aggregate-only transaction")
		children, rawSignatures, err := observer.txPool.Dependency8288Inputs([]types.Hash{tx.Hash()})
		if err != nil || len(children) != 1 || len(rawSignatures) != 0 {
			t.Fatal("peer recovery fabricated raw signatures", err)
		}
	})
	if err = n.Stop(); err != nil {
		t.Fatal(err)
	}
	restored := newTestNode(t, &cfg)
	if restored.txPool.Get(tx.Hash()) == nil || restored.txPool.Dependency8288Coverage(tx.Hash()) == nil {
		t.Fatal("cold restart lost aggregate-only public material")
	}
	children, direct, err := restored.txPool.Dependency8288Inputs([]types.Hash{tx.Hash()})
	if err != nil || len(children) != 1 || len(direct) != 0 {
		t.Fatal("restart fabricated missing raw signatures", err)
	}
	if err = restored.Stop(); err != nil {
		t.Fatal(err)
	}
	path := cfg.ResolvePath("dependency8288.json")
	journal, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]json.RawMessage
	if err = json.Unmarshal(journal, &envelope); err != nil {
		t.Fatal(err)
	}
	envelope["SHA256"] = json.RawMessage(`"0000000000000000000000000000000000000000000000000000000000000000"`)
	journal, _ = json.Marshal(envelope)
	if err = os.WriteFile(path, journal, 0600); err != nil {
		t.Fatal(err)
	}
	if broken, err := New(&cfg); err == nil {
		_ = broken.Stop()
		t.Fatal("corrupt recovery journal was silently discarded")
	}
	t.Run("mode5-proof-history-over-real-ETH-and-native-import", func(t *testing.T) {
		fresh := func() *Node {
			t.Helper()
			owned := cfg
			owned.DataDir = t.TempDir()
			owned.GenesisPath = filepath.Join(owned.DataDir, "genesis.json")
			if err := os.WriteFile(owned.GenesisPath, genesis, 0600); err != nil {
				t.Fatal(err)
			}
			return newTestNode(t, &owned)
		}
		source, target := fresh(), fresh()
		if _, err := source.txPool.AddDependencyWrapper(t.Context(), wrapper, source.dependency8288Runner); err != nil {
			t.Fatal(err)
		}
		builder := coreblock.NewBlockBuilder(source.blockchain.Config(), source.blockchain, nativeNodeMode5Pool{source.txPool})
		builder.SetDependency8288Runner(source.dependency8288Runner)
		builder.SetState(source.blockchain.State().Dup())
		slot := uint64(1)
		beaconRoot := types.Hash{}
		built, receipts, err := builder.BuildBlock(source.blockchain.Genesis().Header(), &coreblock.BuildBlockAttributes{Timestamp: 12, SlotNumber: &slot, BeaconRoot: &beaconRoot, GasLimit: source.blockchain.Genesis().GasLimit()})
		if err != nil || len(receipts) != 1 {
			t.Fatal("native node build failed", err)
		}
		if _, err = source.blockchain.InsertSyncedBlockWithResult(built); err != nil {
			t.Fatal("source native import failed", err)
		}
		if err = source.blockchain.ApplyForkchoice(built.Hash(), types.Hash{}, types.Hash{}); err != nil {
			t.Fatal(err)
		}
		if err = source.Start(); err != nil {
			t.Fatal(err)
		}
		if err = target.Start(); err != nil {
			t.Fatal(err)
		}
		connectSyncNodes(t, source, target)
		fetchCtx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		fetched, err := target.ethHandler.FetchBlock(fetchCtx, built.Hash())
		if err != nil {
			t.Fatal("negotiated mode5 history could not fetch body/proof", err)
		}
		proof, available := fetched.DependencyProof8288()
		if !available || hex.EncodeToString(proof) != hex.EncodeToString(artifact.Proof) {
			t.Fatal("history fetch lost exact aggregate bytes")
		}
		if _, err = target.blockchain.InsertSyncedBlockWithResult(fetched); err != nil {
			t.Fatal("downloaded mode5 block did not re-execute natively", err)
		}
		if err = target.blockchain.ApplyForkchoice(built.Hash(), types.Hash{}, types.Hash{}); err != nil {
			t.Fatal(err)
		}
		if target.blockchain.State().GetRoot() != built.Root() {
			t.Fatal("observer history re-execution root differs")
		}
	})
}
