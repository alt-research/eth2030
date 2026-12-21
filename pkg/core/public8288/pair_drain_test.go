package public8288

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Use a real process and pipes so a late kill or a stale reply is observable.
func TestPairVerifierProcess(t *testing.T) {
	if os.Getenv("P3_DRAIN_CHILD") != "1" {
		return
	}
	for {
		var header [9]byte
		if _, err := io.ReadFull(os.Stdin, header[:]); err != nil {
			os.Exit(0)
		}
		var flag [1]byte
		if _, err := io.ReadFull(os.Stdin, flag[:]); err != nil {
			os.Exit(1)
		}
		if flag[0] == 3 {
			time.Sleep(5 * time.Second)
		}
		os.Stdout.Write([]byte{0, 0, 0, 1, flag[0]})
	}
}

type cancelReader struct {
	io.ReadCloser
	cancel func()
}

func (r *cancelReader) Read(p []byte) (int, error) {
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
	return r.ReadCloser.Read(p)
}

func TestPairVerifierDrain(t *testing.T) {
	for _, tc := range []struct {
		name             string
		status           byte
		cause, errorWant error
		keep             bool
	}{
		{"drained", 0, ErrPairPreempted, context.Canceled, true},
		{"rejected", 1, ErrPairPreempted, ErrRejected, true},
		{"malformed", 2, ErrPairPreempted, ErrUnavailable, false},
		{"stuck", 3, ErrPairPreempted, context.Canceled, false},
		{"shutdown", 3, context.Canceled, context.Canceled, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestPairVerifierProcess$")
			cmd.Env = append(os.Environ(), "P3_DRAIN_CHILD=1")
			in, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			out, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			w := worker{cmd: cmd, in: in, out: out, gate: make(chan struct{}, 1)}
			defer w.close()
			call := func(ctx context.Context, flag byte) error {
				_, err := w.call(ctx, 'V', nil, []byte{flag})
				return err
			}
			if err := call(context.Background(), 0); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancelCause(WithPairPreparation(context.Background()))
			defer cancel(nil)
			w.out = &cancelReader{out, func() { cancel(tc.cause) }}
			mark := time.Now()
			if err := call(ctx, tc.status); !errors.Is(err, tc.errorWant) || (w.cmd == cmd) != tc.keep || time.Since(mark) > time.Second {
				t.Fatal(err, w.cmd == cmd, time.Since(mark))
			}
			if tc.keep {
				if err := call(context.Background(), 1); !errors.Is(err, ErrRejected) {
					t.Fatal("stale response", err)
				}
				if err := call(context.Background(), 0); err != nil {
					t.Fatal("lost worker", err)
				}
			}
		})
	}
}

// Cancel after the complete request has reached the pinned native verifier.
// The next call must read its own frame from the same process.
func TestLivePairVerifierDrain(t *testing.T) {
	pkg := os.Getenv("P3_DRAIN_PACKAGE")
	if pkg == "" {
		t.Skip("requires the P0 native package")
	}
	v, err := OpenVerifier(pkg, "")
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	_, claims := corpus(t)
	artifact := Artifact{Claims: claims, Proof: fixture(t, "v6.proof")}
	if err := v.Verify(t.Context(), artifact); err != nil {
		t.Fatal(err)
	}
	proc := v.worker.cmd
	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithCancelCause(WithPairPreparation(t.Context()))
		orig := v.worker.out
		v.worker.out = &cancelReader{orig, func() { cancel(ErrPairPreempted) }}
		err := v.Verify(ctx, artifact)
		cancel(nil)
		if err != context.Canceled || v.worker.cmd != proc {
			t.Fatal("lost warm process", i, err)
		}
		v.worker.out = orig
		mark := time.Now()
		if err := v.Verify(t.Context(), artifact); err != nil || v.worker.cmd != proc {
			t.Fatal(i, err)
		}
		t.Logf("next_verify_us=%d", time.Since(mark).Microseconds())
	}
}
