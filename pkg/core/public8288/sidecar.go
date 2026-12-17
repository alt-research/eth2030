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
var errProtocol = fmt.Errorf("%w: revision 3 response", ErrUnavailable)
var errDisconnected = errors.New("sidecar disconnected")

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
	table *table
}

func (s *session) exchange(ctx context.Context, data []byte) ([]byte, error) {
	if len(data) > frameLimit {
		return nil, ErrBounds
	}
	deadline, _ := ctx.Deadline()
	if err := s.SetDeadline(deadline); err != nil {
		return nil, errDisconnected
	}
	stop := context.AfterFunc(ctx, func() { s.Close() })
	defer stop()
	err := send(s, be.AppendUint32(nil, uint32(len(data))), data)
	var b []byte
	if err == nil {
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
func (c *Client) connect(ctx context.Context) error {
	con, err := (&net.Dialer{}).DialContext(ctx, "unix", c.cfg.Socket)
	if err != nil {
		return fmt.Errorf("%w: dial: %v", ErrUnavailable, err)
	}
	s := &session{Conn: con}
	req := be.AppendUint32([]byte("OPN3"), 3)
	req = be.AppendUint32(req, 6)
	for _, x := range []string{guest, formatID} {
		b, _ := hex.DecodeString(x)
		req = append(req, b...)
	}
	req = append(req, c.cfg.Region[:]...)
	req = be.AppendUint64(req, c.cfg.Generation)
	req = be.AppendUint32(req, map[string]uint32{"cpu": 0, "metal": 1, "cuda": 2}[c.cfg.Backend])
	req = append(req, "RSM3"...)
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
		!bytes.Equal(ack[136:172], limits) || string(ack[188:]) != "CHK3VFY3AGG3PRE3SEL3\x00\x00\x00\x01RSM3" {
		s.Close()
		return errProtocol
	}
	copy(s.token[:], ack[120:136])
	c.conn = s
	return nil
}

func (s *session) call(ctx context.Context, op string, body []byte) ([]byte, uint32, error) {
	if s.seq == ^uint32(0) {
		return nil, 0, errDisconnected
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
	reply, err := s.exchange(ctx, append(req, body...))
	if err != nil {
		return nil, 0, err
	}
	if len(reply) < 32 || string(reply[:4]) != "RES3" || !bytes.Equal(reply[4:24], req[4:24]) {
		return nil, 0, errProtocol
	}
	status, trees := be.Uint32(reply[24:]), be.Uint32(reply[28:])
	if status != 0 {
		if len(reply) != 32 || trees != 0 || status > 6 {
			return nil, 0, errProtocol
		}
		// The remote service has no authority to invalidate a local input.
		if status == 6 {
			return nil, 0, errDisconnected
		}
		return nil, 0, fmt.Errorf("%w: %s status %d", ErrUnavailable, op, status)
	}
	return reply[32:], trees, nil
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
	var err error
	for range 2 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if c.conn == nil {
			err = c.connect(ctx)
		}
		if c.conn != nil {
			err = do(c.conn)
		}
		if err == nil {
			return nil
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
