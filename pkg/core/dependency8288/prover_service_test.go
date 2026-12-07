package dependency8288

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

const testProverToken = "1111111111111111111111111111111111111111111111111111111111111111"

func TestMode5ServiceRejectsAuthShapeAndCrossProtocolBeforeNativeWork(t *testing.T) {
	runner := &Runner{closed: true, workerSHA256: strings.Repeat("a", 64)}
	handler, err := NewProverService(runner, testProverToken, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		method, path, body, token, contentType string
		want                                   int
	}{
		{"GET", "/readyz", "", "", "", 401},
		{"GET", "/readyz?token=x", "", testProverToken, "", 400},
		{"POST", "/readyz", "", testProverToken, "", 405},
		{"GET", "/readyz", "x", testProverToken, "", 400},
		{"POST", "/v1/proofs", "", testProverToken, "application/json", 404},
		{"POST", "/v3/proofs", "{}", testProverToken, "", 415},
		{"POST", "/v3/proofs", `{"Version":2,"Action":"prove"}`, testProverToken, "application/json", 400},
		{"POST", "/v3/proofs", `{"Version":3,"Action":"verify_xmss"}`, testProverToken, "application/json", 400},
		{"POST", "/v3/proofs", `{"Version":3,"Action":"prove","secret":1}`, testProverToken, "application/json", 400},
		{"POST", "/v3/proofs", `{} {}`, testProverToken, "application/json", 400},
		{"GET", "/readyz", "", testProverToken, "", 503},
	} {
		r := httptest.NewRequest(check.method, check.path, strings.NewReader(check.body))
		if check.token != "" {
			r.Header.Set("Authorization", "Bearer "+check.token)
		}
		r.Header.Set("Content-Type", check.contentType)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != check.want || strings.Contains(w.Body.String(), testProverToken) {
			t.Fatal(check.path, check.body, w.Code, check.want)
		}
	}
	request := httptest.NewRequest("POST", "/v3/proofs", nil)
	request.Header.Set("Authorization", "Bearer "+testProverToken)
	request.ContentLength = MaxRequestBytes + 1
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, request)
	if w.Code != 413 {
		t.Fatal("oversized input reached native work", w.Code)
	}
}

func TestMode5RemoteIdentityAndEndpointCannotSelectHistoricalSDK(t *testing.T) {
	worker := strings.Repeat("a", 64)
	for _, mode := range []string{"valid", "old SDK", "old protocol", "old profile", "wrong VK", "wrong worker", "trailing JSON", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if mode == "redirect" {
					http.Redirect(w, r, "/other", 302)
					return
				}
				status := ProverStatus{Version: ProtocolVersion, ProofProtocol: ProofProtocol, Profile: Profile, VerifyingKey: [32]byte(types.HexToHash(VerificationKeyHex)), LeanVMRevision: LeanVMRevision, WorkerSHA256: worker, Status: "ready"}
				w.Header().Set(ProverWorkerHeader, worker)
				switch mode {
				case "old SDK":
					status.LeanVMRevision = "historical"
				case "old protocol":
					status.ProofProtocol = 1
				case "old profile":
					status.Profile = "private"
				case "wrong VK":
					status.VerifyingKey[0] ^= 1
				case "wrong worker":
					w.Header().Set(ProverWorkerHeader, strings.Repeat("b", 64))
				}
				_ = json.NewEncoder(w).Encode(status)
				if mode == "trailing JSON" {
					_, _ = w.Write([]byte("{}"))
				}
			}))
			defer server.Close()
			remote, err := NewRemoteProver(server.URL, testProverToken, worker)
			if err != nil {
				t.Fatal(err)
			}
			defer remote.Close()
			err = remote.Ready(t.Context())
			if mode == "valid" && err != nil {
				t.Fatal(err)
			}
			if mode != "valid" && !errors.Is(err, ErrUnavailable) {
				t.Fatal("cross-profile readiness accepted", mode, err)
			}
		})
	}
	for _, endpoint := range []string{"http://user:pass@localhost", "http://localhost/path", "http://localhost?token=x", "http://localhost#fragment", "file:///tmp/prover"} {
		if _, err := NewRemoteProver(endpoint, testProverToken, worker); err == nil {
			t.Fatal("invalid endpoint accepted", endpoint)
		}
	}
}
