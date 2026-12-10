package dependency8288

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

type releaseRoundTripper func(*http.Request) (*http.Response, error)

func (f releaseRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Lifecycle doubles establish cleanup ordering, not cryptographic validity.
func TestIncrementalReleaseCannotHoldReceivedProof(t *testing.T) {
	signature := Signature{Claim: Claim{Key: [32]byte{1}, Message: [32]byte{2}}, Signature: make([]byte, 7740)}
	artifact := Artifact{Proof: []byte{3}, Claims: []Claim{signature.Claim}}
	input := signatureMaterial(signature)
	output := proofMaterial(artifact)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v5/materials/resolve":
			_ = json.NewEncoder(w).Encode(map[string]any{"Epoch": strings.Repeat("e", 32), "Present": []bool{false}})
		case "/v5/materials":
			_ = json.NewEncoder(w).Encode(map[string]any{"Epoch": strings.Repeat("e", 32), "IDs": []string{input.id}})
		case "/v5/jobs":
			var job struct{ RequestID string }
			if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
				t.Error(err)
			}
			_ = json.NewEncoder(w).Encode(remoteJobV5{Version: 5, Epoch: strings.Repeat("e", 32), JobID: job.RequestID,
				Status: "proved", ProofProtocol: 5, Profile: Profile, VerifyingKey: [32]byte(types.HexToHash(VerificationKeyHex)),
				MaterialID: output.id, Proof: artifact.Proof, Claims: artifact.Claims})
		default:
			t.Error("unexpected request", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	remote, err := NewIncrementalRemoteProver(server.URL, testProverToken, "")
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	original := remote.client.Transport.(*http.Transport)
	defer original.CloseIdleConnections()
	entered, unblock := make(chan struct{}, 1), make(chan struct{})
	var once sync.Once
	resume := func() { once.Do(func() { close(unblock) }) }
	defer resume()
	remote.client.Transport = releaseRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodDelete {
			return original.RoundTrip(r)
		}
		entered <- struct{}{}
		// Deliberately hold transport completion even after its context ends.
		// This checks dispatch ordering without a timing-based speed assertion.
		<-unblock
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("{}")), Request: r}, nil
	})
	finished := make(chan error, 1)
	go func() {
		got, err := remote.prove(t.Context(), request{Action: "prove", Signatures: []Signature{signature}}, [32]byte(types.HexToHash(VerificationKeyHex)))
		if err == nil && !bytes.Equal(got.Proof, artifact.Proof) {
			err = ErrUnavailable
		}
		finished <- err
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("release request never started")
	}
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("release blocked the caller's independent verification path")
	}
	resume()
	remote.Close()
}
