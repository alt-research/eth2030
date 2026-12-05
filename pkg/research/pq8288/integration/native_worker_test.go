//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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
