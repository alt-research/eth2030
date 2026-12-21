//go:build dependency8288_native

package execution

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/framewallet"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// This is a real-SDK component control, not a persistent devnet. Inputs are
// mandatory. Only the deliberately public qualification SPHINCS key is used.
func TestNativeDependencyWalletBindsFullKeyAndContainingTransaction(t *testing.T) {
	binary, directory := os.Getenv("DEPENDENCY8288_WORKER"), os.Getenv("DEPENDENCY8288_FIXTURES")
	if binary == "" || directory == "" {
		t.Fatal("mandatory native inputs missing")
	}
	var old dependency8288.Artifact
	fixture, err := os.ReadFile(filepath.Join(directory, "direct.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(fixture, &old); err != nil || len(old.Claims) != 1 {
		t.Fatal("qualification key", err)
	}
	key := types.Hash(old.Claims[0].Key)
	db, cfg, header, sender := dependencyWalletFixture(t, key, types.Hash{})
	next := types.Hash{31: 81}
	rotation, err := framewallet.RotatePrimary(next)
	if err != nil {
		t.Fatal(err)
	}
	tx := dependencyWalletTx(cfg, sender, []types.Frame8141{
		walletDependency(key, types.Hash{}), walletVerify(),
		{Mode: types.ModeSender, Data: rotation, Limits: types.FrameGasLimits{Execution: 30_000, State: 100_000}},
	})
	frame := tx.Inner().(*types.FrameTx8141)
	message, err := frame.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal([32]byte(message))
	if err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(t.TempDir(), "public-message.json")
	if err = os.WriteFile(inputPath, input, 0600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), binary, "--public-sphincs-fixture", inputPath).Output()
	if err != nil {
		t.Fatal("public-only offline fixture signer", err)
	}
	var signature dependency8288.Signature
	if err = json.Unmarshal(out, &signature); err != nil || signature.Claim.Key != [32]byte(key) || signature.Claim.Message != [32]byte(message) || len(signature.Signature) != 7740 {
		t.Fatal("genuine signature does not bind tx/key", err)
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
	if err = runner.VerifyDirect(t.Context(), signature.Claim, signature.Signature); err != nil {
		t.Fatal(err)
	}
	wrong := signature.Claim
	wrong.Message[0] ^= 1
	if err = runner.VerifyDirect(t.Context(), wrong, signature.Signature); !errors.Is(err, dependency8288.ErrRejected) {
		t.Fatal("wrong message accepted", err)
	}
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	deps, err := frame.DependenciesDraft8288()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := dependency8288.EncodeWrapper(dependency8288.Wrapper{Transactions: [][]byte{wire}, Dependencies: deps, DirectProofs: [][]byte{signature.Signature}})
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := dependency8288.VerifyWrapper(t.Context(), raw, cfg.FrameExtensions(header.Time), nil, runner)
	if err != nil {
		t.Fatal(err)
	}
	before := db.Dup()
	receipt, _, err := applyTransactionInternal(cfg, nil, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit), nil, nil, vm.Config{Dependency8288Verified: wrapped.Coverage()})
	if err != nil || receipt.FrameResults8141[2].Status != 1 || db.GetState(sender, types.Hash{}) != next {
		t.Fatal("real signed mode5 wallet rotation failed", receipt, err)
	}
	proof, err := runner.Prove(t.Context(), nil, []dependency8288.Signature{signature}, nil)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := dependency8288.DependenciesHash(deps)
	if err != nil {
		t.Fatal(err)
	}
	proofHash := types.Hash(gethcrypto.Keccak256Hash(proof.Proof))
	header.BlockDepsHash, header.DependencyProofHash = &digest, &proofHash
	block, err := types.NewBlock(header, &types.Body{Transactions: []*types.Transaction{tx}}).WithDependencyProof8288(proof.Proof)
	if err != nil {
		t.Fatal(err)
	}
	coverage, err := dependency8288.VerifyBlock(t.Context(), runner, block, cfg.FrameExtensions(header.Time))
	if err != nil {
		t.Fatal(err)
	}
	replayed, _, err := applyTransactionInternal(cfg, nil, before, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit), nil, nil, vm.Config{Dependency8288Verified: coverage})
	if err != nil || replayed.Status != 1 || before.GetRoot() != db.GetRoot() {
		t.Fatal("genuine block-proof replay differs", replayed, err)
	}
	// Same proof/authority must not authenticate changed transaction bytes.
	frame.Frames[2].Data[63] ^= 1
	if coverage.AuthorizesFrame(frame) {
		t.Fatal("changed rotation authorized by prior proof")
	}
}
