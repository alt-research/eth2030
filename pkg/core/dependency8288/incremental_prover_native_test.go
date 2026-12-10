//go:build dependency8288_native && dependency8288_incremental

package dependency8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

// This campaign requires real public witnesses, an external service and a
// separately pinned SDK verifier. Missing inputs fail instead of skipping.
func TestNativeIncrementalPreparationTreeAndIndependentVerification(t *testing.T) {
	binary := os.Getenv("DEPENDENCY8288_WORKER")
	executable, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(executable)
	token, err := ReadProverTokenFile(os.Getenv("DEPENDENCY8288_PROVER_TOKEN_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	remote, err := NewIncrementalRemoteProver(os.Getenv("DEPENDENCY8288_PROVER_URL"), token, os.Getenv("DEPENDENCY8288_PROVER_SHA256"))
	if err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	runner, err := NewPersistentRunnerWithProver(binary, hex.EncodeToString(digest[:]), [32]byte(types.HexToHash(VerificationKeyHex)), 1, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	status, err := remote.Status(ctx)
	if err != nil || status.Version != 5 || status.Capacity != 2 || status.Backend != "cuda" || status.WorkerSHA256 == hex.EncodeToString(digest[:]) {
		t.Fatal("independent two-child CUDA service required", status, err)
	}
	file, err := os.Open(os.Getenv("DEPENDENCY8288_PUBLIC_LOAD_INPUTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	header := make([]byte, 16)
	if _, err = io.ReadFull(file, header); err != nil || string(header[:8]) != "EL5LOAD1" {
		t.Fatal("public witness fixture header", err)
	}
	// Keep this range outside the sustained-load campaign's fresh inputs.
	if _, err = file.Seek(16+2000*7804, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	raw := make([]Signature, 256)
	for i := range raw {
		record := make([]byte, 7804)
		if _, err = io.ReadFull(file, record); err != nil {
			t.Fatal(err)
		}
		copy(raw[i].Claim.Key[:], record[:32])
		copy(raw[i].Claim.Message[:], record[32:64])
		raw[i].Signature = record[64:]
	}
	for offset := 0; offset < 64; offset += 16 {
		if err = runner.StagePreparation(ctx, raw[offset:offset+8]); err != nil {
			t.Fatal("incremental early public upload", err)
		}
		if err = runner.Prepare(ctx, raw[offset:offset+16]); err != nil {
			t.Fatal("early leaf preparation", err)
		}
	}
	if worked, err := runner.PrepareParent(ctx); err != nil || !worked {
		t.Fatal("early parent preparation", worked, err)
	}
	// Expired leaf entries force a smaller selection through the retained
	// parent. A nil keep must still preserve the caller's exact raw union.
	runner.prepareMu.Lock()
	for i := range runner.prepared {
		if runner.prepared[i].level == 0 {
			runner.prepared[i].expires = time.Now().Add(-time.Second)
		}
	}
	runner.prepareMu.Unlock()
	subset, err := runner.Prove(ctx, nil, raw[:16], nil)
	if err != nil || len(subset.Claims) != 16 {
		t.Fatal("parent subset changed the requested statement", err)
	}
	whole, err := runner.Prove(ctx, nil, raw, nil)
	if err != nil || len(whole.Claims) != 256 {
		t.Fatal("logical input quantum composition", err)
	}
	if err = runner.Verify(ctx, whole.Proof, whole.Claims); err != nil {
		t.Fatal("independent SDK verification", err)
	}
	bad := raw[0]
	bad.Signature = bytes.Clone(bad.Signature)
	bad.Signature[0] ^= 1
	if _, err = runner.Prove(ctx, []Artifact{whole}, []Signature{bad}, whole.Claims); err == nil {
		t.Fatal("invalid redundant raw witness borrowed a valid proof")
	}
	if err = runner.Prepare(ctx, raw[:16]); err != nil {
		t.Fatal("prepare exact builder selection", err)
	}
	var transactions []*types.Transaction
	for i, signature := range raw[:16] {
		wire, _, _ := transaction(t, signature.Claim, uint64(i), 1)
		tx, decodeErr := decodeOwnedTransaction(wire)
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		transactions = append(transactions, tx)
	}
	if _, err = AggregateSelected(ctx, runner, transactions, extensions(), nil, raw[:16]); err != nil {
		t.Fatal("exact prepared builder selection", err)
	}
	changed := append([]Signature(nil), raw[:16]...)
	changed[0] = bad
	if _, err = AggregateSelected(ctx, runner, transactions, extensions(), nil, changed); err == nil {
		t.Fatal("builder cache discarded an invalid remaining raw witness")
	}
	// Simulate transport outage only for this runner, leaving shared customers
	// untouched. The exact locally retained parent still requires SDK checking.
	unavailable, err := NewIncrementalRemoteProver("http://127.0.0.1:1", token, "")
	if err != nil {
		t.Fatal(err)
	}
	defer unavailable.Close()
	runner.prover = unavailable
	cached, err := runner.Prove(ctx, nil, raw[:64], nil)
	if err != nil || len(cached.Claims) != 64 {
		t.Fatal("locally verified cached parent unavailable during prover outage", err)
	}
	if err = runner.Verify(ctx, cached.Proof, cached.Claims); err != nil {
		t.Fatal(err)
	}
}
