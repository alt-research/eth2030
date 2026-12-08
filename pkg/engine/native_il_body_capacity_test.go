package engine

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	blockpkg "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// This is an HTTP capacity test, not a native cryptographic acceptance test.
// The structurally canonical maximum tuples contain opaque proof bytes; only
// the explicit transport double consumes them here. Real SDK qualification
// remains in the retaining node integration suite.
func TestNativeILCompleteMaterialHTTPBodyCapacity(t *testing.T) {
	const fullBudget = 64 << 20
	_, base, payload := apiFixture8288()
	backend := &nativeMaterialILFixture{nativeILBackendFixture: &nativeILBackendFixture{
		pq8288APIFixture: base, enabled: true, state: StatusValid, verdict: true,
	}}
	api := NewEngineAPI(backend)
	// Isolate capacity from race-instrumented JSON CPU overhead. Production's
	// unchanged8-second budget and exact cancellation cause are independently
	// enforced by TestNativeILServiceActualHTTPPropagatesDisconnectAndDeadline.
	api.SetRequestTimeout(time.Minute)
	// Leave room for block/header RLP overhead without weakening the actual
	// EIP7934 block limit. This intentionally tests transport, not tx execution.
	large, err := types.NewTransaction(&types.LegacyTx{
		GasPrice: big.NewInt(1), Gas: 30_000_000, Value: big.NewInt(0),
		Data: bytes.Repeat([]byte{0x7f}, blockpkg.MaxRLPBlockSize-4096),
		V:    big.NewInt(27), R: big.NewInt(1), S: big.NewInt(1),
	}).EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	payload.Transactions = [][]byte{large}
	payload.DependencyProof = bytes.Repeat([]byte{0xa5}, types.PQ8288MaxProofBytes)
	materials := make([]string, dependency8288.MaxInclusionMaterials)
	originals := make([][]byte, len(materials))
	list := make([]string, len(materials))
	for i := range materials {
		wire := bytes.Repeat([]byte{byte(i + 1)}, dependency8288.MaxInclusionTransactionBytes)
		material := dependency8288.InclusionMaterial{
			Transactions: [][]byte{wire},
			Proof:        bytes.Repeat([]byte{byte(i + 1)}, dependency8288.MaxProofBytes),
		}
		raw, err := dependency8288.EncodeInclusionMaterial(material)
		if err != nil {
			t.Fatal(err)
		}
		originals[i], materials[i] = raw, "0x"+hex.EncodeToString(raw)
		list[i] = "0x" + hex.EncodeToString(wire)
	}
	requests := []string{"0x0001", "0x0102", "0x0203", "0x0304", "0x0405", "0x0506", "0x0607", "0x0708", "0x0809", "0x090a"}
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "engine_newPayloadPqIlV2",
		"params": []any{payload, []types.Hash{}, types.Hash{}, requests, list, materials},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(body) <= 5<<20 || len(body) >= fullBudget {
		t.Fatalf("complete request dimensions: %d", len(body))
	}
	t.Logf("complete maximum-material request: %d bytes, HTTP budget: %d", len(body), fullBudget)
	server := httptest.NewServer(api.Handler())
	defer server.Close()
	send := func(reader io.Reader, length int64, want int) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, reader)
		if err != nil {
			t.Fatal(err)
		}
		req.ContentLength = length
		req.Header.Set("Content-Type", "application/json")
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		response, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("HTTP%d, want%d: %s (%v)", res.StatusCode, want, response, err)
		}
		if want == http.StatusOK {
			var result struct {
				Result struct {
					Status                 string `json:"status"`
					InclusionListSatisfied *bool  `json:"inclusionListSatisfied"`
				} `json:"result"`
				Error json.RawMessage `json:"error"`
			}
			if json.Unmarshal(response, &result) != nil || len(result.Error) != 0 || result.Result.Status != StatusValid || result.Result.InclusionListSatisfied == nil || !*result.Result.InclusionListSatisfied {
				t.Fatalf("complete request failed dispatch: %s", response)
			}
		}
	}
	// Neither the declared-size nor chunked-body path may bypass the default.
	send(bytes.NewReader(body), int64(len(body)), http.StatusRequestEntityTooLarge)
	send(io.MultiReader(bytes.NewReader(body)), -1, http.StatusRequestEntityTooLarge)
	if backend.processed != 0 {
		t.Fatal("oversized default request reached execution")
	}
	api.SetMaxRequestSize(fullBudget)
	send(bytes.NewReader(body), int64(len(body)), http.StatusOK)
	// Stream valid JSON padded to the exact HTTP limit, then one byte above it.
	padding := strings.Repeat(" ", fullBudget-len(body)+1)
	send(io.MultiReader(bytes.NewReader(body), strings.NewReader(padding[:len(padding)-1])), -1, http.StatusOK)
	send(io.MultiReader(bytes.NewReader(body), strings.NewReader(padding)), fullBudget+1, http.StatusRequestEntityTooLarge)
	send(io.MultiReader(bytes.NewReader(body), strings.NewReader(padding)), -1, http.StatusRequestEntityTooLarge)
	if backend.processed != 2 || len(backend.materials) != len(originals) || len(backend.requests) != 10 || len(backend.list) != 16 || !bytes.Equal(backend.proof, payload.DependencyProof) {
		t.Fatal("body limit changed complete dispatch or allowed over-limit execution")
	}
	for i, raw := range originals {
		if !bytes.Equal(backend.materials[i], raw) {
			t.Fatalf("original complete material%d was truncated", i)
		}
	}
}
