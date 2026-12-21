package dependency8288

import "context"

// AggregationRoundContext marks selected mempool work with its round deadline.
func AggregationRoundContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, proverPriorityKey{}, "round")
}

func (r *Runner) provingQuantum() int {
	if r.prover == nil || r.prover.version != IncrementalProverVersion {
		return 512
	}
	r.prover.hintsMu.Lock()
	defer r.prover.hintsMu.Unlock()
	if r.prover.quantum == 0 {
		return 64
	}
	return r.prover.quantum
}

// proveTree preserves the logical native input limits while composing smaller
// transport units. Every intermediate is independently verified by Prove.
func (r *Runner) proveTree(ctx context.Context, children []Artifact, raw []Signature, keep []Claim) (Artifact, error) {
	quantum := r.provingQuantum()
	fanin := quantum / 16
	var jobs []selectedProofJob
	for offset := 0; offset < len(raw); offset += quantum {
		jobs = append(jobs, selectedProofJob{direct: raw[offset:min(len(raw), offset+quantum)]})
	}
	generated, err := proveSelectedJobs(ctx, r, jobs)
	if err != nil {
		return Artifact{}, err
	}
	active := append(append([]Artifact(nil), children...), generated...)
	for len(active) > fanin {
		jobs = nil
		for offset := 0; offset < len(active); offset += fanin {
			jobs = append(jobs, selectedProofJob{children: active[offset:min(len(active), offset+fanin)]})
		}
		active, err = proveSelectedJobs(ctx, r, jobs)
		if err != nil {
			return Artifact{}, err
		}
	}
	return r.Prove(ctx, active, nil, keep)
}
