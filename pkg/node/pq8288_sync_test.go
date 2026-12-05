package node

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	coreblock "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/types"
	syncbeacon "github.com/eth2030/eth2030/sync/beacon"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// This helper answers readiness only. Empty-block lifecycle tests need no
// signature/proof work; all crypto actions fail unavailable, never VALID.
// Genuine worker acceptance lives in the isolated native module/live campaign.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--serve-one" {
		request, err := pq8288.ReadRequest(os.Stdin)
		if err != nil {
			os.Exit(2)
		}
		status := "unavailable"
		if request.Action == "ready" {
			status = "ready"
		}
		if err := json.NewEncoder(os.Stdout).Encode(pq8288.Response{Version: pq8288.ProtocolVersion, LeanVMRevision: pq8288.LeanVMRevision, Status: status}); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func privatePQCoordinatorNode(t *testing.T, accounts map[string]any) *Node {
	t.Helper()
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	chainConfig := genesis["config"].(map[string]any)
	chainConfig["terminalTotalDifficulty"], chainConfig["hogotaTime"], chainConfig["glamsterdanTime"], chainConfig["amsterdamTime"] = 0, 0, 0, 0
	chainConfig["proof12714Time"], chainConfig["proof12714Revision"], chainConfig["proof12714Verifiers"] = 0, types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
	chainConfig["pq8288"] = map[string]any{"profile": types.PQ8288GenesisRevision, "time": 0}
	for address, account := range accounts {
		genesis["alloc"].(map[string]any)[address] = account
	}
	wire, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	cfg := makeTestConfig(t)
	cfg.MaxPeers = 0
	cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
	if err := os.WriteFile(cfg.GenesisPath, wire, 0600); err != nil {
		t.Fatal(err)
	}
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(binary)
	cfg.PQ8288Worker, cfg.PQ8288WorkerSHA256 = path, hex.EncodeToString(digest[:])
	return newTestNode(t, &cfg)
}

func TestPrivatePQ8288ProductionCoordinatorAdoptsWithoutBogotaListView(t *testing.T) {
	n := privatePQCoordinatorNode(t, nil)
	bc := n.Blockchain()
	builder := coreblock.NewBlockBuilder(bc.Config(), bc, nil)
	builder.SetState(bc.State().Dup())
	builder.SetPQ8288Runner(bc.PQ8288Runner())
	beacon := types.Hash{31: 1}
	block, _, err := builder.BuildBlock(bc.Genesis().Header(), &coreblock.BuildBlockAttributes{Timestamp: 12, GasLimit: 30000000, BeaconRoot: &beacon, Withdrawals: []*types.Withdrawal{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := bc.InsertSyncedBlock(block); err != nil {
		t.Fatal(err)
	}
	view, err := bc.ReadBogotaPayload(block.Hash())
	if err != nil || view != nil {
		t.Fatal("fixture unexpectedly supplied a FOCIL verdict", err)
	}
	if err := n.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: block.Hash(), Safe: bc.Genesis().Hash(), Finalized: bc.Genesis().Hash()}); err != nil {
		t.Fatal("private V4 coordinator demanded an unselected FOCIL view", err)
	}
	if bc.CurrentBlock().Hash() != block.Hash() {
		t.Fatal("production coordinator did not adopt private payload")
	}
}

type privatePQSelectedTransactions struct{ txs []*types.Transaction }

func (p privatePQSelectedTransactions) Pending() []*types.Transaction { return p.txs }

// Real inline secp PROOF deliberately isolates reorg/witness lifecycle from
// native proving. The separate native campaign exercises stripped SPHINCS.
func TestPrivatePQCanonicalReorgReadmitsOriginalCompleteJournalWitness(t *testing.T) {
	key, err := gethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	identity := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
	sender, app := types.Address{0: 0x93, 19: 1}, types.Address{0: 0x93, 19: 2}
	verifier := types.ProofClaimsVerifierAddresses()[0]
	wallet := append([]byte{0x60, 8, 0xb0, 0x5f, 0x54, 0x73}, verifier[:]...)
	wallet = append(wallet, 0xb4)
	wallet = append(wallet, 0x60, byte(len(wallet)+6), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x60, 3, 0x5f, 0x5f, 0xaa)
	n := privatePQCoordinatorNode(t, map[string]any{
		sender.Hex(): map[string]any{"balance": "1000000000000000000", "code": "0x" + hex.EncodeToString(wallet), "storage": map[string]string{(types.Hash{}).Hex(): types.BytesToHash(identity[:]).Hex()}},
		app.Hex():    map[string]any{"balance": "0", "code": "0x60015f5500"},
	})
	bc := n.Blockchain()
	data := make([]byte, 129)
	copy(data[12:32], identity[:])
	p := &types.FrameProof12714{ChainID: bc.Config().ChainID, Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(100000000000000000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: []types.Frame8141{
		{Mode: types.ModeProofClaims75fa, Target: &verifier, Data: data, Limits: types.FrameGasLimits{Execution: 3100}},
		{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
		{Mode: types.ModeSender, Target: &app, Limits: types.FrameGasLimits{Execution: 30000, State: 200000}},
	}}
	p, err = p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	message, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	signature, err := gethcrypto.Sign(message[:], key)
	if err != nil {
		t.Fatal(err)
	}
	p.Frames[0].Data[64] = signature[64]
	copy(p.Frames[0].Data[65:], signature[:64])
	tx := types.NewFrameTransaction12714(p)
	if err := tx.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	original, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if err := n.txPool.AddLocal(tx); err != nil {
		t.Fatal(err)
	}
	if err := n.txJournal.Insert(tx, true); err != nil {
		t.Fatal(err)
	}
	build := func(timestamp uint64, txs []*types.Transaction) *types.Block {
		t.Helper()
		builder := coreblock.NewBlockBuilder(bc.Config(), bc, privatePQSelectedTransactions{txs})
		builder.SetState(bc.State().Dup())
		builder.SetPQ8288Runner(bc.PQ8288Runner())
		beacon := types.Hash{31: 1}
		block, _, err := builder.BuildBlock(bc.Genesis().Header(), &coreblock.BuildBlockAttributes{Timestamp: timestamp, GasLimit: 30000000, BeaconRoot: &beacon, Withdrawals: []*types.Withdrawal{}})
		if err != nil {
			t.Fatal(err)
		}
		if len(block.Transactions()) != len(txs) {
			t.Fatal("real signed test transaction did not execute")
		}
		if err := bc.InsertSyncedBlock(block); err != nil {
			t.Fatal(err)
		}
		return block
	}
	included, alternate := build(12, []*types.Transaction{tx}), build(13, nil)
	if err := n.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: included.Hash()}); err != nil {
		t.Fatal(err)
	}
	if bc.State().GetNonce(sender) != 1 || n.txPool.Get(tx.Hash()) != nil {
		t.Fatal("included transaction was not confirmed/evicted")
	}
	if err := n.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: alternate.Hash()}); err != nil {
		t.Fatal(err)
	}
	if bc.State().GetNonce(sender) != 0 {
		t.Fatal("alternate branch did not revert the sender nonce")
	}
	restored := n.txPool.Get(tx.Hash())
	if restored == nil {
		t.Fatal("canonical reorg lost the locally journaled complete witness")
	}
	raw, err := restored.EncodeRLP()
	if err != nil || !bytes.Equal(raw, original) || !restored.UsesPQ8288() {
		t.Fatal("reorg altered complete witness/private identity", err)
	}
}
