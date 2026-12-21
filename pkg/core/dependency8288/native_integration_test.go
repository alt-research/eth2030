//go:build dependency8288_native

package dependency8288

import (
	"context"
	"crypto/sha256"
	encodingbinary "encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
)

// This suite never skips. The native qualification job supplies the pinned
// executable and real proof fixtures; absent inputs are a failed qualification.
func TestNativeCompleteWrappersAndHeaderBindings(t *testing.T) {
	directory, binary := os.Getenv("DEPENDENCY8288_FIXTURES"), os.Getenv("DEPENDENCY8288_WORKER")
	if directory == "" || binary == "" {
		t.Fatal("native qualification inputs are mandatory")
	}
	read := func(name string, out any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(directory, name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, out); err != nil {
			t.Fatal(err)
		}
	}
	var receipt struct {
		VerifyingKey  [32]byte `json:"verifying_key"`
		Status        string   `json:"status"`
		Revision      string   `json:"revision"`
		ProofProtocol int      `json:"proof_protocol"`
	}
	read("qualification", &receipt)
	if receipt.Status != "passed" || receipt.Revision != LeanVMRevision || receipt.ProofProtocol != ProofProtocol {
		t.Fatal("native receipt identity differs")
	}
	if hex.EncodeToString(receipt.VerifyingKey[:]) != VerificationKeyHex {
		t.Fatal("platform-dependent or changed native VK")
	}
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(executable)
	r, err := NewRunner(binary, hex.EncodeToString(sum[:]), receipt.VerifyingKey, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ctx := context.Background()
	if err = r.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	var xmss xmssInput
	read("xmss", &xmss)
	if len(xmss.Signature) != XMSSSignatureBytes || xmss.ExpectedLeaf == nil {
		t.Fatal("missing published latest XMSS/actual-leaf vector")
	}
	actual := encodingbinary.LittleEndian.Uint32(xmss.Signature[:4])
	if actual != *xmss.ExpectedLeaf {
		t.Fatal("SDK/fixture leaf encoding differs")
	}
	if err = r.VerifyXMSS(ctx, xmss.Key, xmss.Message, xmss.Signature); err != nil {
		t.Fatal("official SDK0.22 KAT failed", err)
	}
	if err = r.VerifyXMSSAt(ctx, xmss.Key, xmss.Message, xmss.Signature, uint64(actual)); err != nil {
		t.Fatal("actual signature leaf not bound", err)
	}
	for _, wrong := range []uint64{0, uint64(actual) ^ 1, 1 << 32} {
		if err = r.VerifyXMSSAt(ctx, xmss.Key, xmss.Message, xmss.Signature, wrong); !errors.Is(err, ErrRejected) {
			t.Fatal("wrong/overflow leaf accepted", wrong, err)
		}
	}
	wrongMessage := xmss.Message
	wrongMessage[0] ^= 1
	if err = r.VerifyXMSS(ctx, xmss.Key, wrongMessage, xmss.Signature); !errors.Is(err, ErrRejected) {
		t.Fatal("wrong XMSS message accepted", err)
	}
	if err = r.VerifyXMSS(ctx, xmss.Key, xmss.Message, make([]byte, 2404)); !errors.Is(err, ErrRejected) {
		t.Fatal("legacy XMSS shape reinterpreted", err)
	}
	t.Run("independent-aggregation-service-local-verification", func(t *testing.T) {
		handler, err := NewProverService(r, testProverToken, 1)
		if err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(handler)
		defer server.Close()
		remote, err := NewRemoteProver(server.URL, testProverToken, hex.EncodeToString(sum[:]))
		if err != nil {
			t.Fatal(err)
		}
		consumer, err := NewRunnerWithProver(binary, hex.EncodeToString(sum[:]), receipt.VerifyingKey, 1, remote)
		if err != nil {
			t.Fatal(err)
		}
		defer consumer.Close()
		if err = consumer.Ready(ctx); err != nil {
			t.Fatal(err)
		}
		var merged Artifact
		read("merged", &merged)
		keep := merged.Claims[:1]
		artifact, err := consumer.Prove(ctx, []Artifact{merged}, nil, keep)
		if err != nil || len(artifact.Claims) != 1 {
			t.Fatal("real external exact-prune proof failed", err)
		}
		if err = r.Verify(ctx, artifact.Proof, keep); err != nil {
			t.Fatal("independent worker rejected external result", err)
		}
		status, err := remote.Status(ctx)
		if err != nil || status.ProofRequests != 1 || status.CompletedProofs != 1 {
			t.Fatal("service did not account for actual proof generation", err)
		}
		cancelCtx, cancel := context.WithCancel(ctx)
		canceled := make(chan error, 1)
		go func() { _, err := consumer.Prove(cancelCtx, []Artifact{merged}, nil, keep); canceled <- err }()
		until := time.Now().Add(3 * time.Second)
		for len(r.slots) == 0 && time.Now().Before(until) {
			time.Sleep(time.Millisecond)
		}
		if len(r.slots) == 0 {
			cancel()
			t.Fatal("remote native proving job never started")
		}
		time.Sleep(25 * time.Millisecond)
		cancel()
		select {
		case err := <-canceled:
			if !errors.Is(err, ErrUnavailable) {
				t.Fatal("canceled native service job became a valid artifact", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("canceled HTTP/native job did not drain")
		}
		until = time.Now().Add(5 * time.Second)
		for len(r.slots) != 0 && time.Now().Before(until) {
			time.Sleep(time.Millisecond)
		}
		if len(r.slots) != 0 {
			t.Fatal("remote cancellation left native worker admission occupied")
		}
		// An authenticated service is still untrusted. Return matching identities
		// and claims with a genuinely invalid proof; local crypto must reject it.
		bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set(ProverWorkerHeader, hex.EncodeToString(sum[:]))
			_ = json.NewEncoder(w).Encode(response{Version: ProtocolVersion, LeanVMRevision: LeanVMRevision, ProofProtocol: ProofProtocol, Profile: Profile, VerifyingKey: receipt.VerifyingKey, Status: "proved", Claims: artifact.Claims, Proof: []byte{1, 2, 3}})
		}))
		defer bad.Close()
		untrusted, err := NewRemoteProver(bad.URL, testProverToken, hex.EncodeToString(sum[:]))
		if err != nil {
			t.Fatal(err)
		}
		bound, err := NewRunnerWithProver(binary, hex.EncodeToString(sum[:]), receipt.VerifyingKey, 1, untrusted)
		if err != nil {
			t.Fatal(err)
		}
		defer bound.Close()
		if _, err = bound.Prove(ctx, []Artifact{merged}, nil, keep); !errors.Is(err, ErrUnavailable) {
			t.Fatal("service output bypassed local native verification", err)
		}
		if err = bound.Verify(ctx, artifact.Proof, keep); err != nil {
			t.Fatal("service failure disabled independent local verification", err)
		}
	})
	var signatures []Signature
	read("signatures", &signatures)
	if len(signatures) != 2 {
		t.Fatal("missing real signatures")
	}
	for _, s := range signatures {
		input := append(append(append([]byte{}, s.Claim.Key[:]...), s.Claim.Message[:]...), s.Signature...)
		if _, _, err := proof12714.VerifyBuiltin(proof12714.LeanSPHINCS, input, 13200); err != nil {
			t.Fatal("latest SDK signature no longer interoperates with original mode3 verifier", err)
		}
	}
	for _, name := range []string{"direct", "second", "merged", "pruned", "mixed", "deep"} {
		t.Run(name, func(t *testing.T) {
			var artifact Artifact
			read(name, &artifact)
			if err := r.Verify(ctx, artifact.Proof, artifact.Claims); err != nil {
				t.Fatal(err)
			}
			w := Wrapper{Mode: 1, Proof: artifact.Proof}
			for i, c := range artifact.Claims {
				wire, _, deps := transaction(t, c, uint64(i), 1)
				w.Transactions = append(w.Transactions, wire)
				w.Dependencies = append(w.Dependencies, deps...)
			}
			w.Dependencies = types.SortDependencies8504(w.Dependencies)
			raw, err := EncodeWrapper(w)
			if err != nil {
				t.Fatal(err)
			}
			v, err := VerifyWrapper(ctx, raw, extensions(), nil, r)
			if err != nil || len(v.IDs()) != len(w.Transactions) {
				t.Fatal(err)
			}
			digest, _ := DependenciesHash(w.Dependencies)
			digest[0] ^= 1
			if err = r.VerifyHeader(ctx, artifact.Proof, digest); !errors.Is(err, ErrRejected) {
				t.Fatal("wrong header not rejected", err)
			}
		})
	}
	t.Run("genuine-IL-exceeds-wrapper-dependency-policy", func(t *testing.T) {
		var wide Artifact
		read("wide", &wide)
		if len(wide.Claims) != 17 {
			t.Fatal("missing real17-claim qualification proof")
		}
		var wires [][]byte
		var deps []types.FrameDependency8288
		for i, claim := range wide.Claims {
			wire, _, d := transaction(t, claim, uint64(i), 1)
			wires = append(wires, wire)
			deps = append(deps, d...)
		}
		deps = types.SortDependencies8504(deps)
		digest, err := DependenciesHash(deps)
		if err != nil {
			t.Fatal(err)
		}
		v, err := VerifyInclusionProof(ctx, r, wires, digest, wide.Proof, extensions())
		if err != nil {
			t.Fatal("real IL inherited wrapper16 limit", err)
		}
		inputs, err := v.ProvingInputs()
		if err != nil || len(inputs) != 1 || len(inputs[0].Claims) != 17 {
			t.Fatal("IL lost native full statement", err)
		}
		produced, err := BuildInclusionProof(ctx, r, wires, extensions(), []Artifact{wide}, nil)
		if err != nil {
			t.Fatal("real IL producer lost17-claim complete statement", err)
		}
		material, err := produced.Material()
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := EncodeInclusionMaterial(material)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeInclusionMaterial(encoded)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := VerifyInclusionProof(ctx, r, decoded.Transactions, decoded.DependenciesHash, decoded.Proof, extensions()); err != nil {
			t.Fatal("transported complete IL did not verify", err)
		}
		material.Proof[0] ^= 1
		if _, err := VerifyInclusionProof(ctx, r, material.Transactions, material.DependenciesHash, material.Proof, extensions()); !errors.Is(err, ErrRejected) {
			t.Fatal("corrupt transported proof", err)
		}
		decoded.DependenciesHash[0] ^= 1
		if _, err := VerifyInclusionProof(ctx, r, decoded.Transactions, decoded.DependenciesHash, decoded.Proof, extensions()); !errors.Is(err, ErrRejected) {
			t.Fatal("relabeled transported digest", err)
		}
		if _, err := BuildInclusionProof(ctx, nil, wires, extensions(), []Artifact{wide}, nil); !errors.Is(err, ErrUnavailable) {
			t.Fatal("producer outage granted IL authority", err)
		}

		if _, err = EncodeWrapper(Wrapper{Mode: 1, Transactions: wires, Dependencies: deps, Proof: wide.Proof}); err == nil {
			t.Fatal("IL allowance changed wrapper policy")
		}
		subsetDigest, err := DependenciesHash(types.SortDependencies8504(deps[:16]))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = VerifyInclusionProof(ctx, r, wires[:16], subsetDigest, wide.Proof, extensions()); !errors.Is(err, ErrRejected) {
			t.Fatal("superset IL proof relabelled as subset", err)
		}
	})
	w := Wrapper{}
	for i, s := range signatures {
		wire, _, deps := transaction(t, s.Claim, uint64(i), 17)
		w.Transactions = append(w.Transactions, wire)
		w.Dependencies = append(w.Dependencies, deps...)
	}
	w.Dependencies = types.SortDependencies8504(w.Dependencies)
	for _, d := range w.Dependencies {
		for _, s := range signatures {
			if s.Claim.Message == [32]byte(d.DataHash) {
				w.DirectProofs = append(w.DirectProofs, s.Signature)
			}
		}
	}
	raw, _ := EncodeWrapper(w)
	direct, err := VerifyWrapper(ctx, raw, extensions(), nil, r)
	if err != nil {
		t.Fatal(err)
	}
	round, err := BuildRound(ctx, r, []*VerifiedWrapper{direct}, extensions(), nil)
	if err != nil || !SameActive(round, []*VerifiedWrapper{direct}) {
		t.Fatal("genuine direct-to-recursive all-active round failed", err)
	}
	survivor, err := round.Select(round.IDs()[:1])
	if err != nil {
		t.Fatal(err)
	}
	pruned, err := BuildRound(ctx, r, []*VerifiedWrapper{survivor}, extensions(), round)
	if err != nil || len(pruned.IDs()) != 1 || len(pruned.Dependencies()) != 1 {
		t.Fatal("genuine aggregate-only expired dependency pruning failed", err)
	}
	if SameActive(pruned, []*VerifiedWrapper{direct}) {
		t.Fatal("pruned round retained a discarded transaction")
	}
	peer, err := round.AsPeerInput()
	if err != nil || !peer.IsPeerInput() {
		t.Fatal("genuine aggregate lost peer provenance", err)
	}
	recovered, err := BuildRound(ctx, r, []*VerifiedWrapper{peer}, extensions(), pruned)
	if err != nil || !SameActive(recovered, []*VerifiedWrapper{direct}) {
		t.Fatal("own/pruned plus genuine peer material lost the complete active set", err)
	}
	w.DirectProofs[0][0] ^= 1
	raw, _ = EncodeWrapper(w)
	if _, err = VerifyWrapper(ctx, raw, extensions(), nil, r); !errors.Is(err, ErrRejected) {
		t.Fatal("corrupt direct signature not rejected", err)
	}
	if err = r.VerifyDirect(ctx, Claim{}, make([]byte, 7740)); !errors.Is(err, ErrRejected) {
		t.Fatal("zero key native rejection missing", err)
	}
}
