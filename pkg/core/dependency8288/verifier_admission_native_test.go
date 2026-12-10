//go:build dependency8288_native

package dependency8288

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

// Deliberately occupy one admission slot, then release a real SDK verification
// burst. No native response is fabricated and every queued result is checked.
func TestNativeSingleSlotConcurrentVerification(t *testing.T) {
	binary, directory := os.Getenv("DEPENDENCY8288_WORKER"), os.Getenv("DEPENDENCY8288_FIXTURES")
	if binary == "" || directory == "" {
		t.Fatal("native qualification inputs are mandatory")
	}
	read := func(name string, out any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(directory, name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatal(err)
		}
	}
	var artifact Artifact
	var signatures []Signature
	var xmss xmssInput
	read("merged", &artifact)
	read("signatures", &signatures)
	read("xmss", &xmss)
	if len(artifact.Claims) == 0 || len(signatures) != 2 || len(xmss.Signature) != XMSSSignatureBytes {
		t.Fatal("missing original native proof/signature fixtures")
	}
	deps := make([]types.FrameDependency8288, len(artifact.Claims))
	for i, claim := range artifact.Claims {
		deps[i] = types.FrameDependency8288{Scheme: types.LeanSPHINCSScheme8288, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
	}
	digest, err := DependenciesHash(deps)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	worker := sha256.Sum256(raw)
	for _, transport := range []string{"serve-one", "framed-v1"} {
		t.Run(transport, func(t *testing.T) {
			constructor := NewRunner
			if transport == "framed-v1" {
				constructor = NewPersistentRunner
			}
			runner, err := constructor(binary, hex.EncodeToString(worker[:]), [32]byte(types.HexToHash(VerificationKeyHex)), 1)
			if err != nil {
				t.Fatal(err)
			}
			defer runner.Close()
			if err := runner.Ready(t.Context()); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()
			release, err := runner.acquireJob(ctx, "verify_header")
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if release != nil {
					release()
				}
			}()
			type result struct {
				index int
				err   error
			}
			results := make(chan result, maxWaitingVerifications)
			for index := range maxWaitingVerifications {
				go func() {
					var err error
					switch index % 5 {
					case 0:
						err = runner.Verify(ctx, artifact.Proof, artifact.Claims)
					case 1:
						err = runner.VerifyHeader(ctx, artifact.Proof, digest)
					case 2:
						err = runner.VerifyDirect(ctx, signatures[0].Claim, signatures[0].Signature)
					case 3:
						err = runner.VerifyXMSS(ctx, xmss.Key, xmss.Message, xmss.Signature)
					case 4:
						wrong := digest
						wrong[0] ^= 1
						err = runner.VerifyHeader(ctx, artifact.Proof, wrong)
					}
					results <- result{index, err}
				}()
			}
			waitVerificationQueue(t, runner, maxWaitingVerifications)
			if len(runner.slots) != 1 || len(results) != 0 {
				t.Fatal("queued native verification bypassed the single occupied slot")
			}
			release()
			release = nil
			for range maxWaitingVerifications {
				select {
				case result := <-results:
					if result.index%5 == 4 {
						if !errors.Is(result.err, ErrRejected) {
							t.Fatal("queued invalid statement changed cryptographic classification", result.err)
						}
					} else if result.err != nil {
						t.Fatal("single-slot native verification did not wait and validate", result.index, result.err)
					}
				case <-ctx.Done():
					t.Fatal("native verification backlog exceeded its original deadline", ctx.Err())
				}
			}
			if len(runner.verificationWaiters) != 0 || len(runner.slots) != 0 {
				t.Fatal("native verification burst leaked admission")
			}
		})
	}
}
