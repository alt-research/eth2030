package dependency8288

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// NewProverService owns no signing keys. Admission covers decoding and native
// work, so authenticated large requests cannot create an unbounded queue.
func NewProverService(runner *Runner, token string, maxRequests int) (http.Handler, error) {
	if runner == nil || runner.prover != nil || !validProverToken(token) || maxRequests < 1 || maxRequests > 16 {
		return nil, errors.New("invalid local aggregation service configuration")
	}
	slots := make(chan struct{}, maxRequests)
	var requested, completed, failed atomic.Uint64
	authorization := []byte("Bearer " + token)
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if subtle.ConstantTimeCompare([]byte(request.Header.Get("Authorization")), authorization) != 1 {
			http.Error(writer, "aggregation service authentication required", http.StatusUnauthorized)
			return
		}
		if request.URL.RawQuery != "" {
			http.Error(writer, "unexpected aggregation service query", http.StatusBadRequest)
			return
		}
		ready := request.URL.Path == "/readyz"
		if !ready && request.URL.Path != "/v3/proofs" {
			http.NotFound(writer, request)
			return
		}
		if (ready && request.Method != http.MethodGet) || (!ready && request.Method != http.MethodPost) {
			http.Error(writer, "unsupported aggregation service method", http.StatusMethodNotAllowed)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(writer, "aggregation service admission exhausted", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
		defer cancel()
		var result any
		if ready {
			if request.ContentLength != 0 {
				http.Error(writer, "readiness request must have no body", http.StatusBadRequest)
				return
			}
			if err := runner.Ready(ctx); err != nil {
				http.Error(writer, "native aggregation backend unavailable", http.StatusServiceUnavailable)
				return
			}
			result = ProverStatus{Version: ProtocolVersion, ProofProtocol: ProofProtocol, Profile: Profile, VerifyingKey: runner.vk, LeanVMRevision: LeanVMRevision, WorkerSHA256: runner.workerSHA256, Status: "ready",
				ProofRequests: requested.Load(), CompletedProofs: completed.Load(), FailedProofs: failed.Load(), ActiveRequests: len(slots) - 1, Capacity: maxRequests}
		} else {
			if request.ContentLength > MaxRequestBytes {
				http.Error(writer, "aggregation request byte budget", http.StatusRequestEntityTooLarge)
				return
			}
			if request.Header.Get("Content-Type") != "application/json" {
				http.Error(writer, "aggregation request requires application/json", http.StatusUnsupportedMediaType)
				return
			}
			request.Body = http.MaxBytesReader(writer, request.Body, MaxRequestBytes)
			input, err := readProverRequest(request.Body)
			if err != nil || input.Action != "prove" {
				http.Error(writer, "invalid public aggregation request", http.StatusBadRequest)
				return
			}
			requested.Add(1)
			var keep []Claim
			if input.Keep != nil {
				keep = *input.Keep
			}
			artifact, err := runner.Prove(ctx, input.Children, input.Signatures, keep)
			if err != nil {
				failed.Add(1)
				http.Error(writer, "native aggregation backend unavailable", http.StatusServiceUnavailable)
				return
			}
			completed.Add(1)
			proofHash := sha256.Sum256(artifact.Proof)
			slog.Info("mode5 proof generated", "proof_sha256", hex.EncodeToString(proofHash[:]),
				"claim_count", len(artifact.Claims), "worker_sha256", runner.workerSHA256)
			result = response{Version: ProtocolVersion, LeanVMRevision: LeanVMRevision, ProofProtocol: ProofProtocol, Profile: Profile, VerifyingKey: runner.vk, Status: "proved", Proof: artifact.Proof, Claims: artifact.Claims}
		}
		raw, err := encodeProverResponse(result)
		if err != nil {
			http.Error(writer, "aggregation response byte budget", http.StatusServiceUnavailable)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("Cache-Control", "no-store")
		writer.Header().Set(ProverWorkerHeader, runner.workerSHA256)
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write(raw)
	}), nil
}
