package public8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/eth2030/eth2030/research/public8288/fixtures"
)

func TestFinalWaitsOnlyForSignedSnapshot(t *testing.T) {
	raw, _ := corpus(t)
	raw = raw[:gpuMin*recordSize]
	for _, tc := range []struct {
		name              string
		change, recursive bool
		want              string
	}{
		{"same", false, false, "joined"}, {"changed witness", true, false, "preempt"}, {"recursive", false, true, "preempt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prep, cancel := context.WithCancel(t.Context())
			defer cancel()
			p := &preparation{id: sha256.Sum256(raw), cancel: cancel, done: make(chan struct{})}
			c := &Client{preparing: p}
			copyRaw := append([]byte{}, raw...)
			if tc.change {
				copyRaw[len(raw)-1] ^= 1
			}
			close(p.done)
			if got := c.beginFinal(t.Context(), copyRaw, !tc.recursive); got != tc.want || (prep.Err() != nil) != (tc.want == "preempt") {
				t.Fatal(got, prep.Err())
			}
		})
	}
}

func TestFinalWaitBudgetAndCancellation(t *testing.T) {
	raw, _ := corpus(t)
	prep, stop := context.WithCancel(t.Context())
	defer stop()
	p := &preparation{id: sha256.Sum256(raw), cancel: stop, done: make(chan struct{})}
	c := &Client{preparing: p}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := c.beginFinal(ctx, raw, true); got != "canceled" || prep.Err() != nil {
		t.Fatal(got)
	}
	short, end := context.WithTimeout(t.Context(), 240*time.Millisecond)
	defer end()
	if got := c.beginFinal(short, raw, true); got != "timeout" || short.Err() != nil || prep.Err() == nil {
		t.Fatal(got, short.Err(), prep.Err())
	}
}

func TestPreparedSelectionTelemetry(t *testing.T) {
	raw, claims := corpus(t)
	for _, tc := range []struct {
		name     string
		limit    int
		mode, op string
	}{
		{"exact", len(claims), "LIV3", "SEL3"}, {"subset", claimSize, "PIP3", "FIN3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := scripted(t, func(req []byte) []byte {
				if string(req[:4]) != tc.op {
					t.Errorf("operation %s", req[:4])
					return nil
				}
				b := be.AppendUint32(make([]byte, 16), 1)
				b = append(b, 0, 0, 0, 0, 42)
				if tc.op == "FIN3" {
					b = append(be.AppendUint32(nil, 1), append(make([]byte, 64), b...)...)
				}
				return response(req, 0, 0, b)
			})
			s.mode = tc.mode
			s.seq = 1
			s.finishing = tc.mode == "PIP3"
			s.table = &table{id: sha256.Sum256(raw), ids: fingerprint(raw), tickets: make([]byte, 16), prepared: true}
			c := Client{cfg: Config{Backend: "cuda", Session: "pip3"}, conn: s}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			tr := new(selectionTrace)
			var stats Stats
			if _, err := c.selectProof(context.WithValue(ctx, traceKey{}, tr), claims[:tc.limit], raw, &stats, true); err != nil {
				t.Fatal(err)
			}
			if tr.prepared != tc.name || tr.operations != tc.op || tr.mode != tc.mode || !stats.RemoteHit || stats.Trees != map[bool]int{true: 1}[tc.op == "FIN3"] {
				t.Fatal(tr, stats)
			}
		})
	}
}

func TestVerifierReadinessVector(t *testing.T) {
	_, want := corpus(t)
	claims, proof, err := fixtures.V6()
	if err != nil || !bytes.Equal(claims, want) || !bytes.Equal(proof, fixture(t, "v6.proof")) {
		t.Fatal("readiness vector does not match the P0 corpus", err)
	}
}

func TestSelectionReconnectAfterExpiredPreparation(t *testing.T) {
	raw, claims := corpus(t)
	for _, tc := range []struct {
		allow bool
		mode  string
	}{{true, "PIP3"}, {false, "LIV3"}} {
		// A missing socket makes the first handshake choice observable
		// without serving a live prover.
		c := Client{cfg: Config{Session: "pip3", Backend: "cuda", Socket: t.TempDir() + "/missing"}}
		tr := new(selectionTrace)
		ctx := context.WithValue(t.Context(), traceKey{}, tr)
		if _, err := c.selectProof(ctx, claims, raw, new(Stats), tc.allow); err == nil || tr.opens != 1 || tr.mode != tc.mode {
			t.Fatal(tr, err)
		}
	}
}

func TestExpiredPreparationRestoresInventory(t *testing.T) {
	raw, claims := corpus(t)
	for _, miss := range []bool{false, true} {
		s := scripted(t, func(req []byte) []byte {
			body := be.AppendUint32(make([]byte, 16), 1)
			body = append(body, 0, 0, 0, 0, 42)
			switch string(req[:4]) {
			case "GET3":
				if miss {
					return response(req, 0, 0, append([]byte("MIS3"), make([]byte, 18)...))
				}
				return response(req, 0, 0, append(append([]byte("OKS3"), make([]byte, 16)...), body...))
			case "PRE3":
				if !bytes.Equal(req[28:], raw) {
					t.Error("wrong inventory repair input")
				}
				return response(req, 0, 1, make([]byte, 16))
			case "SEL3":
				return response(req, 0, 0, body)
			}
			t.Errorf("unexpected op %s", req[:4])
			return nil
		})
		s.mode = "LIV3"
		c := Client{cfg: Config{Session: "pip3", Backend: "cuda"}, conn: s}
		tr := new(selectionTrace)
		ctx, cancel := context.WithTimeout(context.WithValue(t.Context(), traceKey{}, tr), time.Second)
		var st Stats
		b, err := c.selectProof(ctx, claims, raw, &st, false)
		cancel()
		if err != nil || !bytes.Equal(b, []byte{42}) || !st.RemoteHit || tr.prepared != "none" {
			t.Fatal(err, st, tr)
		}
		if miss && (tr.operations != "GET3,PRE3,SEL3" || st.Uploaded != 16 || st.Restored != 0) ||
			!miss && (tr.operations != "GET3" || st.Uploaded != 0 || st.Restored != 16) {
			t.Fatal(st, tr)
		}
	}
}

func TestInterruptedInventorySurvivesOtherWaiter(t *testing.T) {
	raw, claims := corpus(t)
	c := Client{cfg: Config{Session: "pip3", Backend: "cuda", Socket: t.TempDir() + "/missing"}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.prepare(ctx, raw, new(Stats)); err != context.Canceled {
		t.Fatal(err)
	}
	changed := bytes.Clone(raw)
	changed[len(changed)-1] ^= 1
	for _, tc := range []struct {
		input   []byte
		prepare bool
		want    string
	}{
		{raw, false, "LIV3"}, // request that did not observe the timeout
		{raw, true, "LIV3"},  // retry also queries inventory
		{changed, false, "PIP3"},
		{changed, true, "PIP3"},
		{raw, false, "PIP3"}, // previous hint was replaced
	} {
		tr := new(selectionTrace)
		retry := context.WithValue(t.Context(), traceKey{}, tr)
		var err error
		if tc.prepare {
			err = c.prepare(retry, tc.input, new(Stats))
		} else {
			_, err = c.selectProof(retry, claims, tc.input, new(Stats), true)
		}
		if err == nil || tr.opens != 1 || tr.mode != tc.want {
			t.Fatal(tr, err)
		}
	}
}
