//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	worker "github.com/eth2030/eth2030/core/pq8288"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
)

// Actual native signatures/recursive proofs cross disposable OS processes.
// Transport-fault unit fixtures never count as this cryptographic acceptance.
func TestRealPQ8288DisposableWorkerProveVerifyPruneAndReject(t *testing.T) {
	directory := t.TempDir()
	binary := filepath.Join(directory, "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", binary, "./cmd/pq8288-worker")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build actual worker: %v: %s", err, output)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	runner, err := worker.NewRunner(binary, hex.EncodeToString(digest[:]), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := runner.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	backend, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	first, err := backend.SignFixture([32]byte{0x71}, [32]byte{0x91})
	if err != nil {
		t.Fatal(err)
	}
	second, err := backend.SignFixture([32]byte{0x72}, [32]byte{0x92})
	if err != nil {
		t.Fatal(err)
	}
	convert := func(s leanvm.SignedMessage) worker.Signature {
		return worker.Signature{Claim: worker.Claim{Key: s.Claim.Key, Message: s.Claim.Message}, Signature: s.Signature}
	}
	signatures := []worker.Signature{convert(first), convert(second)}
	artifact, err := runner.Prove(ctx, nil, signatures, nil)
	if err != nil {
		t.Fatal("real worker proving", err)
	}
	if len(artifact.Claims) != 2 || len(artifact.Proof) == 0 {
		t.Fatal("worker lost exact claims")
	}
	if err := runner.Verify(ctx, artifact.Proof, artifact.Claims); err != nil {
		t.Fatal("real worker verification", err)
	}
	if err := backend.Verify(artifact.Proof, []leanvm.Claim{first.Claim, second.Claim}); err != nil {
		t.Fatal("independent native consumer", err)
	}
	keep := []worker.Claim{signatures[1].Claim}
	if err := runner.Verify(ctx, artifact.Proof, keep); !errors.Is(err, worker.ErrRejected) {
		t.Fatal("aggregate accepted against subset or failed locally", err)
	}
	wrong := append([]worker.Claim(nil), artifact.Claims...)
	wrong[0].Message[0] ^= 1
	if err := runner.Verify(ctx, artifact.Proof, wrong); !errors.Is(err, worker.ErrRejected) {
		t.Fatal("wrong message statement", err)
	}
	if err := runner.Verify(ctx, append([]byte{1}, artifact.Proof...), artifact.Claims); !errors.Is(err, worker.ErrRejected) {
		t.Fatal("version-prefixed proof accepted or failed locally", err)
	}
	pruned, err := runner.Prove(ctx, []worker.Artifact{artifact}, nil, keep)
	if err != nil {
		t.Fatal("real recursive prune", err)
	}
	if len(pruned.Claims) != 1 || pruned.Claims[0] != keep[0] {
		t.Fatal("recursive prune retained wrong claims")
	}
	if err := runner.Verify(ctx, pruned.Proof, keep); err != nil {
		t.Fatal(err)
	}
	if err := backend.Verify(pruned.Proof, []leanvm.Claim{second.Claim}); err != nil {
		t.Fatal("independent recursive consumer", err)
	}
	if err := runner.Verify(ctx, pruned.Proof, artifact.Claims); !errors.Is(err, worker.ErrRejected) {
		t.Fatal("pruned proof falsely covers removed dependency", err)
	}
	t.Logf("source-built pinned worker sha256=%x; real proof=%d bytes; pruned=%d bytes", digest, len(artifact.Proof), len(pruned.Proof))
}

// This validates actual transaction-derived stripped claims and commitments;
// account execution and native multi-node finality are separate acceptance gates.
func TestRealPQ8288TransactionDerivedBlockProofAuthorization(t *testing.T) {
	directory := t.TempDir()
	binary := filepath.Join(directory, "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", binary, "./cmd/pq8288-worker")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build worker: %v: %s", err, output)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	runner, err := worker.NewRunner(binary, hex.EncodeToString(digest[:]), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	backend, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	seed := [32]byte{0x73}
	probe, err := backend.SignFixture(seed, [32]byte{})
	if err != nil {
		t.Fatal(err)
	}
	verifier := types.ProofClaimsVerifierAddresses()[2]
	app := types.Address{0: 0x90}
	p := &types.FrameProof12714{ChainID: big.NewInt(1337), Sender: types.Address{19: 0xab}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(10000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{
		{Mode: types.ModeProofClaims75fa, Target: &verifier, Data: make([]byte, 64+leanvm.SignatureBytes), Limits: types.FrameGasLimits{Execution: 13300}},
		{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
		{Mode: types.ModeSender, Target: &app, Limits: types.FrameGasLimits{Execution: 100000, State: 1000000}},
	}}
	p, err = p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data[:32], probe.Claim.Key[:])
	message, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := backend.SignFixture(seed, [32]byte(message))
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data[64:], signed.Signature)
	completeTx := types.NewFrameTransaction12714(p)
	if err := completeTx.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	selected, proof, err := worker.AggregateTransactions(ctx, runner, []*types.Transaction{completeTx})
	if err != nil || len(selected) != 1 || len(proof) == 0 {
		t.Fatal("production final-selection aggregation", err)
	}
	tx := selected[0]
	if !tx.Inner().(*types.FrameTx8141).ProofProfile12714().IsStripped8288(0) || completeTx.Inner().(*types.FrameTx8141).ProofProfile12714().IsStripped8288(0) {
		t.Fatal("aggregation did not preserve the complete pooled transaction")
	}
	if tx.Hash() != completeTx.Hash() {
		t.Fatal("builder aggregation changed private identity")
	}
	deps, err := worker.BlockDependencies(selected)
	if err != nil || len(deps) != 1 {
		t.Fatal(deps, err)
	}
	artifact := worker.Artifact{Proof: proof}
	depsHash, err := types.DependenciesHash8288(deps)
	if err != nil {
		t.Fatal(err)
	}
	proofHash := types.Hash(gethcrypto.Keccak256Hash(artifact.Proof))
	header := &types.Header{Number: big.NewInt(1), Time: 1800000000, GasLimit: 30000000, BaseFee: big.NewInt(1), DependencyProofHash: &proofHash, BlockDepsHash: &depsHash}
	block, err := types.NewBlock(header, &types.Body{Transactions: []*types.Transaction{tx}}).WithDependencyProof8288(artifact.Proof)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := worker.VerifyBlock(ctx, runner, block, true)
	if err != nil {
		t.Fatal("real transaction-bound verification", err)
	}
	if !verified.MatchesCommitments(header) || !verified.Authorizes(verifier, types.Hash(signed.Claim.Key), message) {
		t.Fatal("verified aggregate did not establish its exact protocol claim")
	}
	if verified.Authorizes(types.Address{19: 1}, types.Hash(signed.Claim.Key), message) || verified.Authorizes(verifier, types.Hash(signed.Claim.Key), types.Hash{1}) {
		t.Fatal("aggregate authorized another verifier or message")
	}
	if _, err := worker.VerifyBlock(ctx, nil, block, true); !errors.Is(err, worker.ErrUnavailable) {
		t.Fatal("unavailable native verification became validity", err)
	}
	if _, err := worker.VerifyBlock(ctx, runner, types.NewBlock(header, block.Body()), true); !errors.Is(err, worker.ErrUnavailable) {
		t.Fatal("missing proof availability accepted or falsely invalid", err)
	}
	wrongHeader := header.Copy()
	changed := depsHash
	changed[0] ^= 1
	wrongHeader.BlockDepsHash = &changed
	if _, err := worker.VerifyBlock(ctx, runner, block.WithHeader(wrongHeader), true); !errors.Is(err, worker.ErrRejected) {
		t.Fatal("wrong transaction-derived commitment accepted", err)
	}
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.ChainID = big.NewInt(1337)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.PQ8288 = &config.PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &zero}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	fresh := func() *state.MemoryStateDB {
		db := state.NewMemoryStateDB()
		db.AddBalance(p.Sender, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
		db.SetCode(p.Sender, latestPQWallet(verifier))
		db.SetState(p.Sender, types.Hash{}, types.Hash(probe.Claim.Key))
		db.SetCode(app, []byte{0x60, 7, 0x5f, 0x55, 0})
		return db
	}

	completeState, strippedState := fresh(), fresh()
	completeReceipt, completeGas, err := execution.ReplayFrame8141(&cfg, nil, completeState, header, completeTx, nil, vm.Config{})
	if err != nil {
		t.Fatal("native inline signature execution", err)
	}
	strippedReceipt, strippedGas, err := execution.ReplayFrame8141(&cfg, nil, strippedState, header, tx, nil, vm.Config{PQ8288Verified: verified})
	if err != nil {
		t.Fatal("native aggregate-authorized execution", err)
	}
	if completeGas != strippedGas || completeState.GetRoot() != strippedState.GetRoot() || completeReceipt.TxHash != strippedReceipt.TxHash {
		t.Fatal("aggregate changed execution, gas or private transaction identity")
	}
	if strippedState.GetNonce(p.Sender) != 1 || strippedState.GetState(app, types.Hash{}) != (types.Hash{31: 7}) {
		t.Fatal("real PQ authorization failed to execute contract body")
	}
	if strippedReceipt.FrameResults8141[0].GasUsed.Execution != 13300 {
		t.Fatal("stripping changed full proof-frame gas")
	}
	unauthorized := fresh()
	before := unauthorized.GetRoot()
	if _, _, err := execution.ReplayFrame8141(&cfg, nil, unauthorized, header, tx, nil, vm.Config{}); err == nil {
		t.Fatal("stripped execution bypassed mandatory proof evidence")
	}
	if unauthorized.GetRoot() != before {
		t.Fatal("rejected stripped execution leaked state")
	}

}
