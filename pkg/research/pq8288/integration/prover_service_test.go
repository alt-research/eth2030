//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	worker "github.com/eth2030/eth2030/core/pq8288"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
)

func TestRealPQ8288IndependentProverLocalVerificationAndRecovery(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", binary, "./cmd/pq8288-worker")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build source-pinned native worker: %v: %s", err, output)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	checksum := hex.EncodeToString(digest[:])
	const token = "2222222222222222222222222222222222222222222222222222222222222222"
	newBackend := func() *worker.Runner {
		t.Helper()
		runner, err := worker.NewRunner(binary, checksum, 2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(runner.Close)
		return runner
	}
	serviceRunner := newBackend()
	handler, err := worker.NewProverService(serviceRunner, token, 2)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	remote, err := worker.NewRemoteProver(server.URL, token, checksum)
	if err != nil {
		t.Fatal(err)
	}
	local, err := worker.NewRunnerWithProver(binary, checksum, 2, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := local.Ready(ctx); err != nil {
		t.Fatal("real service and independent local verifier readiness", err)
	}
	if err := remote.Ready(ctx); err != nil {
		t.Fatal("real aggregation service readiness", err)
	}
	independent, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	var signatures []worker.Signature
	var expected []leanvm.Claim
	for _, seed := range []byte{0xa7, 0xa8} {
		signed, err := independent.SignFixture([32]byte{seed}, [32]byte{seed, 9})
		if err != nil {
			t.Fatal(err)
		}
		signatures = append(signatures, worker.Signature{Claim: worker.Claim{Key: signed.Claim.Key, Message: signed.Claim.Message}, Signature: signed.Signature})
		expected = append(expected, signed.Claim)
	}
	proof, err := local.Prove(ctx, nil, signatures, nil)
	if err != nil || len(proof.Proof) == 0 || len(proof.Claims) != 2 {
		t.Fatal("real independent service proving", err)
	}
	if err := independent.Verify(proof.Proof, expected); err != nil {
		t.Fatal("independent genuine SDK rejects returned statement", err)
	}
	keep := []worker.Claim{signatures[1].Claim}
	pruned, err := local.Prove(ctx, []worker.Artifact{proof}, nil, keep)
	if err != nil || len(pruned.Claims) != 1 || pruned.Claims[0] != keep[0] {
		t.Fatal("service recursive pruning changed exact statement", err)
	}
	if err := independent.Verify(pruned.Proof, expected[1:]); err != nil {
		t.Fatal(err)
	}
	bad := append([]worker.Signature(nil), signatures...)
	bad[0].Signature = append([]byte(nil), bad[0].Signature...)
	bad[0].Signature[0] ^= 1
	if _, err := local.Prove(ctx, nil, bad, nil); !errors.Is(err, worker.ErrUnavailable) || errors.Is(err, worker.ErrRejected) {
		t.Fatal("failed generation invalidated original transaction input", err)
	}
	status, err := remote.Status(ctx)
	if err != nil || status.ProofRequests != 3 || status.CompletedProofs != 2 || status.FailedProofs != 1 {
		t.Fatal("service counters do not reflect actual native proof operations", status, err)
	}
	for _, input := range []struct {
		name  string
		proof []byte
	}{
		{"corrupted proof", append([]byte{proof.Proof[0] ^ 1}, proof.Proof[1:]...)},
		{"subset proof claiming full statement", pruned.Proof},
	} {
		t.Run(input.name, func(t *testing.T) {
			malicious := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(worker.ProverWorkerHeader, checksum)
				_ = json.NewEncoder(w).Encode(worker.Response{Version: worker.ProtocolVersion, LeanVMRevision: worker.LeanVMRevision, Status: "proved", Proof: input.proof, Claims: proof.Claims})
			}))
			defer malicious.Close()
			client, err := worker.NewRemoteProver(malicious.URL, token, checksum)
			if err != nil {
				t.Fatal(err)
			}
			consumer, err := worker.NewRunnerWithProver(binary, checksum, 1, client)
			if err != nil {
				t.Fatal(err)
			}
			defer consumer.Close()
			if _, err := consumer.Prove(ctx, nil, signatures, nil); !errors.Is(err, worker.ErrUnavailable) || errors.Is(err, worker.ErrRejected) {
				t.Fatal("untrusted generated proof bypassed local native validation or invalidated original input", err)
			}
		})
	}
	address := server.Listener.Addr().String()
	server.Close()
	serviceRunner.Close()
	if err := local.Ready(ctx); err != nil {
		t.Fatal("aggregation outage prevents local verifier startup", err)
	}
	if err := remote.Ready(ctx); !errors.Is(err, worker.ErrUnavailable) {
		t.Fatal("aggregation health check hides service outage", err)
	}
	if err := local.Verify(ctx, proof.Proof, proof.Claims); err != nil {
		t.Fatal("EL verification depends on aggregation service availability", err)
	}
	if _, err := local.Prove(ctx, nil, signatures, nil); !errors.Is(err, worker.ErrUnavailable) || errors.Is(err, worker.ErrRejected) {
		t.Fatal("unavailable service silently bypassed configured proof generation", err)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	recoveredRunner := newBackend()
	recoveredHandler, err := worker.NewProverService(recoveredRunner, token, 2)
	if err != nil {
		t.Fatal(err)
	}
	recovered := httptest.NewUnstartedServer(recoveredHandler)
	_ = recovered.Listener.Close()
	recovered.Listener = listener
	recovered.Start()
	defer recovered.Close()
	if err := local.Ready(ctx); err != nil {
		t.Fatal("local verifier cannot recover independently", err)
	}
	if err := remote.Ready(ctx); err != nil {
		t.Fatal("service recovery requires an EL restart", err)
	}
	again, err := local.Prove(ctx, nil, signatures, nil)
	if err != nil {
		t.Fatal("service did not recover genuine proving", err)
	}
	if err := independent.Verify(again.Proof, expected); err != nil {
		t.Fatal(err)
	}
	t.Logf("actual SDK %s worker=%s proof=%d pruned=%d; service restart preserves local verifier independence", worker.LeanVMRevision, checksum, len(proof.Proof), len(pruned.Proof))
}
