//go:build dependency8288_native

package dependency8288

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

func TestNativeFramedSessionsKeepExactProofAndXMSSAuthorityAcrossWarmJobs(t *testing.T) {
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
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	vk := [32]byte(types.HexToHash(VerificationKeyHex))
	runner, err := NewPersistentRunner(binary, hex.EncodeToString(digest[:]), vk, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	begin := time.Now()
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal("genuine framed SDK startup", err)
	}
	coldReady := time.Since(begin)
	original := <-runner.workers
	runner.workers <- original
	sameProcess := func() {
		t.Helper()
		session := <-runner.workers
		runner.workers <- session
		if session != original || session.command.Process.Pid != original.command.Process.Pid || session.command.ProcessState != nil {
			t.Fatal("valid/negative crypto work failed to reuse the actual native process")
		}
	}
	for _, name := range []string{"direct", "second", "merged", "pruned", "mixed", "deep", "wide"} {
		var artifact Artifact
		read(name, &artifact)
		if err := runner.Verify(t.Context(), artifact.Proof, artifact.Claims); err != nil {
			t.Fatal(name, err)
		}
		deps := make([]types.FrameDependency8288, len(artifact.Claims))
		for i, claim := range artifact.Claims {
			deps[i] = types.FrameDependency8288{Scheme: types.LeanSPHINCSScheme8288, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
		}
		hash, err := DependenciesHash(deps)
		if err != nil {
			t.Fatal(err)
		}
		if err = runner.VerifyHeader(t.Context(), artifact.Proof, hash); err != nil {
			t.Fatal(name, err)
		}
		hash[0] ^= 1
		if err = runner.VerifyHeader(t.Context(), artifact.Proof, hash); !errors.Is(err, ErrRejected) {
			t.Fatal("changed native header accepted", name, err)
		}
		corrupt := append([]byte(nil), artifact.Proof...)
		corrupt[len(corrupt)-1] ^= 1
		if err = runner.Verify(t.Context(), corrupt, artifact.Claims); !errors.Is(err, ErrRejected) {
			t.Fatal("changed native proof accepted", name, err)
		}
		sameProcess()
	}
	var xmss xmssInput
	read("xmss", &xmss)
	if err := runner.VerifyXMSS(t.Context(), xmss.Key, xmss.Message, xmss.Signature); err != nil {
		t.Fatal("published XMSS KAT", err)
	}
	bad := append([]byte(nil), xmss.Signature...)
	bad[0] ^= 1
	if err := runner.VerifyXMSS(t.Context(), xmss.Key, xmss.Message, bad); !errors.Is(err, ErrRejected) {
		t.Fatal("wrong carried leaf accepted", err)
	}
	sameProcess()
	var signatures []Signature
	read("signatures", &signatures)
	var direct, second Artifact
	read("direct", &direct)
	read("second", &second)
	timings := map[string][]int64{"cold_ready_us": {coldReady.Microseconds()}}
	for i := 0; i < 3; i++ {
		begin := time.Now()
		proof, err := runner.Prove(t.Context(), nil, signatures[:1], nil)
		timings["direct_prove_us"] = append(timings["direct_prove_us"], time.Since(begin).Microseconds())
		if err != nil || !reflect.DeepEqual(proof.Claims, direct.Claims) {
			t.Fatal("warm direct proof changed authority", err)
		}
		sameProcess()
	}
	begin = time.Now()
	changed, err := runner.Prove(t.Context(), nil, signatures[1:], nil)
	timings["changed_direct_prove_us"] = []int64{time.Since(begin).Microseconds()}
	if err != nil || !reflect.DeepEqual(changed.Claims, second.Claims) {
		t.Fatal("changed warm input reused stale claims", err)
	}
	sameProcess()
	legacy, err := NewRunner(binary, hex.EncodeToString(digest[:]), vk, 1)
	if err != nil {
		t.Fatal(err)
	}
	begin = time.Now()
	baseline, baselineErr := legacy.Prove(t.Context(), nil, signatures[:1], nil)
	timings["serve_one_direct_prove_us"] = []int64{time.Since(begin).Microseconds()}
	legacy.Close()
	if baselineErr != nil || !reflect.DeepEqual(baseline.Claims, direct.Claims) {
		t.Fatal("retained one-shot crypto behavior changed", baselineErr)
	}
	begin = time.Now()
	pruned, err := runner.Prove(t.Context(), []Artifact{direct, second}, nil, direct.Claims)
	timings["merge_prune_us"] = []int64{time.Since(begin).Microseconds()}
	if err != nil || !reflect.DeepEqual(pruned.Claims, direct.Claims) {
		t.Fatal("warm exact-keep merge/prune", err)
	}
	sameProcess()
	handler, err := NewProverService(runner, testProverToken, 1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	remote, err := NewRemoteProver(server.URL, testProverToken, hex.EncodeToString(digest[:]))
	if err != nil {
		t.Fatal(err)
	}
	consumer, err := NewPersistentRunnerWithProver(binary, hex.EncodeToString(digest[:]), vk, 1, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()
	if err := consumer.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	begin = time.Now()
	produced, err := consumer.Prove(t.Context(), []Artifact{direct, second}, nil, direct.Claims)
	timings["remote_merge_prune_local_verify_us"] = []int64{time.Since(begin).Microseconds()}
	if err != nil || !reflect.DeepEqual(produced.Claims, direct.Claims) {
		t.Fatal("independent warm service/local verification", err)
	}
	sameProcess()
	report, _ := json.Marshal(map[string]any{"sdk": LeanVMRevision, "proof_protocol": ProofProtocol, "worker_pid": original.command.Process.Pid, "transport": "framed-v1", "timings": timings})
	t.Log("NATIVE_WARM_SESSION_MEASUREMENTS " + string(report))
}
