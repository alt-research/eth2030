package ethapi

import (
	"encoding/json"
	"strings"
	"testing"

	testutil "github.com/eth2030/eth2030/rpc/internal/testutil"
)

func TestReadParametersRejectMalformedLookupBeforeBackend(t *testing.T) {
	address := "0x" + strings.Repeat("12", 20)
	hash := "0x" + strings.Repeat("34", 32)
	for _, tc := range []struct {
		method string
		params []any
	}{
		{"eth_getBalance", []any{"0x1", "latest"}},
		{"eth_getCode", []any{strings.Repeat("ab", 20), "latest"}},
		{"eth_getTransactionCount", []any{address + "00", "latest"}},
		{"eth_getTransactionByHash", []any{"not-a-hash"}},
		{"eth_getTransactionReceipt", []any{"0x1"}},
		{"eth_getBlockByHash", []any{hash + "00", false}},
		{"eth_getBlockByHash", []any{hash, "true"}},
		{"eth_getBlockByNumber", []any{"latest", nil}},
		{"eth_getBlockByNumber", []any{"0x00", false}},
		{"eth_getStorageAt", []any{address, "0xz", "latest"}},
		{"eth_getStorageAt", []any{address, "0x", "latest"}},
		{"eth_getStorageAt", []any{address, hash + "00", "latest"}},
		{"eth_getProof", []any{address, []string{"garbage"}, "latest"}},
		{"web3_sha3", []any{"0x0"}},
	} {
		t.Run(tc.method+":"+strings.Join([]string{strings.TrimSpace(string(mustJSON(tc.params)))}, ""), func(t *testing.T) {
			req := &Request{Method: tc.method, ID: json.RawMessage(`1`)}
			for _, value := range tc.params {
				req.Params = append(req.Params, mustJSON(value))
			}
			resp := (&EthAPI{}).HandleRequest(req) // A malformed lookup must not access a backend.
			if resp.Error == nil || resp.Error.Code != ErrCodeInvalidParams {
				t.Fatalf("accepted malformed request: %+v", resp)
			}
		})
	}
}

func mustJSON(value any) json.RawMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}

func TestStorageKeyQuantityAndPaddedDataKeepTheirIdentity(t *testing.T) {
	for _, key := range []string{"0x0", "0x1", "0x123", "0x" + strings.Repeat("00", 32)} {
		if err := validateStorageKey(key); err != nil {
			t.Fatal(key, err)
		}
	}
	backend := testutil.NewMockBackend()
	api := NewEthAPI(backend, nil)
	address := "0x" + strings.Repeat("00", 18) + "aaaa"
	resp := api.HandleRequest(&Request{Method: "eth_getBalance", Params: []json.RawMessage{mustJSON(address), mustJSON("latest")}})
	if resp.Error != nil || resp.Result != "0xde0b6b3a7640000" {
		t.Fatalf("valid address changed: %+v", resp)
	}
}
