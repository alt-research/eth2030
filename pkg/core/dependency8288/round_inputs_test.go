package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func priorityFixture(t *testing.T, tag byte, tip int64, peer, recursive bool, nonce uint64, messages ...byte) *VerifiedWrapper {
	t.Helper()
	w := Wrapper{}
	for i, message := range messages {
		wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{message}}, nonce+uint64(i), 1)
		tx, err := decodeOwnedTransaction(wire)
		if err != nil {
			t.Fatal(err)
		}
		tx.Inner().(*types.FrameTx8141).Fees.MaxPriorityFeePerGas = big.NewInt(tip)
		wire, err = tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		w.Transactions = append(w.Transactions, wire)
		w.Dependencies = append(w.Dependencies, deps...)
	}
	w.Dependencies = types.SortDependencies8504(w.Dependencies)
	if recursive {
		w.Mode, w.Proof = 1, []byte{tag}
	} else {
		for range w.Dependencies {
			signature := make([]byte, 7740)
			signature[0] = tag
			w.DirectProofs = append(w.DirectProofs, signature)
		}
	}
	raw, err := EncodeWrapper(w)
	if err != nil {
		t.Fatal(err)
	}
	v, err := VerifyWrapper(t.Context(), raw, extensions(), nil, new(faultBackend))
	if err != nil {
		t.Fatal(err)
	}
	if peer {
		v, err = v.AsPeerInput()
		if err != nil {
			t.Fatal(err)
		}
	}
	return v
}

func planFixture(t *testing.T, active []*VerifiedWrapper, previous *VerifiedWrapper) ([]Artifact, []Signature) {
	t.Helper()
	var transactions []*types.Transaction
	for _, view := range active {
		txs, err := view.Transactions()
		if err != nil {
			t.Fatal(err)
		}
		transactions = append(transactions, txs...)
	}
	c, d, err := planRoundInputs(t.Context(), active, previous, transactions, extensions())
	if err != nil {
		t.Fatal(err)
	}
	return c, d
}

func TestRoundInputPriorityOwnPeerMarginalTransactionsThenUserFee(t *testing.T) {
	own := priorityFixture(t, 1, 0, false, true, 1, 1)
	small := priorityFixture(t, 2, 100, true, true, 10, 2)
	large := priorityFixture(t, 3, 0, true, true, 20, 3, 4)
	high := priorityFixture(t, 4, 20, false, true, 30, 5)
	low := priorityFixture(t, 5, 1, false, true, 40, 6)
	shared := priorityFixture(t, 6, 1000, false, true, 50, 1)
	active := []*VerifiedWrapper{low, shared, small, high, large, own}
	for i := 0; i < 12; i++ {
		children, direct := planFixture(t, active, own)
		var order []byte
		for _, child := range children {
			order = append(order, child.Proof[0])
		}
		if !bytes.Equal(order, []byte{1, 3, 2, 4, 5}) || len(direct) != 0 {
			t.Fatal("input priority or redundant-proof elimination differs", order)
		}
		active = append(active[1:], active[0])
	}
}

func TestRoundPeerMarginalCountIsRecomputedAfterSharedClaims(t *testing.T) {
	first := priorityFixture(t, 1, 0, true, true, 1, 1, 2, 3)
	overlapped := priorityFixture(t, 2, 0, true, true, 10, 2, 4)
	novel := priorityFixture(t, 3, 0, true, true, 20, 5, 6)
	children, _ := planFixture(t, []*VerifiedWrapper{overlapped, novel, first}, nil)
	var order []byte
	for _, child := range children {
		order = append(order, child.Proof[0])
	}
	if !bytes.Equal(order, []byte{1, 3, 2}) {
		t.Fatal("static advertised wrapper size replaced marginal active contribution", order)
	}
}

func TestRoundDirectInputsFollowUserFeeAndShareOneSignaturePerClaim(t *testing.T) {
	low := priorityFixture(t, 1, 1, false, false, 1, 1)
	high := priorityFixture(t, 2, 20, false, false, 2, 2)
	shared := priorityFixture(t, 3, 100, false, false, 3, 1)
	children, direct := planFixture(t, []*VerifiedWrapper{low, high, shared}, nil)
	if len(children) != 0 || len(direct) != 2 || direct[0].Signature[0] != 3 || direct[1].Signature[0] != 2 {
		t.Fatal("direct fees or duplicate-claim selection differ", direct)
	}
	direct[0].Signature[0] ^= 1
	_, fresh := planFixture(t, []*VerifiedWrapper{low, high, shared}, nil)
	if fresh[0].Signature[0] != 3 {
		t.Fatal("planned bytes alias sealed inputs")
	}
}

func TestPeerProvenanceCannotMintAuthorityOrAlterWireAndSubsetScope(t *testing.T) {
	v, _ := journalFixture(t)
	before, err := v.CompleteWire()
	if err != nil {
		t.Fatal(err)
	}
	peer, err := v.AsPeerInput()
	if err != nil || v.peer || !peer.peer {
		t.Fatal("provenance mutated original", err)
	}
	after, err := peer.CompleteWire()
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("provenance changed RLP", err)
	}
	restored, err := VerifyWrapper(t.Context(), after, extensions(), nil, new(faultBackend))
	if err != nil || restored.peer {
		t.Fatal("wire/journal replay invented peer provenance", err)
	}
	subset, err := peer.Select(peer.IDs()[:1])
	if err != nil || !subset.Origin().peer {
		t.Fatal("subset lost peer source", err)
	}
	again, err := subset.AsPeerInput()
	if err != nil || len(again.IDs()) != 1 || len(again.Origin().IDs()) != 2 {
		t.Fatal("subset relabeled as complete", err)
	}
	for _, invalid := range []*VerifiedWrapper{nil, {}} {
		if _, err := invalid.AsPeerInput(); err == nil {
			t.Fatal("provenance minted authority")
		}
	}
	transactions, err := v.Transactions()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err = planRoundInputs(ctx, []*VerifiedWrapper{v}, nil, transactions, extensions()); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled planner did work", err)
	}
	if _, _, err = planRoundInputs(t.Context(), []*VerifiedWrapper{v}, nil, nil, extensions()); err == nil {
		t.Fatal("wire/identity mismatch accepted")
	}
}
