package pq8288

import (
	"context"
	"errors"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestPQ8288EmptyStatementAndMissingProofAvailability(t *testing.T) {
	empty, _ := types.DependenciesHash8288(nil)
	header := &types.Header{DependencyProofHash: &empty, BlockDepsHash: &empty}
	block := types.NewBlock(header, nil)
	if _, err := VerifyBlock(context.Background(), nil, block, true); !errors.Is(err, ErrUnavailable) {
		t.Fatal("unavailable history falsely invalid or accepted", err)
	}
	block, err := block.WithDependencyProof8288(nil)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := VerifyBlock(context.Background(), nil, block, true)
	if err != nil || !verified.MatchesCommitments(header) {
		t.Fatal("empty statement requires no cryptographic proof", err)
	}
	if verified.Authorizes(types.ProofClaimsVerifierAddresses()[2], types.Hash{1}, types.Hash{2}) {
		t.Fatal("empty aggregate authorized a claim")
	}
	if (&Verified{}).MatchesCommitments(header) || (&Verified{}).Authorizes(types.ProofClaimsVerifierAddresses()[2], types.Hash{1}, types.Hash{2}) {
		t.Fatal("externally empty evidence authorized")
	}
	if _, err := VerifyBlock(context.Background(), nil, block, false); !errors.Is(err, ErrRejected) {
		t.Fatal("implicit activation", err)
	}
	badHeader := header.Copy()
	hash := types.Hash{1}
	badHeader.BlockDepsHash = &hash
	bad := block.WithHeader(badHeader)
	if _, err := VerifyBlock(context.Background(), nil, bad, true); !errors.Is(err, ErrRejected) {
		t.Fatal("wrong dependency root accepted", err)
	}
	if verified.MatchesCommitments(badHeader) {
		t.Fatal("verified claims reused with another commitment")
	}
	nonempty, _ := block.WithDependencyProof8288([]byte{1})
	if _, err := VerifyBlock(context.Background(), nil, nonempty, true); !errors.Is(err, ErrRejected) {
		t.Fatal("nonempty proof with no dependencies accepted", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := VerifyBlock(ctx, nil, block, true); !errors.Is(err, ErrUnavailable) {
		t.Fatal("cancellation changed consensus validity", err)
	}
	if _, err := VerifyBlock(context.Background(), nil, types.NewBlock(&types.Header{}, nil), false); err != nil {
		t.Fatal("old block changed", err)
	}
}
