package dependency8288

import (
	"bytes"
	"context"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

// InclusionMaterial is the draft8288 self-contained FOCIL package. It grants no
// committee or crypto authority until VerifyInclusionProof succeeds. Transport
// is independent from the canonical native signed IL and from mempool wrappers.
// All transaction bytes, including their order, are preserved.
type InclusionMaterial struct {
	Transactions     [][]byte
	DependenciesHash types.Hash
	Proof            []byte
}

const MaxInclusionMaterialBytes = MaxProofBytes + 2*MaxInclusionTransactionBytes + 64

func checkInclusionMaterial(m InclusionMaterial) error {
	if m.Transactions == nil || len(m.Transactions) > MaxInclusionTransactionBytes || len(m.Proof) > MaxProofBytes {
		return fmt.Errorf("%w: IL material collection budget", ErrRejected)
	}
	if m.Proof == nil {
		return ErrUnavailable
	}
	total := 0
	for _, wire := range m.Transactions {
		if len(wire) == 0 || len(wire) > MaxInclusionTransactionBytes-total {
			return fmt.Errorf("%w: IL transaction byte budget", ErrRejected)
		}
		total += len(wire)
	}
	return nil
}

func EncodeInclusionMaterial(material InclusionMaterial) ([]byte, error) {
	if err := checkInclusionMaterial(material); err != nil {
		return nil, err
	}
	return rlp.EncodeToBytes(material)
}

func DecodeInclusionMaterial(raw []byte) (InclusionMaterial, error) {
	var material InclusionMaterial
	if len(raw) > MaxInclusionMaterialBytes {
		return material, fmt.Errorf("%w: IL transport byte budget", ErrRejected)
	}
	fields, err := listItems(raw, 3)
	if err != nil || len(fields) != 3 {
		return material, fmt.Errorf("%w: IL material tuple", ErrRejected)
	}
	items, err := listItems(fields[0], MaxInclusionTransactionBytes)
	if err != nil {
		return material, fmt.Errorf("%w: IL transactions collection", ErrRejected)
	}
	total := 0
	for _, item := range items {
		wire, rest, err := rlp.SplitString(item)
		if err != nil || len(rest) != 0 || len(wire) == 0 || len(wire) > MaxInclusionTransactionBytes-total {
			return material, fmt.Errorf("%w: IL transaction bytes", ErrRejected)
		}
		total += len(wire)
	}
	digest, rest, err := rlp.SplitString(fields[1])
	if err != nil || len(rest) != 0 || len(digest) != 32 {
		return material, fmt.Errorf("%w: IL digest width", ErrRejected)
	}
	proof, rest, err := rlp.SplitString(fields[2])
	if err != nil || len(rest) != 0 || len(proof) > MaxProofBytes {
		return material, fmt.Errorf("%w: IL proof bytes", ErrRejected)
	}
	if err := rlp.DecodeBytes(raw, &material); err != nil {
		return material, fmt.Errorf("%w: IL material encoding: %v", ErrRejected, err)
	}
	// RLP encodes a present empty list/string. Restore available-empty rather than
	// allowing Go's zero value to turn it into an absent transport record.
	if material.Transactions == nil {
		material.Transactions = [][]byte{}
	}
	material.Proof = append([]byte{}, material.Proof...)
	canonical, err := EncodeInclusionMaterial(material)
	if err != nil || !bytes.Equal(canonical, raw) {
		return InclusionMaterial{}, fmt.Errorf("%w: noncanonical IL material", ErrRejected)
	}
	return material, nil
}

func (v *VerifiedInclusion) Material() (InclusionMaterial, error) {
	if v == nil || !v.valid {
		return InclusionMaterial{}, ErrUnavailable
	}
	digest, err := DependenciesHash(v.deps)
	if err != nil {
		return InclusionMaterial{}, err
	}
	material := InclusionMaterial{Transactions: make([][]byte, len(v.wires)), DependenciesHash: digest, Proof: append([]byte{}, v.proof...)}
	for i, wire := range v.wires {
		material.Transactions[i] = bytes.Clone(wire)
	}
	return material, nil
}

// BuildInclusionProof uses exactly the builder's recursive merge/prune path.
// It does not impose the wrapper16-dependency policy on a complete IL. Native
// authority is re-established for the exact output before it can be exported.
func BuildInclusionProof(ctx context.Context, native NativeBackend, wires [][]byte, ext types.FrameExtensions, children []Artifact, direct []Signature) (*VerifiedInclusion, error) {
	if err := checkInclusionMaterial(InclusionMaterial{Transactions: wires, Proof: []byte{}}); err != nil {
		return nil, err
	}
	owned := make([][]byte, len(wires))
	transactions := make([]*types.Transaction, len(wires))
	for i, wire := range wires {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		owned[i] = bytes.Clone(wire)
		tx, err := decodeInclusionTransaction(owned[i])
		if err != nil {
			return nil, fmt.Errorf("%w: IL transaction: %v", ErrRejected, err)
		}
		transactions[i] = tx
	}
	deps, err := types.BlockDependenciesDraft8288(transactions, ext)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	digest, err := DependenciesHash(deps)
	if err != nil {
		return nil, err
	}
	proof, err := AggregateSelected(ctx, native, transactions, ext, children, direct)
	if err != nil {
		return nil, err
	}
	return VerifyInclusionProof(ctx, native, owned, digest, proof, ext)
}
