package rpcserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	rpctypes "github.com/eth2030/eth2030/rpc/types"
)

type countedEnvelopeHandler struct{ calls int }

func (h *countedEnvelopeHandler) HandleRequest(req *rpctypes.Request) *rpctypes.Response {
	h.calls++
	return rpctypes.NewSuccessResponse(req.ID, "ok")
}

func TestSingleEnvelopeValidationAndNotificationDispatch(t *testing.T) {
	for _, extended := range []bool{false, true} {
		handler := &countedEnvelopeHandler{}
		var transport http.Handler
		if extended {
			config := DefaultServerConfig()
			config.AllowedModules = []string{"eth"}
			config.RateLimitPerSec = 0
			transport = NewExtServer(handler, config).Handler()
		} else {
			s := NewServer(handler)
			s.SetAllowedModules([]string{"eth"})
			transport = s.Handler()
		}
		for _, tc := range []struct {
			body string
			code int
		}{
			{`{`, -32700}, {`3`, -32600}, {`{"id":1,"method":"eth_chainId"}`, -32600},
			{`{"jsonrpc":"1.0","id":1,"method":"eth_chainId"}`, -32600},
			{`{"jsonrpc":"2.0","id":true,"method":"eth_chainId"}`, -32600},
			{`{"jsonrpc":"2.0","id":1,"method":"eth_chainId","params":{}}`, -32602},
		} {
			w := httptest.NewRecorder()
			transport.ServeHTTP(w, httptest.NewRequest("POST", "/", bytes.NewBufferString(tc.body)))
			var response rpctypes.Response
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Error == nil || response.Error.Code != tc.code {
				t.Fatalf("extended=%v %s: %s (%v)", extended, tc.body, w.Body.String(), err)
			}
		}
		if handler.calls != 0 {
			t.Fatal("invalid envelope dispatched")
		}
		for _, id := range []string{`"string-id"`, `9007199254740993`, `null`} {
			w := httptest.NewRecorder()
			transport.ServeHTTP(w, httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"jsonrpc":"2.0","method":"eth_chainId","id":`+id+`}`)))
			var response rpctypes.Response
			_ = json.Unmarshal(w.Body.Bytes(), &response)
			if response.Error != nil || string(response.ID) != id {
				t.Fatalf("ID changed: %s", w.Body.String())
			}
		}
		before := handler.calls
		w := httptest.NewRecorder()
		transport.ServeHTTP(w, httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"jsonrpc":"2.0","method":"eth_chainId"}`)))
		if w.Code != 204 || w.Body.Len() != 0 || handler.calls != before+1 {
			t.Fatalf("notification not dispatched silently: %d %s", w.Code, w.Body.String())
		}
		w = httptest.NewRecorder()
		transport.ServeHTTP(w, httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"jsonrpc":"2.0","method":"disabled_method","id":"denied"}`)))
		var denied rpctypes.Response
		_ = json.Unmarshal(w.Body.Bytes(), &denied)
		if denied.Error == nil || denied.Error.Code != -32601 || string(denied.ID) != `"denied"` {
			t.Fatalf("denied response lost ID: %s", w.Body.String())
		}
	}
}

func TestMixedAndNotificationOnlyBatchTransport(t *testing.T) {
	config := DefaultServerConfig()
	config.AllowedModules = []string{"eth"}
	config.RateLimitPerSec = 0
	s := NewExtServer(newStubHandler(), config)
	for _, tc := range []struct {
		body  string
		count int
	}{
		{`[{"jsonrpc":"2.0","method":"eth_chainId"},{"jsonrpc":"2.0","method":"eth_chainId","id":"visible"},3]`, 2},
		{`[{"jsonrpc":"2.0","method":"eth_chainId"}]`, 0},
	} {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest("POST", "/", bytes.NewBufferString(tc.body)))
		if tc.count == 0 {
			if w.Code != 204 || w.Body.Len() != 0 {
				t.Fatalf("notification batch replied: %d %s", w.Code, w.Body.String())
			}
			continue
		}
		var replies []rpctypes.Response
		if err := json.Unmarshal(w.Body.Bytes(), &replies); err != nil || len(replies) != tc.count {
			t.Fatalf("mixed batch lost siblings: %s %v", w.Body.String(), err)
		}
		if string(replies[0].ID) != `"visible"` || replies[0].Error != nil || replies[1].Error == nil || replies[1].Error.Code != -32600 {
			t.Fatalf("incorrect mixed batch: %s", w.Body.String())
		}
	}
}
