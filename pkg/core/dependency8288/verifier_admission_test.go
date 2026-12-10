package dependency8288

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

// The existing executable transport double controls process lifetime, not crypto.
// Genuine SDK verification is exercised separately by the native campaign.
func blockedVerifier(t *testing.T) (*Runner, string, context.CancelFunc, <-chan error) {
	t.Helper()
	runner, log := testPersistentRunner(t, 1)
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		_, err := runner.call(ctx, testFrameRequest(6))
		finished <- err
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("blocking verifier did not drain")
		}
	})
	waitBlocked(t, log)
	return runner, log, cancel, finished
}

func TestVerifierContentionWaitsForLocalSlot(t *testing.T) {
	for _, action := range []string{"verify", "verify_header", "verify_direct", "verify_xmss"} {
		t.Run(action, func(t *testing.T) {
			runner, _, cancel, first := blockedVerifier(t)
			ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
			defer stop()
			second := make(chan error, 1)
			go func() {
				var err error
				switch action {
				case "verify":
					err = runner.Verify(ctx, []byte{0}, []Claim{{Key: [32]byte{1}, Message: [32]byte{2}}})
				case "verify_header":
					err = runner.VerifyHeader(ctx, []byte{0}, types.Hash{1})
				case "verify_direct":
					err = runner.VerifyDirect(ctx, Claim{Key: [32]byte{1}}, make([]byte, 7740))
				case "verify_xmss":
					err = runner.VerifyXMSS(ctx, [32]byte{1}, [32]byte{2}, make([]byte, XMSSSignatureBytes))
				}
				second <- err
			}()
			select {
			case err := <-second:
				t.Fatal("transient contention returned instead of waiting for local verification", err)
			case <-time.After(50 * time.Millisecond):
			}
			cancel()
			if err := <-first; !errors.Is(err, ErrUnavailable) {
				t.Fatal("cancellation became a cryptographic verdict", err)
			}
			select {
			case err := <-second:
				if err != nil {
					t.Fatal("queued verification did not use the released slot", err)
				}
			case <-ctx.Done():
				t.Fatal("queued verification did not complete", ctx.Err())
			}
			if _, err := runner.call(t.Context(), testFrameRequest(1)); !errors.Is(err, ErrRejected) {
				t.Fatal("waiting changed the original negative verification result", err)
			}
		})
	}
}

func TestVerifierQueuedDeadlineDoesNotStartAnotherProcess(t *testing.T) {
	runner, log, _, _ := blockedVerifier(t)
	starts := workerStarts(t, log)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	err := runner.VerifyHeader(ctx, []byte{0}, types.Hash{1})
	if !errors.Is(err, ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrBusy) || errors.Is(err, ErrRejected) {
		t.Fatal("queued deadline did not retain availability/cancellation classification", err)
	}
	if workerStarts(t, log) != starts || len(runner.slots) != 1 {
		t.Fatal("expired waiting verification spawned work or consumed another slot")
	}
}
