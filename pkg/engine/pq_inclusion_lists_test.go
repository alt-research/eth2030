package engine

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"github.com/eth2030/eth2030/core/dependency8288"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

// Wire/dispatch double only. Genuine proof and paired node qualification remain
// independent requirements; this fixture grants no crypto or state authority.
type nativeILBackendFixture struct {
	*pq8288APIFixture
	enabled bool
	verdict bool
	state   string
	list    [][]byte
	proof   []byte
}

func (b *nativeILBackendFixture) IsNativePQInclusionLists(uint64) bool { return b.enabled }
func (b *nativeILBackendFixture) IsHogota(uint64) bool                 { return b.enabled }
func (b *nativeILBackendFixture) CheckPayloadInclusionList(types.Hash, [][]byte) (bool, error) {
	panic("must use retaining backend")
}
func (b *nativeILBackendFixture) PayloadInclusionListSatisfied(types.Hash) bool { return b.verdict }
func (b *nativeILBackendFixture) ProcessBlockV6(p *ExecutionPayloadV5, _ types.Hash, requests, list [][]byte) (PayloadStatusV1, bool, error) {
	b.processed++
	b.requests = requests
	b.list = list
	b.proof = p.DependencyProof
	return PayloadStatusV1{Status: b.state}, b.verdict, nil
}
func (b *nativeILBackendFixture) ForkchoiceUpdatedBogota(ForkchoiceStateV1, *PayloadAttributesV4) (ForkchoiceUpdatedResult, bool, error) {
	return ForkchoiceUpdatedResult{PayloadStatus: PayloadStatusV1{Status: b.state}}, b.verdict, nil
}

func TestNativePQILWirePreservesProofAndAllRequestsWithIndependentVerdict(t *testing.T) {
	_, base, p := apiFixture8288()
	b := &nativeILBackendFixture{pq8288APIFixture: base, enabled: true}
	api := NewEngineAPI(b)
	p.DependencyProof = []byte{0x12, 0x34}
	params := make([]json.RawMessage, 5)
	// IL envelopes are not sorted request tags. Even malformed/empty candidate
	// bytes must reach the omission predicate without request-tag reinterpretation.
	for i, v := range []any{p, []types.Hash{}, types.Hash{}, []string{"0x0001", "0x0102", "0x0203", "0x0304", "0x0405", "0x0506", "0x0607", "0x0708", "0x0809", "0x090a"}, []string{"0x03", "0x00", "0x", "0x03"}} {
		params[i], _ = json.Marshal(v)
	}
	for _, status := range []string{StatusValid, StatusInvalid, StatusSyncing, StatusAccepted} {
		for _, verdict := range []bool{false, true} {
			b.state, b.verdict = status, verdict
			result, err := api.dispatch("engine_newPayloadPqIlV1", params)
			if err != nil {
				t.Fatal(err)
			}
			got := result.(bogotaPayloadStatus)
			if got.Status != status || (got.InclusionListSatisfied != nil) != (status == StatusValid) {
				t.Fatal("satisfaction presence", got)
			}
			if status == StatusValid && *got.InclusionListSatisfied != verdict {
				t.Fatal("execution validity conflated with IL satisfaction")
			}
			if !bytes.Equal(b.proof, p.DependencyProof) || len(b.requests) != 10 || len(b.list) != 4 || len(b.list[2]) != 0 || !bytes.Equal(b.list[0], b.list[3]) {
				t.Fatal("native proof/requests/IL changed")
			}
		}
	}
	if _, err := api.dispatch("engine_newPayloadV7", params[:4]); err == nil || err.Code != UnsupportedForkCode {
		t.Fatal("native genesis accepted old no-IL method", err)
	}
	if _, err := api.dispatch("engine_newPayloadV6", params); err == nil || err.Code != UnsupportedForkCode {
		t.Fatal("native genesis accepted old proof-free method", err)
	}
	b.enabled = false
	if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != UnsupportedForkCode {
		t.Fatal("old genesis accepted new method", err)
	}
}

func TestNativePQILWireRejectsMissingNoncanonicalAndOversizeViewBeforeExecution(t *testing.T) {
	_, base, p := apiFixture8288()
	b := &nativeILBackendFixture{pq8288APIFixture: base, enabled: true, state: StatusValid}
	api := NewEngineAPI(b)
	params := make([]json.RawMessage, 5)
	for i, v := range []any{p, []types.Hash{}, types.Hash{}, []string{}, []string{}} {
		params[i], _ = json.Marshal(v)
	}
	for _, bad := range []string{`null`, `"0x"`, `["AA=="]`, `["0x0"]`, `[[0]]`, `[""]`} {
		params[4] = json.RawMessage(bad)
		if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != InvalidParamsCode {
			t.Fatal("bad IL wire accepted", bad, err)
		}
	}
	params[4], _ = json.Marshal([]string{"0x" + string(bytes.Repeat([]byte("00"), 16*8192+1))})
	if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != InvalidParamsCode {
		t.Fatal("byte budget ignored", err)
	}
	if b.processed != 0 {
		t.Fatal("malformed view reached backend")
	}
}

func TestNativeILCapabilitiesRequireExplicitProfileAndRetainingBackend(t *testing.T) {
	_, base, _ := apiFixture8288()
	b := &nativeILBackendFixture{pq8288APIFixture: base, enabled: true}
	api := NewEngineAPI(b)
	has := func(name string) bool {
		for _, method := range api.ExchangeCapabilities(nil) {
			if method == name {
				return true
			}
		}
		return false
	}
	for _, method := range []string{"engine_newPayloadPqIlV1", "engine_forkchoiceUpdatedV5", "engine_getPayloadV8"} {
		if !has(method) {
			t.Fatal("selected native method not advertised", method)
		}
	}
	b.enabled = false
	if has("engine_newPayloadPqIlV1") {
		t.Fatal("native IL advertised on old private genesis")
	}
	// Mode5 uses the same proof-preserving V8 transport even without the old
	// PQ8288 profile. This is capability negotiation, not signature authority.
	dep := &dependencyOnlyILFixture{pq8288APIFixture: base}
	depAPI := NewEngineAPI(dep)
	found := false
	for _, method := range depAPI.ExchangeCapabilities(nil) {
		if method == "engine_getPayloadV8" {
			found = true
		}
		if method == "engine_newPayloadPqIlV1" {
			t.Fatal("unselected native method")
		}
	}
	if !found {
		t.Fatal("independent mode5 lost getPayloadV8 negotiation")
	}
}

type dependencyOnlyILFixture struct{ *pq8288APIFixture }

func (*dependencyOnlyILFixture) IsPQ8288(uint64) bool         { return false }
func (*dependencyOnlyILFixture) IsDependency8288(uint64) bool { return true }

// A transport double proves wire dispatch only, not proof validity.
type nativeMaterialILFixture struct {
	*nativeILBackendFixture
	materials [][]byte
}

func (b *nativeMaterialILFixture) ProcessBlockPqIl(p *ExecutionPayloadV5, root types.Hash, requests, list, materials [][]byte) (PayloadStatusV1, bool, error) {
	b.materials = materials
	return b.ProcessBlockV6(p, root, requests, list)
}
func TestNativeILMaterialSixthArgumentIsBoundedStrictDataAndRequiresBackend(t *testing.T) {
	_, base, p := apiFixture8288()
	b := &nativeMaterialILFixture{nativeILBackendFixture: &nativeILBackendFixture{pq8288APIFixture: base, enabled: true, state: StatusValid, verdict: false}}
	api := NewEngineAPI(b)
	params := make([]json.RawMessage, 6)
	for i, v := range []any{p, []types.Hash{}, types.Hash{}, []string{}, []string{}, []string{"0xdeadbeef"}} {
		params[i], _ = json.Marshal(v)
	}
	got, rpcErr := api.dispatch("engine_newPayloadPqIlV1", params)
	if rpcErr != nil || got.(bogotaPayloadStatus).InclusionListSatisfied == nil || *got.(bogotaPayloadStatus).InclusionListSatisfied || len(b.materials) != 1 || !bytes.Equal(b.materials[0], []byte{0xde, 0xad, 0xbe, 0xef}) {
		t.Fatal(got, rpcErr)
	}
	api.backend = b.nativeILBackendFixture
	if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != UnsupportedForkCode {
		t.Fatal("missing retaining material backend", err)
	}
	api.backend = b
	for _, bad := range []string{`null`, `"0x"`, `["AA=="]`, `["0x0"]`, `[[1]]`} {
		params[5] = json.RawMessage(bad)
		if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != InvalidParamsCode {
			t.Fatal(bad, err)
		}
	}
	params[5], _ = json.Marshal(make([]string, 17))
	if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != InvalidParamsCode {
		t.Fatal("count", err)
	}
	params[5], _ = json.Marshal([]string{"0x" + hex.EncodeToString(make([]byte, dependency8288.MaxInclusionMaterialBytes+1))})
	if _, err := api.dispatch("engine_newPayloadPqIlV1", params); err == nil || err.Code != InvalidParamsCode {
		t.Fatal("bytes", err)
	}
	if b.processed != 1 {
		t.Fatal("bad material wire reached execution", b.processed)
	}
}

func TestNativeILMaterialV2NegotiatesActualBackendAndRequiresCompleteParameters(t *testing.T) {
	_, base, p := apiFixture8288()
	old := &nativeILBackendFixture{pq8288APIFixture: base, enabled: true, state: StatusValid, verdict: true}
	has := func(api *EngineAPI) bool {
		for _, method := range api.ExchangeCapabilities(nil) {
			if method == "engine_newPayloadPqIlV2" {
				return true
			}
		}
		return false
	}
	if has(NewEngineAPI(old)) {
		t.Fatal("old backend advertised material-aware version")
	}
	b := &nativeMaterialILFixture{nativeILBackendFixture: old}
	api := NewEngineAPI(b)
	if !has(api) {
		t.Fatal("material-aware version missing")
	}
	params := make([]json.RawMessage, 6)
	for i, v := range []any{p, []types.Hash{}, types.Hash{}, []string{}, []string{}, []string{}} {
		params[i], _ = json.Marshal(v)
	}
	if _, err := api.dispatch("engine_newPayloadPqIlV2", params[:5]); err == nil || err.Code != InvalidParamsCode {
		t.Fatal("V2 accepted missing materials", err)
	}
	if _, err := api.dispatch("engine_newPayloadPqIlV2", params); err != nil {
		t.Fatal(err)
	}
	old.enabled = false
	if has(api) {
		t.Fatal("old genesis advertised material-aware version")
	}
}
