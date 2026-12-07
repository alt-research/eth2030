//go:build dependency8288_native

package block_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

type nativeMode5Pool struct {
	txs     []*types.Transaction
	wrapper *dependency8288.VerifiedWrapper
}

func (p *nativeMode5Pool) Pending() []*types.Transaction { return p.txs }
func (p *nativeMode5Pool) Dependency8288Coverage(id types.Hash) *dependency8288.Verified {
	return p.wrapper.Coverage()
}
func (p *nativeMode5Pool) Dependency8288Inputs([]types.Hash) ([]dependency8288.Artifact, []dependency8288.Signature, error) {
	c, d := p.wrapper.ProvingInputs()
	return c, d, nil
}

func TestNativeMode5AggregateOnlyBuilderAndFullReplay(t *testing.T) {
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
		t.Fatal("native fixture", err)
	}
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(executable)
	vk := types.HexToHash(dependency8288.VerificationKeyHex)
	runner, err := dependency8288.NewRunner(binary, hex.EncodeToString(sum[:]), [32]byte(vk), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	if err = runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	cfg := *config.TestConfigHogota
	z := uint64(0)
	cfg.Proof12714Time, cfg.EIP8250Time, cfg.EIP7906Time = &z, &z, &z
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &z, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: vk}
	if err = cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	sender := types.Address{18: 0x81, 19: 1}
	db := state.NewMemoryStateDB()
	eips.ApplyBuilderRequestGenesis(db)
	db.SetNonce(types.NonceManager8250, 1)
	db.SetCode(types.NonceManager8250, types.NonceManagerCode8250)
	// Explicitly permissionless account code isolates genuine dependency proof,
	// fee/receipt and replay plumbing; wallet authentication is a separate gate.
	genesis := (&config.Genesis{Config: &cfg, GasLimit: 30000000, BaseFee: big.NewInt(1), Alloc: config.GenesisAlloc{sender: {Nonce: 1, Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), Code: []byte{0x60, 3, 0x5f, 0x5f, 0xaa}}}}).SetupGenesisBlock(db)
	claim := artifact.Claims[0]
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
	tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: sender, NonceSeq: 1, Frames: []types.Frame8141{{Mode: 5, Data: dep.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
	cfg.BindProofTransaction(tx, 12)
	wire, _ := tx.EncodeRLP()
	wrapperRaw, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Mode: 1, Dependencies: []types.FrameDependency8288{dep}, Proof: artifact.Proof})
	if err != nil {
		t.Fatal(err)
	}
	verified, err := dependency8288.VerifyWrapper(t.Context(), wrapperRaw, cfg.FrameExtensions(12), nil, runner)
	if err != nil {
		t.Fatal(err)
	}
	owned, err := verified.Transactions()
	if err != nil {
		t.Fatal(err)
	}
	pool := &nativeMode5Pool{txs: owned, wrapper: verified}
	builder := block.NewBlockBuilder(&cfg, nil, pool)
	builder.SetDependency8288Runner(runner)
	builder.SetState(db.Dup())
	slot := uint64(1)
	built, receipts, err := builder.BuildBlock(genesis.Header(), &block.BuildBlockAttributes{Timestamp: 12, SlotNumber: &slot, GasLimit: genesis.GasLimit()})
	if err != nil {
		t.Fatal(err)
	}
	if len(built.Transactions()) != 1 || len(receipts) != 1 || receipts[0].FrameResults8141[0].GasUsed.Execution != 3000 || receipts[0].TxHash != tx.Hash() {
		t.Fatal("selected mode5 transaction/receipt missing")
	}
	proof, available := built.DependencyProof8288()
	if !available || hex.EncodeToString(proof) != hex.EncodeToString(artifact.Proof) {
		t.Fatal("exact aggregate was needlessly reproved or lost")
	}
	processor := execution.NewStateProcessor(&cfg).WithDependency8288Runner(runner)
	replay := db.Dup()
	result, err := processor.ProcessWithBAL(built, replay)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || replay.GetRoot() != built.Root() {
		t.Fatal("native builder/import roots differ")
	}
	bad, _ := built.WithDependencyProof8288([]byte{1})
	root := db.GetRoot()
	if _, err = processor.Process(bad, db); !errors.Is(err, dependency8288.ErrRejected) || db.GetRoot() != root {
		t.Fatal("bad proof not rejected before state", err)
	}
	unavailable := execution.NewStateProcessor(&cfg)
	if _, err = unavailable.Process(built, db); !errors.Is(err, dependency8288.ErrUnavailable) || db.GetRoot() != root {
		t.Fatal("unavailable verifier changed state or became INVALID", err)
	}
	if _, err = dependency8288.AggregateSelected(context.Background(), nil, built.Transactions(), cfg.FrameExtensions(12), nil, nil); !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("missing proof material fallback", err)
	}
}
