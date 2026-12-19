package public8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"testing/synctest"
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

func TestExactPublicationWindow(t *testing.T) {
	raw, _ := corpus(t)
	for _, tc := range []struct {
		name, decision                string
		active                        bool
		publish, cancel, budget, want time.Duration
	}{
		{"active leaf finishes late", "joined_late", true, 550, 0, 4000, 550},
		{"no dispatch", "timeout", false, 550, 0, 4000, 400},
		{"never finishes", "timeout", true, 0, 0, 4000, 650},
		{"deadline reserve", "timeout", true, 550, 0, 1800, 450},
		{"cancel during late join", "canceled", true, 0, 490, 4000, 490},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, stop := context.WithTimeout(t.Context(), tc.budget*time.Millisecond)
				defer stop()
				prep, cancel := context.WithCancel(t.Context())
				defer cancel()
				p := &preparation{id: sha256.Sum256(raw), done: make(chan struct{}), cancel: cancel}
				p.inPRE3.Store(tc.active)
				if tc.publish != 0 {
					time.AfterFunc(tc.publish*time.Millisecond, func() { close(p.done) })
				}
				if tc.cancel != 0 {
					time.AfterFunc(tc.cancel*time.Millisecond, stop)
				}
				start := time.Now()
				got := (&Client{preparing: p}).beginFinal(ctx, raw, true)
				if got != tc.decision || time.Since(start) != tc.want*time.Millisecond || (prep.Err() != nil) != (got == "timeout") {
					t.Fatal(got, time.Since(start), prep.Err())
				}
			})
		})
	}
}

func TestInterruptedLeafPublicationProbe(t *testing.T) {
	raw, claims := corpus(t)
	for _, tc := range []struct {
		name, ops             string
		hit, malformed, other bool
		limit                 time.Duration
	}{
		{"published after miss", "GET3,GET3", true, false, false, time.Second},
		{"unpublished", "GET3,GET3,PRE3,SEL3", false, false, false, time.Second},
		{"invalid inventory", "GET3", false, true, false, time.Second},
		{"different witness", "GET3,PRE3,SEL3", false, false, true, time.Second},
		{"preserve deadline", "GET3,PRE3,SEL3", false, false, false, 200 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probes := 0
			s := scripted(t, func(req []byte) []byte {
				body := append(be.AppendUint32(make([]byte, 16), 1), 0, 0, 0, 0, 42)
				switch string(req[:4]) {
				case "GET3":
					probes++
					if tc.malformed {
						return response(req, 0, 0, append([]byte("MIS3"), make([]byte, 17)...))
					}
					if probes == 2 && tc.hit {
						return response(req, 0, 0, append(append([]byte("OKS3"), make([]byte, 16)...), body...))
					}
					return response(req, 0, 0, append([]byte("MIS3"), make([]byte, 18)...))
				case "PRE3":
					if tc.hit || !bytes.Equal(req[28:], raw) {
						t.Error("duplicate or wrong PRE3")
					}
					return response(req, 0, 1, make([]byte, 16))
				case "SEL3":
					return response(req, 0, 0, body)
				}
				t.Errorf("unexpected frame %s", req[:4])
				return nil
			})
			s.mode = "LIV3"
			id := sha256.Sum256(raw)
			if tc.other {
				id[0] ^= 1
			}
			c := Client{cfg: Config{Session: "pip3", Backend: "cuda"}, conn: s, lastPreparation: &id, pendingLeaf: &id}
			trace := new(selectionTrace)
			ctx, stop := context.WithTimeout(context.WithValue(t.Context(), traceKey{}, trace), tc.limit)
			defer stop()
			var stats Stats
			_, err := c.selectProof(ctx, claims, raw, &stats, false)
			if trace.operations != tc.ops || tc.malformed != (err != nil) || tc.malformed && !errors.Is(err, errProtocol) {
				t.Fatal(trace.operations, err)
			}
			if tc.hit && (stats.Restored != 16 || stats.Uploaded != 0) {
				t.Fatal(stats)
			}
		})
	}
}

func TestLostPRE3ReplyDoesNotRepeatLeaf(t *testing.T) {
	raw, _ := corpus(t)
	id := sha256.Sum256(raw)
	c := Client{cfg: Config{Session: "liv3", Backend: "cuda"}}
	ctx, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	s := scripted(t, func(req []byte) []byte {
		if string(req[:4]) != "PRE3" || !bytes.Equal(raw, req[28:]) {
			t.Error("wrong dispatch")
		}
		return nil // the server accepted the entire input but lost its reply
	})
	if err := c.restore(ctx, s, id, raw, new(Stats), make([]byte, 18)); !errors.Is(err, errDisconnected) {
		t.Fatal(err)
	}
	if !c.recoverInventory(id) {
		t.Fatal("lost pending identity")
	}
	probes := 0
	s = scripted(t, func(req []byte) []byte {
		if string(req[:4]) != "INV3" {
			t.Error("duplicate PRE3")
			return nil
		}
		probes++
		reply := make([]byte, 18)
		if probes == 2 {
			reply[16], reply[17] = 255, 255
		}
		return response(req, 0, 0, reply)
	})
	var stats Stats
	if err := c.fill(ctx, s, id, raw, &stats); err != nil || stats.Uploaded != 0 || stats.Restored != 16 || c.pendingLeaf != nil {
		t.Fatal(err, stats)
	}
}

func TestInventoryProbeInterruptedTwice(t *testing.T) {
	raw, _ := corpus(t)
	for _, op := range []string{"INV3", "GET3"} {
		for _, fault := range []string{"cancel", "lost second reply", "malformed"} {
			t.Run(op+"/"+fault, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					id := sha256.Sum256(raw)
					c := &Client{cfg: Config{Session: "liv3", Backend: "cuda"}, pendingLeaf: &id}
					ctx, cancel := context.WithTimeout(t.Context(), time.Second)
					defer cancel()
					probes := 0
					s := scripted(t, func(req []byte) []byte {
						probes++
						if probes == 2 {
							return nil
						}
						miss := make([]byte, 18)
						if op == "GET3" {
							miss = append([]byte("MIS3"), miss...)
						}
						if fault == "malformed" {
							miss = miss[:len(miss)-1]
						}
						return response(req, 0, 0, miss)
					})
					if fault == "cancel" {
						time.AfterFunc(20*time.Millisecond, cancel)
					}
					_, _, err := c.inventoryCall(ctx, s, id, 16, op, nil)
					if fault == "cancel" && !errors.Is(err, context.Canceled) ||
						fault == "lost second reply" && !errors.Is(err, errDisconnected) {
						t.Fatal(err)
					}
					if !c.recoverInventory(id) {
						t.Fatal("incomplete inventory consumed PRE3 recovery")
					}
					count := 0
					next := scripted(t, func(req []byte) []byte {
						count++
						if string(req[:4]) != "INV3" || count > 2 {
							t.Error("unexpected duplicate upload")
							return nil
						}
						inv := make([]byte, 18)
						if count == 2 {
							inv[16], inv[17] = 255, 255
						}
						return response(req, 0, 0, inv)
					})
					retry, stop := context.WithTimeout(t.Context(), time.Second)
					defer stop()
					var stats Stats
					if err := c.fill(retry, next, id, raw, &stats); err != nil || stats.Uploaded != 0 || stats.Restored != 16 || c.pendingLeaf != nil {
						t.Fatal(err, stats)
					}
				})
			})
		}
	}
}
