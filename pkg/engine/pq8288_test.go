package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	enginepayload "github.com/eth2030/eth2030/engine/payload"
)

// Protocol-only fake: real crypto/native execution is independently mandatory.
type pq8288APIFixture struct {
	Backend
	active    bool
	processed int
	requests  [][]byte
	response  *GetPayloadV6Response
}

func (b *pq8288APIFixture) IsPQ8288(uint64) bool     { return b.active }
func (b *pq8288APIFixture) IsAmsterdam(uint64) bool  { return true }
func (b *pq8288APIFixture) GetHeadTimestamp() uint64 { return 1 }
func (b *pq8288APIFixture) ProcessBlockV5(_ *ExecutionPayloadV5, _ []types.Hash, _ types.Hash, requests [][]byte) (PayloadStatusV1, error) {
	b.processed++
	b.requests = requests
	return PayloadStatusV1{Status: StatusValid}, nil
}

func TestPQ8288NewPayloadRequestsUseCanonicalHexData(t *testing.T) {
	api, backend, p := apiFixture8288()
	params := make([]json.RawMessage, 4)
	for i, value := range []any{p, []types.Hash{}, types.Hash{}, []string{"0x0701", "0x0802", "0x0903"}} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		params[i] = raw
	}
	if _, err := api.dispatch("engine_newPayloadV7", params); err != nil {
		t.Fatal("canonical nonempty requests rejected", err)
	}
	if len(backend.requests) != 3 || !bytes.Equal(backend.requests[0], []byte{7, 1}) || !bytes.Equal(backend.requests[1], []byte{8, 2}) || !bytes.Equal(backend.requests[2], []byte{9, 3}) {
		t.Fatal("wire DATA decoded into different request bytes")
	}
	for _, bad := range []string{`null`, `["BwE="]`, `["0701"]`, `["0x701"]`, `[[7,1]]`, `["0x0701","0x0702"]`, `["0x0801","0x0702"]`, `["0x07"]`} {
		params[3] = json.RawMessage(bad)
		before := backend.processed
		if _, err := api.dispatch("engine_newPayloadV7", params); err == nil || err.Code != InvalidParamsCode {
			t.Fatal("noncanonical requests accepted", bad, err)
		}
		if backend.processed != before {
			t.Fatal("malformed requests reached execution")
		}
	}
}
func (b *pq8288APIFixture) GetPayloadV6ByID(PayloadID) (*GetPayloadV6Response, error) {
	return b.response, nil
}
func (b *pq8288APIFixture) GetPayloadV7ByID(PayloadID) (*GetPayloadV6Response, error) {
	return b.response, nil
}
func (b *pq8288APIFixture) GetPayloadByID(PayloadID) (*GetPayloadResponse, error) {
	return &GetPayloadResponse{ExecutionPayload: &b.response.ExecutionPayload.ExecutionPayloadV4}, nil
}
func (b *pq8288APIFixture) GetPayloadV4ByID(PayloadID) (*GetPayloadV4Response, error) {
	return &GetPayloadV4Response{ExecutionPayload: &b.response.ExecutionPayload.ExecutionPayloadV3}, nil
}
func (b *pq8288APIFixture) GetPayloadBodiesByHashV3(h []types.Hash) ([]*enginepayload.ExecutionPayloadBodyV3, error) {
	return make([]*enginepayload.ExecutionPayloadBodyV3, len(h)), nil
}
func (b *pq8288APIFixture) GetPayloadBodiesByRangeV3(_, count uint64) ([]*enginepayload.ExecutionPayloadBodyV3, error) {
	return make([]*enginepayload.ExecutionPayloadBodyV3, count), nil
}
func apiFixture8288() (*EngineAPI, *pq8288APIFixture, ExecutionPayloadV5) {
	p := ExecutionPayloadV5{}
	p.Timestamp = 1
	p.BaseFeePerGas = big.NewInt(1)
	p.SlotNumber = "0x1"
	p.BlockAccessList = json.RawMessage(`"0xc0"`)
	p.DependencyProof = []byte{}
	fixture := &pq8288APIFixture{active: true, response: &GetPayloadV6Response{ExecutionPayload: &p}}
	return NewEngineAPI(fixture), fixture, p
}
func TestPQ8288ProvisionalEngineMethodsRequireProofAndExplicitFork(t *testing.T) {
	api, backend, p := apiFixture8288()
	hashes := []types.Hash{}
	requests := [][]byte{}
	if status, err := api.NewPayloadPQ8288V7(p, hashes, types.Hash{}, requests); err != nil || status.Status != StatusValid || backend.processed != 1 {
		t.Fatal("new surface not dispatched", status, err)
	}
	for _, missing := range []bool{true, false} {
		bad := p
		if missing {
			bad.DependencyProof = nil
		} else {
			bad.DependencyProof = make([]byte, types.PQ8288MaxProofBytes+1)
		}
		status, err := api.NewPayloadPQ8288V7(bad, hashes, types.Hash{}, requests)
		if missing && !errors.Is(err, ErrInvalidParams) {
			t.Fatal("missing proof was not invalid params", err)
		}
		if !missing && (err != nil || status.Status != StatusInvalid) {
			t.Fatal("oversized encoded proof was not INVALID", status, err)
		}
	}
	if backend.processed != 1 {
		t.Fatal("invalid input reached backend")
	}
	for _, submit := range []func() error{
		func() error { _, err := api.NewPayloadV3(p.ExecutionPayloadV3, hashes, types.Hash{}); return err },
		func() error {
			_, err := api.NewPayloadV4(p.ExecutionPayloadV3, hashes, types.Hash{}, requests)
			return err
		},
		func() error { _, err := api.NewPayloadV5(p, hashes, types.Hash{}, requests); return err },
		func() error { _, err := api.NewPayloadV7(NewPayloadV7Request{ExecutionPayload: p}); return err },
	} {
		if err := submit(); !errors.Is(err, ErrUnsupportedFork) {
			t.Fatal("old submission method accepted private timestamp", err)
		}
	}
	if _, err := api.GetPayloadV8(PayloadID{}); err != nil {
		t.Fatal(err)
	}
	for _, get := range []func() error{
		func() error { _, err := api.GetPayloadV3(PayloadID{}); return err }, func() error { _, err := api.GetPayloadV4(PayloadID{}); return err },
		func() error { _, err := api.GetPayloadV5(PayloadID{}); return err }, func() error { _, err := api.GetPayloadV6(PayloadID{}); return err }, func() error { _, err := api.GetPayloadV7(PayloadID{}); return err },
	} {
		if err := get(); !errors.Is(err, ErrUnsupportedFork) {
			t.Fatal("old retrieval method accepted private timestamp", err)
		}
	}
	backend.active = false
	if _, err := api.NewPayloadPQ8288V7(p, hashes, types.Hash{}, requests); !errors.Is(err, ErrUnsupportedFork) {
		t.Fatal("private method activated implicitly", err)
	}
	if _, err := api.GetPayloadV8(PayloadID{}); !errors.Is(err, ErrUnsupportedFork) {
		t.Fatal("wrong-fork retrieval accepted", err)
	}
}
func TestPQ8288EngineWireAndHistoricalBodyMethodBounds(t *testing.T) {
	api, _, p := apiFixture8288()
	values := []any{p, []types.Hash{}, types.Hash{}, [][]byte{}}
	params := make([]json.RawMessage, len(values))
	for i, value := range values {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		params[i] = raw
	}
	if _, err := api.dispatch("engine_newPayloadV7", params); err != nil {
		t.Fatal("four-parameter private surface failed", err)
	}
	var object map[string]json.RawMessage
	json.Unmarshal(params[0], &object)
	for _, proof := range []json.RawMessage{nil, []byte(`null`), []byte(`"0x0"`), []byte(`"not-hex"`)} {
		if proof == nil {
			delete(object, "dependencyProof")
		} else {
			object["dependencyProof"] = proof
		}
		params[0], _ = json.Marshal(object)
		if _, err := api.dispatch("engine_newPayloadV7", params); err == nil || err.Code != InvalidParamsCode {
			t.Fatal("bad proof encoding accepted", err)
		}
	}
	if _, err := api.GetPayloadBodiesByHashV3(make([]types.Hash, 1025)); !errors.Is(err, ErrTooLargeRequest) {
		t.Fatal(err)
	}
	for _, pair := range [][2]uint64{{0, 1}, {1, 0}, {1, 1025}} {
		if _, err := api.GetPayloadBodiesByRangeV3(pair[0], pair[1]); err == nil {
			t.Fatal("invalid body range accepted")
		}
	}
	if result, err := api.dispatch("engine_getPayloadBodiesByRangeV3", []json.RawMessage{[]byte(`"0x1"`), []byte(`"0x1"`)}); err != nil || result == nil {
		t.Fatal(err)
	}
	if _, err := api.dispatch("engine_getPayloadBodiesByRangeV3", []json.RawMessage{[]byte(`1`), []byte(`1`)}); err == nil {
		t.Fatal("non-QUANTITY range accepted")
	}
}
