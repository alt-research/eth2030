package public8288

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

//go:embed native.py
var workerScript string

// The library is never obtained from the prover. Hash the same bytes we unpack.
const packageSHA = "6d209d304bdfab95077ae9b1c426df9b25fea86bb1f37159f6491e391b8cd943"

func extract(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 32<<20))
	if err != nil {
		return "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != packageSHA {
		return "", errors.New("unexpected Ethereum.LeanPq package")
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return "", err
	}
	name := map[string]string{
		"darwin/arm64": "osx/native/liblean_pq_native.dylib",
		"darwin/amd64": "osx/native/liblean_pq_native.dylib",
		"linux/amd64":  "linux-x64/native/liblean_pq_native.so",
		"linux/arm64":  "linux-arm64/native/liblean_pq_native.so",
	}[runtime.GOOS+"/"+runtime.GOARCH]
	if name == "" {
		return "", errors.New("unsupported native platform")
	}
	src, err := z.Open("runtimes/" + name)
	if err != nil {
		return "", err
	}
	defer src.Close()
	lib, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "public8288-v6-")
	if err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(name))
	if err = os.WriteFile(dst, lib, 0600); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dst, nil
}

// Keep proving and verification in separate processes. Only a displaced
// pair may drain a single in-flight verification before surrendering its gate.
const pairDrainGrace = 80 * time.Millisecond

// The returned function synchronizes with a possible kill. It reports true
// only if no callback can still kill this process after the next call starts.
func interruptWorker(ctx context.Context, op byte, proc *os.Process) func() bool {
	if op != 'V' || PairJob(ctx) == 0 {
		return context.AfterFunc(ctx, func() { proc.Kill() })
	}
	drained, finished := make(chan struct{}), make(chan bool, 1)
	stop := context.AfterFunc(ctx, func() {
		if context.Cause(ctx) == ErrPairPreempted {
			timer := time.NewTimer(pairDrainGrace)
			defer timer.Stop()
			select {
			case <-drained:
				finished <- true
				return
			case <-timer.C:
			}
		}
		proc.Kill()
		finished <- false
	})
	return func() bool {
		close(drained)
		return stop() || <-finished
	}
}

type worker struct {
	python, lib string
	gate        chan struct{}
	cmd         *exec.Cmd
	in          io.WriteCloser
	out         io.ReadCloser
	closed      bool
}

func (w *worker) start() error {
	cmd := exec.Command(w.python, "-I", "-B", "-u", "-c", workerScript, w.lib)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return err
	}
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		return err
	}
	w.cmd, w.in, w.out = cmd, in, out
	return nil
}

func (w *worker) stop() {
	if w.cmd != nil {
		w.in.Close()
		w.out.Close()
		w.cmd.Process.Kill()
		w.cmd.Wait()
		w.cmd = nil
	}
}
func (w *worker) close() {
	w.gate <- struct{}{}
	w.closed = true
	w.stop()
	<-w.gate
}
func (w *worker) call(ctx context.Context, op byte, claims, data []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case w.gate <- struct{}{}:
	}
	defer func() { <-w.gate }()
	if w.closed {
		return nil, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if w.cmd == nil {
		if err := w.start(); err != nil {
			return nil, fmt.Errorf("%w: worker: %v", ErrUnavailable, err)
		}
	}
	stop := interruptWorker(ctx, op, w.cmd.Process)
	header := binary.BigEndian.AppendUint32([]byte{op}, uint32(len(claims)))
	header = binary.BigEndian.AppendUint32(header, uint32(len(data)))
	var reply []byte
	err := send(w.in, header, claims, data)
	if err == nil {
		reply, err = receive(w.out, maxProof+1)
	}
	if !stop() || ctx.Err() != nil && (op != 'V' || PairJob(ctx) == 0 || context.Cause(ctx) != ErrPairPreempted) {
		w.stop()
		return nil, ctx.Err()
	}
	if err == nil && len(reply) == 1 && reply[0] == 1 {
		return nil, ErrRejected
	}
	if err != nil || len(reply) < 1 || reply[0] != 0 || (op == 'P') != (len(reply) > 1) {
		w.stop()
		return nil, fmt.Errorf("%w: local worker response", ErrUnavailable)
	}
	// A valid drained response preserves frame alignment, never a verdict.
	// Report malformed frames and explicit rejections above, even on preemption.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return reply[1:], nil
}
