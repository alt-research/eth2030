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
	"time"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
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
	t.Run("aggregate-only-IL-and-direct-pool-exact-builder", func(t *testing.T) {
		var wide dependency8288.Artifact
		raw, err := os.ReadFile(filepath.Join(directory, "wide.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, &wide); err != nil || len(wide.Claims) != 17 {
			t.Fatal("real wide IL proof absent", err)
		}
		makeTx := func(c dependency8288.Claim, nonce uint64, from types.Address) *types.Transaction {
			t.Helper()
			d := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(c.Message), VerificationKeyHash: types.Hash(c.Key)}
			tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: from, NonceSeq: nonce, Frames: []types.Frame8141{{Mode: 5, Data: d.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
			cfg.BindProofTransaction(tx, 12)
			return tx
		}
		var ilWires [][]byte
		var ilTxs []*types.Transaction
		for i := len(wide.Claims) - 1; i >= 0; i-- {
			tx := makeTx(wide.Claims[i], uint64(i+1), sender)
			wire, err := tx.EncodeRLP()
			if err != nil {
				t.Fatal(err)
			}
			ilWires = append(ilWires, wire)
			ilTxs = append(ilTxs, tx)
		}
		deps, err := types.BlockDependenciesDraft8288(ilTxs, cfg.FrameExtensions(12))
		if err != nil {
			t.Fatal(err)
		}
		digest, err := dependency8288.DependenciesHash(deps)
		if err != nil {
			t.Fatal(err)
		}
		il, err := dependency8288.VerifyInclusionProof(t.Context(), runner, ilWires, digest, wide.Proof, cfg.FrameExtensions(12))
		if err != nil {
			t.Fatal(err)
		}
		attrs := &block.BuildBlockAttributes{Timestamp: 12, SlotNumber: &slot, GasLimit: genesis.GasLimit(), InclusionListTxs: ilWires, DependencyInclusions: []*dependency8288.VerifiedInclusion{il}}
		build := func(pool *nativeMode5Pool) *block.BlockBuilder {
			b := block.NewBlockBuilder(&cfg, nil, pool)
			b.SetDependency8288Runner(runner)
			b.SetState(db.Dup())
			return b
		}
		ilOnly, receipts, err := build(&nativeMode5Pool{}).BuildBlock(genesis.Header(), attrs)
		if err != nil || len(ilOnly.Transactions()) != 17 || len(receipts) != 17 {
			t.Fatal("reverse-nonce IL was silently omitted without pool material", err)
		}
		proof, ok := ilOnly.DependencyProof8288()
		if !ok || hex.EncodeToString(proof) != hex.EncodeToString(wide.Proof) {
			t.Fatal("exact IL proof material was lost or needlessly reproved")
		}
		replay := db.Dup()
		if _, err = processor.ProcessWithBAL(ilOnly, replay); err != nil || replay.GetRoot() != ilOnly.Root() {
			t.Fatal("IL-only full replay differs", err)
		}
		async := payload.NewAsyncBuilder(&cfg, &nativeMode5Pool{}, payload.AsyncBuilderConfig{Dependency8288Runner: runner, Workers: 1, Timeout: 30 * time.Second})
		async.Start()
		defer async.Stop()
		asyncWires := make([][]byte, len(ilWires))
		for i, wire := range ilWires {
			asyncWires[i] = append([]byte(nil), wire...)
		}
		asyncAttrs := &payload.BuildAttributes{Timestamp: 12, GasLimit: genesis.GasLimit(), SlotNumber: &slot, InclusionListTxs: asyncWires, DependencyInclusions: []*dependency8288.VerifiedInclusion{il}}
		pending, err := async.QueueBuild(payload.PayloadID{99}, genesis.Hash(), genesis.Header(), db.Dup(), asyncAttrs)
		if err != nil {
			t.Fatal(err)
		}
		asyncAttrs.InclusionListTxs[0][0] ^= 1
		asyncAttrs.DependencyInclusions[0] = nil
		asyncResult, err := pending.Wait(30 * time.Second)
		if err != nil || asyncResult.Status != payload.BuildStatusCompleted || len(asyncResult.Block.Transactions()) != 17 || asyncResult.Block.Root() != ilOnly.Root() {
			t.Fatal("async build lost owned IL material or changed state root", err)
		}
		missing := *attrs
		missing.DependencyInclusions = nil
		if _, _, err = build(&nativeMode5Pool{}).BuildBlock(genesis.Header(), &missing); !errors.Is(err, dependency8288.ErrUnavailable) {
			t.Fatal("missing IL proof excused mandatory transactions", err)
		}
		var signatures []dependency8288.Signature
		raw, err = os.ReadFile(filepath.Join(directory, "signatures.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, &signatures); err != nil {
			t.Fatal(err)
		}
		other := types.Address{18: 0x81, 19: 2}
		extra := makeTx(signatures[0].Claim, 1, other)
		extraWire, err := extra.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		extraDeps, err := extra.Inner().(*types.FrameTx8141).DependenciesDraft8288()
		if err != nil {
			t.Fatal(err)
		}
		directWire, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{extraWire}, Dependencies: extraDeps, DirectProofs: [][]byte{signatures[0].Signature}})
		if err != nil {
			t.Fatal(err)
		}
		direct, err := dependency8288.VerifyWrapper(t.Context(), directWire, cfg.FrameExtensions(12), nil, runner)
		if err != nil {
			t.Fatal(err)
		}
		mixedState := state.NewMemoryStateDB()
		eips.ApplyBuilderRequestGenesis(mixedState)
		mixedState.SetNonce(types.NonceManager8250, 1)
		mixedState.SetCode(types.NonceManager8250, types.NonceManagerCode8250)
		alloc := config.GenesisAlloc{}
		for _, account := range []types.Address{sender, other} {
			alloc[account] = config.GenesisAccount{Nonce: 1, Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), Code: []byte{0x60, 3, 0x5f, 0x5f, 0xaa}}
		}
		mixedGenesis := (&config.Genesis{Config: &cfg, GasLimit: 30000000, BaseFee: big.NewInt(1), Alloc: alloc}).SetupGenesisBlock(mixedState)
		mixedBuilder := block.NewBlockBuilder(&cfg, nil, &nativeMode5Pool{txs: []*types.Transaction{extra}, wrapper: direct})
		mixedBuilder.SetDependency8288Runner(runner)
		mixedBuilder.SetState(mixedState.Dup())
		mixed, mixedReceipts, err := mixedBuilder.BuildBlock(mixedGenesis.Header(), attrs)
		if err != nil || len(mixed.Transactions()) != 18 || len(mixedReceipts) != 18 {
			t.Fatal("direct pool and aggregate-only IL combination failed", err)
		}
		replay = mixedState.Dup()
		if _, err = processor.ProcessWithBAL(mixed, replay); err != nil || replay.GetRoot() != mixed.Root() {
			t.Fatal("mixed IL/pool exact proof and state replay differ", err)
		}
		// One otherwise covered transaction is currently ineligible. Preserve
		// the original17-claim child, then natively prune the final block to16.
		future := makeTx(wide.Claims[16], 999, sender)
		futureWire, err := future.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		futureWires := append([][]byte(nil), ilWires...)
		futureWires[0] = futureWire
		futureIL, err := dependency8288.VerifyInclusionProof(t.Context(), runner, futureWires, digest, wide.Proof, cfg.FrameExtensions(12))
		if err != nil {
			t.Fatal("full IL crypto verification ignored eligible set", err)
		}
		futureAttrs := *attrs
		futureAttrs.InclusionListTxs = futureWires
		futureAttrs.DependencyInclusions = []*dependency8288.VerifiedInclusion{futureIL}
		prunedBlock, prunedReceipts, err := build(&nativeMode5Pool{}).BuildBlock(genesis.Header(), &futureAttrs)
		if err != nil || len(prunedBlock.Transactions()) != 16 || len(prunedReceipts) != 16 {
			t.Fatal("IL ineligibility did not prune selected exact keep", err)
		}
		replay = db.Dup()
		if _, err = processor.ProcessWithBAL(prunedBlock, replay); err != nil || replay.GetRoot() != prunedBlock.Root() {
			t.Fatal("pruned IL proof or full state replay differs", err)
		}
	})
}
