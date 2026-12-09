package backend

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/eth2030/eth2030/engine"
)

// Exercise the real backend: a mock returning the Engine sentinel concealed
// the plain error returned by an actual missing payload-cache entry.
func TestUnknownPayloadCacheEntryHasEngineErrorCode(t *testing.T) {
	b := NewEngineBackend(newTestBackendNode(t))
	t.Cleanup(b.Close)
	api := engine.NewEngineAPI(b)
	for _, version := range []int{3, 4, 5, 6, 7, 8} {
		t.Run(fmt.Sprint(version), func(t *testing.T) {
			request := fmt.Sprintf(`{"jsonrpc":"2.0","method":"engine_getPayloadV%d","params":["0xdeadbeefdeadbeef"],"id":7}`, version)
			var response struct {
				ID    int `json:"id"`
				Error *struct {
					Code int `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(api.HandleRequest([]byte(request)), &response); err != nil {
				t.Fatal(err)
			}
			if response.ID != 7 || response.Error == nil || response.Error.Code != engine.UnknownPayloadCode {
				t.Fatalf("unknown payload must return -38001 with the original ID: %+v", response)
			}
		})
	}
}
