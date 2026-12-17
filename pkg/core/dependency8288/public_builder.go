package dependency8288

import (
	"bytes"
	"context"
	"slices"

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
func (r *Runner) PreparePublic(ctx context.Context, wrappers []*VerifiedWrapper) (v6.Stats, error) {
	var stats v6.Stats
	if !r.IsPublic() {
		return stats, ErrUnavailable
	}
	records, _, e := publicInputs(wrappers)
	if e != nil || len(records) == 0 {
		return stats, e
	}
	stats, e = r.public.Prepare(ctx, records)
	return stats, publicError(e)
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
	output, e := v6.Project(entries)
	if e != nil {
		return nil, ErrRejected
	}
	records, children, e := publicInputs(wrappers)
	if e != nil {
		return nil, e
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
		proof, _, e := r.public.Prove(ctx, keep, raw, group)
		if e != nil {
			return nil, publicError(e)
		}
		children = append(children, v6.Artifact{Claims: keep, Proof: proof})
	}
	if !bytes.Equal(intersect(children, records), output) {
		return nil, ErrUnavailable
	}
	proof, _, e := r.public.Prove(ctx, output, records, children)
	return proof, publicError(e)
}
