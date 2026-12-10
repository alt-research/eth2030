package dependency8288

import (
	"context"
	"fmt"
	"sync"

	"github.com/eth2030/eth2030/core/types"
)

// AggregateSelected consumes retained verified children and direct signatures,
// and publishes exactly the final selection. No missing raw signature fallback
// exists for aggregate-only inputs. Large input counts are recursively batched
// within native per-job bounds; discards are removed in every intermediate.
func AggregateSelected(ctx context.Context, native NativeBackend, transactions []*types.Transaction, ext types.FrameExtensions, children []Artifact, direct []Signature) ([]byte, error) {
	deps, err := types.BlockDependenciesDraft8288(transactions, ext)
	if err != nil {
		return nil, err
	}
	if len(deps) == 0 {
		return []byte{}, nil
	}
	if native == nil {
		return nil, ErrUnavailable
	}
	keep, err := Claims(deps)
	if err != nil {
		return nil, err
	}
	keep, err = CanonicalClaims(keep)
	if err != nil {
		return nil, err
	}
	// A retained aggregate already proving exactly this selection needs no
	// fresh proof. Reverify it locally; prover downtime is not verifier downtime.
	for _, child := range children {
		claims, err := CanonicalClaims(child.Claims)
		if err != nil || len(claims) != len(keep) {
			continue
		}
		same := true
		for i, c := range keep {
			if claims[i] != c {
				same = false
				break
			}
		}
		if !same {
			continue
		}
		if err = native.Verify(ctx, child.Proof, keep); err != nil {
			return nil, err
		}
		digest, err := DependenciesHash(deps)
		if err != nil {
			return nil, err
		}
		if err = native.VerifyHeader(ctx, child.Proof, digest); err != nil {
			return nil, err
		}
		return append([]byte(nil), child.Proof...), nil
	}
	wanted := make(map[Claim]struct{}, len(keep))
	for _, c := range keep {
		wanted[c] = struct{}{}
	}
	var active []Artifact
	for _, child := range children {
		useful := false
		for _, c := range child.Claims {
			if _, ok := wanted[c]; ok {
				useful = true
				break
			}
		}
		if useful {
			active = append(active, child)
		}
	}
	var signatures []Signature
	seen := make(map[Claim]struct{})
	for _, s := range direct {
		if _, ok := wanted[s.Claim]; !ok {
			continue
		}
		if _, ok := seen[s.Claim]; ok {
			continue
		}
		seen[s.Claim] = struct{}{}
		signatures = append(signatures, s)
	}
	if prepared, ok := native.(interface {
		PreparedInputs([]Artifact, []Signature, []Claim) ([]Artifact, []Signature)
	}); ok {
		active, signatures = prepared.PreparedInputs(active, signatures, keep)
		// A partial cache substitution must not discard an unknown raw
		// witness or another child merely because one proof covers keep.
		if len(active) == 1 && len(signatures) == 0 {
			a := active[0]
			if samePreparedClaims(a.Claims, keep) {
				if err := native.Verify(ctx, a.Proof, keep); err != nil {
					return nil, err
				}
				digest, err := DependenciesHash(deps)
				if err != nil {
					return nil, err
				}
				if err = native.VerifyHeader(ctx, a.Proof, digest); err != nil {
					return nil, err
				}
				return append([]byte(nil), a.Proof...), nil
			}
		}
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		if len(active) <= 16 && len(signatures) <= 256 {
			artifact, err := native.Prove(ctx, active, signatures, keep)
			if err != nil {
				return nil, err
			}
			if err = native.Verify(ctx, artifact.Proof, keep); err != nil {
				return nil, fmt.Errorf("%w: selected proof failed verification: %v", ErrUnavailable, err)
			}
			digest, err := DependenciesHash(deps)
			if err != nil {
				return nil, err
			}
			if err = native.VerifyHeader(ctx, artifact.Proof, digest); err != nil {
				return nil, err
			}
			return artifact.Proof, nil
		}
		var next []Artifact
		var jobs []selectedProofJob
		for len(active) > 0 || len(signatures) > 0 {
			nc, ns := min(16, len(active)), min(256, len(signatures))
			cs, ds := active[:nc], signatures[:ns]
			covered := make(map[Claim]struct{})
			for _, a := range cs {
				for _, c := range a.Claims {
					if _, ok := wanted[c]; ok {
						covered[c] = struct{}{}
					}
				}
			}
			for _, s := range ds {
				covered[s.Claim] = struct{}{}
			}
			var subset []Claim
			for c := range covered {
				subset = append(subset, c)
			}
			subset, _ = CanonicalClaims(subset)
			jobs = append(jobs, selectedProofJob{cs, ds, subset})
			active, signatures = active[nc:], signatures[ns:]
		}
		var err error
		next, err = proveSelectedJobs(ctx, native, jobs)
		if err != nil {
			return nil, err
		}
		active = next
	}
}

type selectedProofJob struct {
	children []Artifact
	direct   []Signature
	keep     []Claim
}

func proveSelectedJobs(ctx context.Context, native NativeBackend, jobs []selectedProofJob) ([]Artifact, error) {
	concurrency := 1
	if capable, ok := native.(interface{ ProvingConcurrency() int }); ok {
		concurrency = max(1, min(2, capable.ProvingConcurrency()))
	}
	results := make([]Artifact, len(jobs))
	failures := make([]error, len(jobs))
	if concurrency == 1 {
		for i, job := range jobs {
			artifact, err := native.Prove(ctx, job.children, job.direct, job.keep)
			if err != nil {
				return nil, err
			}
			results[i] = artifact
		}
		return results, nil
	}
	for offset := 0; offset < len(jobs); offset += concurrency {
		var group sync.WaitGroup
		for i := offset; i < min(len(jobs), offset+concurrency); i++ {
			group.Add(1)
			go func() {
				defer group.Done()
				j := jobs[i]
				results[i], failures[i] = native.Prove(ctx, j.children, j.direct, j.keep)
			}()
		}
		group.Wait()
		for i := offset; i < min(len(jobs), offset+concurrency); i++ {
			if failures[i] != nil {
				return nil, failures[i]
			}
		}
	}
	return results, nil
}
