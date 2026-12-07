package dependency8288

import (
	"bytes"
	"context"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

const MaxInclusionTransactionBytes = 8192 // EIP7805's total typed transaction bytes.

// VerifiedInclusion grants exact transaction-wire crypto coverage only. It is
// not committee authentication, current-state eligibility or a mandatory-set
// verdict. Those remain the CL/FOCIL adapter's independent responsibilities.
// Unlike a mempool wrapper, an IL has no16-distinct-dependency policy limit.
type VerifiedInclusion struct {
	valid bool
	wires [][]byte
	deps  []types.FrameDependency8288
	proof []byte
}

func VerifyInclusionProof(ctx context.Context, native NativeBackend, transactions [][]byte, digest types.Hash, proof []byte, ext types.FrameExtensions) (*VerifiedInclusion, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if !ext.Dependency8288 || len(transactions) == 0 || len(transactions) > MaxInclusionTransactionBytes || len(proof) > MaxProofBytes {
		return nil, ErrRejected
	}
	if proof == nil {
		return nil, ErrUnavailable
	}
	v := &VerifiedInclusion{wires: make([][]byte, len(transactions)), proof: bytes.Clone(proof)}
	var owned []*types.Transaction
	total := 0
	for i, wire := range transactions {
		if len(wire) == 0 || len(wire) > MaxInclusionTransactionBytes-total {
			return nil, fmt.Errorf("%w: IL transaction byte budget", ErrRejected)
		}
		total += len(wire)
		v.wires[i] = bytes.Clone(wire)
		tx, err := decodeInclusionTransaction(v.wires[i])
		if err != nil {
			return nil, fmt.Errorf("%w: IL transaction cannot determine complete statement: %v", ErrRejected, err)
		}
		owned = append(owned, tx)
	}
	deps, err := types.BlockDependenciesDraft8288(owned, ext)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	computed, err := DependenciesHash(deps)
	if err != nil || digest != computed {
		return nil, fmt.Errorf("%w: IL dependency digest", ErrRejected)
	}
	if len(deps) == 0 {
		if len(proof) != 0 {
			return nil, fmt.Errorf("%w: IL proof for empty dependency set", ErrRejected)
		}
	} else {
		if len(proof) == 0 {
			return nil, fmt.Errorf("%w: IL proof missing", ErrRejected)
		}
		if native == nil {
			return nil, ErrUnavailable
		}
		claims, err := Claims(deps)
		if err != nil {
			return nil, err
		}
		if err = native.Verify(ctx, v.proof, claims); err != nil {
			return nil, err
		}
		if err = native.VerifyHeader(ctx, v.proof, digest); err != nil {
			return nil, err
		}
	}
	v.deps, v.valid = deps, true
	return v, nil
}
func decodeInclusionTransaction(wire []byte) (*types.Transaction, error) {
	tx, err := types.DecodeBlockTransaction(bytes.Clone(wire))
	if err != nil {
		return nil, err
	}
	if _, frame := tx.Inner().(*types.FrameTx8141); frame {
		if err = tx.BindProofClaimsAtRevision(types.LatestProofClaimsRevision); err != nil {
			return nil, err
		}
	}
	canonical, err := tx.EncodeRLP()
	if err != nil || !bytes.Equal(canonical, wire) {
		return nil, fmt.Errorf("noncanonical IL transaction")
	}
	return tx, nil
}
func (v *VerifiedInclusion) Transactions() ([]*types.Transaction, error) {
	if v == nil || !v.valid {
		return nil, ErrUnavailable
	}
	transactions := make([]*types.Transaction, len(v.wires))
	for i, wire := range v.wires {
		tx, err := decodeInclusionTransaction(wire)
		if err != nil {
			return nil, err
		}
		transactions[i] = tx
	}
	return transactions, nil
}
func (v *VerifiedInclusion) Coverage() *Verified {
	if v == nil || !v.valid {
		return nil
	}
	coverage := &Verified{valid: true, wires: make(map[string]struct{}, len(v.wires))}
	for _, wire := range v.wires {
		coverage.wires[string(wire)] = struct{}{}
	}
	return coverage
}
func (v *VerifiedInclusion) ProvingInputs() ([]Artifact, error) {
	if v == nil || !v.valid {
		return nil, ErrUnavailable
	}
	if len(v.deps) == 0 {
		return nil, nil
	}
	claims, err := Claims(v.deps)
	if err != nil {
		return nil, err
	}
	claims, err = CanonicalClaims(claims)
	if err != nil {
		return nil, err
	}
	return []Artifact{{Proof: bytes.Clone(v.proof), Claims: claims}}, nil
}

// MaterialID is an internal build-cache binding, not an EIP transaction or IL
// identifier. It includes full original wire order/duplicates and proof bytes.
func (v *VerifiedInclusion) MaterialID() (types.Hash, error) {
	if v == nil || !v.valid {
		return types.Hash{}, ErrUnavailable
	}
	raw, err := rlp.EncodeToBytes([]any{v.wires, v.proof})
	if err != nil {
		return types.Hash{}, err
	}
	return types.Hash(gethcrypto.Keccak256Hash(raw)), nil
}
