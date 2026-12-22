package txpool

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
)

var errBundleChanged = errors.New("bundle conflicts with current inventory")

// A private, explicitly enabled ingress for a co-located Builder. Allow one
// following inventory to verify while its predecessor waits for a head
// change. Installation and journal writes remain in acceptance order.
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
	var pending sync.WaitGroup
	defer pending.Wait()
	slots := make(chan struct{}, 2)
	previous := make(chan struct{})
	close(previous)
	for {
		select {
		case <-ctx.Done():
			return
		case slots <- struct{}{}:
		}
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		start := time.Now()
		prev, done := previous, make(chan struct{})
		pending.Go(func() {
			defer func() { <-slots }()
			defer close(done)
			defer conn.Close()
			stop := context.AfterFunc(ctx, func() { conn.Close() })
			defer stop()
			conn.SetDeadline(start.Add(7500 * time.Millisecond))
			job, cancel := context.WithDeadline(ctx, start.Add(7500*time.Millisecond))
			defer cancel()
			err := pool.admitPublicBundle(job, conn, prev)
			reply := "ok"
			if err != nil {
				reply = err.Error()
			}
			slog.Info("public bundle admission", "elapsed_us", time.Since(start).Microseconds(), "result", reply)
			conn.SetWriteDeadline(start.Add(8 * time.Second))
			io.WriteString(conn, reply)
		})
		previous = done
	}
}

func (pool *TxPool) admitPublicBundle(ctx context.Context, data io.Reader, previous <-chan struct{}) error {
	pool.mu.RLock()
	ext := pool.frameConfig.FrameExtensions(pool.frameTime)
	pool.mu.RUnlock()
	start := time.Now()
	group, err := pool.publicRunner.ReadPublicBundle(ctx, data, ext)
	verified := time.Now()
	// Even an invalid or timed-out second request must not let a third
	// overtake the first. All predecessors have earlier read deadlines.
	<-previous
	slog.Info("public bundle verification", "read_verify_us", verified.Sub(start).Microseconds(), "fifo_us", time.Since(verified).Microseconds())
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
			if !errors.Is(err, ErrDependencyHeadChanged) && !errors.Is(err, errBundleChanged) {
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
