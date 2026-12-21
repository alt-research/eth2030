package ethapi

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	testutil "github.com/eth2030/eth2030/rpc/internal/testutil"
)

type wrapperRPCBackend struct {
	*testutil.MockBackend
	calls   int
	ctx     context.Context
	failure error
}

func (b *wrapperRPCBackend) SendDependencyWrapper8288(ctx context.Context, raw []byte) ([]types.Hash, error) {
	b.calls++
	b.ctx = ctx
	if b.failure != nil {
		return nil, b.failure
	}
	return []types.Hash{{31: 1}}, nil
}
func TestDependency8288RPCStrictDataContextAndBackendErrors(t *testing.T) {
	b := &wrapperRPCBackend{MockBackend: testutil.NewMockBackend()}
	api := NewEthAPI(b, nil)
	request := func(params ...string) *Request {
		r := &Request{JSONRPC: "2.0", Method: "eth_sendDependencyWrapper8288", ID: json.RawMessage("1")}
		for _, param := range params {
			r.Params = append(r.Params, json.RawMessage(param))
		}
		return r
	}
	for _, req := range []*Request{request(), request(`"0x01"`, `"0x01"`), request(`1`), request(`"0x"`), request(`"0x1"`), request(`"01"`)} {
		if response := api.HandleRequest(req); response.Error == nil {
			t.Fatal("invalid DATA/arity accepted")
		}
	}
	if b.calls != 0 {
		t.Fatal("bad DATA reached backend")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := request(`"0x01"`).WithContext(ctx)
	response := api.HandleRequest(req)
	if response.Error != nil || b.calls != 1 || b.ctx != ctx {
		t.Fatal("owned request context not forwarded", response.Error)
	}
	b.failure = errors.New("native verification unavailable")
	if response = api.HandleRequest(req); response.Error == nil {
		t.Fatal("backend failure hidden")
	}
	unsupported := NewEthAPI(testutil.NewMockBackend(), nil)
	if response = unsupported.HandleRequest(req); response.Error == nil || response.Error.Code != ErrCodeMethodNotFound {
		t.Fatal("unsupported backend admitted wrapper")
	}
}

type boundedWrapperBackend struct{ *wrapperRPCBackend }

func (b boundedWrapperBackend) DependencyWrapperLimit8288() int { return 2 }
func TestWrapperRPCGenesisByteBudget(t *testing.T) {
	b := boundedWrapperBackend{&wrapperRPCBackend{MockBackend: testutil.NewMockBackend()}}
	api := NewEthAPI(b, nil)
	for i, data := range []string{"0x0102", "0x010203"} {
		raw, _ := json.Marshal(data)
		response := api.HandleRequest(&Request{JSONRPC: "2.0", Method: "eth_sendDependencyWrapper8288", Params: []json.RawMessage{raw}})
		if (response.Error == nil) != (i == 0) || b.calls != 1 {
			t.Fatal("profile byte boundary", i, response.Error)
		}
	}
}
