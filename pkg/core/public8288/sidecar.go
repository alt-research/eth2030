package public8288

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

const (
	guest      = "8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d"
	formatID   = "4f4375145d0c417832b4ab0711cdc9dfe133ecad18c43b1a98f9cb3bfc9d1765"
	frameLimit = 48 << 20
	replyLimit = 2 << 20
)

var be = binary.BigEndian

// ErrAggregateUnavailable identifies only a validated AGG3 status 3.
// A worker may have retired before the caller's deadline.
var ErrAggregateUnavailable = fmt.Errorf("%w: AGG3 status 3", ErrUnavailable)

// ErrRouteNotStarted is reserved for an initial Unix dial failure. A failed
// reconnect after sending a request cannot establish that no work started.
var ErrRouteNotStarted = fmt.Errorf("%w: initial dial", ErrUnavailable)

// ErrAggregateUnconfirmed indicates an AGG3 transfer with no definitive
// response. Neither immediate reconnect nor paired repair can reuse it.
var ErrAggregateUnconfirmed = fmt.Errorf("%w: no AGG3 confirmation", ErrUnavailable)

var errProtocol = fmt.Errorf("%w: revision 3 response", ErrUnavailable)
var errDisconnected = errors.New("sidecar disconnected")
var errFrameNotSent = fmt.Errorf("%w: no frame body sent", errDisconnected)

func send(w io.Writer, parts ...[]byte) error {
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n != len(p) {
			return io.ErrShortWrite
		}
	}
	return nil
}
func receive(r io.Reader, limit uint32) ([]byte, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return nil, err
	}
	n := be.Uint32(b[:])
	if n == 0 || n > limit {
		return nil, errProtocol
	}
	reply := make([]byte, n)
	_, err := io.ReadFull(r, reply)
	return reply, err
}
func blob(dst, data []byte) []byte {
	return append(be.AppendUint32(dst, uint32(len(data))), data...)
}

type session struct {
	net.Conn
	token [16]byte
	seq   uint32
	// Tickets never survive a connection. The inventory associates exact
	// record IDs with fresh tickets after each reconnect.
	table      *table
	mode       string
	finishing  bool
	last       [32]byte
	lastSeq    uint32
	verified   []byte
	cancelCall func([16]byte, uint32)
}

func (s *session) exchange(ctx context.Context, data []byte) ([]byte, error) {
	return s.transfer(ctx, data, false)
}

func (s *session) transfer(ctx context.Context, data []byte, more bool) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(data) > frameLimit {
		return nil, ErrBounds
	}
	deadline, _ := ctx.Deadline()
	if err := s.SetDeadline(deadline); err != nil {
		return nil, errFrameNotSent
	}
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()
	size := uint32(len(data))
	if more {
		size |= 1 << 31
	}
	// A stale idle socket may fail on the length prefix. No payload
	// could have reached the service, so a reconnect is safe.
	if err := send(s, be.AppendUint32(nil, size)); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %v", errFrameNotSent, err)
	}
	err := send(s, data)
	var b []byte
	if err == nil && !more {
		b, err = receive(s, replyLimit)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil && !errors.Is(err, errProtocol) {
		return nil, fmt.Errorf("%w: %v", errDisconnected, err)
	}
	return b, err
}
func (c *Client) connect(ctx context.Context, mode string) error {
	con, err := (&net.Dialer{}).DialContext(ctx, "unix", c.cfg.Socket)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRouteNotStarted, err)
	}
	s := &session{Conn: con, mode: mode}
	window := uint32(1)
	if mode == "PIP3" {
		window = 16
	}
	if mode != "RSM3" {
		s.cancelCall = c.cancelQueued
	}
	req := be.AppendUint32([]byte("OPN3"), 3)
	req = be.AppendUint32(req, 6)
	for _, x := range []string{guest, formatID} {
		b, _ := hex.DecodeString(x)
		req = append(req, b...)
	}
	req = append(req, c.cfg.Region[:]...)
	req = be.AppendUint64(req, c.cfg.Generation)
	req = be.AppendUint32(req, map[string]uint32{"cpu": 0, "metal": 1, "cuda": 2}[c.cfg.Backend])
	req = append(req, mode...)
	ack, err := s.exchange(ctx, req)
	if err != nil {
		s.Close()
		return err
	}
	var limits []byte
	for _, n := range []uint32{36, 36, 5646, 16, 256, 32, 8192, replyLimit - 32, frameLimit} {
		limits = be.AppendUint32(limits, n)
	}
	if len(ack) != 216 || string(ack[:4]) != "ACK3" || !bytes.Equal(ack[4:120], req[4:120]) ||
		!bytes.Equal(ack[136:172], limits) || string(ack[188:208]) != "CHK3VFY3AGG3PRE3SEL3" || be.Uint32(ack[208:]) != window || string(ack[212:]) != mode {
		s.Close()
		return errProtocol
	}
	copy(s.token[:], ack[120:136])
	c.conn = s
	return nil
}

func (s *session) call(ctx context.Context, op string, body []byte) ([]byte, uint32, error) {
	return s.frame(ctx, op, body, false)
}

func (s *session) frame(ctx context.Context, op string, body []byte, more bool) ([]byte, uint32, error) {
	if t := traceFor(ctx); t != nil {
		start := time.Now()
		defer func() { t.frame(op, s.mode, time.Since(start)) }()
	}
	if s.seq == ^uint32(0) {
		return nil, 0, errFrameNotSent
	}
	deadline, _ := ctx.Deadline()
	ms := time.Until(deadline).Milliseconds()
	if ms < 1 {
		return nil, 0, context.DeadlineExceeded
	}
	s.seq++
	req := make([]byte, 0, len(body)+28)
	req = append(req, op...)
	req = append(req, s.token[:]...)
	req = be.AppendUint32(req, s.seq)
	req = be.AppendUint32(req, uint32(min(ms, 240000)))
	if t := traceFor(ctx); op == "PRE3" && t != nil && t.prep != nil {
		t.prep.inPRE3.Store(true)
		defer t.prep.inPRE3.Store(false)
	}
	reply, err := s.transfer(ctx, append(req, body...), more)
	if err != nil && ctx.Err() != nil && s.cancelCall != nil && op != "CAN3" {
		go s.cancelCall(s.token, s.seq)
	}
	if more {
		return nil, 0, err
	}
	if err != nil {
		return nil, 0, err
	}
	if len(reply) < 32 || string(reply[:4]) != "RES3" || !bytes.Equal(reply[4:24], req[4:24]) {
		return nil, 0, errProtocol
	}
	status, trees := be.Uint32(reply[24:]), be.Uint32(reply[28:])
	if status != 0 {
		if len(reply) != 32 || trees != 0 || status > 7 {
			return nil, 0, errProtocol
		}
		// The remote service has no authority to invalidate a local input.
		if status == 6 {
			return nil, 0, errDisconnected
		}
		if status == 3 && op == "AGG3" {
			return nil, 0, ErrAggregateUnavailable
		}
		return nil, 0, fmt.Errorf("%w: %s status %d", ErrUnavailable, op, status)
	}
	return reply[32:], trees, nil
}

// CAN3 uses a separate connection because a live request owns its reply stream.
// The coordinator scopes cancellation to the certificate, profile, token and sequence.
func (c *Client) cancelQueued(token [16]byte, seq uint32) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ctrl := Client{cfg: c.cfg}
	if ctrl.connect(ctx, "RSM3") != nil {
		return
	}
	defer ctrl.disconnect()
	_, _, _ = ctrl.conn.call(ctx, "CAN3", be.AppendUint32(token[:], seq))
}

func (c *Client) disconnect() {
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

// One repair attempt after a transport loss, within the caller's original
// deadline. Explicit rejection, bad framing and capacity are never retried.
func (c *Client) remote(ctx context.Context, do func(*session) error) error {
	return c.route(ctx, false, do)
}
func (c *Client) route(ctx context.Context, upload bool, do func(*session) error) error {
	var err error
	if !upload && c.conn != nil && c.conn.finishing {
		c.disconnect()
	}
	for attempt := range 2 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if c.conn == nil {
			mode := "RSM3"
			if c.cfg.Session != "" {
				mode = "LIV3"
			}
			if attempt == 0 && upload && c.cfg.Session == "pip3" {
				mode = "PIP3"
			}
			start := time.Now()
			err = c.connect(ctx, mode)
			if t := traceFor(ctx); t != nil {
				t.opens++
				t.connect += time.Since(start)
				t.mode = mode
			}
		}
		if c.conn != nil {
			err = do(c.conn)
		}
		if err == nil {
			return nil
		}
		// A disconnected request may already have consumed GPU time.
		// Never authorize a third submission from a reconnect failure.
		if attempt != 0 && (errors.Is(err, ErrRouteNotStarted) || errors.Is(err, ErrAggregateUnavailable)) {
			err = fmt.Errorf("%w: reconnect: %v", ErrUnavailable, err)
		}
		c.disconnect()
		if !errors.Is(err, errDisconnected) {
			break
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("%w: %w", ErrUnavailable, err)
}
