package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestSendFrameRetainsPaidFailureReceipt(t *testing.T) {
	for _, tc := range []struct {
		name, status, cap          string
		grant, dry, report, failed bool
		wantSubmissions            int
		foreign                    bool
	}{
		{"paid body failure", "0x0", "1000000000000000000", true, false, true, true, 1, false},
		{"successful body", "0x1", "1000000000000000000", true, false, true, false, 1, false},
		{"missing grant", "0x1", "1000000000000000000", false, false, false, true, 0, false},
		{"fee above cap", "0x1", "1", true, false, false, true, 0, false},
		{"authorized dry run", "0x1", "1000000000000000000", true, true, true, false, 0, false},
		{"malformed receipt", "0x2", "1000000000000000000", true, false, false, true, 1, false},
		{"foreign receipt", "0x1", "1000000000000000000", true, false, false, true, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			submissions, hash, payer := 0, "", ""
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Method string            `json:"method"`
					Params []json.RawMessage `json:"params"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				mu.Lock()
				defer mu.Unlock()
				var result any
				switch request.Method {
				case "eth_chainId":
					result = "0x539"
				case "eth_getTransactionCount":
					result = "0x0"
				case "eth_getBlockByNumber":
					result = map[string]any{"baseFeePerGas": "0x1"}
				case "eth_sendRawTransaction":
					submissions++
					var encoded string
					if len(request.Params) != 1 || json.Unmarshal(request.Params[0], &encoded) != nil {
						t.Error("submission lost its signed envelope")
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					raw, err := hex.DecodeString(strings.TrimPrefix(encoded, "0x"))
					if err != nil {
						t.Error(err)
						return
					}
					tx, err := types.DecodePooledTransaction(raw)
					if err != nil {
						t.Error(err)
						return
					}
					frame, ok := tx.Inner().(*types.FrameTx8141)
					if !ok || frame.Validate() != nil || len(frame.Signatures) != 2 {
						t.Error("tool submitted an unauthenticated sponsor envelope")
					}
					hash = tx.Hash().Hex()
					payer = frame.Frames[1].Target.Hex()
					result = hash
				case "eth_getTransactionReceipt":
					receiptHash := hash
					if tc.foreign {
						receiptHash = types.Hash{31: 1}.Hex()
					}
					result = map[string]any{"transactionHash": receiptHash, "type": "0x6", "status": tc.status,
						"payer": payer, "gasUsed": "0x5208",
						"frameResults": []any{map[string]any{"status": "0x1"}, map[string]any{"status": "0x1"}, map[string]any{"status": tc.status}}}
				default:
					t.Errorf("unexpected RPC call %s", request.Method)
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			opts := options{rpc: server.URL, key: fmt.Sprintf("%064x", 1), sponsor: fmt.Sprintf("%064x", 2),
				data: "0x", value: "0", execution: 30000, sponsorGrant: tc.grant, sponsorMaxFee: tc.cap, dry: tc.dry}
			var output bytes.Buffer
			err := runWithOutput(opts, &output)
			if (err != nil) != tc.failed {
				t.Fatalf("unexpected CLI outcome: %v", err)
			}
			mu.Lock()
			count := submissions
			mu.Unlock()
			if count != tc.wantSubmissions {
				t.Fatal("unauthorized submission or automatic resubmission", count)
			}
			if !tc.report {
				if output.Len() != 0 {
					t.Fatal("rejected request produced a success report")
				}
				return
			}
			var report struct {
				Sponsorship struct{ Mode, MaximumFeeWei, AuthorizedCapWei string }
				Receipt     map[string]any
				Raw         string
			}
			if err := json.Unmarshal(output.Bytes(), &report); err != nil {
				t.Fatalf("included transaction lost its structured fee/receipt report: %v", err)
			}
			if report.Sponsorship.Mode != "uncompensated-grant" || report.Sponsorship.AuthorizedCapWei != tc.cap || report.Sponsorship.MaximumFeeWei == "" || report.Raw == "" {
				t.Fatal("sponsor authorization missing from report")
			}
			if !tc.dry && (report.Receipt["status"] != tc.status || report.Receipt["payer"] == nil || report.Receipt["frameResults"] == nil) {
				t.Fatal("paid outcome changed or discarded", report.Receipt)
			}
			if tc.status == "0x0" && (err == nil || !strings.Contains(err.Error(), "included") || !strings.Contains(err.Error(), "gas charged")) {
				t.Fatal("failed body was confused with rejection before inclusion", err)
			}
		})
	}
}
