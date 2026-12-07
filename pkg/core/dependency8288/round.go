package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"sort"

	"github.com/eth2030/eth2030/core/types"
)

// BuildRound consumes the entire current active set. Previous exact recursive
// material has priority; stale dependencies are pruned by AggregateSelected.
// Empty pools produce no wrapper (the draft defines no empty recursive proof).
func BuildRound(ctx context.Context, native NativeBackend, active []*VerifiedWrapper, ext types.FrameExtensions, previous *VerifiedWrapper) (*VerifiedWrapper, error) {
	if len(active) == 0 {
		return nil, nil
	}
	if len(active) > MaxWrapperTransactions {
		return nil, errors.New("active transaction budget")
	}
	var children []Artifact
	var direct []Signature
	seenOrigins := make(map[*VerifiedWrapper]bool)
	addOrigin := func(v *VerifiedWrapper) {
		origin := v.Origin()
		if origin == nil || seenOrigins[origin] {
			return
		}
		seenOrigins[origin] = true
		c, d := origin.ProvingInputs()
		children = append(children, c...)
		direct = append(direct, d...)
	}
	addOrigin(previous)
	wires := make(map[types.Hash][]byte)
	for _, view := range active {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if view == nil || !view.valid {
			return nil, errors.New("active view lacks native authority")
		}
		addOrigin(view)
		for _, id := range view.IDs() {
			if _, ok := wires[id]; ok {
				return nil, errors.New("duplicate active transaction")
			}
			wire, ok := view.Wire(id)
			if !ok {
				return nil, errors.New("active wire unavailable")
			}
			wires[id] = wire
		}
	}
	if len(wires) > MaxWrapperTransactions {
		return nil, errors.New("active transaction budget")
	}
	ids := make([]types.Hash, 0, len(wires))
	for id := range wires {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
	wrapper := Wrapper{Mode: 1}
	var transactions []*types.Transaction
	for _, id := range ids {
		wire := wires[id]
		tx, err := decodeOwnedTransaction(wire)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
		wrapper.Transactions = append(wrapper.Transactions, wire)
	}
	deps, err := types.BlockDependenciesDraft8288(transactions, ext)
	if err != nil {
		return nil, err
	}
	if len(deps) > MaxWrapperDependencies {
		return nil, errors.New("active dependency budget")
	}
	wrapper.Dependencies = deps
	wrapper.Proof, err = AggregateSelected(ctx, native, transactions, ext, children, direct)
	if err != nil {
		return nil, err
	}
	raw, err := EncodeWrapper(wrapper)
	if err != nil {
		return nil, err
	}
	return VerifyWrapper(ctx, raw, ext, nil, native)
}

// SameActive compares exact immutable transaction IDs, independently of proof
// encoding and head number. IDs bind all transaction witness bytes.
func SameActive(round *VerifiedWrapper, active []*VerifiedWrapper) bool {
	if round == nil || !round.valid {
		return false
	}
	ids := make(map[types.Hash]bool, len(round.ids))
	for _, view := range active {
		if view == nil || !view.valid {
			return false
		}
		for _, id := range view.ids {
			if ids[id] {
				return false
			}
			ids[id] = true
		}
	}
	if len(ids) != len(round.ids) {
		return false
	}
	for _, id := range round.ids {
		if !ids[id] {
			return false
		}
	}
	return true
}
