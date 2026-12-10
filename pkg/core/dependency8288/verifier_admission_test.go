package dependency8288

import (
	"context"
	"errors"
	"os"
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

func waitVerificationQueue(t *testing.T, runner *Runner, count int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(runner.verificationWaiters) != count {
		if time.Now().After(deadline) {
			t.Fatalf("waiting verification count: got %d, want %d", len(runner.verificationWaiters), count)
		}
		time.Sleep(time.Millisecond)
	}
}

func verificationResult(t *testing.T, results <-chan error) error {
	t.Helper()
	select {
	case err := <-results:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("verification did not drain")
		return nil
	}
}

func TestVerifierWaitingCapacityAndCancellationRemainBounded(t *testing.T) {
	runner, log, _, _ := blockedVerifier(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	results := make(chan error, maxWaitingVerifications)
	for range maxWaitingVerifications {
		go func() { results <- runner.VerifyHeader(ctx, []byte{0}, types.Hash{1}) }()
	}
	waitVerificationQueue(t, runner, maxWaitingVerifications)
	if err := runner.VerifyHeader(t.Context(), []byte{0}, types.Hash{1}); !errors.Is(err, ErrBusy) || !errors.Is(err, ErrUnavailable) {
		t.Fatal("overflow exceeded the bounded validation queue", err)
	}
	if _, err := runner.call(t.Context(), request{Version: ProtocolVersion, Action: "prove"}); !errors.Is(err, ErrBusy) {
		t.Fatal("local proving acquired another slot or an unbounded queue", err)
	}
	if workerStarts(t, log) != 1 || len(runner.slots) != 1 {
		t.Fatal("waiting validation increased worker concurrency")
	}
	cancel()
	for range maxWaitingVerifications {
		if err := verificationResult(t, results); !errors.Is(err, ErrUnavailable) || !errors.Is(err, context.Canceled) || errors.Is(err, ErrBusy) || errors.Is(err, ErrRejected) {
			t.Fatal("queued cancellation changed classification", err)
		}
	}
	if len(runner.verificationWaiters) != 0 || len(runner.slots) != 1 || workerStarts(t, log) != 1 {
		t.Fatal("canceled queue leaked admission or started native work")
	}
}

func TestVerifierShutdownCancelsAndJoinsWaitingJobs(t *testing.T) {
	runner, log, _, first := blockedVerifier(t)
	results := make(chan error, maxWaitingVerifications)
	for range maxWaitingVerifications {
		go func() { results <- runner.VerifyHeader(t.Context(), []byte{0}, types.Hash{1}) }()
	}
	waitVerificationQueue(t, runner, maxWaitingVerifications)
	closed := make(chan struct{})
	go func() { runner.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not cancel and join the verification backlog")
	}
	for range maxWaitingVerifications {
		if err := verificationResult(t, results); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrBusy) || errors.Is(err, ErrRejected) {
			t.Fatal("shutdown became an overload or cryptographic verdict", err)
		}
	}
	if err := verificationResult(t, first); !errors.Is(err, ErrUnavailable) {
		t.Fatal("active process cancellation changed classification", err)
	}
	if len(runner.verificationWaiters) != 0 || len(runner.slots) != 0 || workerStarts(t, log) != 1 {
		t.Fatal("Close left active/waiting work or started an extra worker")
	}
	if _, err := os.Stat(runner.directory); !os.IsNotExist(err) {
		t.Fatal("Close did not remove its private executable after draining", err)
	}
	if err := runner.VerifyHeader(t.Context(), []byte{0}, types.Hash{1}); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrRejected) {
		t.Fatal("closed verifier admitted work", err)
	}
}

func TestVerifierAlreadyCanceledCallerDoesNotReserveAdmission(t *testing.T) {
	runner, log, _, _ := blockedVerifier(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := runner.VerifyHeader(ctx, []byte{0}, types.Hash{1})
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrBusy) || errors.Is(err, ErrRejected) {
		t.Fatal("pre-canceled validation entered admission", err)
	}
	if len(runner.verificationWaiters) != 0 || len(runner.slots) != 1 || workerStarts(t, log) != 1 {
		t.Fatal("pre-canceled validation reserved resources")
	}
}
