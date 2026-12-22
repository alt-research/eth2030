package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

// Snapshot the original sealed inputs, even when a journal restored only a
// subset. A child is indivisible until the guest proves the new selection.
func publicInputs(wrappers []*VerifiedWrapper) ([]byte, []v6.Artifact, error) {
	seen := map[*VerifiedWrapper]bool{}
	direct := map[[72]byte][]byte{}
	var children []v6.Artifact
	for _, w := range wrappers {
		o := w.Origin()
		if o == nil || o.public == nil {
			return nil, nil, ErrUnavailable
		}
		if seen[o] {
			continue
		}
		seen[o] = true
		if a := o.public.child; len(a.Proof) != 0 {
			children = append(children, a)
		}
		for d := o.public.records; len(d) > 0; d = d[5718:] {
			direct[[72]byte(d)] = d[:5718]
		}
	}
	keys := make([][72]byte, 0, len(direct))
	for k := range direct {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b [72]byte) int { return bytes.Compare(a[:], b[:]) })
	records := make([]byte, 0, len(keys)*5718)
	for _, k := range keys {
		records = append(records, direct[k]...)
	}
	return records, children, nil
}

// Track both foreground and background paired work. Runner shutdown must
// cancel a blocked partner before waiting for either client's transport.
func (r *Runner) pairedJob(parent context.Context) (context.Context, func(), error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := parent.Err(); err != nil {
		return nil, nil, err
	}
	if r.closed || r.ctx.Err() != nil {
		return nil, nil, context.Canceled
	}
	r.jobs.Add(1)
	job, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(r.ctx, cancel)
	return job, func() { stop(); cancel(); r.jobs.Done() }, nil
}

func (r *Runner) PreparePublic(ctx context.Context, wrappers []*VerifiedWrapper) (v6.Stats, error) {
	var stats v6.Stats
	if !r.IsPublic() {
		return stats, ErrUnavailable
	}
	if r.PairedPublic() {
		job, finish, err := r.pairedJob(ctx)
		if err != nil {
			return stats, err
		}
		defer finish()
		ctx = job
	}
	records, children, e := publicInputs(wrappers)
	if e == nil && r.tree != nil && (len(records) == 0 || len(children) == 0 && len(records) > maxColdChildren*16*5718 && len(records) <= maxPreparedClaims*5718) {
		return r.tree.prepare(ctx, records, children, r.public.Prove)
	}
	if e != nil || len(records) == 0 {
		return stats, e
	}
	stats, e = r.public.Prepare(ctx, records)
	return stats, publicError(e)
}

// Execution may have reduced a planned exact selection to a strict
// subset. While the worker is recovering allow only a local exact hit.
// The normal client still revalidates the child and its statement.
func (p *publicPair) foregroundProof(prove publicProve) publicProve {
	return func(ctx context.Context, output, raw []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
		// Recheck after execution and compaction. Capacity or the set of
		// usable subtrees can change between planning and submission.
		limit := p.limit(time.Now())
		if limit == reducedUnits && len(children)+(len(raw)/5718+15)/16 > limit {
			return nil, v6.Stats{}, ErrUnavailable
		}
		if limit == 0 {
			if len(raw) != 0 || len(children) != 1 || !bytes.Equal(output, children[0].Claims) {
				return nil, v6.Stats{}, ErrUnavailable
			}
		}
		proof, stats, err := prove(ctx, output, raw, children)
		if err != nil && len(raw) == 0 && len(children) == reducedUnits {
			return p.handoff(ctx, output, children, stats, err)
		}
		return proof, stats, err
	}
}

func (r *Runner) AggregatePublic(ctx context.Context, txs []*types.Transaction, ext types.FrameExtensions, wrappers []*VerifiedWrapper) ([]byte, error) {
	if !ext.Dependency8288 || ext.ProofClaimsRevision != types.Public8288Revision {
		return nil, ErrRejected
	}
	entries, e := publicEntries(txs, ext)
	if e != nil {
		return nil, e
	}
	if len(entries) == 0 {
		return []byte{}, nil
	}
	if !r.IsPublic() {
		return nil, ErrUnavailable
	}
	if r.PairedPublic() {
		job, finish, err := r.pairedJob(ctx)
		if err != nil {
			return nil, err
		}
		defer finish()
		ctx = job
	}
	output, e := v6.Project(entries)
	if e != nil {
		return nil, ErrRejected
	}
	records, children, e := publicInputs(wrappers)
	if e != nil {
		return nil, e
	}
	if r.tree != nil {
		defer r.tree.foreground()()
	}
	prove := r.public.Prove
	var primaryPair, routeFailed bool
	if r.PairedPublic() {
		prove = r.tree.pair.foregroundProof(func(job context.Context, out, raw []byte, inputs []v6.Artifact) ([]byte, v6.Stats, error) {
			proof, stats, err := r.public.Prove(job, out, raw, inputs)
			// Observe the primary before a successful secondary can mask a
			// route failure. Never turn an ambiguous reply into a retry.
			routeFailed = routeFailed || errors.Is(err, v6.ErrRouteNotStarted) ||
				errors.Is(err, v6.ErrAggregateUnavailable) || errors.Is(err, v6.ErrAggregateUnconfirmed)
			primaryPair = err == nil && len(inputs) == reducedUnits && len(raw) == 0 &&
				stats.Trees > 0 && !stats.SmallCPU && !stats.LocalHit && !stats.RemoteHit
			return proof, stats, err
		})
	}
	start := time.Now()
	proof, err := aggregateWithTree(ctx, output, records, children, prove, r.tree)
	if r.PairedPublic() && len(records) == 0 && len(children) >= 2 {
		now := time.Now()
		if end, ok := ctx.Deadline(); ok && end.After(start) {
			// A socket deadline can race the context timer. A canceled
			// branch or already-expired candidate must not create work.
			recoverable := err != nil && ctx.Err() != context.Canceled && RetryPublicPair(err) &&
				(!now.Before(end) || errors.Is(err, v6.ErrAggregateUnavailable))
			if ctx.Err() != context.Canceled && (err == nil || recoverable || routeFailed) {
				r.tree.pair.observeFinal(now, now.Sub(start), end.Sub(start), recoverable || routeFailed, primaryPair && err == nil)
			}
			if recoverable {
				r.recoverPublicPair(children, r.public.RecoverPair)
			}
		}
	}
	if r.EconomicPublic() && err != nil && ctx.Err() == context.DeadlineExceeded {
		r.tree.economy.backoff(time.Now())
	}
	return proof, err
}

// A changed block candidate may remove complete origins as well as individual
// transactions. Only sealed, already admitted inputs reach this function.
// Keep the direct inventory intact for PRE3 reuse. For Mode 1, discard
// redundant origins, never trim the statement of a retained proof in place.
func aggregateSelection(ctx context.Context, output, records []byte, children []v6.Artifact,
	prove publicProve) ([]byte, error) {
	return aggregateWithTree(ctx, output, records, children, prove, nil)
}
func aggregateWithTree(ctx context.Context, output, records []byte, children []v6.Artifact, prove publicProve, tree *publicTree) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	missing := make(map[[72]byte]bool, len(output)/72)
	for d := output; len(d) > 0; d = d[72:] {
		missing[[72]byte(d)] = true
	}
	for d := records; len(d) > 0; d = d[5718:] {
		delete(missing, [72]byte(d))
	}
	var needed []v6.Artifact
	for _, a := range children {
		// An exact match already covers the whole candidate. Prove still
		// performs local verification before returning its bytes.
		if bytes.Equal(output, a.Claims) {
			proof, _, err := prove(ctx, output, nil, []v6.Artifact{a})
			return proof, publicError(err)
		}
		before := len(missing)
		for d := a.Claims; len(d) > 0; d = d[72:] {
			delete(missing, [72]byte(d))
		}
		if len(missing) < before {
			needed = append(needed, a)
		}
	}
	if len(missing) != 0 {
		return nil, ErrUnavailable
	}
	children = needed
	if tree != nil && len(records) == 0 {
		children = tree.compact(children, true)
	} else if tree != nil && len(children) == 0 && len(records) <= maxPreparedClaims*5718 {
		records, children = tree.reuseRecords(records, true)
	}
	// Reduce oversized recursive requests in locally checked groups. Retain
	// only the intersection of each group and the builder's final statement.
	intersect := func(group []v6.Artifact, raw []byte) []byte {
		have := map[[72]byte]bool{}
		for _, a := range group {
			for d := a.Claims; len(d) > 0; d = d[72:] {
				have[[72]byte(d)] = true
			}
		}
		for d := raw; len(d) > 0; d = d[5718:] {
			have[[72]byte(d)] = true
		}
		var keep []byte
		for d := output; len(d) > 0; d = d[72:] {
			if have[[72]byte(d)] {
				keep = append(keep, d[:72]...)
			}
		}
		return keep
	}
	for len(children) > 16 || len(children) > 0 && len(records) > 256*5718 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var group []v6.Artifact
		var raw []byte
		if len(records) > 256*5718 {
			raw, records = records, nil
		} else {
			group, children = children[:16], children[16:]
		}
		keep := intersect(group, raw)
		if len(keep) == 0 {
			continue
		}
		proof, _, e := prove(ctx, keep, raw, group)
		if e != nil {
			return nil, publicError(e)
		}
		children = append(children, v6.Artifact{Claims: keep, Proof: proof})
	}
	proof, _, e := prove(ctx, output, records, children)
	return proof, publicError(e)
}
