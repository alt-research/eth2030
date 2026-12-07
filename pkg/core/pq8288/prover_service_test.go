package pq8288

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const transportToken = "1111111111111111111111111111111111111111111111111111111111111111"

func transportProveRequest(code byte) Request {
	signature := make([]byte, 7740)
	signature[0] = code
	return Request{Version: ProtocolVersion, Action: "prove", Signatures: []Signature{{Claim: Claim{Key: [32]byte{1}, Message: [32]byte{2}}, Signature: signature}}}
}

func remoteTransportRunner(t *testing.T, endpoint, digest string) *Runner {
	t.Helper()
	client, err := NewRemoteProver(endpoint, transportToken, digest)
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunnerWithProver(binary, digest, 1, client)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runner.Close)
	return runner
}

func TestProverServiceAuthenticatesBeforeWorkAndRejectsUnsupportedInputs(t *testing.T) {
	runner := testRunner(t, 1)
	handler, err := NewProverService(runner, transportToken, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		name, method, path, body, token, contentType string
		length                                       int64
		want                                         int
	}{
		{name: "missing auth", method: "GET", path: "/readyz", want: 401},
		{name: "wrong auth", method: "GET", path: "/readyz", token: strings.Repeat("2", 64), want: 401},
		{name: "wrong route", method: "POST", path: "/verify", token: transportToken, want: 404},
		{name: "wrong method", method: "POST", path: "/readyz", token: transportToken, want: 405},
		{name: "query", method: "GET", path: "/readyz?token=bad", token: transportToken, want: 400},
		{name: "readiness body", method: "GET", path: "/readyz", body: "x", token: transportToken, want: 400},
		{name: "oversized", method: "POST", path: "/v1/proofs", token: transportToken, length: MaxRequestBytes + 1, want: 413},
		{name: "media type", method: "POST", path: "/v1/proofs", token: transportToken, want: 415},
		{name: "unknown field", method: "POST", path: "/v1/proofs", token: transportToken, contentType: "application/json", body: `{"Version":2,"Action":"ready","secret":1}`, want: 400},
		{name: "verification oracle", method: "POST", path: "/v1/proofs", token: transportToken, contentType: "application/json", body: `{"Version":2,"Action":"ready"}`, want: 400},
		{name: "trailing object", method: "POST", path: "/v1/proofs", token: transportToken, contentType: "application/json", body: `{} {}`, want: 400},
		{name: "native readiness", method: "GET", path: "/readyz", token: transportToken, want: 200},
	} {
		t.Run(check.name, func(t *testing.T) {
			request := httptest.NewRequest(check.method, check.path, strings.NewReader(check.body))
			if check.token != "" {
				request.Header.Set("Authorization", "Bearer "+check.token)
			}
			request.Header.Set("Content-Type", check.contentType)
			if check.length != 0 {
				request.ContentLength = check.length
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != check.want || strings.Contains(response.Body.String(), transportToken) {
				t.Fatal("unexpected or secret-bearing response", response.Code)
			}
		})
	}
	runner.Close()
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	request.Header.Set("Authorization", "Bearer "+transportToken)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != 503 {
		t.Fatal("closed native backend reported ready")
	}
}

func TestRemoteProverUntrustedOutputCannotReplaceLocalVerification(t *testing.T) {
	local := testRunner(t, 1)
	input := transportProveRequest(0)
	for _, mode := range []string{"valid", "invalid proof", "changed claim", "wrong SDK", "wrong worker", "oversize response", "trailing JSON", "unavailable", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/proofs" || r.Header.Get("Authorization") != "Bearer "+transportToken {
					t.Error("unexpected remote operation")
				}
				response := Response{Version: ProtocolVersion, LeanVMRevision: LeanVMRevision, Status: "proved", Proof: []byte{0}, Claims: []Claim{input.Signatures[0].Claim}}
				w.Header().Set(ProverWorkerHeader, local.workerSHA256)
				switch mode {
				case "invalid proof":
					response.Proof[0] = 1
				case "changed claim":
					response.Claims[0].Key[0] = 2
				case "wrong SDK":
					response.LeanVMRevision = "wrong"
				case "wrong worker":
					w.Header().Set(ProverWorkerHeader, strings.Repeat("0", 64))
				case "oversize response":
					_, _ = w.Write(bytes.Repeat([]byte{'x'}, MaxResponseBytes+1))
					return
				case "unavailable":
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				case "redirect":
					w.Header().Set("Location", "/readyz")
					w.WriteHeader(http.StatusFound)
					return
				}
				_ = json.NewEncoder(w).Encode(response)
				if mode == "trailing JSON" {
					_, _ = io.WriteString(w, "{}")
				}
			}))
			defer server.Close()
			runner := remoteTransportRunner(t, server.URL, local.workerSHA256)
			artifact, err := runner.Prove(context.Background(), nil, input.Signatures, nil)
			if mode == "valid" {
				if err != nil || len(artifact.Proof) == 0 {
					t.Fatal("valid transport fixture failed", err)
				}
			} else if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrRejected) {
				t.Fatal("untrusted service output became proof or consensus-invalid input", err)
			}
			server.Close()
			if err := runner.Verify(context.Background(), []byte{0}, []Claim{input.Signatures[0].Claim}); err != nil {
				t.Fatal("local verification depends on external service", err)
			}
			if _, err := runner.Prove(context.Background(), nil, input.Signatures, nil); !errors.Is(err, ErrUnavailable) {
				t.Fatal("failed remote proving silently fell back locally", err)
			}
		})
	}
}

func TestProverServiceAdmissionCancellationAndCloseJoinNativeWork(t *testing.T) {
	native := testRunner(t, 1)
	handler, err := NewProverService(native, transportToken, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	runner := remoteTransportRunner(t, server.URL, native.workerSHA256)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := runner.Prove(ctx, nil, transportProveRequest(3).Signatures, nil)
		result <- err
	}()
	waitSlots := func(want int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for len(native.slots) != want && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if len(native.slots) != want {
			t.Fatal("native worker lifecycle did not settle", want)
		}
	}
	waitSlots(1)
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	request.Header.Set("Authorization", "Bearer "+transportToken)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != 503 {
		t.Fatal("service queued unbounded work")
	}
	runner.Close()
	if err := <-result; !errors.Is(err, ErrUnavailable) {
		t.Fatal("close did not join the canceled remote request", err)
	}
	waitSlots(0)
	client := remoteTransportRunner(t, server.URL, native.workerSHA256)
	if err := client.Ready(context.Background()); err != nil {
		t.Fatal("service did not recover native capacity", err)
	}
	if _, err := client.Prove(context.Background(), nil, transportProveRequest(0).Signatures, nil); err != nil {
		t.Fatal("service cannot prove after cancellation", err)
	}
}

func TestProverConfigurationRejectsCredentialRedirectAndReceiptConfusion(t *testing.T) {
	digest := strings.Repeat("a", 64)
	for _, endpoint := range []string{"", "file:///tmp/proof", "http://user:password@host", "http://host/path", "http://host?secret=x", "http://host#fragment", "http://host?"} {
		if client, err := NewRemoteProver(endpoint, transportToken, digest); err == nil {
			client.Close()
			t.Fatal("ambiguous endpoint accepted")
		}
	}
	for _, token := range []string{"", "short", strings.Repeat("z", 64), strings.Repeat("1", 66)} {
		if _, err := NewRemoteProver("http://localhost:8388", token, digest); err == nil {
			t.Fatal("invalid token accepted")
		}
		path := filepath.Join(t.TempDir(), "token")
		if err := os.WriteFile(path, []byte(token), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadProverTokenFile(path); err == nil {
			t.Fatal("invalid token file accepted")
		}
	}
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte(transportToken+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if token, err := ReadProverTokenFile(path); err != nil || token != transportToken {
		t.Fatal("valid private token file rejected", err)
	}
	local := testRunner(t, 1)
	client, err := NewRemoteProver("http://localhost:8388", transportToken, digest)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if runner, err := NewRunnerWithProver(local.binary, local.workerSHA256, 1, client); err == nil {
		runner.Close()
		t.Fatal("different local and service worker receipts accepted")
	}
}
