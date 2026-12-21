//go:build dependency8288_native

package dependency8288

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

// The ordinary native campaign uses a real SDK prover behind a v4 transport
// double. GPU qualification explicitly requires the external adapter and CUDA
// metadata; absent inputs fail rather than substitute the CPU test service.
func TestNativeIndependentProverWrappersAndBlockBinding(t *testing.T) {
	binary, directory := os.Getenv("DEPENDENCY8288_WORKER"), os.Getenv("DEPENDENCY8288_FIXTURES")
	if binary == "" || directory == "" {
		t.Fatal("native verifier and fixture inputs are mandatory")
	}
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(executable)
	localSHA := hex.EncodeToString(digest[:])
	vk := [32]byte(types.HexToHash(VerificationKeyHex))
	local, err := NewPersistentRunner(binary, localSHA, vk, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	raw, err := os.ReadFile(filepath.Join(directory, "signatures.json"))
	if err != nil {
		t.Fatal(err)
	}
	var signatures []Signature
	if err = json.Unmarshal(raw, &signatures); err != nil || len(signatures) != 2 {
		t.Fatal("missing real public signatures", err)
	}
	url, token := os.Getenv("DEPENDENCY8288_PROVER_URL"), testProverToken
	requireGPU := os.Getenv("DEPENDENCY8288_GPU_REQUIRED") == "1"
	if requireGPU && url == "" {
		t.Fatal("GPU qualification requires an external prover URL")
	}
	if url == "" {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set(ProverWorkerHeader, localSHA)
			status := independentStatus()
			status.WorkerSHA256, status.Backend = localSHA, "cpu"
			if req.URL.Path == "/readyz" {
				_ = json.NewEncoder(w).Encode(status)
				return
			}
			var input request
			if err := json.NewDecoder(req.Body).Decode(&input); err != nil || input.Version != IndependentProverVersion || input.Action != "prove" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			var keep []Claim
			if input.Keep != nil {
				keep = *input.Keep
			}
			artifact, err := local.Prove(req.Context(), input.Children, input.Signatures, keep)
			if err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(independentProofResponse{Version: IndependentProverVersion, ProofProtocol: ProofProtocol,
				Profile: Profile, VerifyingKey: vk, ProverRevision: status.ProverRevision, WorkerSHA256: localSHA,
				Status: "proved", Proof: artifact.Proof, Claims: artifact.Claims})
		}))
		defer server.Close()
		url = server.URL
	} else {
		token, err = ReadProverTokenFile(os.Getenv("DEPENDENCY8288_PROVER_TOKEN_FILE"))
		if err != nil {
			t.Fatal(err)
		}
	}
	remote, err := NewIndependentRemoteProver(url, token, os.Getenv("DEPENDENCY8288_PROVER_SHA256"))
	if version := os.Getenv("DEPENDENCY8288_PROVER_API"); version != "" {
		if version != "v5" || os.Getenv("DEPENDENCY8288_PROVER_URL") == "" {
			t.Fatal("incremental qualification requires an explicit v5 external service")
		}
		remote, err = NewIncrementalRemoteProver(url, token, os.Getenv("DEPENDENCY8288_PROVER_SHA256"))
	}
	if err != nil {
		t.Fatal(err)
	}
	consumer, err := NewPersistentRunnerWithProver(binary, localSHA, vk, 1, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()
	status, err := remote.Status(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if requireGPU && (status.Backend != "cuda" || status.WorkerSHA256 == localSHA || status.ProverRevision == LeanVMRevision) {
		t.Fatal("GPU qualification did not use an independent CUDA prover build")
	}
	t.Log("prover", status.Backend, status.WorkerSHA256, status.ProverRevision, "local verifier", localSHA, LeanVMRevision)
	full, err := consumer.Prove(t.Context(), nil, signatures, nil)
	if err != nil || len(full.Claims) != 2 {
		t.Fatal("external raw aggregation failed", err)
	}
	pruned, err := consumer.Prove(t.Context(), []Artifact{full}, nil, full.Claims[:1])
	if err != nil {
		t.Fatal("external exact pruning failed", err)
	}
	if err := local.Verify(t.Context(), pruned.Proof, full.Claims); !errors.Is(err, ErrRejected) {
		t.Fatal("pruned proof authorized the original statement", err)
	}
	var late []Signature
	for _, signature := range signatures {
		if signature.Claim != pruned.Claims[0] {
			late = append(late, signature)
		}
	}
	mixed, err := consumer.Prove(t.Context(), []Artifact{pruned}, late, full.Claims)
	if err != nil {
		t.Fatal("external child and late signature aggregation failed", err)
	}
	for _, artifact := range []Artifact{full, pruned, mixed} {
		wrapper := Wrapper{Mode: 1, Proof: artifact.Proof}
		var transactions []*types.Transaction
		for i, claim := range artifact.Claims {
			wire, _, deps := transaction(t, claim, uint64(i), 1)
			wrapper.Transactions = append(wrapper.Transactions, wire)
			wrapper.Dependencies = append(wrapper.Dependencies, deps...)
			tx, err := decodeOwnedTransaction(wire)
			if err != nil {
				t.Fatal(err)
			}
			transactions = append(transactions, tx)
		}
		wrapper.Dependencies = types.SortDependencies8504(wrapper.Dependencies)
		raw, err := EncodeWrapper(wrapper)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := VerifyWrapper(t.Context(), raw, extensions(), nil, local); err != nil {
			t.Fatal("local verifier rejected remote wrapper", err)
		}
		base := types.NewBlock(&types.Header{Number: big.NewInt(1), Difficulty: new(big.Int)}, &types.Body{Transactions: transactions})
		block, err := AttachPayloadProof(base, artifact.Proof, extensions())
		if err != nil {
			t.Fatal(err)
		}
		if verified, err := VerifyBlock(t.Context(), local, block, extensions()); err != nil || !verified.MatchesCommitments(block.Header()) {
			t.Fatal("local header verification rejected remote proof", err)
		}
		header := block.Header()
		wrong := *header.BlockDepsHash
		wrong[0] ^= 1
		header.BlockDepsHash = &wrong
		if _, err := VerifyBlock(t.Context(), local, block.WithHeader(header), extensions()); !errors.Is(err, ErrRejected) {
			t.Fatal("wrong block statement accepted", err)
		}
	}
	zeroWire, _, zeroDeps := transaction(t, Claim{Key: signatures[0].Claim.Key}, 12, 1)
	zeroTx, err := decodeOwnedTransaction(zeroWire)
	if err != nil {
		t.Fatal(err)
	}
	message, err := zeroTx.Inner().(*types.FrameTx8141).SigningHash()
	if err != nil || len(zeroDeps) != 1 || zeroDeps[0].DataHash != message {
		t.Fatal("zero declaration was not resolved to the actual transaction hash", err)
	}
	messageFile := filepath.Join(t.TempDir(), "public-message.json")
	encodedMessage, _ := json.Marshal([32]byte(message))
	if err := os.WriteFile(messageFile, encodedMessage, 0600); err != nil {
		t.Fatal(err)
	}
	signed, err := exec.CommandContext(t.Context(), binary, "--public-sphincs-fixture", messageFile).Output()
	if err != nil {
		t.Fatal("offline public fixture signer failed", err)
	}
	var zeroSignature Signature
	if err := json.Unmarshal(signed, &zeroSignature); err != nil || zeroSignature.Claim.Key != signatures[0].Claim.Key || zeroSignature.Claim.Message != [32]byte(message) {
		t.Fatal("public signature did not bind the actual transaction hash", err)
	}
	zeroArtifact, err := consumer.Prove(t.Context(), nil, []Signature{zeroSignature}, nil)
	if err != nil {
		t.Fatal("resolved transaction signature was not aggregated", err)
	}
	zeroWrapper := Wrapper{Mode: 1, Transactions: [][]byte{zeroWire}, Dependencies: zeroDeps, Proof: zeroArtifact.Proof}
	encodedZero, err := EncodeWrapper(zeroWrapper)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyWrapper(t.Context(), encodedZero, extensions(), nil, local); err != nil {
		t.Fatal("remote aggregate did not bind the unchanged zero-message wire", err)
	}
	zeroBlock := types.NewBlock(&types.Header{Number: big.NewInt(2), Difficulty: new(big.Int)}, &types.Body{Transactions: []*types.Transaction{zeroTx}})
	zeroBlock, err = AttachPayloadProof(zeroBlock, zeroArtifact.Proof, extensions())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyBlock(t.Context(), local, zeroBlock, extensions()); err != nil {
		t.Fatal("zero-message transaction block proof failed", err)
	}
	if output := os.Getenv("DEPENDENCY8288_PROVER_OUTPUT"); output != "" {
		if err := os.MkdirAll(output, 0700); err != nil {
			t.Fatal(err)
		}
		for name, artifact := range map[string]Artifact{"full": full, "pruned": pruned, "mixed": mixed, "zero-message": zeroArtifact} {
			raw, err := json.Marshal(artifact)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(output, name+".json"), raw, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	// A valid exact proof also works without reported implementation metadata.
	// Reusing a proof for the same statement requires no trust in its producer.
	noMetadata := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_ = json.NewEncoder(w).Encode(independentProofResponse{Version: IndependentProverVersion, ProofProtocol: ProofProtocol,
			Profile: Profile, VerifyingKey: vk, Status: "proved", Proof: full.Proof, Claims: full.Claims})
	}))
	defer noMetadata.Close()
	anonymousBuild, err := NewIndependentRemoteProver(noMetadata.URL, testProverToken, "")
	if err != nil {
		t.Fatal(err)
	}
	independent, err := NewPersistentRunnerWithProver(binary, localSHA, vk, 1, anonymousBuild)
	if err != nil {
		t.Fatal(err)
	}
	defer independent.Close()
	if _, err := independent.Prove(t.Context(), nil, signatures, nil); err != nil {
		t.Fatal("build metadata became proof authority", err)
	}
	// The HTTP client never grants proof authority, even when all metadata matches.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set(ProverWorkerHeader, status.WorkerSHA256)
		_ = json.NewEncoder(w).Encode(independentProofResponse{Version: IndependentProverVersion, ProofProtocol: ProofProtocol,
			Profile: Profile, VerifyingKey: vk, ProverRevision: status.ProverRevision, WorkerSHA256: status.WorkerSHA256,
			Status: "proved", Proof: []byte{1, 2, 3}, Claims: full.Claims})
	}))
	defer bad.Close()
	untrusted, err := NewIndependentRemoteProver(bad.URL, testProverToken, "")
	if err != nil {
		t.Fatal(err)
	}
	bound, err := NewPersistentRunnerWithProver(binary, localSHA, vk, 1, untrusted)
	if err != nil {
		t.Fatal(err)
	}
	defer bound.Close()
	if _, err := bound.Prove(t.Context(), nil, signatures, nil); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrRejected) {
		t.Fatal("forged result bypassed local verification or invalidated its inputs", err)
	}
	bad.Close()
	if err := bound.Verify(t.Context(), full.Proof, full.Claims); err != nil {
		t.Fatal("prover outage disabled local proof verification", err)
	}
	if err := bound.VerifierReady(t.Context()); err != nil {
		t.Fatal("prover outage disabled local verifier readiness", err)
	}
}
