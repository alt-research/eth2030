package payload

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestPQ8288PayloadJSONPreservesAbsentAndExplicitEmptyProof(t *testing.T) {
	for _, proof := range [][]byte{nil, {}, {1, 2, 3}} {
		p := ExecutionPayloadV3{DependencyProof: proof}
		wire, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(wire, &fields); err != nil {
			t.Fatal(err)
		}
		if _, ok := fields["dependencyProof"]; ok != (proof != nil) {
			t.Fatal("proof presence changed")
		}
		if proof != nil && len(proof) == 0 && string(fields["dependencyProof"]) != "\"0x\"" {
			t.Fatal("empty proof did not encode as DATA")
		}
		var restored ExecutionPayloadV3
		if err := json.Unmarshal(wire, &restored); err != nil {
			t.Fatal(err)
		}
		if (proof == nil) != (restored.DependencyProof == nil) || !bytes.Equal(proof, restored.DependencyProof) {
			t.Fatal("proof roundtrip lost availability")
		}
	}
}
func TestPQ8288BodyV3NullEmptyAndHistoricalMethods(t *testing.T) {
	empty, _ := types.DependenciesHash8288(nil)
	header := &types.Header{DependencyProofHash: &empty, BlockDepsHash: &empty}
	unavailable := types.NewBlock(header, nil)
	available, err := unavailable.WithDependencyProof8288(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct {
		block    *types.Block
		expected string
	}{{types.NewBlock(&types.Header{}, nil), "null"}, {unavailable, "null"}, {available, "\"0x\""}} {
		body := BlockToPayloadBodyV3(input.block)
		wire, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		json.Unmarshal(wire, &fields)
		if string(fields["dependencyProof"]) != input.expected {
			t.Fatal("pre-fork/pruned/empty proof conflated", string(wire))
		}
		var restored ExecutionPayloadBodyV3
		if err := json.Unmarshal(wire, &restored); err != nil {
			t.Fatal(err)
		}
		if (restored.DependencyProof == nil) != (body.DependencyProof == nil) {
			t.Fatal("body lost proof availability")
		}
		old, err := json.Marshal(BlockToPayloadBodyV2(input.block))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(old, []byte("dependencyProof")) {
			t.Fatal("historical method silently changed schema")
		}
	}
}
