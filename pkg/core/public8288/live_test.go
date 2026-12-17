package public8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"net"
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
			if _, err := c.selectProof(ctx, claims, rows, &Stats{}); !errors.Is(err, errProtocol) || c.conn != nil {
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
