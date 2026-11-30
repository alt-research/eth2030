package node

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
)

// This review probe observes the selected implementation. It does not select
// the unmerged first-view-wins proposal or certify multi-CL interoperability.
func TestCompositionReviewRepeatedPayloadChangesRetainedView(t *testing.T) {
	const token = "composition-review-view"
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	config := genesis["config"].(map[string]any)
	config["terminalTotalDifficulty"], config["amsterdamTime"], config["bogotaTime"] = 0, 0, 0
	sender := types.Address{18: 0x78, 19: 0x30}
	genesis["alloc"].(map[string]any)[sender.Hex()] = map[string]any{"balance": "1000000000000000000", "code": "0x5f5ffd"}
	wire, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	makeConfig := func() *Config {
		cfg := makeTestConfig(t)
		cfg.EngineAuthToken, cfg.GenesisPath = token, filepath.Join(cfg.DataDir, "genesis.json")
		if err := os.WriteFile(cfg.GenesisPath, wire, 0600); err != nil {
			t.Fatal(err)
		}
		return &cfg
	}
	producer, receiver := newTestNode(t, makeConfig()), newTestNode(t, makeConfig())
	source, destination := track4NodeRPC(t, producer, token), track4NodeRPC(t, receiver, token)
	beacon := types.Hash{31: 1}
	attrs := map[string]any{"timestamp": "0xc", "slotNumber": "0x1", "withdrawals": []any{}, "prevRandao": types.Hash{}, "suggestedFeeRecipient": types.Address{}, "parentBeaconBlockRoot": beacon, "targetGasLimit": "0x1c9c380", "inclusionListTransactions": []string{}}
	var fc payload.ForkchoiceUpdatedResult
	source.call(t, "engine_forkchoiceUpdatedV5", &fc, payload.ForkchoiceStateV1{HeadBlockHash: producer.Blockchain().Genesis().Hash()}, attrs)
	if fc.PayloadID == nil {
		t.Fatal(fc)
	}
	var envelope bogotaIntegrationPayload
	source.call(t, "engine_getPayloadV6", &envelope, fc.PayloadID)
	frame := &types.FrameTx8141{ChainID: big.NewInt(1337), Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(100000000000000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 20000}}}}
	raw, err := types.EncodeFrameTx8141(frame)
	if err != nil {
		t.Fatal(err)
	}
	viewA := []string{"0x" + hex.EncodeToString(raw)}
	views := [][]string{viewA, {}, viewA}
	wants := []bool{false, true, false}
	for i, view := range views {
		var status bogotaIntegrationStatus
		destination.call(t, "engine_newPayloadV6", &status, envelope.ExecutionPayload, []types.Hash{}, beacon, envelope.ExecutionRequests, view)
		if status.Status != "VALID" || status.InclusionListSatisfied == nil || *status.InclusionListSatisfied != wants[i] {
			t.Fatalf("call %d returned %+v", i, status)
		}
		var retained struct{ PayloadStatus bogotaIntegrationStatus }
		destination.call(t, "engine_forkchoiceUpdatedV5", &retained, payload.ForkchoiceStateV1{HeadBlockHash: envelope.ExecutionPayload.BlockHash}, nil)
		if retained.PayloadStatus.Status != "VALID" || retained.PayloadStatus.InclusionListSatisfied == nil || *retained.PayloadStatus.InclusionListSatisfied != wants[i] {
			t.Fatalf("retained call %d returned %+v", i, retained)
		}
		t.Logf("same payload %s, view entries=%d: newPayload=VALID/%t, FCU=VALID/%t", envelope.ExecutionPayload.BlockHash, len(view), wants[i], wants[i])
	}
}
