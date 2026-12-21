package dependency8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/gofrs/flock"
)

// Opt-in only for two co-located Builders handling the same PUBLIC mempool.
// Share no signatures, transaction data, verification results or session state.
// A peer result is an untrusted hint until verified against our own leaves.
const streamWidth = 8
const streamBytes = streamWidth * 16 * 72

type publicStream struct {
	mu         sync.Mutex
	pauseUntil time.Time // protected by the tree mutex
	dir        string
	seen       [maxPreparedNodes][32]byte
}

func (r *Runner) StreamingPublic() bool { return r.PairedPublic() && r.tree.pair.stream != nil }

// Atomic replacement keeps readers safe across cancellation and process exit.
// Slots are reused. A reservation without proof expires even after a crash.
func (s *publicStream) publish(slot int, claims, proof []byte) error {
	f, err := os.CreateTemp(s.dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(bytes.Clone(claims), proof...))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path(slot))
}

func (s *publicStream) path(i int) string { return filepath.Join(s.dir, fmt.Sprintf("part-%02d", i)) }

func streamRead(path string) ([]byte, time.Time) {
	f, e := os.Open(path)
	if e != nil {
		return nil, time.Time{}
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() < streamBytes || info.Size() > streamBytes+MaxProofBytes {
		return nil, time.Time{}
	}
	b, e := io.ReadAll(io.LimitReader(f, info.Size()))
	if e != nil || int64(len(b)) != info.Size() {
		return nil, time.Time{}
	}
	return b, info.ModTime()
}

// Called serially by the pool preparer. A nonblocking host lock prevents
// duplicate claims across the two lanes. Never hold it through a GPU call.
func (t *publicTree) streamPart(ctx context.Context, children []v6.Artifact, prove publicProve) (bool, error) {
	s := t.pair.stream
	if !s.mu.TryLock() {
		return true, nil
	}
	defer s.mu.Unlock()
	if len(children) == 0 || len(children) > 64 || t.pair.limit(time.Now()) <= reducedUnits || t.economy.cooling(time.Now()) {
		return false, nil
	}
	live := map[[72]byte]bool{}
	for _, a := range children {
		if len(a.Proof) == 0 || len(a.Claims) != 16*72 {
			return false, nil
		}
		for d := a.Claims; len(d) > 0; d = d[72:] {
			k := [72]byte(d)
			if live[k] {
				return false, nil
			}
			live[k] = true
		}
	}
	// An exact, verified bundle is already the cheapest possible plan.
	// Do not start speculative subtrees while it waits for the next slot.
	if len(children) == 64 {
		if nodes := t.compact(children, true); len(nodes) == 1 && bytes.Equal(nodes[0].Claims, publicUnion(children)) {
			return false, nil
		}
	}
	lease := flock.New(t.pair.lease)
	defer lease.Close()
	lane, err := t.pair.waveSlot(lease)
	if err != nil || lane == nil {
		return true, err
	}
	defer lane.Close()
	lock := flock.New(filepath.Join(s.dir, "schedule"))
	defer lock.Close()
	if ok, e := lock.TryLock(); !ok || e != nil {
		return true, e
	}
	used := map[[72]byte]bool{}
	pending := false
	slot := -1
	var oldest time.Time
	for i := range s.seen {
		data, stamp := streamRead(s.path(i))
		if len(data) == 0 || len(data) == streamBytes && time.Since(stamp) > pairWaveBudget {
			slot = i
			oldest = time.Time{}
			continue
		}
		a := v6.Artifact{Claims: data[:streamBytes], Proof: data[streamBytes:]}
		matches := 0
		for d := a.Claims; len(d) > 0; d = d[72:] {
			if live[[72]byte(d)] {
				matches++
			}
		}
		if matches == 0 {
			if len(a.Proof) > 0 && (slot < 0 || stamp.Before(oldest)) {
				slot = i
				oldest = stamp
			}
			continue
		}
		if len(a.Proof) == 0 {
			pending = true
		}
		if len(a.Proof) > 0 {
			digest := sha256.Sum256(data)
			if digest != s.seen[i] {
				if matches < 2*16 {
					continue
				}
				if e := t.pair.verify(ctx, a); e != nil {
					return false, e
				}
				t.rememberStream(a)
				s.seen[i] = digest
				slog.Info("P8 imported subtree", "proof_sha256", fmtHash(a.Proof))
			}
		}
		for d := a.Claims; len(d) > 0; d = d[72:] {
			used[[72]byte(d)] = true
		}
	}
	var part []v6.Artifact
	for _, a := range children {
		covered := false
		for d := a.Claims; len(d) > 0; d = d[72:] {
			if used[[72]byte(d)] {
				covered = true
				break
			}
		}
		if !covered {
			part = append(part, a)
		}
		if len(part) == streamWidth {
			break
		}
	}
	if slot < 0 || len(part) < streamWidth {
		return pending, nil
	}
	t.mu.Lock()
	if t.stop != nil || t.finals > 0 || time.Now().Before(s.pauseUntil) {
		t.mu.Unlock()
		return true, nil
	}
	job, cancel := context.WithCancelCause(ctx)
	t.stop = func() { cancel(v6.ErrPairPreempted) }
	t.mu.Unlock()
	defer func() { cancel(nil); t.mu.Lock(); t.stop = nil; t.mu.Unlock() }()
	// A paused worker can resume after the reservation expires. Keep its
	// slot locked until it finishes so it cannot erase a newer result.
	owner := flock.New(s.path(slot) + ".lock")
	defer owner.Close()
	if ok, e := owner.TryLock(); !ok || e != nil {
		return true, e
	}
	claims := publicUnion(part)
	if err = s.publish(slot, claims, nil); err != nil {
		return false, err
	}
	if err = lock.Unlock(); err != nil {
		return false, err
	}
	attempt, end := context.WithTimeout(v6.WithPairPreparation(job), pairWaveBudget)
	defer end()
	start := time.Now()
	proof, stats, err := prove(attempt, claims, nil, part)
	slog.Info("P8 stream subtree", "slot", slot, "inputs", len(part), "elapsed_us", time.Since(start).Microseconds(), "trees", stats.Trees, "proof_sha256", fmtHash(proof), "error", err)
	if err == nil {
		err = attempt.Err()
	}
	if err == nil && (len(proof) == 0 || len(proof) > MaxProofBytes) {
		err = ErrRejected
	}
	if err != nil {
		os.Remove(s.path(slot))
		return true, err
	}
	t.rememberStream(v6.Artifact{Claims: claims, Proof: bytes.Clone(proof)})
	if err = s.publish(slot, claims, proof); err != nil {
		return false, err
	}
	s.seen[slot] = sha256.Sum256(append(bytes.Clone(claims), proof...))
	return true, nil
}

func (t *publicTree) rememberStream(a v6.Artifact) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.nodes = append([]v6.Artifact{a}, t.nodes[:min(len(t.nodes), maxPreparedNodes-1)]...)
}

func (r *Runner) PrepareStream(ctx context.Context, wrappers []*VerifiedWrapper) (bool, error) {
	if !r.StreamingPublic() {
		return false, nil
	}
	job, finish, err := r.pairedJob(ctx)
	if err != nil {
		return false, err
	}
	defer finish()
	raw, children, err := publicInputs(wrappers)
	if err != nil || len(raw) != 0 {
		return false, err
	}
	return r.tree.streamPart(job, children, r.public.Prove)
}

// DrainStream reserves this producer's lane through selection and execution.
// Canceling a running GPU job doesn't free the device. Allow a bounded drain,
// then reprice with newly verified nodes and only the remaining slot time.
func (r *Runner) DrainStream(ctx context.Context, wrappers []*VerifiedWrapper) bool {
	if !r.StreamingPublic() || len(wrappers) < 6 {
		return true
	}
	end, ok := ctx.Deadline()
	if !ok {
		return false
	}
	t := r.tree
	s := t.pair.stream
	t.mu.Lock()
	if end.After(s.pauseUntil) {
		s.pauseUntil = end
	}
	t.mu.Unlock()
	start := time.Now()
	for !s.mu.TryLock() {
		if time.Until(end) < 900*time.Millisecond {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(10 * time.Millisecond):
		}
	}
	s.mu.Unlock()
	if ctx.Err() != nil || time.Until(end) < 500*time.Millisecond {
		return false
	}
	// The host reservation prevents new GPU work here. A busy peer may
	// delay imports until the next observation but never grants coverage.
	if _, err := r.PrepareStream(ctx, wrappers); err != nil {
		slog.Warn("P8 peer refresh failed", "error", err)
	}
	slog.Info("P8 foreground drain", "elapsed_us", time.Since(start).Microseconds())
	return ctx.Err() == nil
}
