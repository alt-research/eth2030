package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/gofrs/flock"
)

// The original isolated recovery route remains the default. A registered
// tenant needs the exact region and generation on both coordinator lanes.
func configureRecovery(cfg *v6.Config, region, generation string) error {
	if region == "" && generation == "" {
		cfg.Generation = 1
		for i := range cfg.Region {
			cfg.Region[i] = byte(i)
		}
		return nil
	}
	key, e := hex.DecodeString(region)
	n, err := strconv.ParseUint(generation, 10, 64)
	if err != nil || n == 0 || e != nil || len(key) != len(cfg.Region) || strconv.FormatUint(n, 10) != generation {
		return errors.New("expected a 32-byte recovery region and a positive generation")
	}
	copy(cfg.Region[:], key)
	cfg.Generation = n
	return nil
}

func TestTenantRecoveryConfig(t *testing.T) {
	var cfg v6.Config
	if configureRecovery(&cfg, "", "") != nil || cfg.Region[31] != 31 || cfg.Generation != 1 {
		t.Fatal("legacy recovery")
	}
	raw := bytes.Repeat([]byte{3}, 32)
	region := hex.EncodeToString(raw)
	if configureRecovery(&cfg, region, "9") != nil || cfg.Generation != 9 || !bytes.Equal(cfg.Region[:], raw) {
		t.Fatal("registered route")
	}
	for _, bad := range [][2]string{{region, ""}, {region, "0"}, {"", "1"}, {region, "18446744073709551616"}, {region[:62], "1"}, {region, "09"}} {
		if configureRecovery(&cfg, bad[0], bad[1]) == nil {
			t.Fatal("accepted incomplete route")
		}
	}
}

type recoveryLog struct {
	slog.Handler
	done chan bool
}

func (h recoveryLog) Handle(ctx context.Context, record slog.Record) error {
	if record.Message == "P3 worker recovery" {
		var success bool
		record.Attrs(func(a slog.Attr) bool {
			if a.Key == "success" {
				success = a.Value.Bool()
			}
			return true
		})
		select {
		case h.done <- success:
		default:
		}
	}
	return h.Handler.Handle(ctx, record)
}

// Exercise a lost first connection without stopping or modifying a shared
// service. Only a private temporary socket is redirected. Both subsequent
// aggregations must use the real service and local pinned verifier.
func TestPublicPairLiveRecovery(t *testing.T) {
	path := os.Getenv("P3_RECOVERY_GROUPS")
	if path == "" {
		t.Skip("requires an isolated CUDA test route and 64 public groups")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	groups, keys, err := readCold(file)
	if err != nil {
		t.Fatal(err)
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "p3-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "test")
	bad, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Close()
	bad.SetUnlinkOnClose(false)
	route := os.Getenv("P3_RECOVERY_SOCKET")
	info, err := os.Stat(route)
	if err != nil || !filepath.IsAbs(route) || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("expected primary CUDA socket")
	}
	// An external test harness can retire a private test worker before
	// invoking this test. In that case require the real AGG3 status.
	retired := os.Getenv("P4_RETIRED_WORKER") == "1"
	if retired {
		socket = route
	}
	cfg := v6.Config{Package: os.Getenv("P3_RECOVERY_PACKAGE"), Socket: socket, Backend: "cuda", Session: "pip3", Scope: sha256.Sum256(keys)}
	if err := configureRecovery(&cfg, os.Getenv("P3_RECOVERY_REGION"), os.Getenv("P3_RECOVERY_GENERATION")); err != nil {
		t.Fatal(err)
	}
	runner, err := dep.NewPairedPublicRunner(cfg, filepath.Join(dir, "offline"), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := runner.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	seals, err := admitCold(ctx, runner, groups[:3], txs)
	if err != nil {
		t.Fatal(err)
	}
	logs := recoveryLog{slog.NewTextHandler(os.Stderr, nil), make(chan bool, 1)}
	old := slog.Default()
	slog.SetDefault(slog.New(logs))
	defer slog.SetDefault(old)
	type result struct {
		proof []byte
		err   error
	}
	busy := flock.New(filepath.Join(dir, "public8288-preparation.lock"))
	defer busy.Close()
	if ok, err := busy.TryLock(); err != nil || !ok {
		t.Fatal("lease", err)
	}
	timed := make(chan result, 1)
	go func() {
		timeout := time.Second
		if retired {
			timeout = 5 * time.Second
		}
		first, stop := context.WithTimeout(ctx, timeout)
		defer stop()
		b, err := runner.AggregatePublic(first, txs[:48], extensions, seals)
		timed <- result{b, err}
	}()
	if !retired {
		if err := bad.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
			t.Fatal(err)
		}
		conn, err := bad.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if err := bad.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(socket); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(route, socket); err != nil {
			t.Fatal(err)
		}
	}
	first := <-timed
	if retired && !errors.Is(first.err, v6.ErrAggregateUnavailable) {
		t.Fatal("missing provider failure", first.err)
	}
	if len(first.proof) > 0 || !errors.Is(first.err, dep.ErrUnavailable) {
		t.Fatal("unexpected initial proof", first.err)
	}
	// A locally verified leaf can still be selected while the probe
	// waits behind another tenant. A dropped probe cannot pass this test.
	exact, err := runner.AggregatePublic(ctx, txs[:16], extensions, seals[:1])
	if err != nil || len(exact) == 0 {
		t.Fatal("exact", err)
	}
	time.Sleep(150 * time.Millisecond)
	if err := busy.Unlock(); err != nil {
		t.Fatal(err)
	}
	select {
	case ok := <-logs.done:
		if !ok {
			t.Fatal("unverified recovery")
		}
	case <-time.After(18 * time.Second):
		t.Fatal("no bounded CUDA recovery")
	}
	// Use exactly the two probe children. The recovery cannot populate a
	// cache which would allow this check to pass without a second GPU call.
	proof, err := runner.AggregatePublic(ctx, txs[:32], extensions, seals[:2])
	if err != nil || len(proof) == 0 {
		t.Fatal("final", err)
	}
	want, err := claims(txs[:32])
	if err != nil {
		t.Fatal(err)
	}
	check, err := v6.OpenVerifier(cfg.Package, "")
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	if err = check.Verify(ctx, v6.Artifact{Claims: want, Proof: bytes.Clone(proof)}); err != nil {
		t.Fatal(err)
	}
}

// The primary path deliberately has no socket. Only the configured CUDA
// partner can produce the exact two-leaf proof. Use no persistent cache.
func TestPublicPairLiveHandoff(t *testing.T) {
	route := os.Getenv("P8_HANDOFF_SOCKET")
	if route == "" {
		t.Skip("requires the isolated partner CUDA route")
	}
	file, err := os.Open(os.Getenv("P3_RECOVERY_GROUPS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	groups, keys, err := readCold(file)
	if err != nil {
		t.Fatal(err)
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg := v6.Config{Package: os.Getenv("P3_RECOVERY_PACKAGE"), Socket: filepath.Join(dir, "offline"), Backend: "cuda", Session: "pip3", Scope: sha256.Sum256(keys)}
	if err := configureRecovery(&cfg, os.Getenv("P3_RECOVERY_REGION"), os.Getenv("P3_RECOVERY_GENERATION")); err != nil {
		t.Fatal(err)
	}
	runner, err := dep.NewPairedPublicRunnerWithCapacity(cfg, route, dir, true)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	if err := runner.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	seals, err := admitCold(ctx, runner, groups[:2], txs)
	if err != nil {
		t.Fatal(err)
	}
	proposal, stop := context.WithTimeout(ctx, 2600*time.Millisecond)
	defer stop()
	proof, err := runner.AggregatePublic(proposal, txs[:32], extensions, seals)
	if err != nil || proposal.Err() != nil || len(proof) == 0 {
		t.Fatal("handoff", err, proposal.Err())
	}
	want, err := claims(txs[:32])
	if err != nil {
		t.Fatal(err)
	}
	check, err := v6.OpenVerifier(cfg.Package, "")
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	if err := check.Verify(ctx, v6.Artifact{Claims: want, Proof: proof}); err != nil {
		t.Fatal(err)
	}
}

// Compare proof-only merges with a fresh local inventory on each pass.
// Use identical sealed users, counterbalance the order and verify every root.
func TestPublicPairLiveWidths(t *testing.T) {
	if os.Getenv("P3_LIVE_WIDTHS") != "1" {
		t.Skip("requires isolated CUDA route")
	}
	f, err := os.Open(os.Getenv("P3_RECOVERY_GROUPS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	groups, keys, err := readCold(f)
	if err != nil {
		t.Fatal(err)
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	cfg := v6.Config{Package: os.Getenv("P3_RECOVERY_PACKAGE"), Socket: os.Getenv("P3_RECOVERY_SOCKET"), Backend: "cuda", Session: "liv3", Scope: sha256.Sum256(keys)}
	if err := configureRecovery(&cfg, os.Getenv("P3_RECOVERY_REGION"), os.Getenv("P3_RECOVERY_GENERATION")); err != nil {
		t.Fatal(err)
	}
	check, err := v6.OpenVerifier(cfg.Package, "")
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	for n := 2; n <= 5; n++ {
		for i, warm := range []bool{false, true, true, false} {
			if n == 5 && warm {
				continue
			}
			t.Run(strconv.Itoa(n)+"-"+strconv.Itoa(i), func(t *testing.T) {
				dir := t.TempDir()
				r, err := dep.NewPairedPublicRunner(cfg, filepath.Join(dir, "unused"), dir)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				if err := r.Ready(ctx); err != nil {
					t.Fatal(err)
				}
				start := (i/2)*16 + n*2
				inputs, err := admitCold(ctx, r, groups[start:start+n], txs)
				if err != nil {
					t.Fatal(err)
				}
				users := txs[start*groupSize : (start+n)*groupSize]
				want, err := claims(users)
				if err != nil {
					t.Fatal(err)
				}
				var prep time.Duration
				if warm {
					mark := time.Now()
					stats, err := r.PreparePublic(ctx, inputs)
					prep = time.Since(mark)
					if err != nil || stats.Trees == 0 || stats.Uploaded != 0 {
						t.Fatal(stats, err)
					}
				}
				mark := time.Now()
				proof, err := r.AggregatePublic(ctx, users, extensions, inputs)
				elapsed := time.Since(mark)
				if err != nil {
					t.Fatal(err)
				}
				if err := check.Verify(ctx, v6.Artifact{Claims: want, Proof: proof}); err != nil {
					t.Fatal(err)
				}
				t.Logf("width=%d warm=%t prep_us=%d final_us=%d bytes=%d", n, warm, prep.Microseconds(), elapsed.Microseconds(), len(proof))
			})
		}
	}
}
