package dependency8288

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

// This server tests framing and retries, not cryptographic validity.
func TestIncrementalTransportUploadsOnlyMissingMaterialAndRepairsEviction(t *testing.T) {
	var mu sync.Mutex
	uploaded, acknowledged := 0, 0
	released := make(chan struct{}, 3)
	materials := make(map[string]bool)
	claim := Claim{Key: [32]byte{1}, Message: [32]byte{2}}
	artifact := Artifact{Proof: []byte{3}, Claims: []Claim{claim}}
	output := proofMaterial(artifact)
	epoch := strings.Repeat("e", 32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+testProverToken {
			t.Error("missing tenant authentication")
			w.WriteHeader(401)
			return
		}
		if r.Method == http.MethodDelete {
			acknowledged++
			json.NewEncoder(w).Encode(map[string]any{})
			released <- struct{}{}
			return
		}
		if r.URL.Path == "/v5/materials/resolve" {
			var query struct{ IDs []string }
			json.NewDecoder(r.Body).Decode(&query)
			present := make([]bool, len(query.IDs))
			for i, id := range query.IDs {
				present[i] = materials[id]
			}
			json.NewEncoder(w).Encode(map[string]any{"Epoch": epoch, "Present": present})
			return
		}
		if r.URL.Path == "/v5/materials" {
			if r.Header.Get("Content-Type") != "application/octet-stream" {
				t.Error("not binary")
			}
			raw, _ := io.ReadAll(r.Body)
			if len(raw) < 8 || string(raw[:4]) != "E5M1" {
				t.Error("batch framing")
				w.WriteHeader(400)
				return
			}
			count := int(binary.BigEndian.Uint32(raw[4:8]))
			offset := 8
			ids := []string{}
			for range count {
				kind := raw[offset]
				n := int(binary.BigEndian.Uint32(raw[offset+1 : offset+5]))
				offset += 5
				id := materialID(kind, raw[offset:offset+n])
				offset += n
				materials[id] = true
				ids = append(ids, id)
				uploaded++
			}
			if offset != len(raw) {
				t.Error("trailing bytes")
			}
			json.NewEncoder(w).Encode(map[string]any{"Epoch": epoch, "IDs": ids})
			return
		}
		var id string
		if r.URL.Path == "/v5/jobs" {
			var job struct {
				Version              int
				RequestID            string
				Signatures, Children []string
				Keep                 *[]Claim
				Priority             string
				BudgetMs             int
			}
			if json.NewDecoder(r.Body).Decode(&job) != nil || job.Version != 5 || job.BudgetMs <= 0 {
				t.Error("job shape")
			}
			for _, input := range append(job.Signatures, job.Children...) {
				if !materials[input] {
					w.WriteHeader(409)
					return
				}
			}
			id = job.RequestID
			json.NewEncoder(w).Encode(remoteJobV5{Version: 5, Epoch: epoch, JobID: id, Status: "queued"})
			return
		}
		id = strings.TrimPrefix(r.URL.Path, "/v5/jobs/")
		json.NewEncoder(w).Encode(remoteJobV5{Version: 5, Epoch: epoch, JobID: id, Status: "proved", ProofProtocol: 5, Profile: Profile,
			VerifyingKey: [32]byte(types.HexToHash(VerificationKeyHex)), MaterialID: output.id, Proof: artifact.Proof, Claims: artifact.Claims})
	}))
	defer server.Close()
	remote, err := NewIncrementalRemoteProver(server.URL, testProverToken, "")
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	input := request{Action: "prove", Signatures: []Signature{{Claim: claim, Signature: make([]byte, 7740)}}}
	for range 2 {
		got, err := remote.prove(t.Context(), input, [32]byte(types.HexToHash(VerificationKeyHex)))
		if err != nil || !bytes.Equal(got.Proof, artifact.Proof) {
			t.Fatal(err)
		}
	}
	mu.Lock()
	if uploaded != 1 {
		t.Fatal("re-uploaded unchanged public material", uploaded)
	}
	clear(materials)
	mu.Unlock()
	if _, err = remote.prove(t.Context(), input, [32]byte(types.HexToHash(VerificationKeyHex))); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		select {
		case <-released:
		case <-time.After(5 * time.Second):
			t.Fatal("completed jobs were not released")
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if uploaded != 2 || acknowledged != 3 {
		t.Fatal("eviction repair or result acknowledgement", uploaded, acknowledged)
	}
}

func TestPreparedCacheBindsExactRawWitnessAndReturnsOwnedMaterial(t *testing.T) {
	sig := Signature{Claim: Claim{Key: [32]byte{1}, Message: [32]byte{2}}, Signature: make([]byte, 7740)}
	entry := preparedEntry{witnesses: map[string]bool{signatureMaterial(sig).id: true}, artifact: Artifact{Proof: []byte{3}, Claims: []Claim{sig.Claim}}, expires: time.Now().Add(time.Minute)}
	runner := &Runner{prover: &RemoteProver{version: 5}, prepared: []preparedEntry{entry}}
	_, _, exact := runner.preparedInputs(nil, []Signature{sig}, []Claim{sig.Claim})
	if exact == nil {
		t.Fatal("exact preparation unavailable")
	}
	exact.Proof[0] = 9
	_, _, again := runner.preparedInputs(nil, []Signature{sig}, []Claim{sig.Claim})
	if again == nil || again.Proof[0] != 3 {
		t.Fatal("borrowed prepared proof")
	}
	altered := sig
	altered.Signature = bytes.Clone(sig.Signature)
	altered.Signature[0] = 1
	_, remaining, exact := runner.preparedInputs(nil, []Signature{sig, altered}, []Claim{sig.Claim})
	if exact != nil || len(remaining) != 1 || remaining[0].Signature[0] != 1 {
		t.Fatal("bad redundant witness borrowed the prepared verdict")
	}
	altered = sig
	altered.Claim.Message[0] ^= 1
	if len(runner.NeedsPreparation([]Signature{altered})) != 1 {
		t.Fatal("different message reused preparation")
	}
	runner.prepared[0].expires = time.Now().Add(-time.Second)
	if len(runner.NeedsPreparation([]Signature{sig})) != 1 {
		t.Fatal("expired preparation reused")
	}
}

type preparedSelectionBackend struct {
	faultBackend
	runner *Runner
	proved int
}

func (b *preparedSelectionBackend) PreparedInputs(c []Artifact, s []Signature, keep []Claim) ([]Artifact, []Signature) {
	return b.runner.PreparedInputs(c, s, keep)
}
func (b *preparedSelectionBackend) Prove(context.Context, []Artifact, []Signature, []Claim) (Artifact, error) {
	b.proved++
	return Artifact{}, ErrRejected
}

func TestSelectedCacheCannotDiscardAnUnknownRemainingWitness(t *testing.T) {
	first := Signature{Claim: Claim{Key: [32]byte{1}, Message: [32]byte{1}}, Signature: make([]byte, 7740)}
	second := Signature{Claim: Claim{Key: [32]byte{1}, Message: [32]byte{2}}, Signature: make([]byte, 7740)}
	var transactions []*types.Transaction
	for i, sig := range []Signature{first, second} {
		wire, _, _ := transaction(t, sig.Claim, uint64(i), 1)
		tx, err := decodeOwnedTransaction(wire)
		if err != nil {
			t.Fatal(err)
		}
		transactions = append(transactions, tx)
	}
	entry := preparedEntry{witnesses: map[string]bool{signatureMaterial(first).id: true, signatureMaterial(second).id: true},
		artifact: Artifact{Proof: []byte{3}, Claims: []Claim{first.Claim, second.Claim}}, expires: time.Now().Add(time.Minute)}
	runner := &Runner{prover: &RemoteProver{version: 5}, prepared: []preparedEntry{entry}}
	backend := &preparedSelectionBackend{runner: runner}
	if _, err := AggregateSelected(t.Context(), backend, transactions, extensions(), nil, []Signature{first, second}); err != nil || backend.proved != 0 {
		t.Fatal("known complete selection did not retain locally verified cache use", err)
	}
	second.Signature = bytes.Clone(second.Signature)
	second.Signature[0] ^= 1
	if _, err := AggregateSelected(t.Context(), backend, transactions, extensions(), nil, []Signature{first, second}); !errors.Is(err, ErrRejected) || backend.proved != 1 {
		t.Fatal("selected cache discarded an unknown redundant witness", err, backend.proved)
	}
}

type concurrentSelectedBackend struct {
	faultBackend
	mu                sync.Mutex
	active, maxActive int
	pair              chan struct{}
}

func (b *concurrentSelectedBackend) ProvingConcurrency() int { return 2 }
func (b *concurrentSelectedBackend) Prove(ctx context.Context, _ []Artifact, _ []Signature, keep []Claim) (Artifact, error) {
	b.mu.Lock()
	b.active++
	b.maxActive = max(b.maxActive, b.active)
	if b.active == 2 {
		close(b.pair)
	}
	b.mu.Unlock()
	select {
	case <-b.pair:
	case <-ctx.Done():
		return Artifact{}, ctx.Err()
	}
	b.mu.Lock()
	b.active--
	b.mu.Unlock()
	return Artifact{Proof: []byte{keep[0].Key[0]}, Claims: keep}, nil
}
func TestSelectedLeavesDispatchTwoJobsWithoutReorderingStatements(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	backend := &concurrentSelectedBackend{pair: make(chan struct{})}
	jobs := []selectedProofJob{{keep: []Claim{{Key: [32]byte{1}}}}, {keep: []Claim{{Key: [32]byte{2}}}}}
	got, err := proveSelectedJobs(ctx, backend, jobs)
	if err != nil || len(got) != 2 || got[0].Proof[0] != 1 || got[1].Proof[0] != 2 || backend.maxActive != 2 {
		t.Fatal("pipeline dispatch/order", got, err, backend.maxActive)
	}
}

func TestIncrementalResponseRejectsPaddedTruncatedAndNullHashArrays(t *testing.T) {
	valid := remoteJobV5{Version: 5, Status: "proved", VerifyingKey: [32]byte(types.HexToHash(VerificationKeyHex)),
		Claims: []Claim{{Key: [32]byte{1}, Message: [32]byte{2}}}}
	raw, err := json.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	var decoded remoteJobV5
	if err = strictJSON(raw, &decoded); err != nil || decoded.VerifyingKey != valid.VerifyingKey || decoded.Claims[0] != valid.Claims[0] {
		t.Fatal("canonical response rejected", err)
	}
	for _, mutation := range []func(map[string]any){
		func(v map[string]any) { v["VerifyingKey"] = v["VerifyingKey"].([]any)[:31] },
		func(v map[string]any) { v["VerifyingKey"] = append(v["VerifyingKey"].([]any), 0) },
		func(v map[string]any) { v["Claims"].([]any)[0].(map[string]any)["Key"] = []any{1} },
		func(v map[string]any) { v["Claims"].([]any)[0].(map[string]any)["Message"].([]any)[31] = nil },
		func(v map[string]any) { delete(v["Claims"].([]any)[0].(map[string]any), "Message") },
	} {
		var value map[string]any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		mutation(value)
		changed, _ := json.Marshal(value)
		if err := strictJSON(changed, new(remoteJobV5)); err == nil {
			t.Fatal("ambiguous fixed-byte response accepted", string(changed))
		}
	}
}
