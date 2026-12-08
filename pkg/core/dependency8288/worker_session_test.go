package dependency8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
)

// Child transport double only. It cannot establish native cryptographic
// authority; the separate dependency8288_native suite uses the real SDK worker.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--serve-framed-v1" {
		framedTransportDouble()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func framedTransportDouble() {
	log := func(event string) {
		file, err := os.OpenFile(os.Getenv("ETH2030_TEST_FRAME_LOG"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
		if err == nil {
			_, _ = fmt.Fprintf(file, "%s %d\n", event, os.Getpid())
			_ = file.Close()
		}
	}
	log("START")
	for {
		var header [4]byte
		if _, err := io.ReadFull(os.Stdin, header[:]); err != nil {
			return
		}
		length := binary.BigEndian.Uint32(header[:])
		if length == 0 || length > MaxRequestBytes {
			return
		}
		raw := make([]byte, int(length))
		if _, err := io.ReadFull(os.Stdin, raw); err != nil {
			return
		}
		var req request
		if json.Unmarshal(raw, &req) != nil {
			return
		}
		var control byte
		if len(req.Proof) != 0 {
			control = req.Proof[0]
		}
		out := response{Version: ProtocolVersion, LeanVMRevision: LeanVMRevision, ProofProtocol: ProofProtocol, Profile: Profile, VerifyingKey: [32]byte(types.HexToHash(VerificationKeyHex)), Status: "valid"}
		if req.Action == "ready" {
			out.Status = "ready"
		}
		switch control {
		case 1:
			out.Status = "invalid"
		case 3:
			binary.BigEndian.PutUint32(header[:], MaxResponseBytes+1)
			_, _ = os.Stdout.Write(header[:])
			return
		case 4:
			_, _ = os.Stdout.Write([]byte{0, 0})
			return
		case 5:
			_, _ = os.Stdout.Write([]byte{0, 0, 0, 8, '{', '}'})
			return
		case 6:
			log("BLOCK")
			time.Sleep(10 * time.Minute) // The parent must kill and Wait, not reuse.
			return
		case 7:
			out.Profile = "wrong-profile"
		case 9:
			return
		case 10:
			out.Proof = make([]byte, MaxProofBytes+1)
		case 11:
			out.Status = "invalid"
			out.Proof = []byte{1}
		}
		raw, _ = json.Marshal(out)
		if control == 2 {
			raw = []byte("{invalid-json}")
		}
		if control == 8 {
			raw = append(raw, []byte(" {}")...)
		}
		binary.BigEndian.PutUint32(header[:], uint32(len(raw)))
		if writeAll(os.Stdout, header[:]) != nil || writeAll(os.Stdout, raw) != nil {
			return
		}
	}
}

func testPersistentRunner(t *testing.T, jobs int) (*Runner, string) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "workers.log")
	t.Setenv("ETH2030_TEST_FRAME_LOG", log)
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	runner, err := NewPersistentRunner(path, hex.EncodeToString(digest[:]), [32]byte(types.HexToHash(VerificationKeyHex)), jobs)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runner.Close)
	return runner, log
}
func testFrameRequest(control byte) request {
	return request{Version: ProtocolVersion, Action: "verify", Proof: []byte{control}, Claims: []Claim{{Key: [32]byte{1}, Message: [32]byte{2}}}}
}
func workerStarts(t *testing.T, path string) int {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(raw), "START ")
}
func waitBlocked(t *testing.T, path string) {
	t.Helper()
	end := time.Now().Add(5 * time.Second)
	for time.Now().Before(end) {
		if raw, _ := os.ReadFile(path); bytes.Contains(raw, []byte("BLOCK ")) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("child did not receive the blocking request")
}

func TestPersistentWorkerWarmsAndReusesBoundedPrivateChildren(t *testing.T) {
	runner, log := testPersistentRunner(t, 2)
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	if workerStarts(t, log) != 2 {
		t.Fatal("readiness did not warm every configured session")
	}
	for range 5 {
		if err := runner.Ready(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if workerStarts(t, log) != 2 {
		t.Fatal("stable requests started new worker processes")
	}
	runner.Close()
	if _, err := os.Stat(runner.directory); !os.IsNotExist(err) {
		t.Fatal("private executable copy not removed", err)
	}
	if err := runner.Ready(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("closed worker reused", err)
	}
}

func TestPersistentWorkerKeepsAuthenticatedNegativeButRetiresBrokenReplies(t *testing.T) {
	for _, control := range []byte{1, 2, 3, 4, 5, 7, 8, 9, 10, 11} {
		t.Run(strconv.Itoa(int(control)), func(t *testing.T) {
			runner, log := testPersistentRunner(t, 1)
			if err := runner.Ready(t.Context()); err != nil {
				t.Fatal(err)
			}
			_, err := runner.call(t.Context(), testFrameRequest(control))
			if control == 1 {
				if !errors.Is(err, ErrRejected) {
					t.Fatal("well-shaped negative lost crypto classification", err)
				}
			} else if !errors.Is(err, ErrUnavailable) {
				t.Fatal("broken response granted authority", err)
			}
			if err := runner.Ready(t.Context()); err != nil {
				t.Fatal(err)
			}
			want := 2
			if control == 1 {
				want = 1
			}
			if workerStarts(t, log) != want {
				t.Fatal("incorrect broken/negative session reuse", control)
			}
		})
	}
}

func TestPersistentWorkerCancellationDrainsBeforeReplacementAndKeepsAdmissionBound(t *testing.T) {
	runner, log := testPersistentRunner(t, 1)
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	session := <-runner.workers
	runner.workers <- session
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 1)
	go func() { _, err := runner.call(ctx, testFrameRequest(6)); finished <- err }()
	waitBlocked(t, log)
	if err := runner.Ready(t.Context()); !errors.Is(err, ErrBusy) {
		t.Fatal("exceeded bounded admission", err)
	}
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, ErrUnavailable) {
			t.Fatal("cancellation became crypto verdict", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("canceled child was not drained")
	}
	if session.command.ProcessState == nil {
		t.Fatal("replacement admitted before old process Wait")
	}
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	if workerStarts(t, log) != 2 {
		t.Fatal("replacement process not created")
	}
}

func TestPersistentWorkerCloseDrainsActiveJobAndIsConcurrentIdempotent(t *testing.T) {
	runner, log := testPersistentRunner(t, 1)
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { _, err := runner.call(t.Context(), testFrameRequest(6)); finished <- err }()
	waitBlocked(t, log)
	var callers sync.WaitGroup
	for range 2 {
		callers.Go(runner.Close)
	}
	done := make(chan struct{})
	go func() { callers.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent Close did not drain")
	}
	if err := <-finished; !errors.Is(err, ErrUnavailable) {
		t.Fatal("close became crypto verdict", err)
	}
	if len(runner.slots) != 0 {
		t.Fatal("shutdown leaked job admission")
	}
}

type partialFrameWriter struct {
	bytes.Buffer
	zero, invalid bool
}

func (w *partialFrameWriter) Write(p []byte) (int, error) {
	if w.zero {
		return 0, nil
	}
	if w.invalid {
		return len(p) + 1, nil
	}
	return w.Buffer.Write(p[:1])
}
func TestWorkerFrameWritesHandleShortAndInvalidWriters(t *testing.T) {
	writer := &partialFrameWriter{}
	if err := writeAll(writer, []byte("abc")); err != nil || writer.String() != "abc" {
		t.Fatal(err, writer.String())
	}
	for _, writer := range []*partialFrameWriter{{zero: true}, {invalid: true}} {
		if err := writeAll(writer, []byte("abc")); !errors.Is(err, io.ErrShortWrite) {
			t.Fatal(err)
		}
	}
}
