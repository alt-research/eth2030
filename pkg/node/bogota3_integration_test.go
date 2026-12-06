package node

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	coreconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	syncbeacon "github.com/eth2030/eth2030/sync/beacon"
)

func TestBogota3FramesOnlyEngineSyncAndPersistedAuthority(t *testing.T) {
	const token = "bogota3-composition-integration"
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	c := *coreconfig.TestConfigHogota
	zero := uint64(0)
	c.Proof12714Time, c.Proof12714Revision, c.Proof12714Verifiers = &zero, types.LatestProofClaimsRevision, coreconfig.ProofClaimsVerifiers()
	c.EIP8250Time, c.EIP7906Time = &zero, &zero
	c.BogotaDevnet3 = coreconfig.BogotaDevnet3Revision
	genesis["config"] = &c
	wire, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	makeConfig := func() *Config {
		t.Helper()
		cfg := makeTestConfig(t)
		cfg.GenesisPath = filepath.Join(cfg.DataDir, "genesis.json")
		cfg.EngineAuthToken = token
		if err := os.WriteFile(cfg.GenesisPath, wire, 0600); err != nil {
			t.Fatal(err)
		}
		return &cfg
	}
	sourceCfg, receiverCfg := makeConfig(), makeConfig()
	source, receiver := newTestNode(t, sourceCfg), newTestNode(t, receiverCfg)
	if !source.blockchain.Config().IsBogotaDevnet3(0) || source.blockchain.Config().UsesBogotaInclusionLists(0) {
		t.Fatal("genesis loader lost Frames-only authority")
	}
	sourceRPC, receiverRPC := track4NodeRPC(t, source, token), track4NodeRPC(t, receiver, token)
	root, beacon := source.blockchain.Genesis().Hash(), types.Hash{31: 1}
	attrs := map[string]any{"timestamp": "0xc", "slotNumber": "0x1", "withdrawals": []any{}, "prevRandao": types.Hash{}, "suggestedFeeRecipient": types.Address{19: 1}, "parentBeaconBlockRoot": beacon, "targetGasLimit": "0x1c9c380"}
	var fc payload.ForkchoiceUpdatedResult
	sourceRPC.call(t, "engine_forkchoiceUpdatedV4", &fc, payload.ForkchoiceStateV1{HeadBlockHash: root}, attrs)
	if fc.PayloadID == nil || fc.PayloadStatus.Status != "VALID" {
		t.Fatal("Frames-only Amsterdam build rejected", fc)
	}
	var envelope bogotaIntegrationPayload
	sourceRPC.call(t, "engine_getPayloadV6", &envelope, fc.PayloadID)
	var status payload.PayloadStatusV1
	receiverRPC.call(t, "engine_newPayloadV5", &status, envelope.ExecutionPayload, []types.Hash{}, beacon, envelope.ExecutionRequests)
	if status.Status != "VALID" {
		t.Fatal("Frames-only native import rejected", status)
	}
	head := envelope.ExecutionPayload.BlockHash
	if record, err := receiver.blockchain.ReadBogotaPayload(head); err != nil || record != nil {
		t.Fatal("Frames-only import fabricated an inclusion-list view", err)
	}
	if err := receiver.applyExecutionTarget(syncbeacon.ExecutionTarget{Head: head, Safe: head, Finalized: head}); err != nil {
		t.Fatal("Frames-only execution sync required FOCIL view", err)
	}
	badAttrs := map[string]any{}
	for k, v := range attrs {
		badAttrs[k] = v
	}
	badAttrs["inclusionListTransactions"] = []string{}
	var rejected payload.ForkchoiceUpdatedResult
	err = sourceRPC.invoke("engine_forkchoiceUpdatedV5", &rejected, payload.ForkchoiceStateV1{HeadBlockHash: root}, badAttrs)
	var rpcErr *track4RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != -38005 {
		t.Fatal("Frames-only profile accepted FOCIL build surface", err)
	}
	if err := receiver.Stop(); err != nil {
		t.Fatal(err)
	}
	restarted, err := New(receiverCfg)
	if err != nil {
		t.Fatal("persisted Frames-only restart", err)
	}
	if !restarted.blockchain.Config().IsBogotaDevnet3(12) || restarted.blockchain.CurrentBlock().Hash() != head {
		t.Fatal("restart lost authority/head")
	}
	if err := restarted.Stop(); err != nil {
		t.Fatal(err)
	}
	c.BogotaDevnet3 = ""
	wire, err = json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(receiverCfg.GenesisPath, wire, 0600); err != nil {
		t.Fatal(err)
	}
	if changed, err := New(receiverCfg); err == nil {
		changed.Stop()
		t.Fatal("executed history silently switched to inclusion-list semantics")
	}
}
