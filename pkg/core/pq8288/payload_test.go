package pq8288

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestPQ8288PayloadReconstructionPreservesAvailabilityAndProfile(t *testing.T) {
	base := types.NewBlock(&types.Header{Number: big.NewInt(1), Difficulty: new(big.Int)}, nil)
	if _, err := AttachPayloadProof(base, nil, true); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing payload proof accepted", err)
	}
	if _, err := AttachPayloadProof(base, []byte{}, false); !errors.Is(err, ErrRejected) {
		t.Fatal("private proof crossed profile boundary", err)
	}
	if old, err := AttachPayloadProof(base, nil, false); err != nil || old != base {
		t.Fatal("historical payload changed", err)
	}
	if _, err := AttachPayloadProof(base, make([]byte, types.PQ8288MaxProofBytes+1), true); !errors.Is(err, ErrRejected) {
		t.Fatal("oversized proof accepted", err)
	}
	attached, err := AttachPayloadProof(base, []byte{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if base.Header().DependencyProofHash != nil {
		t.Fatal("input header mutated")
	}
	if proof, ok := attached.DependencyProof8288(); !ok || proof == nil || len(proof) != 0 {
		t.Fatal("empty proof became unavailable")
	}
	if _, err := VerifyBlock(context.Background(), nil, attached, true); err != nil {
		t.Fatal(err)
	}
	malformed := types.NewBlock(base.Header(), &types.Body{Transactions: []*types.Transaction{nil}})
	if _, err := AttachPayloadProof(malformed, []byte{}, true); !errors.Is(err, ErrRejected) {
		t.Fatal("invalid transaction bypassed static checks", err)
	}
	mixed := base.Header()
	x := types.Hash{}
	mixed.DependencyWitnessesHash = &x
	if _, err := AttachPayloadProof(base.WithHeader(mixed), []byte{}, true); !errors.Is(err, ErrRejected) {
		t.Fatal("mixed profile accepted", err)
	}
}
