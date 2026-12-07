package dependency8288

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestBlockStatementAvailabilityAndSealedCoverage(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	tx, err := decodeOwnedTransaction(wire)
	if err != nil {
		t.Fatal(err)
	}
	base := types.NewBlock(&types.Header{Number: big.NewInt(1), Difficulty: new(big.Int)}, &types.Body{Transactions: []*types.Transaction{tx}})
	block, err := AttachPayloadProof(base, []byte{1}, extensions())
	if err != nil {
		t.Fatal(err)
	}
	b := new(faultBackend)
	v, err := VerifyBlock(t.Context(), b, block, extensions())
	if err != nil || b.calls != 1 || !v.MatchesCommitments(block.Header()) || !v.AuthorizesFrame(tx.Inner().(*types.FrameTx8141)) {
		t.Fatal("valid block binding", err, b.calls)
	}
	header := block.Header()
	header.Time++
	if v.MatchesCommitments(header) {
		t.Fatal("unrelated header authorized")
	}
	other, _, _ := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 1, 1)
	otherTx, _ := decodeOwnedTransaction(other)
	if v.AuthorizesFrame(otherTx.Inner().(*types.FrameTx8141)) || new(Verified).AuthorizesFrame(tx.Inner().(*types.FrameTx8141)) {
		t.Fatal("unrelated/zero token authorized")
	}
	missing := types.NewBlock(block.Header(), block.Body())
	if _, err = VerifyBlock(t.Context(), b, missing, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing proof misclassified", err)
	}
	if _, err = VerifyBlock(t.Context(), nil, block, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing verifier misclassified", err)
	}
	corrupt, _ := block.WithDependencyProof8288([]byte{2})
	if _, err = VerifyBlock(t.Context(), b, corrupt, extensions()); !errors.Is(err, ErrRejected) {
		t.Fatal("corrupt proof hash accepted", err)
	}
	header = block.Header()
	digest, _ := DependenciesHash(deps)
	digest[0] ^= 1
	header.BlockDepsHash = &digest
	if _, err = VerifyBlock(t.Context(), b, block.WithHeader(header), extensions()); !errors.Is(err, ErrRejected) {
		t.Fatal("wrong statement accepted", err)
	}
	empty := types.NewBlock(&types.Header{Number: big.NewInt(1), Difficulty: new(big.Int)}, nil)
	empty, err = AttachPayloadProof(empty, []byte{}, extensions())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = VerifyBlock(t.Context(), nil, empty, extensions()); err != nil {
		t.Fatal("available-empty needs no worker", err)
	}
	if _, err = AttachPayloadProof(base, nil, extensions()); !errors.Is(err, ErrUnavailable) {
		t.Fatal("nil proof became empty", err)
	}
}
