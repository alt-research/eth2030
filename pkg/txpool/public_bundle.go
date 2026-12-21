package txpool

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
)

// A private, explicitly enabled ingress for a co-located Builder. One
// in-flight bundle per process. Backpressure stays outside the live pool.
func (pool *TxPool) publicIngress(ctx context.Context, path string) {
	info, err := os.Stat(filepath.Dir(path))
	if err != nil || !filepath.IsAbs(path) || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		slog.Error("public bundle socket requires a private absolute directory")
		return
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		slog.Error("public bundle listen failed", "error", err)
		return
	}
	defer ln.Close()
	stop := context.AfterFunc(ctx, func() { ln.Close() })
	defer stop()
	for ctx.Err() == nil {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		// Keep time to return a definite failure after the admission deadline.
		conn.SetDeadline(time.Now().Add(5500 * time.Millisecond))
		closeOnCancel := context.AfterFunc(ctx, func() { conn.Close() })
		start := time.Now()
		data, err := io.ReadAll(io.LimitReader(conn, dep.PublicBundleLimit+1))
		if err == nil {
			job, cancel := context.WithDeadline(ctx, start.Add(5*time.Second))
			err = pool.admitPublicBundle(job, data)
			cancel()
		}
		reply := "ok"
		if err != nil {
			reply = err.Error()
		}
		slog.Info("public bundle admission", "elapsed_us", time.Since(start).Microseconds(), "result", reply)
		io.WriteString(conn, reply)
		closeOnCancel()
		conn.Close()
	}
}

func (pool *TxPool) admitPublicBundle(ctx context.Context, data []byte) error {
	pool.mu.RLock()
	ext := pool.frameConfig.FrameExtensions(pool.frameTime)
	pool.mu.RUnlock()
	group, err := pool.publicRunner.VerifyPublicBundle(ctx, data, ext)
	if err != nil {
		return err
	}
	for {
		pool.mu.RLock()
		gen := pool.headGeneration
		current := pool.frameConfig.FrameExtensions(pool.frameTime)
		// A peer can deliver some of this exact inventory before the
		// second Builder finishes native verification. Never wait for those
		// origins to be mined separately, or overwrite unrelated material.
		fits := pool.bundleFitsLocked(group)
		pool.mu.RUnlock()
		if ext != current {
			return ErrDependencyHeadChanged
		}
		if fits {
			_, err = pool.installVerifiedGroup(ctx, group, gen, true)
			if !errors.Is(err, ErrDependencyHeadChanged) {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (pool *TxPool) matchPublicOriginLocked(raw []byte) *dep.VerifiedWrapper {
	seen := make(map[*dep.VerifiedWrapper]bool)
	for _, w := range pool.lookup.mode5Wrappers {
		origin := w.Origin()
		if seen[origin] {
			continue
		}
		seen[origin] = true
		if !origin.SamePublicWire(raw) {
			continue
		}
		for _, id := range origin.IDs() {
			if pool.lookup.Get(id) == nil || pool.lookup.mode5Wrappers[id].Origin() != origin {
				return nil
			}
		}
		return origin
	}
	return nil
}

func (pool *TxPool) bundleFitsLocked(group []*dep.VerifiedWrapper) bool {
	live := len(pool.lookup.mode5Wrappers)
	if live == 0 {
		return true
	}
	for _, w := range group {
		var raw []byte
		for _, id := range w.IDs() {
			if prior := pool.lookup.mode5Wrappers[id]; prior != nil {
				if raw == nil {
					raw, _ = w.CompleteWire()
				}
				if !prior.SamePublicWire(raw) {
					return false
				}
				live--
			}
		}
	}
	return live == 0
}
