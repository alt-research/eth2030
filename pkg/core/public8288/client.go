// Package public8288 is the opt-in P0 v6 prover adapter. It has no node
// registration or SDK022 dependencies. All arguments are borrowed for the
// duration of a call. Claims are concatenated canonical 72-byte guest rows.
package public8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	claimSize  = 72
	recordSize = 5718
	maxProof   = 1 << 20
	maxRows    = 8192
	gpuMin     = 16
)

var (
	ErrRejected    = errors.New("public8288: invalid public input or proof")
	ErrUnavailable = errors.New("public8288: provider or verifier unavailable")
	ErrBounds      = errors.New("public8288: service capacity exceeded")
	// Keep provider faults distinct from invalid caller inputs. A preparer
	// must also distinguish a rejected result from a lost transport.
	ErrInvalidOutput = fmt.Errorf("%w: produced proof failed local verification", ErrUnavailable)
)

// Config is explicit. Scope is the chain/fork identity chosen by the caller.
// A cache directory is optional and must be local to this node.
type Config struct {
	Package, Python     string
	Socket, Backend     string
	Session             string
	ConcurrentRecursive bool // Dedicated cold lane only. Never share these workers with an EL.
	FreshPipeline       bool // Isolated PIP3 devnet control, never enabled implicitly.
	SingleAttemptAGG3   bool // Paired proofs with an uncertain outcome cannot be replayed.
	Generation          uint64
	Region, Scope       [32]byte
	CacheDir            string
}

type Artifact struct{ Claims, Proof []byte }
type Stats struct {
	Uploaded, Restored, Trees     int
	LocalHit, RemoteHit, SmallCPU bool
}
type Client struct {
	cfg            Config
	prepMu         sync.Mutex
	preparing      *preparation
	finals         int
	gate           chan struct{}
	validationGate chan struct{}
	local          *Verifier
	// Session builds can cancel a native check when forkchoice changes.
	// Keep that process and its queue away from admission and import.
	admission, proofCheck *worker
	small                 worker
	conn                  *session
	// Gate-protected routing hint only. No tickets or verification results
	// survive disconnect. The last attempted inventory may still exist.
	lastPreparation *[32]byte
	pendingLeaf     *[32]byte
	checked         map[[32]byte]struct{}
	closed          bool
	once            sync.Once
	closeErr        error
}

// Verifier needs only the pinned local package. It can run without a
// Sidecar, coordinator, proving process or writable proof cache.
type Verifier struct {
	worker   worker
	once     sync.Once
	closeErr error
}

func OpenVerifier(packagePath, python string) (*Verifier, error) {
	if python == "" {
		python = "python3"
	}
	py, err := exec.LookPath(python)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	lib, err := extract(packagePath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return &Verifier{worker: worker{lib: lib, python: py, gate: make(chan struct{}, 1)}}, nil
}

func (v *Verifier) Close() error {
	v.once.Do(func() {
		v.worker.close()
		v.closeErr = os.RemoveAll(filepath.Dir(v.worker.lib))
	})
	return v.closeErr
}

func ValidSession(mode string) bool {
	return mode == "" || mode == "liv3" || mode == "pip3"
}

func New(cfg Config) (*Client, error) {
	if cfg.ConcurrentRecursive && (cfg.Session == "" || cfg.Backend != "cuda" || !cfg.SingleAttemptAGG3) || cfg.FreshPipeline && cfg.Session != "pip3" || !ValidSession(cfg.Session) || cfg.Socket == "" || cfg.Scope == [32]byte{} || cfg.Generation == 0 ||
		(cfg.Backend != "metal" && cfg.Backend != "cuda" && cfg.Backend != "cpu") {
		return nil, fmt.Errorf("%w: incomplete v6 route", ErrUnavailable)
	}
	if cfg.CacheDir != "" {
		cfg.CacheDir = filepath.Join(cfg.CacheDir, "public8288-v6", fmt.Sprintf("%x", cfg.Scope))
		if err := os.MkdirAll(cfg.CacheDir, 0700); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
	}
	local, err := OpenVerifier(cfg.Package, cfg.Python)
	if err != nil {
		return nil, err
	}
	small := worker{lib: local.worker.lib, python: local.worker.python, gate: make(chan struct{}, 1)}
	c := &Client{cfg: cfg, gate: make(chan struct{}, 1), local: local, small: small}
	if cfg.ConcurrentRecursive {
		c.validationGate = make(chan struct{}, 1)
	}
	if cfg.Session != "" {
		lane := func() *worker {
			return &worker{lib: local.worker.lib, python: local.worker.python, gate: make(chan struct{}, 1)}
		}
		c.admission, c.proofCheck = lane(), lane()
	}
	return c, nil
}

func (c *Client) Close() error {
	c.once.Do(func() {
		c.gate <- struct{}{}
		defer c.release()
		c.closed = true
		c.disconnect()
		c.small.close()
		if c.admission != nil {
			c.admission.close()
			c.proofCheck.close()
		}
		c.closeErr = c.local.Close()
	})
	return c.closeErr
}

func (c *Client) acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case c.gate <- struct{}{}:
		if c.closed {
			c.release()
			return ErrUnavailable
		}
		return nil
	}
}
func (c *Client) release() { <-c.gate }

func validClaim(row []byte) bool {
	return [36]byte(row) != [36]byte{} && [4]byte(row[68:]) == [4]byte{}
}
func canonical(claims []byte) bool {
	if len(claims) == 0 || len(claims)%claimSize != 0 {
		return false
	}
	for i := 0; i < len(claims); i += claimSize {
		if !validClaim(claims[i:]) || i > 0 && bytes.Compare(claims[i-claimSize:i], claims[i:i+claimSize]) >= 0 {
			return false
		}
	}
	return true
}

// Verify checks a nonempty P0 statement independently of remote availability.
// Only completed cryptographic rejections or malformed inputs yield ErrRejected.
// Prover capacity limits do not determine payload validity.
func (c *Verifier) Verify(ctx context.Context, a Artifact) error {
	return c.worker.verify(ctx, a)
}

func (w *worker) verify(ctx context.Context, a Artifact) error {
	if len(a.Proof) == 0 || len(a.Proof) > maxProof || !canonical(a.Claims) {
		return ErrRejected
	}
	if uint64(len(a.Claims)) > 1<<32-1 {
		return ErrBounds
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	_, err := w.call(ctx, 'V', a.Claims, a.Proof)
	return err
}

// validate all material before any cache lookup. A new signature for the
// same claim never inherits the verdict on its predecessor.
func (c *Client) validate(ctx context.Context, output, records []byte, children []Artifact) error {
	return c.validateInputs(ctx, output, records, children, false)
}

// Only dedicated proof-only clients may validate ahead of the transport.
// Each child is still checked locally on its original statement. No verdict
// survives the call and returned roots always pass the independent verifier.
func (c *Client) validateInputs(ctx context.Context, output, records []byte, children []Artifact, parallel bool) error {
	n := len(records) / recordSize
	if n > maxRows || len(output) > maxRows*claimSize || len(children) > 16 || len(children) > 0 && n > 256 {
		return ErrBounds
	}
	if len(records)%recordSize != 0 || n+len(children) == 0 || output != nil && !canonical(output) {
		return ErrRejected
	}
	covered := make(map[[claimSize]byte]bool, n)
	for i := 0; i < len(records); i += recordSize {
		if !validClaim(records[i:]) {
			return ErrRejected
		}
		covered[[claimSize]byte(records[i:])] = true
	}
	for _, a := range children {
		n += len(a.Claims) / claimSize
		if n > maxRows {
			return ErrBounds
		}
		if parallel {
			if len(a.Proof) == 0 || len(a.Proof) > maxProof || !canonical(a.Claims) {
				return ErrRejected
			}
		} else if err := c.local.Verify(ctx, a); err != nil {
			return err
		}
		for i := 0; i < len(a.Claims); i += claimSize {
			covered[[claimSize]byte(a.Claims[i:])] = true
		}
	}
	for i := 0; i < len(output); i += claimSize {
		if !covered[[claimSize]byte(output[i:])] {
			return ErrRejected
		}
	}
	if parallel {
		if len(records) != 0 || len(children) == 0 || c.validationGate == nil {
			return ErrRejected
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case c.validationGate <- struct{}{}:
		}
		defer func() { <-c.validationGate }()
		return checkRecursive(ctx, children, c.admission.verify, c.proofCheck.verify)
	}
	return c.checkRecords(ctx, records)
}

func checkRecursive(ctx context.Context, children []Artifact, first, second func(context.Context, Artifact) error) error {
	group, job := errgroup.WithContext(ctx)
	for lane, verify := range []func(context.Context, Artifact) error{first, second} {
		group.Go(func() error {
			for i := lane; i < len(children); i += 2 {
				if err := job.Err(); err != nil {
					return err
				}
				if err := verify(job, children[i]); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return group.Wait()
}

// Only the previous admitted snapshot is retained, keyed by the full signed
// record. Reorders and replacements check only new bytes. A cancelled or
// rejected batch never updates this set. Aggregate verification is mandatory
// even on exact hits.
func (c *Client) checkRecords(ctx context.Context, records []byte) error {
	if len(records) == 0 {
		return nil
	}
	next := make(map[[32]byte]struct{}, len(records)/recordSize)
	var pending []byte
	for off := 0; off < len(records); off += recordSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		row := records[off : off+recordSize]
		digest := sha256.Sum256(row)
		if _, ok := next[digest]; ok {
			continue
		}
		next[digest] = struct{}{}
		if _, ok := c.checked[digest]; ok {
			continue
		}
		pending = append(pending, row...)
		if len(pending) == 256*recordSize {
			if _, err := c.local.worker.call(ctx, 'C', nil, pending); err != nil {
				return err
			}
			pending = pending[:0]
		}
	}
	if len(pending) > 0 {
		if _, err := c.local.worker.call(ctx, 'C', nil, pending); err != nil {
			return err
		}
	}
	c.checked = next
	return nil
}

// Prepare admits a new snapshot and starts proof work before builder selection.
// Sub-threshold snapshots are verified here and closed locally on Prove.
func (c *Client) Prepare(ctx context.Context, records []byte) (stats Stats, err error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	t := &selectionTrace{start: time.Now()}
	if c.cfg.Session != "" {
		ctx = context.WithValue(ctx, traceKey{}, t)
		defer func() { t.report("prepare", c.cfg.Session, records, nil, stats, err) }()
	}
	if err := c.acquire(ctx); err != nil {
		return stats, err
	}
	defer c.release()
	t.gate = time.Since(t.start)
	if c.cfg.Session != "" {
		if len(records) > maxRows*recordSize {
			return stats, ErrBounds
		}
		p := &preparation{id: sha256.Sum256(records), cancel: cancel, done: make(chan struct{})}
		c.prepMu.Lock()
		if c.finals != 0 {
			c.prepMu.Unlock()
			return stats, context.Canceled
		}
		c.preparing = p
		t.prep = p
		c.prepMu.Unlock()
		defer func() { c.prepMu.Lock(); c.preparing = nil; close(p.done); c.prepMu.Unlock() }()
	}
	start := time.Now()
	err = c.validate(ctx, nil, records, nil)
	t.validate = time.Since(start)
	if err != nil {
		return stats, err
	}
	if len(records) < gpuMin*recordSize {
		return stats, nil
	}
	start = time.Now()
	err = c.prepare(ctx, records, &stats)
	t.remote = time.Since(start)
	if err == nil && c.cfg.Session != "" {
		c.conn.table.prepared = true
		t.mode = c.conn.mode
		slog.Info("prepared P0 sidecar inventory", "session", c.conn.mode, "uploaded", stats.Uploaded, "restored", stats.Restored)
	}
	return stats, err
}

// Prove takes a caller-derived, strictly sorted, exact selection. Supersets
// require recursion. A lost ticket is repaired from caller-owned input only.
func (c *Client) Prove(ctx context.Context, output, records []byte, children []Artifact) ([]byte, Stats, error) {
	return c.prove(ctx, output, records, children, false, false)
}

// ProveCold sends one bounded leaf directly to AGG3. A single-use
// inventory needs neither PRE3 tickets nor a selective bitmap. Keep
// the ordinary local input checks and independent output verification.
func (c *Client) ProveCold(ctx context.Context, output, records []byte, children []Artifact) ([]byte, Stats, error) {
	if c.cfg.Backend != "cuda" || len(records) != 256*recordSize || len(children) != 0 || len(output) != 256*claimSize {
		return nil, Stats{}, ErrBounds
	}
	return c.prove(ctx, output, records, nil, false, true)
}

// RecoverPair exercises the actual CUDA worker after a missed deadline.
// A cache hit or a forwarded child would leave a retired worker cold.
// Never upload signatures or publish the probe as a final selection.
func (c *Client) RecoverPair(ctx context.Context, output []byte, children []Artifact) (Stats, error) {
	if c.cfg.Backend != "cuda" || c.cfg.Session == "" || len(children) != 2 {
		return Stats{}, ErrRejected
	}
	// Isolate the recovery transport and local worker. A cold CUDA
	// startup cannot hold the gate for a verified exact-leaf selection.
	if err := ctx.Err(); err != nil {
		return Stats{}, err
	}
	cfg := c.cfg
	cfg.CacheDir = ""
	probe, err := New(cfg)
	if err != nil {
		return Stats{}, err
	}
	defer probe.Close()
	_, stats, err := probe.prove(ctx, output, nil, children, true, false)
	return stats, err
}

func (c *Client) prove(ctx context.Context, output, records []byte, children []Artifact, recovery, cold bool) (proof []byte, stats Stats, err error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	t := &selectionTrace{start: time.Now(), prepared: "none"}
	if c.cfg.Session != "" {
		ctx = context.WithValue(ctx, traceKey{}, t)
		stage := "final"
		if recovery {
			stage = "recovery"
		}
		if !recovery && PairJob(ctx) != 0 {
			t.job, stage = PairJob(ctx), "prepare"
		}
		defer func() {
			t.preempted = t.job != 0 && err == context.Canceled && context.Cause(ctx) == ErrPairPreempted
			t.report(stage, c.cfg.Session, records, proof, stats, err)
		}()
	}
	if len(output) == 0 {
		return nil, stats, ErrRejected
	}
	if ctx.Err() != nil {
		return nil, stats, ctx.Err()
	}
	allowPipeline := true
	if c.cfg.Session != "" {
		decision := c.beginFinal(ctx, records, len(children) == 0)
		allowPipeline = decision != prepTimedOut
		t.decision = decision
		t.wait = time.Since(t.start)
		defer func() { c.prepMu.Lock(); c.finals--; c.prepMu.Unlock() }()
	}
	overlap := c.cfg.ConcurrentRecursive && !recovery && len(records) == 0 && len(children) > 0
	if overlap {
		start := time.Now()
		err = c.validateInputs(ctx, output, nil, children, true)
		t.validate = time.Since(start)
		if err != nil {
			return nil, stats, err
		}
	}
	start := time.Now()
	if err := c.acquire(ctx); err != nil {
		return nil, stats, err
	}
	defer c.release()
	t.gate = time.Since(start)
	if !overlap {
		start = time.Now()
		err = c.validate(ctx, output, records, children)
		t.validate = time.Since(start)
		if err != nil {
			return nil, stats, err
		}
	}
	if !recovery {
		start = time.Now()
		cached := c.cached(output)
		t.cache = time.Since(start)
		if b := cached; b != nil {
			start = time.Now()
			err := c.local.Verify(ctx, Artifact{output, b})
			t.verify += time.Since(start)
			if err == nil {
				stats.LocalHit = true
				return b, stats, nil
			}
			if !errors.Is(err, ErrRejected) {
				return nil, stats, err
			}
		}
		for _, child := range children {
			if bytes.Equal(output, child.Claims) {
				c.store(output, child.Proof)
				return bytes.Clone(child.Proof), stats, nil
			}
		}
	}
	start = time.Now()
	switch {
	case cold || len(children) > 0:
		proof, err = c.aggregate(ctx, output, records, children, &stats)
	case len(records) < gpuMin*recordSize:
		stats.SmallCPU = true
		proof, err = c.small.call(ctx, 'P', output, records)
	default:
		proof, err = c.selectProof(ctx, output, records, &stats, allowPipeline)
	}
	t.remote = time.Since(start)
	if err == nil {
		start = time.Now()
		err = c.local.Verify(ctx, Artifact{output, proof})
		t.verify += time.Since(start)
	}
	if err != nil {
		if errors.Is(err, ErrRejected) {
			c.disconnect()
			return nil, stats, ErrInvalidOutput
		}
		return nil, stats, err
	}
	if c.conn != nil && c.conn.lastSeq != 0 && len(children) == 0 && !stats.SmallCPU && c.conn.last == sha256.Sum256(output) {
		c.conn.verified = bytes.Clone(proof)
		slog.Info("verified P0 sidecar selection", "session", c.conn.mode, "trees", stats.Trees, "claims", len(output)/claimSize, "proof_sha256", fmt.Sprintf("%x", sha256.Sum256(proof)))
	}
	if !recovery {
		c.store(output, proof)
	}
	return proof, stats, nil
}

// 32 direct-mapped slots per scope. Store only proof bytes, never raw
// signatures or verdicts. A collision costs a reproof, not a stale hit.
func (c *Client) slot(claims []byte) (string, []byte) {
	h := sha256.New()
	h.Write([]byte(formatID))
	h.Write(c.cfg.Scope[:])
	h.Write(claims)
	id := h.Sum(nil)
	return filepath.Join(c.cfg.CacheDir, fmt.Sprintf("%02x.proof", id[0]%32)), id
}
func (c *Client) cached(claims []byte) []byte {
	if c.cfg.CacheDir == "" {
		return nil
	}
	path, id := c.slot(claims)
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	return readCacheSlot(f, id)
}

// A direct-mapped collision is common on a fresh sequence of blocks. Read
// only the scoped digest before spending the selection budget on proof I/O.
func readCacheSlot(r io.Reader, id []byte) []byte {
	var header [sha256.Size]byte
	if _, err := io.ReadFull(r, header[:]); err != nil || !bytes.Equal(header[:], id) {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(r, maxProof+1))
	if err != nil || len(b) == 0 || len(b) > maxProof {
		return nil
	}
	return b
}

func (c *Client) store(claims, proof []byte) {
	if c.cfg.CacheDir == "" {
		return
	}
	path, id := c.slot(claims)
	f, err := os.CreateTemp(c.cfg.CacheDir, ".pending-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	err = send(f, id, proof)
	if f.Close() == nil && err == nil {
		_ = os.Rename(f.Name(), path)
	}
}

// VerifyRecords never acquires the proving gate. A pending GPU job must not
// block local admission, execution or block verification.
func (c *Client) VerifyRecords(ctx context.Context, records []byte) error {
	if len(records) == 0 || len(records)%recordSize != 0 || len(records) > 256*recordSize {
		return ErrRejected
	}
	for i := 0; i < len(records); i += recordSize {
		if !validClaim(records[i:]) {
			return ErrRejected
		}
	}
	w := c.admission
	if w == nil {
		w = &c.local.worker
	}
	_, err := w.call(ctx, 'C', nil, records)
	return err
}
func (c *Client) Verify(ctx context.Context, a Artifact) error {
	if c.proofCheck != nil {
		return c.proofCheck.verify(ctx, a)
	}
	return c.local.Verify(ctx, a)
}

// VerifyPrepared uses the Builder worker for a partner proof. A canceled
// proposal must not queue behind, or restart, the independent import worker.
func (c *Client) VerifyPrepared(ctx context.Context, a Artifact) error {
	return c.local.Verify(ctx, a)
}

// ReadyForAggregation warms the local workers used by a proof-only
// partner. Dedicated concurrent lanes check two independent input workers.
func (c *Client) ReadyForAggregation(ctx context.Context) error {
	if c.cfg.ConcurrentRecursive {
		return readyWorkers(ctx, &c.local.worker, c.admission, c.proofCheck)
	}
	return readyWorkers(ctx, &c.local.worker)
}

func (c *Client) Ready(ctx context.Context) error {
	if c.cfg.Session == "" {
		_, err := c.local.worker.call(ctx, 'C', nil, nil)
		return err
	}
	// An empty signature check only starts Python. Exercise the native
	// aggregate verifier on both independent lanes before advertising readiness.
	// No cache or admission state is populated by this self-test.
	if _, err := c.admission.call(ctx, 'C', nil, nil); err != nil {
		return err
	}
	return readyWorkers(ctx, &c.local.worker, c.proofCheck)
}

// The pinned P0 readiness pair is 16 canonical public claims followed by
// their v6 proof. Keep the runtime independent of the research package.
// TestVerifierReadinessVector compares both sections against the source corpus.
//
//go:embed readiness.v6
var readinessV6 string

// ReadinessVector returns a fresh copy of the pinned public v6 startup pair.
func ReadinessVector() ([]byte, []byte, error) {
	const size = 16 * claimSize
	data := []byte(readinessV6)
	if len(data) <= size || fmt.Sprintf("%x", sha256.Sum256(data)) != "00e9ec49b87aae4bf526c937f5388abbc5d2d360d022cf1676054d0081824299" {
		return nil, nil, errors.New("invalid v6 readiness vector")
	}
	return data[:size:size], data[size:], nil
}

func readyWorkers(ctx context.Context, workers ...*worker) error {
	claims, proof, err := ReadinessVector()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	for _, w := range workers {
		if err = w.verify(ctx, Artifact{claims, proof}); err != nil {
			if errors.Is(err, ErrRejected) {
				return fmt.Errorf("%w: local v6 readiness check rejected", ErrUnavailable)
			}
			return err
		}
	}
	return nil
}
