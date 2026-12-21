package dependency8288

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

// One exclusive checkout owns each process's request/response stream. Public
// material only: no key generation, signing seed or leaf history crosses IPC.
type workerSession struct {
	command *exec.Cmd
	input   io.WriteCloser
	output  io.ReadCloser
	stop    sync.Once
}

func (r *Runner) startSession() (*workerSession, error) {
	command := exec.CommandContext(r.ctx, r.binary, "--serve-framed-v1")
	command.Stderr = io.Discard
	command.WaitDelay = 2 * time.Second
	input, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		input.Close()
		return nil, err
	}
	if err = command.Start(); err != nil {
		input.Close()
		output.Close()
		return nil, err
	}
	return &workerSession{command: command, input: input, output: output}, nil
}

func (s *workerSession) close() {
	s.stop.Do(func() {
		// Close pipes too: cancellation must interrupt a blocked write/read.
		_ = s.input.Close()
		_ = s.output.Close()
		_ = s.command.Process.Kill()
		_ = s.command.Wait()
	})
}

func (s *workerSession) exchange(ctx context.Context, raw []byte) ([]byte, error) {
	if len(raw) == 0 || len(raw) > MaxRequestBytes {
		return nil, ErrUnavailable
	}
	stop := context.AfterFunc(ctx, s.close)
	defer stop()
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(raw)))
	if err := writeAll(s.input, header[:]); err != nil {
		return nil, err
	}
	if err := writeAll(s.input, raw); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(s.output, header[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(header[:])
	if length == 0 || length > MaxResponseBytes {
		return nil, errors.New("framed worker response byte budget")
	}
	result := make([]byte, int(length))
	if _, err := io.ReadFull(s.output, result); err != nil {
		return nil, err
	}
	// Once cancellation fires, drain Wait before the session can be returned.
	if !stop() || ctx.Err() != nil {
		s.close()
		return nil, ctx.Err()
	}
	return result, nil
}

func writeAll(writer io.Writer, bytes []byte) error {
	for len(bytes) != 0 {
		n, err := writer.Write(bytes)
		if n < 0 || n > len(bytes) {
			return io.ErrShortWrite
		}
		bytes = bytes[n:]
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func (r *Runner) callPersistent(ctx context.Context, req request, raw []byte) (response, error) {
	var out response
	var session *workerSession
	select {
	case session = <-r.workers:
	case <-ctx.Done():
		return out, fmt.Errorf("%w: %v", ErrUnavailable, ctx.Err())
	}
	healthy := false
	defer func() {
		if session != nil && !healthy {
			session.close()
			session = nil
		}
		r.workers <- session
	}()
	if err := ctx.Err(); err != nil {
		return out, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if session == nil {
		var err error
		session, err = r.startSession()
		if err != nil {
			return out, fmt.Errorf("%w: framed process: %v", ErrUnavailable, err)
		}
	}
	result, err := session.exchange(ctx, raw)
	if err != nil {
		return out, fmt.Errorf("%w: framed exchange: %v", ErrUnavailable, err)
	}
	out, err = r.decodeResponse(req, result)
	if ctx.Err() != nil {
		return out, fmt.Errorf("%w: %v", ErrUnavailable, ctx.Err())
	}
	// Authenticated well-shaped negative crypto verdicts may reuse a process.
	// Malformed JSON, wrong receipts/status or broken framing cannot.
	healthy = err == nil || errors.Is(err, ErrRejected)
	return out, err
}
