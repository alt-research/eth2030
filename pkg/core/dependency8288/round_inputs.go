package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"math/big"

	"github.com/eth2030/eth2030/core/types"
)

type roundSource struct {
	origin *VerifiedWrapper
	ids    []types.Hash // Only currently active members of this complete original.
	tie    types.Hash
}

// planRoundInputs orders retained, already authenticated sources, not untrusted
// advertised wrapper sizes. The complete active transaction set is unchanged.
// Every chosen source must add a wanted claim, so there are at most sixteen
// sources for a legal active set, independently of wrapper overlap or fanout.
// The old aggregate comes first; AggregateSelected's exact keep prunes removed
// dependencies. Peer ingress then ranks by newly covered active transactions;
// local user objects rank by their highest newly covered transaction priority
// fee. Shared claims do not require repeated signatures/child verification.
func planRoundInputs(ctx context.Context, active []*VerifiedWrapper, previous *VerifiedWrapper, transactions []*types.Transaction, ext types.FrameExtensions) ([]Artifact, []Signature, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	deps, err := types.BlockDependenciesDraft8288(transactions, ext)
	if err != nil {
		return nil, nil, err
	}
	claims, err := Claims(deps)
	if err != nil {
		return nil, nil, err
	}
	wanted := make(map[Claim]bool, len(claims))
	for _, c := range claims {
		wanted[c] = true
	}
	covered := make(map[Claim]bool, len(claims))
	needs := make(map[types.Hash][]Claim, len(transactions))
	fees := make(map[types.Hash]*big.Int, len(transactions))
	for _, tx := range transactions {
		frame, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			return nil, nil, errors.New("non-Frame active input")
		}
		declarations, err := frame.DependenciesDraft8288()
		if err != nil {
			return nil, nil, err
		}
		needs[tx.Hash()], err = Claims(declarations)
		if err != nil {
			return nil, nil, err
		}
		fees[tx.Hash()] = new(big.Int)
		if tip := tx.GasTipCap(); tip != nil {
			fees[tx.Hash()].Set(tip)
		}
	}
	var children []Artifact
	var direct []Signature
	useful := func(v *VerifiedWrapper) bool {
		for _, d := range v.deps {
			c := Claim{Key: [32]byte(d.VerificationKeyHash), Message: [32]byte(d.DataHash)}
			if wanted[c] && !covered[c] {
				return true
			}
		}
		return false
	}
	add := func(v *VerifiedWrapper) {
		c, d := v.ProvingInputs()
		children = append(children, c...)
		for _, s := range d {
			if wanted[s.Claim] && !covered[s.Claim] {
				direct = append(direct, s)
				covered[s.Claim] = true
			}
		}
		for _, dep := range v.deps {
			c := Claim{Key: [32]byte(dep.VerificationKeyHash), Message: [32]byte(dep.DataHash)}
			if wanted[c] {
				covered[c] = true
			}
		}
	}
	if prior := previous.Origin(); prior != nil && useful(prior) {
		add(prior)
	}
	groups := make(map[*VerifiedWrapper]*roundSource)
	for _, view := range active {
		origin := view.Origin()
		if origin == nil || len(view.ids) == 0 {
			return nil, nil, errors.New("unverified or empty round input")
		}
		source := groups[origin]
		if source == nil {
			source = &roundSource{origin: origin, tie: view.ids[0]}
			groups[origin] = source
		}
		for _, id := range view.ids {
			if _, ok := fees[id]; !ok {
				return nil, nil, errors.New("round input identity mismatch")
			}
			source.ids = append(source.ids, id)
			if bytes.Compare(id[:], source.tie[:]) < 0 {
				source.tie = id
			}
		}
	}
	score := func(s *roundSource) (int, *big.Int) {
		count, tip := 0, new(big.Int)
		for _, id := range s.ids {
			missing := false
			for _, c := range needs[id] {
				if !covered[c] {
					missing = true
					break
				}
			}
			if missing {
				count++
				if fees[id].Cmp(tip) > 0 {
					tip.Set(fees[id])
				}
			}
		}
		return count, tip
	}
	// No peer-controlled round timestamp/priority field participates in this
	// order. Recompute marginal contributions after each source is selected.
	for _, peers := range []bool{true, false} {
		for {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			var best *roundSource
			bestCount, bestFee := -1, new(big.Int)
			for _, s := range groups {
				if s.origin.peer != peers || !useful(s.origin) {
					continue
				}
				count, fee := score(s)
				better := best == nil
				if best != nil {
					if peers {
						better = count > bestCount || (count == bestCount && bytes.Compare(s.tie[:], best.tie[:]) < 0)
					} else {
						better = fee.Cmp(bestFee) > 0 || (fee.Cmp(bestFee) == 0 && bytes.Compare(s.tie[:], best.tie[:]) < 0)
					}
				}
				if better {
					best, bestCount, bestFee = s, count, fee
				}
			}
			if best == nil {
				break
			}
			add(best.origin)
			delete(groups, best.origin)
		}
	}
	if len(covered) != len(wanted) {
		return nil, nil, ErrUnavailable
	}
	return children, direct, nil
}
