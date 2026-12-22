package dependency8288

import (
	"bytes"
	"context"
	"crypto/sha256"
	"log/slog"
	"slices"
	"sync"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

// The tree belongs to one runner (genesis, verifier and revision). Nodes
// contain verified proof bytes, never authorizations or secret material.
type publicTree struct {
	pair    *publicPair
	economy *economicState
	mu      sync.Mutex
	nodes   []v6.Artifact // most recent first
	stop    context.CancelFunc
	finals  int
}

const (
	maxPreparedNodes  = 16
	maxPreparedClaims = 1024
	maxColdChildren   = 5
)

type publicProve func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error)

func NewScheduledPublicRunner(cfg v6.Config) (*Runner, error) {
	r, err := NewPublicRunner(cfg)
	if err != nil {
		return nil, err
	}
	r.tree = &publicTree{}
	return r, nil
}
func (r *Runner) ScheduledPublic() bool { return r != nil && r.tree != nil }

// Foreground work preempts speculation. The underlying v6 gate remains
// responsible for draining a canceled transport before the next request.
func (t *publicTree) foreground() func() {
	t.mu.Lock()
	t.finals++
	if t.pair != nil && t.pair.stream != nil {
		t.pair.stream.pauseUntil = time.Time{}
	}
	if t.stop != nil {
		t.stop()
	}
	t.mu.Unlock()
	return func() { t.mu.Lock(); t.finals--; t.mu.Unlock() }
}

func publicUnion(children []v6.Artifact) []byte {
	var rows [][72]byte
	for _, child := range children {
		for d := child.Claims; len(d) > 0; d = d[72:] {
			rows = append(rows, [72]byte(d))
		}
	}
	slices.SortFunc(rows, func(a, b [72]byte) int { return bytes.Compare(a[:], b[:]) })
	rows = slices.Compact(rows)
	out := make([]byte, 0, len(rows)*72)
	for _, row := range rows {
		out = append(out, row[:]...)
	}
	return out
}

// Replace whole children only. In a final selection the caller has already
// checked coverage against the live pool. A cached superset is allowed only
// as a proof input and still has to be pruned to the exact output by Prove.
func (t *publicTree) compact(children []v6.Artifact, final bool) []v6.Artifact {
	t.mu.Lock()
	nodes := slices.Clone(t.nodes)
	t.mu.Unlock()
	if len(nodes) == 0 || len(children) < 2 {
		return children
	}
	// A newer superset (or overlapping partial node) must not mask an
	// older exact hit during a reduced-capacity proposal or worker probe.
	// Match only the full union of the supplied, already authorized leaves.
	if final && t.pair != nil && len(children) <= maxColdChildren {
		want := publicUnion(children)
		for _, node := range nodes {
			if bytes.Equal(node.Claims, want) {
				return []v6.Artifact{node}
			}
		}
	}
	pending := slices.Clone(children)
	var out []v6.Artifact
	for _, node := range nodes {
		have := make(map[[72]byte]bool, len(node.Claims)/72)
		for d := node.Claims; len(d) > 0; d = d[72:] {
			have[[72]byte(d)] = true
		}
		var keep, match []v6.Artifact
		for _, a := range pending {
			covered := true
			for d := a.Claims; len(d) > 0; d = d[72:] {
				if !have[[72]byte(d)] {
					covered = false
					break
				}
			}
			if covered {
				match = append(match, a)
			} else {
				keep = append(keep, a)
			}
		}
		if len(match) < 2 {
			continue
		}
		// A rolling 128-claim subtree may overlap a previous payload.
		// Only the final GPU prune may discard these displaced claims.
		// Eight such inputs fit the scheduled 1024-claim bound.
		rolling := final && t.pair != nil && t.pair.stream != nil && len(node.Claims) == streamBytes
		if !rolling && (!final || len(keep) > 0 || len(out) > 0) && !bytes.Equal(publicUnion(match), node.Claims) {
			continue
		}
		out = append(out, node)
		pending = keep
		if len(pending) < 2 {
			break
		}
	}
	return append(out, pending...)
}

// Convert only records covered by a verified node. The remainder stays
// in canonical order. This never fabricates a signature or a leaf proof.
func (t *publicTree) reuseRecords(raw []byte, final bool) ([]byte, []v6.Artifact) {
	var leaves []v6.Artifact
	for d := raw; len(d) > 0; d = d[5718:] {
		leaves = append(leaves, v6.Artifact{Claims: d[:72]})
	}
	combined := t.compact(leaves, final)
	if len(combined) == len(leaves) {
		return raw, nil
	}
	var children []v6.Artifact
	var rest []byte
	for _, a := range combined {
		if len(a.Proof) == 0 {
			rest = append(rest, a.Claims[:5718]...)
		} else {
			children = append(children, a)
		}
	}
	return rest, children
}

func (t *publicTree) prepare(parent context.Context, raw []byte, children []v6.Artifact, prove publicProve) (stats v6.Stats, err error) {
	// Both capacity modes can reuse a pair. Limit small Mode 1 waves to
	// one speculative round and preserve the foreground admission checks.
	small := len(raw) == 0 && len(children) <= maxColdChildren
	if small && t.pair != nil && t.pair.stream != nil || small && !t.warmPairs(children, time.Now()) || len(children) > 64 || len(raw) > maxPreparedClaims*5718 {
		return stats, nil
	}
	t.mu.Lock()
	if t.stop != nil || t.finals > 0 {
		t.mu.Unlock()
		return stats, nil
	}
	ctx, cancel := context.WithCancelCause(parent)
	t.stop = func() { cancel(v6.ErrPairPreempted) }
	t.mu.Unlock()
	defer func() { cancel(nil); t.mu.Lock(); t.stop = nil; t.mu.Unlock() }()
	started := time.Now()
	work := t.compact(children, false)
	if len(raw) > 0 {
		raw, work = t.reuseRecords(raw, false)
	}
	// Two original leaves may be worth staging for a later arrival.
	// Never fold an already compacted two-input frontier again here.
	if len(work) == 1 && len(raw) == 0 || small && len(children) > reducedUnits && len(work) <= reducedUnits {
		return stats, nil
	}
	// Stable grouping across pool iteration order. Use a previously completed
	// prefix again even if the next level was canceled or the pool grew.
	work = slices.Clone(work)
	slices.SortFunc(work, func(a, b v6.Artifact) int { return bytes.Compare(a.Claims, b.Claims) })
	if len(publicUnion(work)) > maxPreparedClaims*72 {
		return stats, nil
	}
	if t.pair != nil && len(raw) == 0 && len(children) > 0 {
		return t.preparePaired(ctx, work, prove, len(children))
	}
	calls := 0
	for len(work) > 1 || len(raw) > 0 {
		if err = ctx.Err(); err != nil {
			return stats, err
		}
		n := min(16, len(work))
		if t.economy != nil && calls == 0 && len(raw) == 0 && len(work) > 16 {
			// Pay the short merge first. Each later call replaces 16 inputs
			// with one. E.g. 64 starts with 4 instead of 16, still five calls.
			n = 2 + (len(work)-2)%15
		}
		var batch []byte
		if len(raw) > 0 {
			// Emit full direct chunks first, then merge their proofs with the prefix.
			size := min(len(raw), 256*5718)
			batch, raw = raw[:size], raw[size:]
			if len(raw) > 0 || len(batch) >= 16*5718 {
				n = 0
			}
		}
		part := work[:n]
		claims := publicUnion(part)
		if len(batch) > 0 {
			var extra []byte
			for d := batch; len(d) > 0; d = d[5718:] {
				extra = append(extra, d[:72]...)
			}
			claims = publicUnion([]v6.Artifact{{Claims: claims}, {Claims: extra}})
		}
		proof, s, e := prove(ctx, claims, batch, part)
		if e != nil {
			return stats, publicError(e)
		}
		if len(proof) == 0 {
			return stats, ErrUnavailable
		}
		node := v6.Artifact{Claims: claims, Proof: bytes.Clone(proof)}
		t.mu.Lock()
		if err = ctx.Err(); err == nil {
			t.nodes = append([]v6.Artifact{node}, t.nodes[:min(len(t.nodes), maxPreparedNodes-1)]...)
		}
		t.mu.Unlock()
		if err != nil {
			return stats, err
		}
		stats.Trees += s.Trees
		stats.Uploaded += s.Uploaded
		stats.Restored += s.Restored
		calls++
		if t.economy != nil {
			slog.Info("P2 verified subtree", "inputs", len(part), "claims", len(claims)/72, "proof_bytes", len(proof), "elapsed_us", time.Since(started).Microseconds(), "proof_sha256", fmtHash(proof))
		}
		work = append(work[n:], node)
	}
	slog.Info("P1 prepared recursive selection", "children", len(children), "calls", calls, "trees", stats.Trees, "elapsed_us", time.Since(started).Microseconds(), "proof_sha256", fmtHash(work[0].Proof))
	return stats, nil
}

func fmtHash(b []byte) string { return types.Hash(sha256.Sum256(b)).Hex()[2:] }

// BudgetPublic keeps the first distinct origins in Builder priority order.
// A full verified tree costs one final prune, even across many origins.
// No decision here substitutes for the post-execution statement check.
func (r *Runner) BudgetPublic(wrappers []*VerifiedWrapper, remaining time.Duration) map[types.Hash]bool {
	keep := map[types.Hash]bool{}
	if remaining < time.Second {
		return keep
	}
	limit := min(maxColdChildren, 1+int((remaining-time.Second)/(300*time.Millisecond)))
	if len(wrappers) > limit && len(wrappers) <= 64 {
		raw, children, err := publicInputs(wrappers)
		if err != nil {
			return keep
		}
		if len(raw) == 0 {
			if len(r.tree.compact(children, true)) <= limit {
				limit = len(wrappers)
			}
		} else if len(children) == 0 {
			if rest, nodes := r.tree.reuseRecords(raw, true); len(rest) == 0 && len(nodes) <= limit {
				limit = len(wrappers)
			}
		}
	}
	for _, w := range wrappers[:min(limit, len(wrappers))] {
		for _, id := range w.IDs() {
			keep[id] = true
		}
	}
	return keep
}
