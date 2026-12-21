//go:build public8288_native

package public8288

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/eth2030/eth2030/research/public8288/fixtures"
)

func liveConfig(t *testing.T) Config {
	cfg := Config{Package: os.Getenv("P1_PACKAGE"), Socket: os.Getenv("P1_SOCKET"), Backend: "metal", Generation: 1, Scope: [32]byte{1}}
	for i := range cfg.Region {
		cfg.Region[i] = byte(i)
	}
	if cfg.Package == "" || cfg.Socket == "" {
		t.Fatal("use replay.py with the P0 pins")
	}
	return cfg
}

func openClient(t *testing.T, cfg Config) *Client {
	t.Helper()
	c, e := New(cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := c.Close(); e != nil {
			t.Error(e)
		}
	})
	return c
}
func prove(t *testing.T, c *Client, target, raw []byte, children ...Artifact) ([]byte, Stats) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	proof, stats, err := c.Prove(ctx, target, raw, children)
	if err != nil {
		t.Fatal(err, stats)
	}
	if err = c.local.Verify(ctx, Artifact{target, proof}); err != nil {
		t.Fatal(err)
	}
	t.Logf("claims=%d proof=%d %+v", len(target)/72, len(proof), stats)
	return proof, stats
}
func TestMetal(t *testing.T) {
	cfg := liveConfig(t)
	c := openClient(t, cfg)
	ctx := t.Context()
	raw, claims := corpus(t)
	if e := c.local.Verify(ctx, Artifact{claims, fixture(t, "v7.proof")}); !errors.Is(e, ErrRejected) {
		t.Fatal(e)
	}
	if e := c.local.Verify(ctx, Artifact{claims, fixture(t, "v6.proof")}); e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{1, 4, 8, 15} {
		_, st := prove(t, c, claims[:n*72], raw[:n*recordSize])
		if !st.SmallCPU || c.conn != nil {
			t.Fatal("small batch used metal")
		}
	}
	_, st := prove(t, c, claims[:72], raw[:4*recordSize])
	if !st.SmallCPU {
		t.Fatal(st)
	}
	st, err := c.Prepare(ctx, raw)
	if err != nil || st.Uploaded != 16 || st.Trees == 0 {
		t.Fatal(st, err)
	}
	t.Logf("cold preparation %+v", st)
	full, st := prove(t, c, claims, raw)
	if !bytes.Equal(full, fixture(t, "v6.proof")) || st.Uploaded != 0 {
		t.Fatal("P0 bytes or ticket reuse")
	}
	// Leave the session in place with a broken transport.
	c.conn.Close()
	_, st = prove(t, c, claims[72:], raw)
	if st.Restored != 16 || st.Uploaded != 0 || st.Trees == 0 {
		t.Fatal("resume", st)
	}
	// One fresh signature joins sixteen restored records. Reordering the
	// manifest must not change the result or force a complete upload.
	extra := inlineRecord(t)
	expanded := append(bytes.Clone(extra), raw...)
	selected := [][]byte{extra[:72], claims[:72], claims[15*72:]}
	slices.SortFunc(selected, bytes.Compare)
	target := bytes.Join(selected, nil)
	_, st = prove(t, c, target, expanded)
	if st.Restored != 16 || st.Uploaded != 1 || st.Trees == 0 {
		t.Fatal("delta", st)
	}
	a := Artifact{claims, full}
	sub, st := prove(t, c, claims[:72], nil, a)
	if st.Trees == 0 {
		t.Fatal("child was not pruned")
	}
	if e := c.local.Verify(ctx, Artifact{claims, sub}); !errors.Is(e, ErrRejected) {
		t.Fatal("superset claim", e)
	}
	_, st = prove(t, c, target, extra, a)
	if st.Trees == 0 {
		t.Fatal("external child + new record")
	}
	// Same authenticated route, new EL process without any local tickets.
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	next := openClient(t, cfg)
	_, st = prove(t, next, claims, raw)
	if st.Restored != 16 || st.Uploaded != 0 {
		t.Fatal("client restart", st)
	}
}

func inlineRecord(t *testing.T) []byte {
	var v struct {
		Cases []struct{ Name, Wire, Hash40 string }
	}
	if e := json.Unmarshal(fixture(t, "vectors.json"), &v); e != nil {
		t.Fatal(e)
	}
	row := v.Cases[1]
	wire, e := hex.DecodeString(row.Wire)
	if e != nil || row.Name != "inline" {
		t.Fatal("fixture")
	}
	// RLP long byte string, 5716 bytes, followed by 36/32 claim lengths.
	at := bytes.Index(wire, []byte{0xb9, 0x16, 0x54, 36, 32})
	if at < 0 {
		t.Fatal("missing inline claim")
	}
	h, e := hex.DecodeString(row.Hash40)
	if e != nil {
		t.Fatal(e)
	}
	data := wire[at+3:][:5716]
	return bytes.Join([][]byte{data[2:38], h[:32], make([]byte, 4), data[70:]}, nil)
}

func TestRecovery(t *testing.T) {
	cfg := liveConfig(t)
	cfg.CacheDir = t.TempDir()
	ctx := t.Context()
	raw, claims := corpus(t)
	c := openClient(t, cfg)
	proof, st := prove(t, c, claims, raw)
	if st.Trees == 0 || st.Uploaded != 16 || st.Restored != 0 {
		t.Fatal("cold server", st)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	disconnected := cfg
	disconnected.Socket = cfg.Socket + ".missing"
	local := openClient(t, disconnected)
	got, st := prove(t, local, claims, raw)
	if !st.LocalHit || !bytes.Equal(got, proof) {
		t.Fatal("restart cache")
	}
	// Wrong raw witness or v7 child cannot inherit a cached claim verdict.
	bad := bytes.Clone(raw)
	bad[len(bad)-1] ^= 1
	if _, _, e := local.Prove(ctx, claims, bad, nil); !errors.Is(e, ErrRejected) {
		t.Fatal("witness", e)
	}
	if _, _, e := local.Prove(ctx, claims, nil, []Artifact{{claims, fixture(t, "v7.proof")}}); !errors.Is(e, ErrRejected) {
		t.Fatal("child", e)
	}
	if _, _, e := local.Prove(ctx, claims[:72], raw, nil); !errors.Is(e, ErrUnavailable) {
		t.Fatal("cached superset", e)
	}
	slot, id := local.slot(claims)
	if e := os.WriteFile(slot, append(id, fixture(t, "v7.proof")...), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, e := local.Prove(ctx, claims, raw, nil); !errors.Is(e, ErrUnavailable) {
		t.Fatal("poisoned cache", e)
	}
	healed := openClient(t, cfg)
	_, st = prove(t, healed, claims, raw)
	if st.LocalHit || st.Restored != 16 {
		t.Fatal("failed to repair cache")
	}
	_, st = prove(t, local, claims, raw)
	if !st.LocalHit {
		t.Fatal("not repaired")
	}
	// A verifier outage must not turn a cache hit into acceptance or INVALID.
	local.local.worker.stop()
	local.local.worker.python = "/missing-verifier"
	if _, _, e := local.Prove(ctx, claims, raw, nil); !errors.Is(e, ErrUnavailable) {
		t.Fatal("worker unavailable", e)
	}
}

func TestNativeFaults(t *testing.T) {
	cfg := liveConfig(t)
	cfg.CacheDir = t.TempDir()
	c := openClient(t, cfg)
	raw, claims := corpus(t)
	proof := fixture(t, "v6.proof")
	deps := dependencies(t)
	ctx := t.Context()
	offline, e := OpenVerifier(cfg.Package, "")
	if e != nil {
		t.Fatal(e)
	}
	defer offline.Close()
	if e = offline.VerifyCommitments(ctx, deps, proof, keccak(deps), keccak(proof)); e != nil {
		t.Fatal("offline", e)
	}
	if e := c.local.VerifyCommitments(ctx, deps, proof, keccak(deps), keccak(proof)); e != nil {
		t.Fatal(e)
	}
	if e := c.local.VerifyCommitments(ctx, deps, proof, keccak(deps[90:]), keccak(proof)); !errors.Is(e, ErrRejected) {
		t.Fatal(e)
	}
	if e := c.local.VerifyCommitments(ctx, deps[90:], proof, keccak(deps[90:]), keccak(proof)); !errors.Is(e, ErrRejected) {
		t.Fatal(e)
	}
	if e := c.local.VerifyCommitments(ctx, deps, proof, keccak(deps), [32]byte{}); !errors.Is(e, ErrRejected) {
		t.Fatal(e)
	}
	foreign := fixture(t, "v7.proof")
	// A well-framed reply for the wrong guest is provider failure, not an
	// invalid transaction. Nothing unverified may reach the persistent cache.
	c.conn = scripted(t, func(req []byte) []byte { return response(req, 0, 2, foreign) })
	if _, _, e := c.Prove(ctx, claims[:72], nil, []Artifact{{claims, proof}}); !errors.Is(e, ErrUnavailable) || errors.Is(e, ErrRejected) || c.cached(claims[:72]) != nil {
		t.Fatal(e)
	}
	if err := c.local.worker.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if e := c.local.Verify(ctx, Artifact{claims, proof}); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	if e := c.local.Verify(ctx, Artifact{claims, proof}); e != nil {
		t.Fatal(e)
	}
	// Cold CPU generation is interruptible, without retiring the verifier.
	if _, e := c.Prepare(ctx, raw[:4*recordSize]); e != nil {
		t.Fatal(e)
	}
	short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	if _, _, e := c.Prove(short, claims[:4*72], raw[:4*recordSize], nil); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
	prove(t, c, claims[:4*72], raw[:4*recordSize])
	wrong := cfg
	wrong.Generation++
	if _, e := openClient(t, wrong).Prepare(ctx, raw); !errors.Is(e, ErrUnavailable) {
		t.Fatal("route mismatch", e)
	}
}

// The harness replaces both the Sidecar and coordinator after PRE3 and
// before SEL3. The old token, inventory and server cache are all gone.
func TestRestart(t *testing.T) {
	cfg := liveConfig(t)
	cfg.Session = os.Getenv("P1_RESTART_SESSION")
	client := openClient(t, cfg)
	raw, claims := corpus(t)
	stats, err := client.Prepare(t.Context(), raw)
	if err != nil || stats.Uploaded != 16 {
		t.Fatal(stats, err)
	}
	if e := os.WriteFile(cfg.Socket+".restart", []byte("ready"), 0600); e != nil {
		t.Fatal(e)
	}
	end := time.Now().Add(45 * time.Second)
	for {
		if _, e := os.Stat(cfg.Socket + ".ready"); e == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("restart timeout")
		}
		time.Sleep(20 * time.Millisecond)
	}
	proof, st := prove(t, client, claims, raw)
	if st.Uploaded != 16 || st.Restored != 0 || st.Trees == 0 || !bytes.Equal(proof, fixture(t, "v6.proof")) {
		t.Fatal("cold repair", st)
	}
}

func TestMultiLeaf(t *testing.T) {
	cfg := liveConfig(t)
	c := openClient(t, cfg)
	raw, claims := corpus(t)
	extra, e := os.ReadFile(filepath.Join(filepath.Dir(cfg.Socket), "extra"))
	if e != nil || len(extra) != 257*recordSize {
		t.Fatal("supplemental records", e)
	}
	stream := append(raw, extra...)
	base := stream[:272*recordSize]
	stats, e := c.Prepare(t.Context(), base)
	if e != nil || stats.Uploaded != 272 || stats.Trees < 2 {
		t.Fatal("two cold leaves", stats, e)
	}
	t.Logf("two leaves %+v", stats)
	all := make([][]byte, 0, 272)
	for i := 0; i < len(base); i += recordSize {
		all = append(all, base[i:i+claimSize])
	}
	slices.SortFunc(all, bytes.Compare)
	_, stats = prove(t, c, bytes.Join(all, nil), base)
	if stats.Uploaded != 0 {
		t.Fatal("reupload", stats)
	}
	// Select one row from each original leaf plus a one-record suffix.
	target := [][]byte{claims[:72], stream[256*recordSize:][:72], stream[272*recordSize:][:72]}
	slices.SortFunc(target, bytes.Compare)
	_, stats = prove(t, c, bytes.Join(target, nil), stream)
	if stats.Restored != 272 || stats.Uploaded != 1 || stats.Trees == 0 {
		t.Fatal("tail repair", stats)
	}
}

func TestLiveMetal(t *testing.T) {
	cfg := liveConfig(t)
	cfg.Session = "liv3"
	c := openClient(t, cfg)
	rows, claims := corpus(t)
	proof, st := prove(t, c, claims, rows)
	if st.Uploaded != 16 || st.Trees == 0 || !bytes.Equal(proof, fixture(t, "v6.proof")) {
		t.Fatal("cold GET3 repair", st)
	}
	seq := c.conn.seq
	again, st := prove(t, c, claims, rows)
	if !bytes.Equal(proof, again) || !st.RemoteHit || c.conn.seq != seq+1 || c.conn.lastSeq != seq {
		t.Fatal("RPT3", st)
	}
	c.conn.Close()
	_, st = prove(t, c, claims[claimSize:], rows)
	if st.Restored != 16 || st.Uploaded != 0 {
		t.Fatal("GET3 reconnect", st)
	}
	expanded := append(bytes.Clone(rows), inlineRecord(t)...)
	target := [][]byte{claims[:claimSize], expanded[len(rows):][:claimSize]}
	slices.SortFunc(target, bytes.Compare)
	_, st = prove(t, c, bytes.Join(target, nil), expanded)
	if st.Restored != 16 || st.Uploaded != 1 {
		t.Fatal("GET3 delta", st)
	}
}

func TestPipelineMetal(t *testing.T) {
	cfg := liveConfig(t)
	cfg.Session = "pip3"
	c := openClient(t, cfg)
	raw, claims := corpus(t)
	extra, err := os.ReadFile(filepath.Join(filepath.Dir(cfg.Socket), "extra"))
	if err != nil {
		t.Fatal(err)
	}
	pool := append(bytes.Clone(raw), extra...)
	stats, err := c.Prepare(t.Context(), pool)
	if err != nil || stats.Uploaded != 273 || !c.conn.finishing || c.conn.seq != 2 {
		t.Fatal(stats, err)
	}
	// Builder selection uses a strict subset of the prepared pool.
	proof, st := prove(t, c, claims, raw)
	if c.conn.finishing || c.conn.seq != 3 || st.Uploaded != 0 || st.Trees == 0 {
		t.Fatal("FIN3", st)
	}
	again, st := prove(t, c, claims, raw)
	if !bytes.Equal(proof, again) || !st.RemoteHit {
		t.Fatal("RPT3", st)
	}
	_, st = prove(t, c, extra[len(extra)-recordSize:][:claimSize], pool)
	if st.Uploaded != 0 {
		t.Fatal("skipped ticket", st)
	}
	c.conn.Close()
	_, st = prove(t, c, claims[claimSize:], raw)
	if st.Restored != 16 || st.Uploaded != 0 || c.conn.mode != "LIV3" {
		t.Fatal("restore", st)
	}
}

func TestSessionVerificationIsolation(t *testing.T) {
	records, claims := corpus(t)
	for _, mode := range []string{"", "pip3", "liv3"} {
		cfg := liveConfig(t)
		cfg.Session = mode
		c := openClient(t, cfg)
		ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
		defer cancel()
		if err := c.Ready(ctx); err != nil {
			t.Fatal(err)
		}
		if len(c.checked) != 0 || c.conn != nil || c.cached(claims) != nil {
			t.Fatal("readiness primed admission, transport or proof cache")
		}
		if mode == "" {
			if c.admission != nil || c.proofCheck != nil {
				t.Fatal("changed default")
			}
			continue
		}
		func() {
			c.local.worker.gate <- struct{}{}
			defer func() { <-c.local.worker.gate }()
			if err := c.VerifyRecords(ctx, records); err != nil {
				t.Fatal(err)
			}
			c.admission.gate <- struct{}{}
			defer func() { <-c.admission.gate }()
			a := Artifact{claims, fixture(t, "v6.proof")}
			if err := c.Verify(ctx, a); err != nil {
				t.Fatal(err)
			}
			if err := c.Verify(ctx, Artifact{claims, fixture(t, "v7.proof")}); !errors.Is(err, ErrRejected) {
				t.Fatal(err)
			}
			if err := c.proofCheck.cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			if err := c.Verify(ctx, a); !errors.Is(err, ErrUnavailable) {
				t.Fatal(err)
			}
			if err := c.Verify(ctx, a); err != nil {
				t.Fatal(err)
			}
		}()
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
		if err := c.VerifyRecords(ctx, records); !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
		if err := c.Verify(ctx, Artifact{claims, fixture(t, "v6.proof")}); !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
	}
}

// Only the pinned local verification package is needed. Neither client
// should dial its CUDA socket before an actual aggregation request.
func TestPublicPairedOfflineReadiness(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cfg := Config{Package: os.Getenv("P1_PACKAGE"), Socket: filepath.Join(t.TempDir(), "absent"), Backend: "cuda", Generation: 1, Session: "pip3", SingleAttemptAGG3: true, Scope: [32]byte{1}}
	primary := openClient(t, cfg)
	cfg.Socket = filepath.Join(t.TempDir(), "absent")
	partner := openClient(t, cfg)
	if err := primary.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	if err := partner.ReadyForAggregation(ctx); err != nil {
		t.Fatal(err)
	}
	if partner.local.worker.cmd == nil || partner.admission.cmd != nil || partner.proofCheck.cmd != nil || partner.small.cmd != nil || primary.conn != nil || partner.conn != nil {
		t.Fatal("unexpected partner workers or connection")
	}
	claims, proof, err := fixtures.V6()
	if err != nil {
		t.Fatal(err)
	}
	a := Artifact{Claims: claims, Proof: proof}
	importCmd := primary.proofCheck.cmd
	primary.proofCheck.gate <- struct{}{}
	func() {
		defer func() { <-primary.proofCheck.gate }()
		busy, stop := context.WithTimeout(ctx, 3*time.Second)
		defer stop()
		if err := primary.VerifyPrepared(busy, a); err != nil {
			t.Fatal("blocked by import", err)
		}
	}()
	partner.local.worker.stop()
	if err := partner.ReadyForAggregation(ctx); err != nil {
		t.Fatal(err)
	}
	if err := partner.VerifyPrepared(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := primary.Verify(ctx, a); err != nil || primary.proofCheck.cmd != importCmd {
		t.Fatal("import worker changed", err)
	}
}
