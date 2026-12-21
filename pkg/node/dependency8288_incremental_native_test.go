//go:build dependency8288_native && dependency8288_incremental

package node

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestNativeIncrementalNodePreparesRawInputsAndPublishesExactRound(t *testing.T) {
	binary, directory := os.Getenv("DEPENDENCY8288_WORKER"), os.Getenv("DEPENDENCY8288_FIXTURES")
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	public, err := os.ReadFile(filepath.Join(directory, "signatures.json"))
	if err != nil {
		t.Fatal(err)
	}
	var signatures []dependency8288.Signature
	if err = json.Unmarshal(public, &signatures); err != nil || len(signatures) != 2 {
		t.Fatal("mandatory native public witnesses", err)
	}
	genesis, chainConfig, sender := mode5GenesisJSON(t)
	cfg := makeTestConfig(t)
	cfg.MaxPeers = 0
	cfg.EngineAuthToken = "incremental-node-native-test"
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	if err = os.WriteFile(cfg.GenesisPath, genesis, 0600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(executable)
	cfg.Dependency8288Worker, cfg.Dependency8288WorkerSHA256 = binary, hex.EncodeToString(sum[:])
	cfg.Dependency8288WorkerTransport = "framed-v1"
	cfg.Dependency8288ProverAPI = "v5"
	cfg.Dependency8288ProverURL = os.Getenv("DEPENDENCY8288_PROVER_URL")
	cfg.Dependency8288ProverSHA256 = os.Getenv("DEPENDENCY8288_PROVER_SHA256")
	token, err := dependency8288.ReadProverTokenFile(os.Getenv("DEPENDENCY8288_PROVER_TOKEN_FILE"))
	if err != nil || cfg.Dependency8288ProverURL == "" {
		t.Fatal("mandatory external incremental service", err)
	}
	cfg.Dependency8288ProverToken = filepath.Join(cfg.DataDir, "tenant.token")
	if err = os.WriteFile(cfg.Dependency8288ProverToken, []byte(token), 0600); err != nil {
		t.Fatal(err)
	}
	n := newTestNode(t, &cfg)
	if n.dependency8288Runner.ProvingConcurrency() != 2 {
		t.Fatal("node did not select the incremental transport")
	}
	claim := signatures[0].Claim
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: chainConfig.ChainID,
		NonceKeys: []*big.Int{big.NewInt(42)}, NonceSeq: 0, Sender: sender,
		Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000, State: types.KeyedNonceFirstUseStateGas8250}}},
		Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
	chainConfig.BindProofTransaction(tx, 0)
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	wrapper, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Mode: 0,
		Dependencies: []types.FrameDependency8288{dep}, DirectProofs: [][]byte{signatures[0].Signature}})
	if err != nil {
		t.Fatal(err)
	}
	client := track4NodeRPC(t, n, cfg.EngineAuthToken)
	var ids []types.Hash
	client.call(t, "eth_sendDependencyWrapper8288", &ids, "0x"+hex.EncodeToString(wrapper))
	if len(ids) != 1 || ids[0] != tx.Hash() {
		t.Fatal("native raw wrapper admission")
	}
	if err = n.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		n.mode5Network.mu.Lock()
		round := n.mode5Network.round
		n.mode5Network.mu.Unlock()
		if round != nil {
			got, err := dependency8288.DecodeWrapper(round.raw)
			if err != nil || got.Mode != 1 || len(got.Transactions) != 1 || len(got.Dependencies) != 1 || got.Dependencies[0] != dep {
				t.Fatal("wrong published aggregation statement", err)
			}
			if err = n.dependency8288Runner.Verify(t.Context(), got.Proof, []dependency8288.Claim{claim}); err != nil {
				t.Fatal("node published without independent SDK verification", err)
			}
			if len(n.dependency8288Runner.NeedsPreparation(signatures[:1])) != 0 {
				t.Fatal("early proof was not retained by exact witness identity")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("incremental node did not publish its exact native round")
}
