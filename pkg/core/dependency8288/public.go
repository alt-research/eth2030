package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	proof "github.com/eth2030/eth2030/core/proof12714"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

const (
	PublicProfile      = "eth2030-8288-p0-v6"
	PublicVK           = "8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d"
	PublicSDK          = "c61a17c4349fc810cb3715cf6d7ae71a871da365"
	PublicWrapperBytes = 2 << 20
)

func NewPublicRunner(cfg v6.Config) (*Runner, error) {
	c, e := v6.New(cfg)
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Runner{public: c, vk: types.HexToHash(PublicVK), ctx: ctx, cancel: cancel}, nil
}
func (r *Runner) IsPublic() bool { return r != nil && r.public != nil }
func publicError(e error) error {
	if e == nil {
		return nil
	}
	if errors.Is(e, v6.ErrRejected) {
		return fmt.Errorf("%w: %w", ErrRejected, e)
	}
	return fmt.Errorf("%w: %w", ErrUnavailable, e)
}
func (r *Runner) VerifyPublic(ctx context.Context, records []byte) error {
	if !r.IsPublic() {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return publicError(r.public.VerifyRecords(ctx, records))
}
func (r *Runner) verifyPublicProof(ctx context.Context, a v6.Artifact) error {
	if !r.IsPublic() {
		return ErrUnavailable
	}
	return publicError(r.public.Verify(ctx, a))
}

type publicMaterial struct {
	raw, records []byte
	child        v6.Artifact
}
type publicContent struct {
	Dependencies []types.PublicDependency
	Material     rlp.RawValue
}

func decodePublicWrapper(raw []byte) (wrapperWire, publicContent, error) {
	var w wrapperWire
	var c publicContent
	bad := func() (wrapperWire, publicContent, error) {
		return wrapperWire{}, publicContent{}, fmt.Errorf("%w: malformed P0 wrapper", ErrRejected)
	}
	if len(raw) > PublicWrapperBytes {
		return bad()
	}
	top, e := listItems(raw, 3)
	if e != nil || len(top) != 3 {
		return bad()
	}
	if txs, e := listItems(top[0], MaxWrapperTransactions); e != nil || len(txs) == 0 {
		return bad()
	}
	if rlp.DecodeBytes(raw, &w) != nil || w.Mode > 1 {
		return bad()
	}
	pair, e := listItems(w.Content, 2)
	if e != nil || len(pair) != 2 {
		return bad()
	}
	if deps, e := listItems(pair[0], MaxWrapperDependencies); e != nil || len(deps) == 0 {
		return bad()
	}
	if rlp.DecodeBytes(w.Content, &c) != nil {
		return bad()
	}
	if w.Mode == 0 {
		if sigs, e := listItems(c.Material, MaxWrapperDependencies); e != nil || len(sigs) != len(c.Dependencies) {
			return bad()
		}
	}
	return w, c, nil
}

func verifyPublicWrapper(ctx context.Context, raw []byte, ext types.FrameExtensions, r *Runner) (*VerifiedWrapper, error) {
	if !ext.Dependency8288 {
		return nil, ErrRejected
	}
	w, c, e := decodePublicWrapper(raw)
	if e != nil {
		return nil, e
	}
	v := &VerifiedWrapper{wires: w.Transactions, public: &publicMaterial{raw: bytes.Clone(raw)}}
	var rows []types.PublicDependency
	var inline []*types.FrameTx8141
	for i, wire := range w.Transactions {
		tx, e := decodeAtRevision(wire, types.Public8288Revision)
		if e != nil {
			return nil, fmt.Errorf("%w: %v", ErrRejected, e)
		}
		f := tx.Inner().(*types.FrameTx8141)
		if e = f.ValidateWithExtensions(ext); e != nil {
			return nil, fmt.Errorf("%w: %v", ErrRejected, e)
		}
		if len(f.BlobVersionedHashes) != 0 || !f.HasDependencyFrames8288() {
			return nil, ErrRejected
		}
		if f.ProofCount12714() != 0 {
			inline = append(inline, f)
		}
		id := tx.Hash()
		if i > 0 && bytes.Compare(v.ids[i-1][:], id[:]) >= 0 {
			return nil, ErrRejected
		}
		v.ids = append(v.ids, id)
		d, e := f.PublicDependencies()
		if e != nil {
			return nil, ErrRejected
		}
		rows = append(rows, d...)
	}
	entries := types.PublicUnion(rows)
	if len(entries) != len(c.Dependencies)*90 {
		return nil, ErrRejected
	}
	for i, d := range c.Dependencies {
		if d != types.PublicDependency(entries[i*90:]) {
			return nil, ErrRejected
		}
	}
	// Check canonical order and exact coverage before starting native work.
	for _, f := range inline {
		if e = r.PreflightPublic(ctx, f); e != nil {
			return nil, e
		}
	}
	claims, e := v6.Project(entries)
	if e != nil {
		return nil, ErrRejected
	}
	if w.Mode == 0 {
		var sigs [][]byte
		if rlp.DecodeBytes(c.Material, &sigs) != nil {
			return nil, ErrRejected
		}
		for i, sig := range sigs {
			if len(sig) != 5646 {
				return nil, ErrRejected
			}
			v.public.records = append(v.public.records, claims[i*72:(i+1)*72]...)
			v.public.records = append(v.public.records, sig...)
		}
		e = r.VerifyPublic(ctx, v.public.records)
	} else {
		a := v6.Artifact{Claims: claims}
		if rlp.DecodeBytes(c.Material, &a.Proof) != nil || len(a.Proof) == 0 || len(a.Proof) > MaxProofBytes {
			return nil, ErrRejected
		}
		v.public.child = a
		e = r.verifyPublicProof(ctx, a)
	}
	if e != nil {
		return nil, e
	}
	v.valid = true
	return v, nil
}

func publicEntries(txs []*types.Transaction, ext types.FrameExtensions) ([]byte, error) {
	var rows []types.PublicDependency
	for _, tx := range txs {
		if tx == nil {
			return nil, ErrRejected
		}
		f, ok := tx.Inner().(*types.FrameTx8141)
		if !ok {
			continue
		}
		if err := tx.BindProofClaimsAtRevision(types.Public8288Revision); err != nil {
			return nil, err
		}
		if err := f.ValidateWithExtensions(ext); err != nil {
			return nil, err
		}
		d, e := f.PublicDependencies()
		if e != nil {
			return nil, e
		}
		rows = append(rows, d...)
	}
	return types.PublicUnion(rows), nil
}

// VerifyPublicInline verifies protocol claims only. Contract verifiers always
// run in the EVM's pure context. No wrapper can substitute for an inline proof.
func (r *Runner) VerifyPublicInline(ctx context.Context, a types.Address, claim, sig []byte, gas uint64) error {
	v := types.ProofClaimsVerifierAddresses()
	switch a {
	case v[0]:
		if len(claim) != 66 || claim[0] != 32 || claim[1] != 32 || gas < 3000 {
			return ErrRejected
		}
		if _, _, e := proof.VerifyBuiltin(proof.Secp256k1, append(bytes.Clone(claim[2:]), sig...), gas); e != nil {
			return ErrRejected
		}
	case v[2]:
		if len(claim) != 70 || claim[0] != 36 || claim[1] != 32 || len(sig) != 5646 || gas < 21200 {
			return ErrRejected
		}
		record := make([]byte, 5718)
		copy(record, claim[2:])
		copy(record[72:], sig)
		return r.VerifyPublic(ctx, record)
	}
	return nil
}
func (r *Runner) PreflightPublic(ctx context.Context, f *types.FrameTx8141) error {
	if f.ProofCount12714() == 0 {
		return nil
	}
	p := f.ProofProfile12714()
	h, e := p.SigningHash40()
	if e != nil {
		return e
	}
	for i, n := 0, f.ProofCount12714(); i < n; i++ {
		a, c, s, e := p.PublicClaim(i, h)
		if e != nil {
			return e
		}
		gas := f.Frames[i].Limits.Execution
		if gas < 100 {
			return ErrRejected
		}
		if e = r.VerifyPublicInline(ctx, a, c, s, gas-100); e != nil {
			return e
		}
	}
	return nil
}

// EncodePublicWrapper canonicalizes complete transactions and reconstructs
// the exact dependency set. Supply either signatures in resolved entry order
// or one aggregate. Verification is still required at every ingress.
func EncodePublicWrapper(txs []*types.Transaction, signatures [][]byte, proof []byte) ([]byte, error) {
	if len(txs) == 0 || len(txs) > MaxWrapperTransactions || (len(proof) > 0) == (len(signatures) > 0) || len(proof) > MaxProofBytes {
		return nil, ErrRejected
	}
	ext := types.FrameExtensions{ProofClaimsRevision: types.Public8288Revision, Dependency8288: true, Proof12714: true, ProofClaims: true, ReservedNonceKeys8141: true}
	type item struct {
		id   types.Hash
		wire []byte
	}
	ordered := make([]item, len(txs))
	var rows []types.PublicDependency
	size := 0
	for i, tx := range txs {
		if tx == nil {
			return nil, ErrRejected
		}
		f, ok := tx.Inner().(*types.FrameTx8141)
		if !ok || !f.HasDependencyFrames8288() || !f.IsPublic8288() || len(f.BlobVersionedHashes) != 0 {
			return nil, ErrRejected
		}
		if err := f.ValidateWithExtensions(ext); err != nil {
			return nil, err
		}
		raw, err := tx.EncodeRLP()
		if err != nil {
			return nil, err
		}
		size += len(raw)
		if size > PublicWrapperBytes {
			return nil, ErrRejected
		}
		ordered[i] = item{tx.Hash(), raw}
		d, err := f.PublicDependencies()
		if err != nil {
			return nil, err
		}
		rows = append(rows, d...)
	}
	slices.SortFunc(ordered, func(a, b item) int { return bytes.Compare(a.id[:], b.id[:]) })
	var wires [][]byte
	for i, x := range ordered {
		if i > 0 && x.id == ordered[i-1].id {
			return nil, ErrRejected
		}
		wires = append(wires, x.wire)
	}
	union := types.PublicUnion(rows)
	if len(union) > MaxWrapperDependencies*90 {
		return nil, ErrRejected
	}
	var deps []types.PublicDependency
	for d := union; len(d) > 0; d = d[90:] {
		deps = append(deps, types.PublicDependency(d[:90]))
	}
	var mode uint8
	var material any = signatures
	if len(proof) > 0 {
		mode, material = 1, proof
	} else {
		if len(signatures) != len(deps) {
			return nil, ErrRejected
		}
		for _, sig := range signatures {
			if len(sig) != 5646 {
				return nil, ErrRejected
			}
		}
	}
	raw, e := rlp.EncodeToBytes([]any{wires, mode, []any{deps, material}})
	if e != nil || len(raw) > PublicWrapperBytes {
		return nil, ErrRejected
	}
	return raw, nil
}
