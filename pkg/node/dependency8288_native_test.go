//go:build dependency8288_native

package node

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestNativeMode5NodeRPCAndDurableAggregateOnlyRecovery(t *testing.T) {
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
}
