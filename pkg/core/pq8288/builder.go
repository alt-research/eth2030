package pq8288

import (
	"bytes"
	"context"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
)

// AggregateTransactions replaces only eligible already-selected complete proofs.
// It never drops a transaction. Excess distinct raw signatures remain inline
// under the local 256-signature proving budget, as permitted by the draft.
func AggregateTransactions(ctx context.Context, runner *Runner, transactions []*types.Transaction) ([]*types.Transaction, []byte, error) {
	if _, err := BlockDependencies(transactions); err != nil {
		return nil, nil, err
	}
	signatures := make([]Signature, 0)
	selected := make(map[int][]int)
	seen := make(map[Claim]struct{})
	for txIndex, tx := range transactions {
		frame, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			continue
		}
		p := frame.ProofProfile12714()
		if p == nil {
			continue
		}
		hash, err := p.SigningHash()
		if err != nil {
			return nil, nil, err
		}
		for index, f := range p.Frames {
			if p.IsStripped8288(index) {
				return nil, nil, fmt.Errorf("%w: aggregate-only input requires retained coverage", ErrUnavailable)
			}
			if !p.Aggregatable8288(index) {
				continue
			}
			var claim Claim
			copy(claim.Key[:], f.Data[:32])
			copy(claim.Message[:], f.Data[32:64])
			if claim.Message == ([32]byte{}) {
				claim.Message = [32]byte(hash)
			}
			if _, ok := seen[claim]; !ok {
				if len(signatures) == 256 {
					continue
				}
				seen[claim] = struct{}{}
				signatures = append(signatures, Signature{Claim: claim, Signature: bytes.Clone(f.Data[64:])})
			}
			selected[txIndex] = append(selected[txIndex], index)
		}
	}
	out := append([]*types.Transaction(nil), transactions...)
	if len(signatures) == 0 {
		return out, []byte{}, nil
	}
	if runner == nil {
		return nil, nil, ErrUnavailable
	}
	artifact, err := runner.Prove(ctx, nil, signatures, nil)
	if err != nil {
		return nil, nil, err
	}
	for txIndex, indices := range selected {
		original := transactions[txIndex]
		p := original.Inner().(*types.FrameTx8141).ProofProfile12714()
		stripped, err := p.StripProofs8288(indices)
		if err != nil {
			return nil, nil, err
		}
		tx := types.NewFrameTransaction12714(stripped)
		if err := tx.BindPQ8288(); err != nil {
			return nil, nil, err
		}
		if sender := original.Sender(); sender != nil {
			tx.SetSender(*sender)
		}
		if sidecar := original.BlobSidecar(); sidecar != nil {
			clone := func(input [][]byte) [][]byte {
				out := make([][]byte, len(input))
				for i, b := range input {
					out[i] = bytes.Clone(b)
				}
				return out
			}
			tx.SetBlobSidecar(&types.BlobSidecarData{Version: sidecar.Version, Blobs: clone(sidecar.Blobs), Commitments: clone(sidecar.Commitments), Proofs: clone(sidecar.Proofs)})
		}
		out[txIndex] = tx
	}
	return out, artifact.Proof, nil
}
