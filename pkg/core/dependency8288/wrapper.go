package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

const (
	MaxWrapperBytes         = 16 << 20 // Experimental transport allocation budget.
	MaxWrapperTransactions  = 256
	MaxWrapperReferences    = 32 // Bound untrusted lookup amplification per object.
	MaxWrapperDependencies  = 16
	MaxTransactionWireBytes = 1 << 20
)

var ErrReferenceUnavailable = errors.New("mode5 wrapper transaction reference unavailable")

// Wire transactions are complete typed byte strings or exactly32-byte IDs.
// The wrapper itself is never a transaction and never acquires a transaction ID.
type Wrapper struct {
	Transactions [][]byte
	Mode         uint8
	Dependencies []types.FrameDependency8288
	DirectProofs [][]byte
	Proof        []byte
}
type dependencyWire struct {
	Scheme       uint8
	Message, Key types.Hash
}
type wrapperWire struct {
	Transactions [][]byte
	Mode         uint8
	Content      rlp.RawValue
}
type directContent struct {
	Dependencies []dependencyWire
	Proofs       [][]byte
}
type aggregateContent struct {
	Dependencies []dependencyWire
	Proof        []byte
}

func EncodeWrapper(w Wrapper) ([]byte, error) {
	if err := wrapperShape(w); err != nil {
		return nil, err
	}
	deps := make([]dependencyWire, len(w.Dependencies))
	for i, d := range w.Dependencies {
		deps[i] = dependencyWire{Scheme: d.Scheme, Message: d.DataHash, Key: d.VerificationKeyHash}
	}
	var content []byte
	var err error
	if w.Mode == 0 {
		content, err = rlp.EncodeToBytes(directContent{Dependencies: deps, Proofs: w.DirectProofs})
	} else {
		content, err = rlp.EncodeToBytes(aggregateContent{Dependencies: deps, Proof: w.Proof})
	}
	if err != nil {
		return nil, err
	}
	raw, err := rlp.EncodeToBytes(wrapperWire{Transactions: w.Transactions, Mode: w.Mode, Content: content})
	if len(raw) > MaxWrapperBytes {
		return nil, errors.New("wrapper byte budget")
	}
	return raw, err
}
func DecodeWrapper(raw []byte) (Wrapper, error) {
	var out Wrapper
	if len(raw) == 0 || len(raw) > MaxWrapperBytes {
		return out, errors.New("wrapper byte budget")
	}
	// Preflight collections before reflection decoding allocates their elements.
	// A16MiB list of empty strings must not allocate millions of Go objects.
	if err := preflightWrapper(raw); err != nil {
		return out, err
	}
	var wire wrapperWire
	if err := rlp.DecodeBytes(raw, &wire); err != nil {
		return out, err
	}
	out.Transactions, out.Mode = wire.Transactions, wire.Mode
	var deps []dependencyWire
	switch wire.Mode {
	case 0:
		var c directContent
		if err := rlp.DecodeBytes(wire.Content, &c); err != nil {
			return out, err
		}
		deps, out.DirectProofs = c.Dependencies, c.Proofs
	case 1:
		var c aggregateContent
		if err := rlp.DecodeBytes(wire.Content, &c); err != nil {
			return out, err
		}
		deps, out.Proof = c.Dependencies, c.Proof
	default:
		return out, errors.New("unknown wrapper mode")
	}
	out.Dependencies = make([]types.FrameDependency8288, len(deps))
	for i, d := range deps {
		out.Dependencies[i] = types.FrameDependency8288{Scheme: d.Scheme, DataHash: d.Message, VerificationKeyHash: d.Key}
	}
	if err := wrapperShape(out); err != nil {
		return Wrapper{}, err
	}
	canonical, err := EncodeWrapper(out)
	if err != nil || !bytes.Equal(canonical, raw) {
		return Wrapper{}, errors.New("noncanonical wrapper RLP")
	}
	return out, nil
}

func listItems(raw []byte, limit int) ([]rlp.RawValue, error) {
	content, rest, err := rlp.SplitList(raw)
	if err != nil || len(rest) != 0 {
		return nil, errors.New("expected exactly one RLP list")
	}
	var items []rlp.RawValue
	for len(content) != 0 {
		if len(items) == limit {
			return nil, errors.New("RLP collection budget")
		}
		_, _, tail, err := rlp.Split(content)
		if err != nil {
			return nil, err
		}
		items = append(items, content[:len(content)-len(tail)])
		content = tail
	}
	return items, nil
}
func preflightWrapper(raw []byte) error {
	top, err := listItems(raw, 3)
	if err != nil || len(top) != 3 {
		return errors.New("wrapper requires three RLP fields")
	}
	txs, err := listItems(top[0], MaxWrapperTransactions)
	if err != nil {
		return err
	}
	for _, item := range txs {
		value, _, err := rlp.SplitString(item)
		if err != nil || len(value) > MaxTransactionWireBytes {
			return errors.New("wrapper transaction byte budget")
		}
	}
	content, err := listItems(top[2], 2)
	if err != nil || len(content) != 2 {
		return errors.New("wrapper content requires two RLP fields")
	}
	deps, err := listItems(content[0], MaxWrapperDependencies)
	if err != nil {
		return err
	}
	for _, dep := range deps {
		if items, err := listItems(dep, 3); err != nil || len(items) != 3 {
			return errors.New("dependency triple shape")
		}
	}
	var mode uint8
	if err := rlp.DecodeBytes(top[1], &mode); err != nil {
		return err
	}
	if mode == 0 {
		proofs, err := listItems(content[1], MaxWrapperDependencies)
		if err != nil {
			return err
		}
		for _, proof := range proofs {
			value, _, err := rlp.SplitString(proof)
			if err != nil || len(value) != 7740 {
				return errors.New("direct signature length")
			}
		}
	} else if mode == 1 {
		value, _, err := rlp.SplitString(content[1])
		if err != nil || len(value) > MaxProofBytes {
			return errors.New("aggregate proof byte budget")
		}
	} else {
		return errors.New("unknown wrapper mode")
	}
	return nil
}
func wrapperShape(w Wrapper) error {
	if len(w.Transactions) == 0 || len(w.Transactions) > MaxWrapperTransactions || len(w.Dependencies) > MaxWrapperDependencies {
		return errors.New("wrapper collection budget")
	}
	refs := 0
	for _, wire := range w.Transactions {
		if len(wire) == 32 {
			refs++
		} else if len(wire) == 0 || len(wire) > MaxTransactionWireBytes || wire[0] != types.FrameTxType {
			return errors.New("wrapper requires complete typed Frame bytes or hash32")
		}
	}
	if refs > MaxWrapperReferences {
		return errors.New("wrapper reference budget")
	}
	canonical := types.SortDependencies8504(w.Dependencies)
	if len(canonical) != len(w.Dependencies) {
		return errors.New("duplicate wrapper dependency")
	}
	for i, d := range canonical {
		if d.Scheme != types.LeanSPHINCSScheme8288 || d != w.Dependencies[i] {
			return errors.New("reserved scheme or noncanonical dependency order")
		}
	}
	switch w.Mode {
	case 0:
		if len(w.Proof) != 0 || len(w.DirectProofs) != len(w.Dependencies) {
			return errors.New("direct proof count")
		}
		for _, p := range w.DirectProofs {
			if len(p) != 7740 {
				return errors.New("direct signature length")
			}
		}
	case 1:
		if len(w.DirectProofs) != 0 || len(w.Dependencies) == 0 || len(w.Proof) == 0 || len(w.Proof) > MaxProofBytes {
			return errors.New("recursive proof shape")
		}
	default:
		return errors.New("unknown wrapper mode")
	}
	return nil
}

// Resolver returns the complete canonical wire for this profile and ID.
// Missing data is retriable availability, never a consensus-invalid verdict.
type Resolver interface {
	Resolve(context.Context, types.Hash) ([]byte, error)
}
type NativeBackend interface {
	Verify(context.Context, []byte, []Claim) error
	VerifyHeader(context.Context, []byte, types.Hash) error
	VerifyDirect(context.Context, Claim, []byte) error
	Prove(context.Context, []Artifact, []Signature, []Claim) (Artifact, error)
}

// VerifiedWrapper owns all canonical wires and signature/proof material. Only
// successful complete verification constructs it. It grants crypto coverage,
// not a payer/state admission verdict or permission to mutate a transaction pool.
type VerifiedWrapper struct {
	public   *publicMaterial
	valid    bool
	peer     bool // Local scheduling provenance only; never crypto authority or wire data.
	origin   *VerifiedWrapper
	wires    [][]byte
	ids      []types.Hash
	deps     []types.FrameDependency8288
	artifact *Artifact
	direct   []Signature
}

// AsPeerInput preserves sealed material and marks local ingress provenance on
// an immutable copy. A subset still points at its complete original statement.
// Provenance is deliberately not part of consensus serialization or the journal:
// after cold re-verification, restored materials receive ordinary user priority.
func (v *VerifiedWrapper) AsPeerInput() (*VerifiedWrapper, error) {
	if v == nil || !v.valid {
		return nil, errors.New("peer input lacks native authority")
	}
	original := *v.Origin()
	original.peer = true
	if v.origin == nil {
		return &original, nil
	}
	view := *v
	view.origin = &original
	return &view, nil
}

// IsPeerInput reports local scheduling provenance, never proof validity.
func (v *VerifiedWrapper) IsPeerInput() bool {
	origin := v.Origin()
	return origin != nil && origin.peer
}

func (v *VerifiedWrapper) IDs() []types.Hash {
	if v == nil || !v.valid {
		return nil
	}
	return append([]types.Hash(nil), v.ids...)
}
func (v *VerifiedWrapper) Dependencies() []types.FrameDependency8288 {
	if v == nil || !v.valid {
		return nil
	}
	return append([]types.FrameDependency8288(nil), v.deps...)
}
func (v *VerifiedWrapper) Transactions() ([]*types.Transaction, error) {
	if v == nil || !v.valid {
		return nil, errors.New("missing verified wrapper")
	}
	txs := make([]*types.Transaction, len(v.wires))
	for i, wire := range v.wires {
		revision := types.LatestProofClaimsRevision
		if v.public != nil {
			revision = types.Public8288Revision
		}
		tx, err := decodeAtRevision(wire, revision)
		if err != nil {
			return nil, err
		}
		txs[i] = tx
	}
	return txs, nil
}
func decodeOwnedTransaction(wire []byte) (*types.Transaction, error) {
	return decodeAtRevision(wire, types.LatestProofClaimsRevision)
}
func decodeAtRevision(wire []byte, revision string) (*types.Transaction, error) {
	tx, err := types.DecodeTxRLP(bytes.Clone(wire))
	if err != nil {
		return nil, err
	}
	if _, ok := tx.Inner().(*types.FrameTx8141); !ok {
		return nil, errors.New("wrapper contains non-Frame transaction")
	}
	if err = tx.BindProofClaimsAtRevision(revision); err != nil {
		return nil, err
	}
	encoded, err := tx.EncodeRLP()
	if err != nil || !bytes.Equal(encoded, wire) {
		return nil, errors.New("noncanonical complete Frame wire")
	}
	return tx, nil
}

func (v *VerifiedWrapper) Wire(id types.Hash) ([]byte, bool) {
	if v == nil || !v.valid {
		return nil, false
	}
	for i, h := range v.ids {
		if h == id {
			return bytes.Clone(v.wires[i]), true
		}
	}
	return nil, false
}
func (v *VerifiedWrapper) RetainedBytes() uint64 {
	if v == nil || !v.valid {
		return 0
	}
	if v.origin != nil {
		return v.origin.RetainedBytes()
	}
	n := uint64(len(v.deps)*96 + len(v.ids)*32)
	if p := v.public; p != nil {
		n += uint64(len(p.raw) + len(p.records) + len(p.child.Claims) + len(p.child.Proof))
	}
	for _, wire := range v.wires {
		n += uint64(len(wire))
	}
	for _, s := range v.direct {
		n += uint64(len(s.Signature) + 64)
	}
	if v.artifact != nil {
		n += uint64(len(v.artifact.Proof) + len(v.artifact.Claims)*64)
	}
	return n
}

// ProvingInputs returns owned public material, never a mutable native handle.
// Every recursive consumer still verifies children and its exact output keep.
func (v *VerifiedWrapper) ProvingInputs() ([]Artifact, []Signature) {
	if v == nil || !v.valid {
		return nil, nil
	}
	var children []Artifact
	var direct []Signature
	if v.artifact != nil {
		children = append(children, Artifact{Proof: bytes.Clone(v.artifact.Proof), Claims: append([]Claim(nil), v.artifact.Claims...)})
	}
	for _, s := range v.direct {
		direct = append(direct, Signature{Claim: s.Claim, Signature: bytes.Clone(s.Signature)})
	}
	return children, direct
}

func VerifyWrapper(ctx context.Context, raw []byte, ext types.FrameExtensions, resolver Resolver, native NativeBackend) (*VerifiedWrapper, error) {
	if ext.ProofClaimsRevision == types.Public8288Revision {
		if ctx.Err() != nil {
			return nil, publicError(ctx.Err())
		}
		return verifyPublicWrapper(ctx, raw, ext, LocalXMSSRunner(native))
	}
	if !ext.Dependency8288 || native == nil {
		return nil, ErrUnavailable
	}
	w, err := DecodeWrapper(bytes.Clone(raw))
	if err != nil {
		return nil, err
	}
	owned := &VerifiedWrapper{wires: make([][]byte, len(w.Transactions)), ids: make([]types.Hash, len(w.Transactions)), deps: w.Dependencies}
	seen := make(map[types.Hash]struct{})
	var union []types.FrameDependency8288
	var resolvedBytes int
	for i, wire := range w.Transactions {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		var ref *types.Hash
		if len(wire) == 32 {
			id := types.BytesToHash(wire)
			ref = &id
			if resolver == nil {
				return nil, ErrReferenceUnavailable
			}
			wire, err = resolver.Resolve(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("%w: %v", ErrReferenceUnavailable, err)
			}
			if len(wire) == 32 || len(wire) > MaxTransactionWireBytes {
				return nil, errors.New("resolver returned an invalid transaction wire")
			}
		}
		resolvedBytes += len(wire)
		if resolvedBytes > MaxWrapperBytes {
			return nil, errors.New("resolved wrapper byte budget")
		}
		tx, err := decodeOwnedTransaction(wire)
		if err != nil {
			return nil, err
		}
		if ref != nil && tx.Hash() != *ref {
			return nil, errors.New("resolved wrapper transaction ID differs")
		}
		if _, ok := seen[tx.Hash()]; ok {
			return nil, errors.New("duplicate wrapper transaction")
		}
		seen[tx.Hash()] = struct{}{}
		frame := tx.Inner().(*types.FrameTx8141)
		if err = frame.ValidateWithExtensions(ext); err != nil {
			return nil, err
		}
		deps, err := frame.DependenciesDraft8288()
		if err != nil {
			return nil, err
		}
		if len(deps) > types.MaxDependenciesPerTransaction8288 {
			return nil, errors.New("transaction distinct dependency policy")
		}
		union = types.SortDependencies8504(append(union, deps...))
		if len(union) > MaxWrapperDependencies {
			return nil, errors.New("wrapper distinct dependency policy")
		}
		owned.wires[i], owned.ids[i] = bytes.Clone(wire), tx.Hash()
	}
	if len(union) != len(w.Dependencies) {
		return nil, errors.New("wrapper dependency union differs")
	}
	for i, d := range union {
		if d != w.Dependencies[i] {
			return nil, errors.New("wrapper dependency union differs")
		}
	}
	// References may expand the input substantially. Bound the complete object
	// (including proof and RLP overhead) before expensive native verification;
	// every admitted wrapper must be independently recoverable and forwardable.
	w.Transactions = owned.wires
	if _, err = EncodeWrapper(w); err != nil {
		return nil, err
	}
	claims, err := Claims(union)
	if err != nil {
		return nil, err
	}
	if w.Mode == 0 {
		for i, c := range claims {
			if err = native.VerifyDirect(ctx, c, w.DirectProofs[i]); err != nil {
				return nil, err
			}
			owned.direct = append(owned.direct, Signature{Claim: c, Signature: bytes.Clone(w.DirectProofs[i])})
		}
	} else {
		if err = native.Verify(ctx, w.Proof, claims); err != nil {
			return nil, err
		}
		digest, err := DependenciesHash(union)
		if err != nil {
			return nil, err
		}
		if err = native.VerifyHeader(ctx, w.Proof, digest); err != nil {
			return nil, err
		}
		owned.artifact = &Artifact{Proof: bytes.Clone(w.Proof), Claims: append([]Claim(nil), claims...)}
	}
	owned.valid = true
	return owned, nil
}

// CompleteWire retains the original complete authenticated object even when a
// recovery view selects only some surviving transactions. A superset proof is
// never relabelled as a new exact-subset network wrapper.
func (v *VerifiedWrapper) CompleteWire() ([]byte, error) {
	if v == nil || !v.valid {
		return nil, errors.New("missing verified wrapper")
	}
	if v.origin != nil {
		return v.origin.CompleteWire()
	}
	if v.public != nil {
		return bytes.Clone(v.public.raw), nil
	}
	w := Wrapper{Transactions: v.wires, Dependencies: v.deps}
	if v.artifact != nil {
		w.Mode = 1
		w.Proof = v.artifact.Proof
	} else {
		for _, s := range v.direct {
			w.DirectProofs = append(w.DirectProofs, s.Signature)
		}
	}
	return EncodeWrapper(w)
}
func (v *VerifiedWrapper) Origin() *VerifiedWrapper {
	if v == nil || !v.valid {
		return nil
	}
	if v.origin != nil {
		return v.origin
	}
	return v
}

func (v *VerifiedWrapper) Select(ids []types.Hash) (*VerifiedWrapper, error) {
	if v == nil || !v.valid || len(ids) == 0 || len(ids) > MaxWrapperTransactions {
		return nil, errors.New("invalid verified subset")
	}
	out := &VerifiedWrapper{valid: true, public: v.public, origin: v.Origin(), artifact: v.artifact, direct: v.direct}
	seen := make(map[types.Hash]struct{})
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return nil, errors.New("duplicate verified subset ID")
		}
		seen[id] = struct{}{}
		wire, ok := v.Wire(id)
		if !ok {
			return nil, errors.New("uncovered verified subset ID")
		}
		if v.public != nil {
			out.wires = append(out.wires, wire)
			out.ids = append(out.ids, id)
			continue
		}
		tx, err := decodeOwnedTransaction(wire)
		if err != nil {
			return nil, err
		}
		deps, err := tx.Inner().(*types.FrameTx8141).DependenciesDraft8288()
		if err != nil {
			return nil, err
		}
		out.wires = append(out.wires, wire)
		out.ids = append(out.ids, id)
		out.deps = types.SortDependencies8504(append(out.deps, deps...))
	}
	return out, nil
}
