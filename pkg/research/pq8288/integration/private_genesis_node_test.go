//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/config"
	worker "github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine"
	"github.com/eth2030/eth2030/engine/payload"
	"github.com/eth2030/eth2030/eth"
	"github.com/eth2030/eth2030/node"
	"github.com/eth2030/eth2030/p2p"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
	leanpq "leanvm.org/go"
)

// Two real durable nodes and Engine HTTP handlers compose the source-built SDK
// worker, HTTP pool admission, builder stripping, import, forkchoice and restart.
// This does not replace the separate CL/VC process/finality acceptance gate.
func TestPrivatePQ8288GenesisTwoNodeEngineHTTPAggregationAndRestart(t *testing.T) {
	runPrivatePQ8288GenesisTwoNode(t, false)
}

func TestPrivatePQ8288GenesisRequestsEngineHTTPAggregationAndRestart(t *testing.T) {
	runPrivatePQ8288GenesisTwoNode(t, true)
}

func runPrivatePQ8288GenesisTwoNode(t *testing.T, withRequests bool) {
	binary := filepath.Join(t.TempDir(), "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", binary, "./cmd/pq8288-worker")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("source-built worker: %v: %s", err, output)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	sdk, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, initial, cfg, _, app := freshExecution(t, sdk)
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	p, err = p.WithProofClaimsRevision(cfg.Proof12714Revision)
	if err != nil {
		t.Fatal(err)
	}
	p.Frames[0].Mode = p.ProofMode()
	p.Frames[0].Target = &cfg.Proof12714Verifiers.LeanSPHINCS
	signed := resignExecution(t, sdk, p, executionSeed)
	initial.SetCode(p.Sender, latestPQWallet(cfg.Proof12714Verifiers.LeanSPHINCS))
	initial.SetState(p.Sender, types.Hash{}, types.Hash(signed.Claim.Key))
	zero := uint64(0)
	cfg.PQ8288 = &config.PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &zero}
	var expectedRequests [][]byte
	if withRequests {
		cfg.PQ8288.Requests = config.PQRequestsGenesisProfile
		key, err := leanpq.GenerateXmssSecretKey()
		if err != nil {
			t.Fatal(err)
		}
		defer key.Close()
		public, err := key.PublicKey()
		if err != nil {
			t.Fatal(err)
		}
		for role, address := range types.PQGenesisRequestAddresses() {
			record := make([]byte, [3]int{96, 64, 32}[role])
			copy(record, public[:])
			if len(record) >= 64 {
				record[32] = 1
				record[63] = 0x55
			}
			if len(record) >= 96 {
				record[95] = 0x82
			}
			message, err := pqrequests.PQGenesisOwnershipMessage(cfg.ChainID, address, record)
			if err != nil {
				t.Fatal(err)
			}
			signature, err := key.Sign([32]byte(message), uint32(30+role))
			if err != nil {
				t.Fatal(err)
			}
			p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &address, Value: big.NewInt(1), Limits: types.FrameGasLimits{Execution: 500000, State: 1000000}, Data: append(bytes.Clone(record), signature[:]...)})
			expectedRequests = append(expectedRequests, append([]byte{byte(role + 7)}, record...))
		}
		signed = resignExecution(t, sdk, p, executionSeed)
	}
	wire := pqGenesisWire(t, p, initial, cfg, app)
	configs := []node.Config{pqNodeConfig(t, wire), pqNodeConfig(t, wire)}
	for i := range configs {
		configs[i].PQ8288Worker, configs[i].PQ8288WorkerSHA256 = binary, hex.EncodeToString(digest[:])
		// The real cold SDK plus three disposable XMSS jobs exceeds the default
		// eight-second local budget on two-core Linux CI. Keep all verification
		// and aggregate assertions, with an explicit bounded diagnostic budget.
		configs[i].EngineTimeout = time.Minute
	}
	// Startup must fail closed; failures must also release the database lock.
	missing := configs[0]
	missing.PQ8288Worker = ""
	if n, err := node.New(&missing); err == nil {
		n.Stop()
		t.Fatal("private genesis started without worker")
	}
	wrong := configs[0]
	wrong.PQ8288WorkerSHA256 = hex.EncodeToString(make([]byte, 32))
	if n, err := node.New(&wrong); err == nil {
		n.Stop()
		t.Fatal("private genesis started with wrong build receipt")
	}
	fixtures := make([]*pqNodeFixture, 2)
	servers := make([]*httptest.Server, 2)
	clients := make([]pqHTTP, 2)
	closeOne := func(i int) {
		if servers[i] != nil {
			servers[i].Close()
			servers[i] = nil
		}
		if fixtures[i] != nil {
			fixtures[i].close(t)
			fixtures[i] = nil
		}
	}
	openOne := func(i int) {
		fixtures[i] = openPQNode(t, &configs[i])
		api := engine.NewEngineAPI(fixtures[i].engine)
		api.SetRequestTimeout(configs[i].EngineTimeout)
		servers[i] = httptest.NewServer(api.Handler())
		clients[i] = pqHTTP{servers[i].URL}
	}
	defer func() {
		for i := range fixtures {
			closeOne(i)
		}
	}()
	for i := range fixtures {
		openOne(i)
	}
	genesis := fixtures[0].node.Blockchain().CurrentBlock().Hash()
	if fixtures[1].node.Blockchain().CurrentBlock().Hash() != genesis {
		t.Fatal("genesis mismatch")
	}
	encoded, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewFrameTransaction12714(p)
	if err := tx.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	var admitted types.Hash
	if err := fixtures[0].rpc.call("eth_sendRawTransaction", &admitted, "0x"+hex.EncodeToString(encoded)); err != nil || admitted != tx.Hash() {
		t.Fatal("private pool identity/admission", admitted, err)
	}
	attrs := &payload.PayloadAttributesV4{SlotNumber: 1}
	attrs.Timestamp, attrs.PrevRandao, attrs.SuggestedFeeRecipient = 6, types.Hash{31: 1}, types.Address{19: 0xee}
	attrs.Withdrawals = []*payload.Withdrawal{}
	attrs.ParentBeaconBlockRoot = types.Hash{31: 2}
	fc := payload.ForkchoiceStateV1{HeadBlockHash: genesis, SafeBlockHash: genesis, FinalizedBlockHash: genesis}
	var started payload.ForkchoiceUpdatedResult
	if err := clients[0].call("engine_forkchoiceUpdatedV4", &started, fc, attrs); err != nil || started.PayloadStatus.Status != engine.StatusValid || started.PayloadID == nil {
		t.Fatal("start real builder", started, err)
	}
	var built payload.GetPayloadV6Response
	if err := clients[0].call("engine_getPayloadV8", &built, started.PayloadID); err != nil {
		t.Fatal("get real aggregate", err)
	}
	ep := built.ExecutionPayload
	// Positional Engine request elements are hex DATA, not Go []byte base64.
	requestWire := make([]string, len(built.ExecutionRequests))
	for i, request := range built.ExecutionRequests {
		requestWire[i] = "0x" + hex.EncodeToString(request)
	}
	if withRequests {
		if len(built.ExecutionRequests) != len(expectedRequests) {
			t.Fatal("missing private request families", len(built.ExecutionRequests))
		}
		for i, expected := range expectedRequests {
			if !bytes.Equal(built.ExecutionRequests[i], expected) {
				t.Fatalf("private request family %d differs", i+7)
			}
		}
	}
	var historical payload.GetPayloadV6Response
	if err := clients[0].call("engine_getPayloadV6", &historical, started.PayloadID); err == nil {
		t.Fatal("old payload method accepted private timestamp")
	}
	if ep == nil || len(ep.Transactions) != 1 || len(ep.DependencyProof) == 0 {
		t.Fatal("builder did not aggregate actual pool transaction")
	}
	stripped, err := types.DecodeBlockTransaction(ep.Transactions[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := stripped.BindPQ8288(); err != nil {
		t.Fatal(err)
	}
	if stripped.Hash() != admitted || !stripped.Inner().(*types.FrameTx8141).ProofProfile12714().IsStripped8288(0) {
		t.Fatal("lost stripped encoding or stable identity")
	}
	pooled := fixtures[0].node.TxPool().Get(admitted)
	if pooled == nil || pooled.Inner().(*types.FrameTx8141).ProofProfile12714().IsStripped8288(0) {
		t.Fatal("builder overwrote complete pooled witness")
	}
	submit := func(i int, p *payload.ExecutionPayloadV5) payload.PayloadStatusV1 {
		t.Helper()
		var status payload.PayloadStatusV1
		if err := clients[i].call("engine_newPayloadV7", &status, p, []types.Hash{}, attrs.ParentBeaconBlockRoot, requestWire); err != nil {
			t.Fatal("Engine submission", err)
		}
		return status
	}
	if status := submit(0, ep); status.Status != engine.StatusValid {
		t.Fatal("builder's aggregate failed import", status)
	}
	badHash := *ep
	badHash.BlockHash[0] ^= 1
	if status := submit(1, &badHash); status.Status != engine.StatusInvalid || status.LatestValidHash != nil {
		t.Fatal("hash mismatch response violated candidate", status)
	}
	tooLarge := *ep
	tooLarge.DependencyProof = make([]byte, types.PQ8288MaxProofBytes+1)
	if status := submit(1, &tooLarge); status.Status != engine.StatusInvalid {
		t.Fatal("oversized well-encoded proof accepted", status)
	}
	missingProof := *ep
	missingProof.DependencyProof = nil
	var missingStatus payload.PayloadStatusV1
	if err := clients[1].call("engine_newPayloadV7", &missingStatus, &missingProof, []types.Hash{}, attrs.ParentBeaconBlockRoot, requestWire); err == nil {
		t.Fatal("missing proof accepted by wire parser")
	}
	block := fixtures[0].node.Blockchain().GetBlock(ep.BlockHash)
	if block == nil {
		t.Fatal("validated import missing")
	}
	// Local SDK shutdown must never poison the payload's consensus validity.
	fixtures[1].node.Blockchain().PQ8288Runner().Close()
	if status := submit(1, ep); status.Status != engine.StatusSyncing {
		t.Fatal("local verifier failure became invalid", status)
	}
	closeOne(1)
	openOne(1)
	// Rebind the header commitment to malformed proof bytes, so hash checks pass
	// and the actual SDK must reject the cryptographic proof.
	bad := *ep
	bad.DependencyProof = []byte{0x42}
	badBlock, err := worker.AttachPayloadProof(block, bad.DependencyProof, true)
	if err != nil {
		t.Fatal(err)
	}
	bad.BlockHash = badBlock.Hash()
	if status := submit(1, &bad); status.Status != engine.StatusInvalid {
		t.Fatal("malformed aggregate accepted", status)
	}
	if fixtures[1].node.Blockchain().HasValidatedBlock(bad.BlockHash) || fixtures[1].node.Blockchain().State().GetNonce(p.Sender) != 0 {
		t.Fatal("invalid import leaked publication/state")
	}
	if status := submit(1, ep); status.Status != engine.StatusValid {
		t.Fatal("second node did not verify exact aggregate", status)
	}
	fc.HeadBlockHash, fc.SafeBlockHash, fc.FinalizedBlockHash = ep.BlockHash, ep.BlockHash, ep.BlockHash
	for i := range fixtures {
		var adopted payload.ForkchoiceUpdatedResult
		if err := clients[i].call("engine_forkchoiceUpdatedV4", &adopted, fc, nil); err != nil || adopted.PayloadStatus.Status != engine.StatusValid {
			t.Fatal("canonical adoption", adopted, err)
		}
	}
	root := fixtures[0].node.Blockchain().State().GetRoot()
	verify := func(i int) {
		t.Helper()
		bc := fixtures[i].node.Blockchain()
		if bc.CurrentBlock().Hash() != ep.BlockHash || bc.State().GetRoot() != root || bc.State().GetNonce(p.Sender) != 1 || bc.State().GetState(app, types.Hash{}) != (types.Hash{31: 7}) {
			t.Fatal("durable node state diverged")
		}
		for _, full := range []bool{false, true} {
			var rpcBlock map[string]any
			if err := fixtures[i].rpc.call("eth_getBlockByHash", &rpcBlock, ep.BlockHash.Hex(), full); err != nil || rpcBlock["dependencyProofHash"] != bc.CurrentBlock().Header().DependencyProofHash.Hex() || rpcBlock["blockDepsHash"] != bc.CurrentBlock().Header().BlockDepsHash.Hex() {
				t.Fatal("public block header omitted private commitments", err)
			}
		}
		var bodies []*payload.ExecutionPayloadBodyV3
		if err := clients[i].call("engine_getPayloadBodiesByHashV3", &bodies, []types.Hash{genesis, ep.BlockHash}); err != nil || len(bodies) != 2 || bodies[0] == nil || bodies[0].DependencyProof == nil || len(bodies[0].DependencyProof) != 0 || bodies[1] == nil || !bytes.Equal(bodies[1].DependencyProof, ep.DependencyProof) {
			t.Fatal("proof availability/history lost", err)
		}
		var rangeBodies []*payload.ExecutionPayloadBodyV3
		if err := clients[i].call("engine_getPayloadBodiesByRangeV3", &rangeBodies, "0x1", "0x1"); err != nil || len(rangeBodies) != 1 || rangeBodies[0] == nil || !bytes.Equal(rangeBodies[0].DependencyProof, ep.DependencyProof) {
			t.Fatal("canonical range proof missing", err)
		}
		var receipt map[string]any
		if err := fixtures[i].rpc.call("eth_getTransactionReceipt", &receipt, admitted.Hex()); err != nil || receipt["transactionHash"] != admitted.Hex() || receipt["blockHash"] != ep.BlockHash.Hex() {
			t.Fatal("private receipt identity/history lost", err)
		}
		retained, ok, err := bc.DependencyProof8288(ep.BlockHash)
		if err != nil || !ok || !bytes.Equal(retained, ep.DependencyProof) {
			t.Fatal("durable proof differs", err)
		}
	}
	for i := range fixtures {
		verify(i)
		closeOne(i)
		openOne(i)
		verify(i)
	}
	if !errors.Is(fixtures[1].node.Blockchain().PQ8288Runner().Verify(t.Context(), []byte{0x42}, []worker.Claim{{Key: signed.Claim.Key, Message: signed.Claim.Message}}), worker.ErrRejected) {
		t.Fatal("restarted native worker not operational")
	}

	// A fresh third node obtains the proof separately from the finalized body's
	// RLP over negotiated encrypted eth/74, then executes with its real worker.
	thirdConfig := pqNodeConfig(t, wire)
	thirdConfig.PQ8288Worker, thirdConfig.PQ8288WorkerSHA256 = binary, hex.EncodeToString(digest[:])
	third := openPQNode(t, &thirdConfig)
	defer third.close(t)
	source := eth.NewHandler(fixtures[0].node.Blockchain(), fixtures[0].node.TxPool(), 1337)
	target := eth.NewHandler(third.node.Blockchain(), third.node.TxPool(), 1337)
	source.EnablePQ8288Protocol(true)
	target.EnablePQ8288Protocol(true)
	startPeer := func(handler *eth.Handler) *p2p.Server {
		server := p2p.NewServer(p2p.Config{ListenAddr: "127.0.0.1:0", EnableRLPx: true, Protocols: handler.Protocols()})
		if err := server.Start(); err != nil {
			t.Fatal(err)
		}
		return server
	}
	sourceServer, targetServer := startPeer(source), startPeer(target)
	defer sourceServer.Stop()
	defer targetServer.Stop()
	_, port, err := net.SplitHostPort(sourceServer.ListenAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := targetServer.AddPeer("enode://" + sourceServer.LocalID() + "@" + net.JoinHostPort("127.0.0.1", port)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for target.Peers().Peer(sourceServer.LocalID()) == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	peer := target.Peers().Peer(sourceServer.LocalID())
	if peer == nil || peer.Version() != eth.ETH74 {
		t.Fatal("private proof peers did not negotiate eth/74")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	fetched, err := target.FetchBlock(ctx, ep.BlockHash)
	if err != nil {
		t.Fatal("encrypted peer proof fetch", err)
	}
	receivedProof, available := fetched.DependencyProof8288()
	if !available || !bytes.Equal(receivedProof, ep.DependencyProof) {
		t.Fatal("peer sync lost out-of-body proof")
	}
	if err := third.node.Blockchain().InsertSyncedBlock(fetched); err != nil {
		t.Fatal("native worker peer-block execution", err)
	}
	if err := third.node.Blockchain().ApplyForkchoice(ep.BlockHash, ep.BlockHash, ep.BlockHash); err != nil {
		t.Fatal(err)
	}
	if third.node.Blockchain().State().GetRoot() != root || third.node.Blockchain().State().GetNonce(p.Sender) != 1 || third.node.Blockchain().State().GetState(app, types.Hash{}) != (types.Hash{31: 7}) {
		t.Fatal("fresh peer execution diverged")
	}
	var thirdReceipt map[string]any
	if err := third.rpc.call("eth_getTransactionReceipt", &thirdReceipt, admitted.Hex()); err != nil || thirdReceipt["transactionHash"] != admitted.Hex() {
		t.Fatal("fresh peer lost private receipt identity", err)
	}
	t.Logf("two actual nodes imported and restarted private aggregate: proof=%d bytes, id=%s", len(ep.DependencyProof), admitted)
}
