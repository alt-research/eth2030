package public8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func TestLiveTicketOrderAndWitness(t *testing.T) {
	raw, claims := corpus(t)
	ids := fingerprint(raw)
	ids[0], ids[15] = ids[15], ids[0]
	tbl := table{ids: ids}
	wanted := map[[claimSize]byte]bool{[claimSize]byte(claims): true}
	if !bytes.Equal(tbl.bitmap(raw[:recordSize], wanted), []byte{0, 128}) {
		t.Fatal("wrong inventory order")
	}
	raw[recordSize-1] ^= 1
	if tbl.bitmap(raw, wanted) != nil {
		t.Fatal("inherited previous witness")
	}
}

func TestCorruptLiveResponses(t *testing.T) {
	rows, claims := corpus(t)
	for _, tc := range []struct {
		name, op string
		payload  []byte
	}{
		{"miss bitmap", "GET3", append([]byte("MIS3"), make([]byte, 17)...)},
		{"bad prefix", "GET3", make([]byte, 40)},
		{"short receipt", "UPL3", make([]byte, 15)},
		{"missing metrics", "FIN3", make([]byte, 67)},
		{"missing GPU work", "FIN3", make([]byte, 100)},
		{"forged reference", "RPT3", append(be.AppendUint32(make([]byte, 16), 2), make([]byte, 36)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := scripted(t, func(req []byte) []byte {
				if string(req[:4]) != tc.op {
					t.Errorf("unexpected %q", req[:4])
					return nil
				}
				return response(req, 0, 0, tc.payload)
			})
			s.mode = "LIV3"
			switch tc.op {
			case "UPL3":
				s.mode = "PIP3"
			case "FIN3":
				s.mode = "PIP3"
				s.finishing = true
				s.seq = 1
				s.table = &table{ids: fingerprint(rows), tickets: make([]byte, 16)}
			case "RPT3":
				s.lastSeq = 1
				s.seq = 1
				s.verified = []byte("verified")
				s.last = sha256.Sum256(claims)
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			c := Client{cfg: Config{Backend: "metal", Session: "pip3"}, conn: s}
			if _, err := c.selectProof(ctx, claims, rows, &Stats{}, true); !errors.Is(err, errProtocol) || c.conn != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLiveCancellationBindsSequence(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	notified := make(chan bool, 1)
	s := &session{Conn: a, token: [16]byte{42}, seq: 6, cancelCall: func(id [16]byte, seq uint32) { notified <- id == [16]byte{42} && seq == 7 }}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	go func() { _, _ = receive(b, frameLimit); cancel() }()
	if _, _, err := s.call(ctx, "GET3", nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case ok := <-notified:
		if !ok {
			t.Fatal("wrong owner")
		}
	case <-time.After(time.Second):
		t.Fatal("no cancellation")
	}
}

func TestBuilderPreemptsPreparation(t *testing.T) {
	// Simulate a background request holding the connection, then a
	// preparation arriving just as a final selection takes priority.
	started, cancel := context.WithCancel(t.Context())
	c := &Client{cfg: Config{Session: "pip3"}, gate: make(chan struct{}, 1), preparing: &preparation{cancel: cancel}}
	c.gate <- struct{}{}
	done := make(chan error, 1)
	go func() { _, _, err := c.Prove(t.Context(), []byte{1}, nil, nil); done <- err }()
	select {
	case <-started.Done():
	case <-time.After(time.Second):
		t.Fatal("final selection did not cancel background request")
	}
	c.release()
	if err := <-done; !errors.Is(err, ErrRejected) {
		t.Fatal(err)
	}
	if c.finals != 0 {
		t.Fatal("leaked final intent")
	}
	c.finals = 1
	if _, err := c.Prepare(t.Context(), nil); !errors.Is(err, context.Canceled) {
		t.Fatal("admitted competing preparation", err)
	}
}

func TestPipelineWindowReceipt(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	s := &session{Conn: a, mode: "PIP3"}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// One row more than eight full leaves. The ninth request must start
	// a new window and must not be a one-record GPU leaf.
	rows := make([]byte, (8*256+1)*recordSize)
	done := make(chan error, 1)
	go func() {
		var total int
		var word [4]byte
		for i := 1; i <= 9; i++ {
			if _, err := io.ReadFull(b, word[:]); err != nil {
				done <- err
				return
			}
			size := be.Uint32(word[:])
			if (size>>31 != 0) != (i < 8) || size&0x7fffffff > 28+recordSize*256 {
				done <- errProtocol
				return
			}
			req := make([]byte, size&0x7fffffff)
			if _, err := io.ReadFull(b, req); err != nil {
				done <- err
				return
			}
			if len(req) < 28+gpuMin*recordSize || string(req[:4]) != "UPL3" || be.Uint32(req[20:]) != uint32(i) {
				done <- errProtocol
				return
			}
			total += len(req) - 28
			if i >= 8 {
				n := 1
				if i == 8 {
					n = 8
				}
				if err := send(b, blob(nil, response(req, 0, 0, make([]byte, 16*n)))); err != nil {
					done <- err
					return
				}
			}
		}
		if total != len(rows) {
			done <- errProtocol
			return
		}
		done <- nil
	}()
	var stats Stats
	if err := s.upload(ctx, sha256.Sum256(rows), rows, &stats); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if stats.Uploaded != 2049 || len(s.table.tickets) != 9*16 || !s.finishing || s.seq != 9 {
		t.Fatal(stats)
	}
}

func TestSessionHandshakeNoDowngrade(t *testing.T) {
	for _, tc := range []struct {
		mode, echo string
		window     uint32
		ok         bool
	}{
		{"PIP3", "PIP3", 16, true}, {"PIP3", "PIP3", 1, false}, {"PIP3", "LIV3", 16, false},
		{"LIV3", "RSM3", 1, false}, {"LIV3", "LIV3", 1, true}, {"RSM3", "RSM3", 1, true},
	} {
		t.Run(tc.mode+"-"+tc.echo, func(t *testing.T) {
			dir, err := os.MkdirTemp("/tmp", "s3-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			addr := dir + "/relay"
			listener, err := net.Listen("unix", addr)
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan error, 1)
			go func() {
				conn, err := listener.Accept()
				if err != nil {
					done <- err
					return
				}
				defer conn.Close()
				req, err := receive(conn, 124)
				if err != nil || len(req) != 124 || string(req[120:]) != tc.mode {
					done <- errProtocol
					return
				}
				ack := append([]byte("ACK3"), req[4:120]...)
				ack = append(ack, make([]byte, 16)...)
				for _, n := range []uint32{36, 36, 5646, 16, 256, 32, 8192, replyLimit - 32, frameLimit} {
					ack = be.AppendUint32(ack, n)
				}
				ack = append(ack, make([]byte, 16)...)
				ack = append(ack, "CHK3VFY3AGG3PRE3SEL3"...)
				ack = append(be.AppendUint32(ack, tc.window), tc.echo...)
				done <- send(conn, blob(nil, ack))
			}()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			c := Client{cfg: Config{Socket: addr, Backend: "metal"}}
			defer c.disconnect()
			err = c.connect(ctx, tc.mode)
			if (err == nil) != tc.ok || !tc.ok && !errors.Is(err, errProtocol) {
				t.Fatal(tc, err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPublicUnavailableAggregationStatus(t *testing.T) {
	for _, tc := range []struct {
		op            string
		status, trees uint32
		want          bool
	}{
		{"AGG3", 3, 0, true}, {"FIN3", 3, 0, false}, {"AGG3", 2, 0, false}, {"AGG3", 4, 0, false}, {"AGG3", 3, 1, false}, {"AGG3", 8, 0, false},
	} {
		s := scripted(t, func(req []byte) []byte { return response(req, tc.status, tc.trees, nil) })
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_, _, err := s.call(ctx, tc.op, nil)
		cancel()
		if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrAggregateUnavailable) != tc.want {
			t.Fatal(tc, err)
		}
	}
}
