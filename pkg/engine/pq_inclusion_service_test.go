package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// Wire/cancellation double only. Genuine native producer and verifier are
// independently exercised by the mandatory SDK backend qualification.
type nativeILServiceFixture struct {
	*nativeMaterialILFixture
	produce func(context.Context, types.Hash, uint64) ([]byte, error)
	verify  func(context.Context, []byte, uint64) (bool, error)
}

func (b *nativeILServiceFixture) GetInclusionListPq(ctx context.Context, h types.Hash, ts uint64) ([]byte, error) {
	return b.produce(ctx, h, ts)
}
func (b *nativeILServiceFixture) VerifyInclusionListPq(ctx context.Context, raw []byte, ts uint64) (bool, error) {
	return b.verify(ctx, raw, ts)
}
func nativeILServiceDouble() *nativeILServiceFixture {
	_, base, _ := apiFixture8288()
	return &nativeILServiceFixture{nativeMaterialILFixture: &nativeMaterialILFixture{nativeILBackendFixture: &nativeILBackendFixture{pq8288APIFixture: base, enabled: true}}}
}
func TestNativeILServiceWireProfileCapabilitiesAndLocalErrors(t *testing.T) {
	b := nativeILServiceDouble()
	api := NewEngineAPI(b)
	calls := 0
	b.produce = func(_ context.Context, h types.Hash, ts uint64) ([]byte, error) {
		calls++
		if h != (types.Hash{31: 1}) || ts != 12 {
			t.Fatal(h, ts)
		}
		return []byte{1, 2, 3}, nil
	}
	b.verify = func(_ context.Context, raw []byte, ts uint64) (bool, error) {
		calls++
		if !bytes.Equal(raw, []byte{1, 2, 3}) || ts != 12 {
			t.Fatal(raw, ts)
		}
		return false, nil
	}
	params := []json.RawMessage{json.RawMessage(`"0x` + strings.Repeat("00", 31) + `01"`), json.RawMessage(`"0xc"`)}
	got, err := api.dispatch("engine_getInclusionListPqV1", params)
	if err != nil || got != "0x010203" {
		t.Fatal(got, err)
	}
	got, err = api.dispatch("engine_verifyInclusionListPqV1", []json.RawMessage{json.RawMessage(`"0x010203"`), params[1]})
	if err != nil || got != false {
		t.Fatal("completed rejection not crypto-only false", got, err)
	}
	b.verify = func(context.Context, []byte, uint64) (bool, error) { return false, dependency8288.ErrUnavailable }
	if _, err := api.dispatch("engine_verifyInclusionListPqV1", []json.RawMessage{json.RawMessage(`"0x010203"`), params[1]}); err == nil {
		t.Fatal("unavailable became false/true")
	}
	for _, method := range []string{"engine_getInclusionListPqV1", "engine_verifyInclusionListPqV1"} {
		if _, err := api.dispatch(method, params[:1]); err == nil || err.Code != InvalidParamsCode {
			t.Fatal(method, err)
		}
		bad := append([]json.RawMessage{}, params...)
		bad[1] = json.RawMessage(`"0x0c"`)
		if _, err := api.dispatch(method, bad); err == nil || err.Code != InvalidParamsCode {
			t.Fatal("noncanonical timestamp", err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := api.dispatchContext(ctx, method, params); err == nil {
			t.Fatal("canceled work accepted")
		}
	}
	if calls != 2 {
		t.Fatal("bad input reached backend", calls)
	}
	for _, bad := range []string{`null`, `[1]`, `"AA=="`, `"0x0"`, `"0x` + strings.Repeat("00", dependency8288.MaxInclusionMaterialBytes+1) + `"`} {
		if _, err := api.dispatch("engine_verifyInclusionListPqV1", []json.RawMessage{json.RawMessage(bad), params[1]}); err == nil || err.Code != InvalidParamsCode {
			t.Fatal("bad material DATA", err)
		}
	}
	caps := strings.Join(api.ExchangeCapabilities(nil), ",")
	for _, method := range []string{"engine_getInclusionListPqV1", "engine_verifyInclusionListPqV1"} {
		if !strings.Contains(caps, method) {
			t.Fatal("missing actual service capability")
		}
	}
	b.enabled = false
	if strings.Contains(strings.Join(api.ExchangeCapabilities(nil), ","), "engine_getInclusionListPqV1") {
		t.Fatal("legacy profile advertised native service")
	}
	if _, err := api.dispatch("engine_getInclusionListPqV1", params); err == nil || err.Code != UnsupportedForkCode {
		t.Fatal("legacy profile accepted native service", err)
	}
}

func TestNativeILServiceActualHTTPPropagatesDisconnectAndDeadline(t *testing.T) {
	for _, timeout := range []time.Duration{0, time.Minute, 25 * time.Millisecond} {
		t.Run(timeout.String(), func(t *testing.T) {
			b := nativeILServiceDouble()
			started, done := make(chan struct{}), make(chan error, 1)
			b.verify = func(ctx context.Context, _ []byte, _ uint64) (bool, error) {
				close(started)
				<-ctx.Done()
				done <- ctx.Err()
				return false, ctx.Err()
			}
			api := NewEngineAPI(b)
			api.SetRequestTimeout(timeout)
			server := httptest.NewServer(api.Handler())
			defer server.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"engine_verifyInclusionListPqV1","params":["0x00","0xc"]}`))
			if err != nil {
				t.Fatal(err)
			}
			clientDone := make(chan error, 1)
			go func() {
				resp, err := server.Client().Do(req)
				if resp != nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}
				clientDone <- err
			}()
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("actual HTTP service never started")
			}
			want := context.DeadlineExceeded
			if timeout != 25*time.Millisecond {
				want = context.Canceled
				cancel()
			}
			select {
			case err := <-done:
				if !errors.Is(err, want) {
					t.Fatal(err, want)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("native backend kept running after request ended")
			}
			select {
			case <-clientDone:
			case <-time.After(2 * time.Second):
				t.Fatal("HTTP request did not finish")
			}
		})
	}
}
