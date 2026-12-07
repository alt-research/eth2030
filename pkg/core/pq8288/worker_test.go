package pq8288

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// Child branches simulate transport faults only, never cryptographic evidence.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--serve-one" {
		request, err := ReadRequest(os.Stdin)
		if err != nil {
			os.Exit(2)
		}
		response := Response{Version: ProtocolVersion, LeanVMRevision: LeanVMRevision, Status: "ready"}
		if request.Action == "verify" {
			switch request.Proof[0] {
			case 0:
				response.Status = "valid"
			case 1:
				response.Status = "invalid"
			case 2:
				os.Exit(3)
			case 3:
				time.Sleep(time.Hour)
			case 4:
				fmt.Print(string(make([]byte, MaxResponseBytes+1)))
				os.Exit(0)
			case 5:
				response.Status = "unavailable"
			case 6:
				response.Status = "valid"
				response.LeanVMRevision = "wrong"
			}
		}
		if request.Action == "prove" {
			response.Status = "proved"
			covered := append([]Claim(nil), request.Keep...)
			if request.Keep == nil {
				for _, signature := range request.Signatures {
					covered = append(covered, signature.Claim)
				}
				for _, child := range request.Children {
					covered = append(covered, child.Claims...)
				}
			}
			response.Claims, err = canonicalClaims(covered)
			if err != nil {
				os.Exit(2)
			}
			response.Proof = []byte{0}
			if len(request.Signatures) > 0 {
				response.Proof[0] = request.Signatures[0].Signature[0]
			}
			if response.Proof[0] == 3 {
				time.Sleep(time.Hour)
			}
		}
		json.NewEncoder(os.Stdout).Encode(response)
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func testRunner(t *testing.T, jobs int) *Runner {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(binary)
	runner, err := NewRunner(path, hex.EncodeToString(hash[:]), jobs)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runner.Close)
	return runner
}
func TestWorkerTransportRejectsCrashOversizeWrongRevisionAndLocalFailure(t *testing.T) {
	runner := testRunner(t, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := runner.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	claims := []Claim{{Key: [32]byte{1}}}
	for _, input := range []struct {
		code byte
		want error
	}{{0, nil}, {1, ErrRejected}, {2, ErrUnavailable}, {4, ErrUnavailable}, {5, ErrUnavailable}, {6, ErrUnavailable}} {
		err := runner.Verify(ctx, []byte{input.code}, claims)
		if input.want == nil {
			if err != nil {
				t.Fatal(err)
			}
		} else if !errors.Is(err, input.want) {
			t.Fatal(input.code, err)
		}
	}
}
func TestWorkerCancellationCloseAndAdmissionTerminateActualProcesses(t *testing.T) {
	runner := testRunner(t, 1)
	claims := []Claim{{Key: [32]byte{1}}}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := runner.Verify(ctx, []byte{3}, claims); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("cancellation did not join native worker")
	}
	result := make(chan error, 1)
	go func() { result <- runner.Verify(context.Background(), []byte{3}, claims) }()
	deadline := time.Now().Add(5 * time.Second)
	for len(runner.slots) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(runner.slots) != 1 {
		t.Fatal("worker was not admitted")
	}
	if err := runner.Verify(context.Background(), []byte{0}, claims); !errors.Is(err, ErrBusy) {
		t.Fatal("unbounded queued work", err)
	}
	runner.Close()
	if err := <-result; !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if err := runner.Ready(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("closed runner accepted work", err)
	}
}
func TestWorkerRejectsUnpinnedBinaryAndMalformedRequests(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewRunner(path, hex.EncodeToString(make([]byte, 32)), 1); err == nil {
		t.Fatal("wrong executable checksum accepted")
	}
	for _, request := range []Request{{Version: 1, Action: "ready"}, {Version: ProtocolVersion + 1, Action: "ready"}, {Version: ProtocolVersion, Action: "unknown"}, {Version: ProtocolVersion, Action: "verify"}, {Version: ProtocolVersion, Action: "prove"}, {Version: ProtocolVersion, Action: "ready", Proof: []byte{1}}, {Version: ProtocolVersion, Action: "verify_xmss"}, {Version: ProtocolVersion, Action: "verify_xmss", Signatures: []Signature{{Signature: make([]byte, 7740)}}}} {
		if ValidateRequest(request) == nil {
			t.Fatal("invalid request accepted")
		}
	}
}
