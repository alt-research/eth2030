package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestAggregationCommandVersionAndCredentialValidation(t *testing.T) {
	var output, diagnostic bytes.Buffer
	if err := run(context.Background(), []string{"--version"}, &output, &diagnostic); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "sdk="+dependency8288.LeanVMRevision) || !strings.Contains(output.String(), "protocol=3") {
		t.Fatal("service version does not identify its SDK and protocol")
	}
	for _, args := range [][]string{{"--unknown"}, {"unexpected"}, {"--jobs", "0"}, {"health", "--token-file", "missing"}} {
		if err := run(context.Background(), args, &output, &diagnostic); err == nil {
			t.Fatal("invalid or unauthenticated service command accepted", args)
		}
	}
}

func TestHealthCommandAuthenticatesAndChecksActualWorkerIdentity(t *testing.T) {
	const token = "3333333333333333333333333333333333333333333333333333333333333333"
	digest := strings.Repeat("a", 64)
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte(token), 0600); err != nil {
		t.Fatal(err)
	}
	var wrongWorker atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" || r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		identity := digest
		if wrongWorker.Load() {
			identity = strings.Repeat("b", 64)
		}
		w.Header().Set(dependency8288.ProverWorkerHeader, identity)
		_ = json.NewEncoder(w).Encode(dependency8288.ProverStatus{Version: dependency8288.ProtocolVersion, ProofProtocol: dependency8288.ProofProtocol, Profile: dependency8288.Profile, VerifyingKey: [32]byte(types.HexToHash(dependency8288.VerificationKeyHex)), LeanVMRevision: dependency8288.LeanVMRevision, WorkerSHA256: identity, Status: "ready", Capacity: 2})
	}))
	defer server.Close()
	args := []string{"health", "--url", server.URL, "--token-file", path, "--worker-sha256", digest}
	var output, diagnostic bytes.Buffer
	if err := run(context.Background(), args, &output, &diagnostic); err != nil {
		t.Fatal(err)
	}
	var status dependency8288.ProverStatus
	if err := json.Unmarshal(output.Bytes(), &status); err != nil || status.WorkerSHA256 != digest || status.Capacity != 2 {
		t.Fatal("health command did not return the service identity", err)
	}
	wrongWorker.Store(true)
	if err := run(context.Background(), args, &output, &diagnostic); err == nil {
		t.Fatal("health command accepted a different worker receipt")
	}
	if strings.Contains(output.String(), token) || strings.Contains(diagnostic.String(), token) {
		t.Fatal("health command exposed authentication material")
	}
}

func TestWorkerTransportCannotSilentlySelectAnUnsupportedProtocol(t *testing.T) {
	var output, diagnostic bytes.Buffer
	err := run(context.Background(), []string{"--worker-transport", "unsupported"}, &output, &diagnostic)
	if err == nil || !strings.Contains(err.Error(), "worker transport") {
		t.Fatal("unsupported worker transport was not rejected before token/native work", err)
	}
}
