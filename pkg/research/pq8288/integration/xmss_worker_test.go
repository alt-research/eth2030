//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	worker "github.com/eth2030/eth2030/core/pq8288"
	leanpq "leanvm.org/go"
)

func realXMSSOwnershipRunner(t *testing.T) *worker.Runner {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "pq8288-worker")
	build := exec.Command("go", "build", "-tags", "leanvm", "-o", binary, "./cmd/pq8288-worker")
	build.Dir = ".."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real worker: %v: %s", err, output)
	}
	raw, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	runner, err := worker.NewRunner(binary, hex.EncodeToString(digest[:]), 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runner.Close)
	return runner
}

func TestRealXMSSOwnershipWorkerAcceptsNonzeroLeafAndRejectsCorruption(t *testing.T) {
	runner := realXMSSOwnershipRunner(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := runner.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	key, err := leanpq.GenerateXmssSecretKey()
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	public, err := key.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	message := [32]byte{0x93}
	// One message is signed at one unused leaf. Exit ownership must not force
	// reuse of the registration leaf zero.
	signature, err := key.Sign(message, 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := leanpq.XmssVerify(public, message, signature); err != nil {
		t.Fatal(err)
	}
	if err := runner.VerifyXMSS(ctx, public, message, signature[:]); err != nil {
		t.Fatal(err)
	}
	wrongKey, wrongMessage, wrongSignature := public, message, signature
	wrongKey[0] ^= 1
	wrongMessage[0] ^= 1
	wrongSignature[len(wrongSignature)-1] ^= 1
	for _, test := range []struct {
		name         string
		key, message [32]byte
		signature    []byte
	}{
		{"different key", wrongKey, message, signature[:]},
		{"different message", public, wrongMessage, signature[:]},
		{"corrupt signature", public, message, wrongSignature[:]},
		{"short signature", public, message, signature[:2403]},
		{"long signature", public, message, append(signature[:], 0)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := runner.VerifyXMSS(ctx, test.key, test.message, test.signature); !errors.Is(err, worker.ErrRejected) {
				t.Fatal("expected completed cryptographic rejection", err)
			}
		})
	}
	runner.Close()
	if err := runner.VerifyXMSS(ctx, public, message, signature[:]); !errors.Is(err, worker.ErrUnavailable) {
		t.Fatal("closed worker must remain a local failure", err)
	}
}
