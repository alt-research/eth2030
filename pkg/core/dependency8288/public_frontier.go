package dependency8288

import (
	"bytes"
	"slices"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

// A verified pair can straddle the fee frontier. Look for a better complete
// selection among the first five origins while retaining the original oldest
// origin and every due transaction selected by the ordinary plan. A partial,
// overlapping or displaced leaf is never a source of extra authorization.
func (t *publicTree) pairedAlternative(ws []*VerifiedWrapper, live map[types.Hash][]types.PublicDependency,
	ages map[types.Hash]time.Duration, target time.Duration, gasLimit uint64, budgets map[types.Hash]types.FrameGasBudget,
	sizes [6]int, best economicChoice, keep map[types.Hash]bool, limit int, deadline time.Time) (economicChoice, map[types.Hash]bool) {
	if len(ws) < 3 || best.claims > 48 || time.Until(deadline) < 250*time.Millisecond {
		return best, keep
	}
	t.mu.Lock()
	cached := len(t.nodes) > 0
	t.mu.Unlock()
	if !cached {
		return best, keep
	}
	ws = ws[:min(len(ws), maxColdChildren)]
	// Only consider complete 16-user leaves. Resolve the original claims
	// against the live snapshot, including after a reorg or journal replay.
	var usable uint
	all := make(map[types.Hash]bool)
	for i, w := range ws {
		o := w.Origin()
		if o == nil || o.public == nil || len(o.ids) != 16 || len(o.public.records) != 0 || len(o.public.child.Proof) == 0 {
			continue
		}
		var rows []types.PublicDependency
		for _, id := range o.ids {
			if len(live[id]) != 1 || all[id] || budgets[id].StateReservation != 0 {
				return best, keep
			}
			all[id] = true
			rows = append(rows, live[id][0])
		}
		want, err := v6.Project(types.PublicUnion(rows))
		if err != nil || len(want) != 16*72 || !bytes.Equal(want, o.public.child.Claims) {
			return best, keep
		}
		usable |= 1 << i
	}
	// Two feasible triples can have the same foreground cost but leave
	// very different residual proofs. Price the entire two-block selection
	// only when all four leaves are independent and complete. Never
	// use a partial inventory to predict a singleton.
	full := len(ws) == 4 && usable == 15 && len(live) == 64
	seen := map[types.PublicDependency]bool{}
	for id := range all {
		row := live[id][0]
		if seen[row] {
			return best, keep
		}
		seen[row] = true
	}
	score := func(c economicChoice, ids map[types.Hash]bool) int {
		if full && (c.claims == 32 || c.claims == 48) && len(ids) == c.claims {
			var tail []v6.Artifact
			for _, w := range ws {
				o := w.Origin()
				kept := 0
				for _, id := range o.ids {
					if ids[id] {
						kept++
					}
				}
				if kept == 0 {
					tail = append(tail, o.public.child)
				} else if kept != 16 {
					return c.saved()
				}
			}
			return c.saved() + tailSavings(t, tail, sizes)
		}
		return c.saved()
	}
	// Only the original plan establishes mandatory due IDs. Earlier
	// alternatives must not block a better match later in the search.
	required := keep
	bestScore := score(best, keep)
	// A two-leaf alternative must be exact. For three leaves, a verified
	// subtree must reduce the call to two inputs. Prefer the original plan
	// on ties, including a cheaper verified hit.
	for i := 1; i < len(ws); i++ {
		for j := i; j < len(ws); j++ {
			mask := uint(1 | 1<<i | 1<<j)
			if mask&usable != mask || time.Until(deadline) < 250*time.Millisecond {
				continue
			}
			var ids []types.Hash
			var parts []v6.Artifact
			rows := map[types.PublicDependency]bool{}
			remaining, extra := gasLimit, uint64(0)
			due := 0
			for k, w := range ws {
				if mask&(1<<k) == 0 {
					continue
				}
				o := w.Origin()
				parts = append(parts, o.public.child)
				for _, id := range o.ids {
					b := budgets[id]
					floor := max(b.Intrinsic, b.CalldataFloor)
					if floor > remaining {
						remaining = 0
						break
					}
					remaining -= floor
					extra = max(extra, b.ExecutionReservation-floor)
					ids = append(ids, id)
					rows[live[id][0]] = true
					if ages[id] >= target {
						due++
					}
				}
			}
			if len(rows) != 16*len(parts) || remaining < extra || due < best.due {
				continue
			}
			c := t.estimate(parts, nil, rows, sizes, len(parts))
			c.due = due
			if (i == j && !c.exact) || (!c.exact && c.work > limit) || !c.fits(time.Until(deadline)) ||
				(due == 0 && c.saved() <= 0) {
				continue
			}
			retained := true
			for id := range required {
				if ages[id] >= target && !slices.Contains(ids, id) {
					retained = false
					break
				}
			}
			if !retained {
				continue
			}
			candidate := make(map[types.Hash]bool, len(ids))
			for _, id := range ids {
				candidate[id] = true
			}
			value := score(c, candidate)
			if due == best.due && (value < bestScore || value == bestScore && c.cost >= best.cost) {
				continue
			}
			best, keep, bestScore = c, candidate, value
		}
	}
	return best, keep
}

// Exact residual nodes require no recursive proof. A cached superset still
// requires pruning, so use the observed price for the residual claim count.
func tailSavings(t *publicTree, tail []v6.Artifact, sizes [6]int) int {
	n := 16 * len(tail)
	if len(tail) == 1 {
		return n*rawSignatureBytes - len(tail[0].Proof)
	}
	if nodes := t.compact(tail, true); len(nodes) == 1 && bytes.Equal(nodes[0].Claims, publicUnion(tail)) {
		return n*rawSignatureBytes - len(nodes[0].Proof)
	}
	return n*rawSignatureBytes - projectedBytes(sizes, n)
}
