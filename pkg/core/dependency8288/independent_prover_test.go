package dependency8288

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

func independentStatus() ProverStatus {
	return ProverStatus{Version: IndependentProverVersion, ProofProtocol: ProofProtocol,
		Profile: Profile, VerifyingKey: [32]byte(types.HexToHash(VerificationKeyHex)),
		WorkerSHA256: strings.Repeat("a", 64), ProverRevision: strings.Repeat("b", 40),
		Backend: "cuda", Status: "ready", Capacity: 1}
}

func TestIndependentProverPinsProofIdentityWithoutPinningItsSDKRevision(t *testing.T) {
	for _, mode := range []string{"valid", "optional build pin", "no build metadata", "other implementation", "wrong API", "wrong proof", "wrong profile", "wrong VK", "wrong receipt", "wrong revision", "pretend local SDK", "unknown field"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/readyz" || r.Header.Get("Authorization") != "Bearer "+testProverToken {
					t.Error("unexpected prover request")
				}
				status := independentStatus()
				w.Header().Set(ProverWorkerHeader, status.WorkerSHA256)
				switch mode {
				case "no build metadata":
					status.WorkerSHA256, status.ProverRevision = "", ""
					w.Header().Del(ProverWorkerHeader)
				case "other implementation":
					status.ProverRevision = "independent-release-2026.12"
				case "wrong API":
					status.Version = ProtocolVersion
				case "wrong proof":
					status.ProofProtocol = 1
				case "wrong profile":
					status.Profile = "historical"
				case "wrong VK":
					status.VerifyingKey[0] ^= 1
				case "wrong receipt":
					status.WorkerSHA256 = strings.Repeat("c", 64)
				case "wrong revision":
					status.ProverRevision = strings.Repeat("x", 129)
				case "pretend local SDK":
					status.LeanVMRevision = LeanVMRevision
				}
				if mode == "unknown field" {
					encoded, _ := json.Marshal(status)
					var fields map[string]any
					_ = json.Unmarshal(encoded, &fields)
					fields["verifierAuthority"] = true
					_ = json.NewEncoder(w).Encode(fields)
				} else {
					_ = json.NewEncoder(w).Encode(status)
				}
			}))
			defer server.Close()
			pin := ""
			if mode == "optional build pin" {
				pin = independentStatus().WorkerSHA256
			}
			client, err := NewIndependentRemoteProver(server.URL, testProverToken, pin)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			status, err := client.Status(t.Context())
			if mode == "valid" || mode == "optional build pin" || mode == "no build metadata" || mode == "other implementation" {
				if err != nil || status.ProverRevision == LeanVMRevision {
					t.Fatal("independent implementation rejected", err)
				}
			} else if !errors.Is(err, ErrUnavailable) {
				t.Fatal("incorrect proof contract accepted", mode, err)
			}
		})
	}
}

func TestLocalVerifierAndRemoteProverReceiptsAreSeparate(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	remote, err := NewRemoteProver("http://127.0.0.1:1", testProverToken, strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	runner, err := NewPersistentRunnerWithProver(path, hex.EncodeToString(digest[:]), [32]byte(types.HexToHash(VerificationKeyHex)), 1, remote)
	if err != nil {
		t.Fatal("prover build was required to equal the verifier build", err)
	}
	defer runner.Close()
	if _, err = NewRunnerWithProver(path, strings.Repeat("0", 64), [32]byte(types.HexToHash(VerificationKeyHex)), 1, remote); err == nil {
		t.Fatal("independence removed the local executable pin")
	}
}

func TestRemoteProvingCannotConsumeLocalVerificationAdmission(t *testing.T) {
	// This test checks transport and admission with the existing executable
	// double. The native suite separately checks real proof rejection.
	runner, _ := testPersistentRunner(t, 1)
	started, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/readyz" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if req.URL.Path != "/v4/proofs" {
			t.Error("wrong proof endpoint")
		}
		budget, err := strconv.Atoi(req.Header.Get(ProverBudgetHeader))
		if err != nil || budget < 1 || budget > 120000 {
			t.Error("missing bounded remote deadline")
		}
		var input request
		_ = json.NewDecoder(req.Body).Decode(&input)
		if input.Version != IndependentProverVersion || input.Action != "prove" {
			t.Error("local worker IPC was sent as an independent HTTP contract")
		}
		close(started)
		select {
		case <-release:
		case <-req.Context().Done():
			return
		}
		w.Header().Set(ProverWorkerHeader, independentStatus().WorkerSHA256)
		_ = json.NewEncoder(w).Encode(independentProofResponse{Version: IndependentProverVersion, ProofProtocol: ProofProtocol,
			Profile: Profile, VerifyingKey: runner.vk, ProverRevision: independentStatus().ProverRevision,
			WorkerSHA256: independentStatus().WorkerSHA256, Status: "proved", Proof: []byte{0}, Claims: *input.Keep})
	}))
	defer server.Close()
	remote, err := NewIndependentRemoteProver(server.URL, testProverToken, "")
	if err != nil {
		t.Fatal(err)
	}
	runner.prover, runner.proverSlots = remote, make(chan struct{}, 1)
	if err := runner.VerifierReady(t.Context()); err != nil {
		t.Fatal("remote outage disabled local verifier readiness", err)
	}
	if err := remote.Ready(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("unavailable prover readiness accepted", err)
	}
	claim := Claim{Key: [32]byte{1}, Message: [32]byte{2}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		_, err := runner.Prove(ctx, []Artifact{{Proof: []byte{0}, Claims: []Claim{claim}}}, nil, []Claim{claim})
		finished <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("proving request never reached the service")
	}
	verifyErr := runner.Verify(ctx, []byte{0}, []Claim{claim})
	close(release)
	if verifyErr != nil {
		t.Fatal("remote prover occupied the verifier's admission", verifyErr)
	}
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
}
