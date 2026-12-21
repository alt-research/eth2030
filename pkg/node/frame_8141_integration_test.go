package node

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine/payload"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestCanonicalFrame8141ThroughEngineAndRestart(t *testing.T) {
	for _, nonce := range []uint64{0, math.MaxUint64 - 1} {
		t.Run(fmt.Sprintf("nonce_%d", nonce), func(t *testing.T) {
			canonicalFrameThroughEngineAndRestart(t, nonce)
		})
	}
}

func TestProof12714ThroughEngineAndRestart(t *testing.T) {
	canonicalFrameThroughEngineAndRestart(t, 0, true)
}

func TestProofClaimsThroughRPCP2PEngineReorgAndRestart(t *testing.T) {
	canonicalFrameThroughEngineAndRestart(t, 0, true, true)
}

func TestProofClaimsMode3ThroughRPCP2PEngineReorgAndRestart(t *testing.T) {
	canonicalFrameThroughEngineAndRestart(t, 0, true, true, false, true)
}

func TestReservedNonceKeys8141ThroughRPCP2PEngineReorgAndRestart(t *testing.T) {
	canonicalFrameThroughEngineAndRestart(t, 0, true, true, false, true, true)
}

func TestProofClaimsMode3AdoptionThroughRPCP2PEngineReorgAndRestart(t *testing.T) {
	canonicalFrameThroughEngineAndRestart(t, 0, true, true, true, true)
}

func TestLatestAdoptionRPCP2PEngineBALAndRestart(t *testing.T) {
	canonicalFrameThroughEngineAndRestart(t, 0, true, true, true)
}

func canonicalFrameThroughEngineAndRestart(t *testing.T, nonce uint64, proofProfile ...bool) {
	useProof := len(proofProfile) > 0 && proofProfile[0]
	useClaims := len(proofProfile) > 1 && proofProfile[1]
	useAdoption := len(proofProfile) > 2 && proofProfile[2]
	useMode3 := len(proofProfile) > 3 && proofProfile[3]
	useReserved := len(proofProfile) > 4 && proofProfile[4]
	revision := types.ProofClaimsRevision
	if useMode3 {
		revision = types.LatestProofClaimsRevision
	}
	const token = "canonical-frame-integration"
	var genesis map[string]any
	if err := json.Unmarshal(builderRequestGenesisJSON(1337), &genesis); err != nil {
		t.Fatal(err)
	}
	genesis["gasLimit"] = "0x186a0"
	spec := genesis["config"].(map[string]any)
	spec["terminalTotalDifficulty"], spec["amsterdamTime"], spec["bogotaTime"] = 0, 0, 0
	if useClaims {
		spec["proof12714Revision"] = revision
	}
	if useReserved {
		spec["eip8141ReservedNonceKeysTime"] = 0
	}
	if useAdoption {
		spec["eip8298Time"], spec["eip8298DeferredTime"], spec["eip8298Revision"] = 0, 0, config.DeferredAdoptionRevision
	}
	if useProof {
		spec["glamsterdamTime"], spec["proof12714Time"] = 0, 0
		spec["proof12714Verifiers"] = map[string]string{"secp256k1": "0x0000000000000000000000000000000000001001", "p256": "0x0000000000000000000000000000000000001002", "leansphincs": "0x0000000000000000000000000000000000001003"}
	}
	if useClaims {
		spec["proof12714Verifiers"] = map[string]string{"secp256k1": "0x00000000000000000000000000000000000081a1", "p256": "0x00000000000000000000000000000000000081a2", "leansphincs": "0x00000000000000000000000000000000000081a3"}
	}
	alloc := genesis["alloc"].(map[string]any)
	keys := []string{fmt.Sprintf("%064x", 1), fmt.Sprintf("%064x", 2)}
	addresses := make([]types.Address, 2)
	for i, text := range keys {
		key, err := gethcrypto.HexToECDSA(text)
		if err != nil {
			t.Fatal(err)
		}
		addresses[i] = types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
		alloc[addresses[i].Hex()] = map[string]string{"balance": "1000000000000000000"}
	}
	alloc[addresses[0].Hex()].(map[string]string)["nonce"] = fmt.Sprintf("0x%x", nonce)
	target := types.Address{18: 0x89}
	alloc[target.Hex()] = map[string]string{"code": "0x60015f555f5fa000", "balance": "0", "nonce": "1"}
	adoptedCode := []byte{0x60, 1, 0x5f, 0x55, 0x5f, 0x5f, 0xa0, 0}
	if useAdoption {
		template := types.Address{18: 0x90}
		code := append(append([]byte(nil), adoptedCode[:len(adoptedCode)-1]...), 0x73)
		code = append(code, template[:]...)
		code = append(code, 0xa7, 0x50, 0)
		alloc[target.Hex()].(map[string]string)["code"] = "0x" + hex.EncodeToString(code)
		alloc[template.Hex()] = map[string]string{"code": "0x" + hex.EncodeToString(adoptedCode), "balance": "0", "nonce": "1"}
	}
	rawGenesis, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	config := func() *Config {
		cfg := makeTestConfig(t)
		cfg.GenesisPath, cfg.EngineAuthToken = filepath.Join(cfg.DataDir, "genesis.json"), token
		if err := os.WriteFile(cfg.GenesisPath, rawGenesis, 0600); err != nil {
			t.Fatal(err)
		}
		return &cfg
	}
	producer := newTestNode(t, config())
	receiverConfig := config()
	receiver := newTestNode(t, receiverConfig)
	if useProof {
		if err := producer.Start(); err != nil {
			t.Fatal(err)
		}
		if err := receiver.Start(); err != nil {
			t.Fatal(err)
		}
		connectSyncNodes(t, producer, receiver)
	}
	source, destination := track4NodeRPC(t, producer, token), track4NodeRPC(t, receiver, token)
	frame := &types.FrameTx8141{ChainID: big.NewInt(1337), Sender: addresses[0], Nonce: nonce,
		Fees: types.FrameFeeBudget{MaxFee: big.NewInt(100_000_000_000_000_000), MaxPriorityFeePerGas: big.NewInt(1_000_000_000)},
		Frames: []types.Frame8141{
			{Mode: types.ModeVerify, Flags: 2, Limits: types.FrameGasLimits{Execution: 1000}},
			{Mode: types.ModeVerify, Flags: 1, Target: &addresses[1], Limits: types.FrameGasLimits{Execution: 4000}},
			{Mode: types.ModeSender, Target: &target, Limits: types.FrameGasLimits{Execution: 30000, State: 97920}},
		}, Signatures: make([]types.FrameSignature, 2)}
	if useAdoption {
		frame.Frames[2].Limits.Execution = 50000
	}
	for i := range frame.Signatures {
		frame.Signatures[i] = types.FrameSignature{Scheme: 1, Signature: make([]byte, 65)}
	}
	frame.Signatures[1].Signer = &addresses[1]
	hash, err := frame.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range keys {
		key, _ := gethcrypto.HexToECDSA(text)
		signature, err := gethcrypto.Sign(hash[:], key)
		if err != nil {
			t.Fatal(err)
		}
		frame.Signatures[i].Signature = append([]byte{signature[64]}, signature[:64]...)
	}
	if useProof {
		proofs := make([]types.Frame8141, 2)
		secp := types.HexToAddress("0x1001")
		if useClaims {
			secp = types.ProofClaimsVerifierAddresses()[0]
		}
		for i := range proofs {
			data := make([]byte, 129)
			copy(data[12:32], addresses[i][:])
			proofs[i] = types.Frame8141{Mode: types.ModeProof12714, Target: &secp, Data: data, Limits: types.FrameGasLimits{Execution: 3100}}
			frame.Frames[i].Data = []byte{byte(i)}
			if useClaims {
				frame.Frames[i].Data = nil
			}
		}
		p := &types.FrameProof12714{ChainID: frame.ChainID, Nonce: nonce, Sender: frame.Sender, Frames: append(proofs, frame.Frames...), Fees: frame.Fees}
		if useClaims {
			p, err = p.WithProofClaimsRevision(revision)
			if err != nil {
				t.Fatal(err)
			}
			for i := range proofs {
				p.Frames[i].Mode = p.ProofMode()
			}
		}
		if useReserved {
			p, err = p.WithReservedNonceKeys8141()
			if err != nil {
				t.Fatal(err)
			}
		}
		hash, err := p.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		for i, text := range keys {
			key, _ := gethcrypto.HexToECDSA(text)
			sig, err := gethcrypto.Sign(hash[:], key)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[i].Data[64] = sig[64]
			copy(p.Frames[i].Data[65:], sig[:64])
		}
		frame = types.NewFrameTransaction12714(p).Inner().(*types.FrameTx8141)
	}
	raw, err := types.EncodeFrameTx8141(frame)
	if err != nil {
		t.Fatal(err)
	}
	rawHex := "0x" + hex.EncodeToString(raw)
	var txHash types.Hash
	beacon := types.Hash{31: 1}
	var emptyFC payload.ForkchoiceUpdatedResult
	source.call(t, "engine_forkchoiceUpdatedV5", &emptyFC, payload.ForkchoiceStateV1{HeadBlockHash: producer.Blockchain().Genesis().Hash()}, map[string]any{
		"timestamp": "0x6", "slotNumber": "0x1", "withdrawals": []any{}, "prevRandao": types.Hash{}, "suggestedFeeRecipient": types.Address{}, "parentBeaconBlockRoot": beacon, "targetGasLimit": "0x186a0", "inclusionListTransactions": []string{}})
	if emptyFC.PayloadID == nil {
		t.Fatal("could not build empty gas-accounting alternative")
	}
	var empty bogotaIntegrationPayload
	source.call(t, "engine_getPayloadV6", &empty, emptyFC.PayloadID)
	var omitted bogotaIntegrationStatus
	destination.call(t, "engine_newPayloadV6", &omitted, empty.ExecutionPayload, []types.Hash{}, beacon, empty.ExecutionRequests, []string{rawHex})
	if omitted.Status != "VALID" || omitted.InclusionListSatisfied == nil || !*omitted.InclusionListSatisfied {
		t.Fatalf("base FOCIL did not exclude an omitted Frame: %+v", omitted)
	}
	destination.call(t, "engine_forkchoiceUpdatedV5", &emptyFC, payload.ForkchoiceStateV1{HeadBlockHash: receiver.Blockchain().Genesis().Hash()}, nil)
	source.call(t, "eth_sendRawTransaction", &txHash, rawHex)
	if useProof {
		deadline := time.Now().Add(5 * time.Second)
		for receiver.TxPool().Get(txHash) == nil && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		peer := receiver.TxPool().Get(txHash)
		if peer == nil {
			t.Fatal("selected PROOF envelope did not traverse public P2P")
		}
		wire, err := peer.EncodeRLP()
		if err != nil || !bytes.Equal(wire, raw) {
			t.Fatal("P2P changed PROOF bytes", err)
		}
	}
	expectedTx := types.NewTransaction(frame)
	if useClaims {
		expectedTx.BindProofClaims()
	}
	if txHash != expectedTx.Hash() {
		t.Fatal("pool changed Frame identity")
	}
	attrs := map[string]any{"timestamp": "0xc", "slotNumber": "0x1", "withdrawals": []any{}, "prevRandao": types.Hash{},
		"suggestedFeeRecipient": types.Address{19: 0xfe}, "parentBeaconBlockRoot": beacon, "targetGasLimit": "0x186a0", "inclusionListTransactions": []string{rawHex}}
	var fc payload.ForkchoiceUpdatedResult
	source.call(t, "engine_forkchoiceUpdatedV5", &fc, payload.ForkchoiceStateV1{HeadBlockHash: producer.Blockchain().Genesis().Hash()}, attrs)
	if fc.PayloadStatus.Status != "VALID" || fc.PayloadID == nil {
		t.Fatalf("Frame build FCU: %+v", fc)
	}
	var envelope bogotaIntegrationPayload
	source.call(t, "engine_getPayloadV6", &envelope, fc.PayloadID)
	if len(envelope.ExecutionPayload.Transactions) != 1 {
		t.Fatal("normal pool Frame was not built after IL exclusion")
	}
	var expectedBAL string
	if err := json.Unmarshal(envelope.ExecutionPayload.BlockAccessList, &expectedBAL); err != nil {
		t.Fatal(err)
	}
	if useAdoption {
		encoded, err := hex.DecodeString(expectedBAL[2:])
		if err != nil {
			t.Fatal(err)
		}
		accounts, err := bal.DecodeRLP(encoded)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, account := range accounts {
			if account.Address != target {
				continue
			}
			for _, change := range account.CodeChanges {
				hash, adopted := account.AdoptedCodeHash(change.Index)
				if adopted && hash == types.Hash(gethcrypto.Keccak256Hash(adoptedCode)) && len(change.Value) == 0 {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("native payload did not encode the adopted code as its hash")
		}
	}
	for _, rpc := range []track4RPC{source, destination} {
		var status bogotaIntegrationStatus
		rpc.call(t, "engine_newPayloadV6", &status, envelope.ExecutionPayload, []types.Hash{}, beacon, envelope.ExecutionRequests, []string{rawHex})
		if status.Status != "VALID" || status.InclusionListSatisfied == nil || !*status.InclusionListSatisfied {
			t.Fatalf("Frame payload/list verdict: %+v", status)
		}
		rpc.call(t, "engine_forkchoiceUpdatedV5", &fc, payload.ForkchoiceStateV1{HeadBlockHash: envelope.ExecutionPayload.BlockHash}, nil)
		if fc.PayloadStatus.Status != "VALID" {
			t.Fatalf("Frame FCU: %+v", fc)
		}
	}
	read := func(rpc track4RPC) map[string]any {
		t.Helper()
		if useAdoption {
			var code string
			rpc.call(t, "eth_getCode", &code, target.Hex(), "latest")
			if code != "0x"+hex.EncodeToString(adoptedCode) {
				t.Fatal("adopted bytecode missing across node lifecycle", code)
			}
		}
		if useClaims {
			var transaction map[string]any
			rpc.call(t, "eth_getTransactionByHash", &transaction, txHash.Hex())
			if transaction["hash"] != txHash.Hex() {
				t.Fatalf("historical/latest hash drift: %+v", transaction)
			}
		}
		var receipt map[string]any
		rpc.call(t, "eth_getTransactionReceipt", &receipt, txHash.Hex())
		if receipt["type"] != "0x6" || receipt["payer"] != addresses[1].Hex() {
			t.Fatalf("missing Frame RPC receipt: %+v", receipt)
		}
		frames, ok := receipt["frameResults"].([]any)
		if !ok || len(frames) != len(frame.Frames) || frames[len(frames)-1].(map[string]any)["stateGasUsed"] != "0x17e80" {
			t.Fatalf("split Frame receipt: %+v", receipt)
		}
		var value types.Hash
		rpc.call(t, "eth_getStorageAt", &value, target.Hex(), "0x0", receipt["blockNumber"])
		if value != (types.Hash{31: 1}) {
			t.Fatal("Frame application state missing")
		}
		var count string
		rpc.call(t, "eth_getTransactionCount", &count, addresses[0].Hex(), receipt["blockNumber"])
		if count != fmt.Sprintf("0x%x", nonce+1) {
			t.Fatalf("wrong persisted post-approval nonce: %s", count)
		}
		for _, version := range []string{"V1", "V2"} {
			for _, byHash := range []bool{true, false} {
				var bodies []map[string]any
				if byHash {
					rpc.call(t, "engine_getPayloadBodiesByHash"+version, &bodies, []types.Hash{envelope.ExecutionPayload.BlockHash, {31: 0xff}})
					if len(bodies) != 2 || bodies[1] != nil {
						t.Fatal("payload body lookup lost the unknown-hash position")
					}
				} else {
					rpc.call(t, "engine_getPayloadBodiesByRange"+version, &bodies, "0x1", "0x1")
				}
				if len(bodies) == 0 || bodies[0] == nil {
					t.Fatal("historical Frame body missing")
				}
				transactions, ok := bodies[0]["transactions"].([]any)
				if !ok || len(transactions) != 1 || transactions[0] != rawHex {
					t.Fatalf("historical transactions must retain exact hex DATA: %+v", bodies[0])
				}
				if version == "V2" && bodies[0]["blockAccessList"] != expectedBAL {
					t.Fatal("historical body lost the original execution-validated RLP BAL")
				}
				if withdrawals, ok := bodies[0]["withdrawals"].([]any); !ok || len(withdrawals) != 0 {
					t.Fatal("post-Shanghai empty withdrawals must remain an array")
				}
			}
		}
		return receipt
	}
	expected := read(source)
	if useProof {
		var status bogotaIntegrationStatus
		source.call(t, "engine_newPayloadV6", &status, empty.ExecutionPayload, []types.Hash{}, beacon, empty.ExecutionRequests, []string{})
		if status.Status != "VALID" {
			t.Fatal("empty sibling rejected", status)
		}
		for _, rpc := range []track4RPC{source, destination} {
			rpc.call(t, "engine_forkchoiceUpdatedV5", &fc, payload.ForkchoiceStateV1{HeadBlockHash: empty.ExecutionPayload.BlockHash}, nil)
			if fc.PayloadStatus.Status != "VALID" {
				t.Fatal("proof reorg failed", fc)
			}
			var n string
			rpc.call(t, "eth_getTransactionCount", &n, addresses[0].Hex(), "latest")
			if n != fmt.Sprintf("0x%x", nonce) {
				t.Fatal("reorg did not restore nonce", n)
			}
			rpc.call(t, "engine_forkchoiceUpdatedV5", &fc, payload.ForkchoiceStateV1{HeadBlockHash: envelope.ExecutionPayload.BlockHash}, nil)
			if fc.PayloadStatus.Status != "VALID" || !reflect.DeepEqual(expected, read(rpc)) {
				t.Fatal("reorg restoration changed receipt", fc)
			}
		}
	}
	if !reflect.DeepEqual(expected, read(destination)) {
		t.Fatal("Engine peers returned different receipts")
	}
	if err := receiver.Stop(); err != nil {
		t.Fatal(err)
	}
	reopened := newTestNode(t, receiverConfig)
	if useReserved && (!reopened.Blockchain().Config().IsEIP8141ReservedNonceKeys(0) || reopened.Blockchain().Config().IsEIP8250(0)) {
		t.Fatal("reserved account-nonce authority lost at disk restart")
	}
	if useAdoption && !reopened.Blockchain().Config().IsLatestAdoption(0) {
		t.Fatal("adoption authority lost at disk restart")
	}
	if !reflect.DeepEqual(expected, read(track4NodeRPC(t, reopened, token))) {
		t.Fatal("Frame receipt changed across a node restart")
	}
}
