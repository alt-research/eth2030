// Package pq8288 implements pinned, nonactivated draft components. It deliberately
// has no node configuration, pool admission or block-validity activation hook.
package pq8288

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/pqlab/crypto"
	crypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

type Revision string

const (
	Proof040        Revision = "8141-040e94a488a536414436b5a574ccca9355f088ce"
	Aggregation870  Revision = "8288-87000095e49d539ea818daadcfaacc42fdb8df6e"
	VerifierCallGas uint64   = 13300
	// This is a public-pool rule in the 8288 candidate, not a block limit.
	MaxPublicMempoolDependencies = 16
)

type Context uint8

const (
	Complete Context = iota
	Block
	PoolAggregate
)

var (
	ErrComposition       = errors.New("8141/8288 identity and verifier-access composition is not specified; activation disabled")
	ErrMissingWitness    = errors.New("stripped proof cannot reconstruct original witness or 8141 identifying hash")
	ErrUndefinedIdentity = errors.New("8288 candidate does not define a complete/stripped identifying hash")
)

// Transaction is an immutable revision-bound view of the shared native codec.
// Stripped proof bytes are represented internally by length-only zero buffers
// for shared signing/pricing; CompleteCopy refuses to export those placeholders.
type Transaction struct {
	p        *types.FrameProof12714
	revision Revision
	stripped map[int]uint64
}

// ActivationError never selects a locally invented composition for a node.
func ActivationError() error { return ErrComposition }

func New(p *types.FrameProof12714, revision Revision) (*Transaction, error) {
	raw, err := p.Encode()
	if err != nil {
		return nil, err
	}
	return Decode(raw, revision, Complete, types.Address{})
}

// boundedList rejects excess items before allocating their representations.
// The envelope byte limit alone does not bound []RawValue allocation overhead.
func boundedList(raw []byte, limit int) ([]rlp.RawValue, error) {
	contents, rest, err := rlp.SplitList(raw)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, errors.New("trailing RLP list bytes")
	}
	items := make([]rlp.RawValue, 0, limit)
	for len(contents) != 0 {
		if len(items) == limit {
			return nil, errors.New("RLP list item budget")
		}
		_, _, tail, err := rlp.Split(contents)
		if err != nil {
			return nil, err
		}
		items = append(items, contents[:len(contents)-len(tail)])
		contents = tail
	}
	return items, nil
}

func Decode(raw []byte, revision Revision, context Context, verifier types.Address) (*Transaction, error) {
	if revision != Proof040 && revision != Aggregation870 {
		return nil, errors.New("unknown immutable research revision")
	}
	if context > PoolAggregate {
		return nil, errors.New("unknown decoding context")
	}
	if len(raw) == 0 || raw[0] != types.FrameTxType || len(raw) > 8<<20 {
		return nil, errors.New("invalid research transaction envelope")
	}
	fields, err := boundedList(raw[1:], 6)
	if err != nil {
		return nil, err
	}
	if len(fields) != 6 {
		return nil, errors.New("expected shared six-field envelope")
	}
	// Enforce the same existing blob-count limit as the shared codec, before
	// asking its typed decoder to allocate a caller-sized hash array.
	if _, err := boundedList(fields[5], types.FrameMaxBlobs); err != nil {
		return nil, err
	}
	frameItems, err := boundedList(fields[3], 64)
	if err != nil {
		return nil, err
	}
	if len(frameItems) == 0 {
		return nil, errors.New("frame count outside 1..64")
	}
	frames := make([][]rlp.RawValue, len(frameItems))
	stripped := make(map[int]uint64)
	for i, item := range frameItems {
		f, err := boundedList(item, 6)
		if err != nil {
			return nil, err
		}
		frames[i] = f
		if len(f) != 6 {
			return nil, errors.New("invalid frame field count")
		}
		kind, _, _, err := rlp.Split(f[5])
		if err != nil {
			return nil, err
		}
		if kind == rlp.List {
			if context == Complete || revision != Aggregation870 {
				return nil, ErrComposition
			}
			pair, err := boundedList(f[5], 2)
			if err != nil {
				return nil, err
			}
			if len(pair) != 2 {
				return nil, errors.New("stripped data must be [claim, proof_length]")
			}
			var claim []byte
			var n uint64
			if err := rlp.DecodeBytes(pair[0], &claim); err != nil {
				return nil, err
			}
			if err := rlp.DecodeBytes(pair[1], &n); err != nil {
				return nil, err
			}
			if len(claim) != 64 || n != leanvm.SignatureBytes {
				return nil, errors.New("invalid stripped claim/proof length")
			}
			data := append(bytes.Clone(claim), make([]byte, int(n))...)
			frames[i][5], err = rlp.EncodeToBytes(data)
			if err != nil {
				return nil, err
			}
			stripped[i] = n
		}
	}
	fields[3], err = rlp.EncodeToBytes(frames)
	if err != nil {
		return nil, err
	}
	payload, err := rlp.EncodeToBytes(fields)
	if err != nil {
		return nil, err
	}
	p, err := types.DecodeProof12714(append([]byte{types.FrameTxType}, payload...))
	if err != nil {
		return nil, err
	}
	if err = p.Validate(); err != nil {
		return nil, err
	}
	tx := &Transaction{p: p, revision: revision, stripped: stripped}
	for i, f := range p.Frames {
		if revision == Proof040 && f.Mode == types.ModeProof12714 && f.Flags&types.ProofReadFlag12714 != 0 {
			return nil, errors.New("READ flag removed in 040e94a4")
		}
		if _, ok := stripped[i]; ok && !tx.eligible(i, verifier) {
			return nil, errors.New("stripped frame is not aggregatable")
		}
		if context == PoolAggregate && tx.eligible(i, verifier) {
			if _, ok := stripped[i]; !ok {
				return nil, errors.New("pool aggregate form must strip every eligible frame")
			}
		}
	}
	if context == PoolAggregate && len(stripped) == 0 {
		return nil, errors.New("aggregate form requires an eligible frame")
	}
	return tx, nil
}

func (t *Transaction) Revision() Revision                       { return t.revision }
func (t *Transaction) SigningHash() (types.Hash, error)         { return t.p.SigningHash() }
func (t *Transaction) GasBudget() (types.FrameGasBudget, error) { return t.p.GasBudget() }
func (t *Transaction) DataLength(i int) (uint64, error) {
	if i < 0 || i >= len(t.p.Frames) {
		return 0, errors.New("frame index")
	}
	return uint64(len(t.p.Frames[i].Data)), nil
}
func (t *Transaction) FrameData(current, index int) ([]byte, error) {
	if current < 0 || current >= len(t.p.Frames) || index < 0 || index >= len(t.p.Frames) {
		return nil, errors.New("frame index")
	}
	if t.revision == Proof040 && t.p.Frames[index].Mode == types.ModeProof12714 {
		return nil, errors.New("PROOF data cannot be read, including zero-length copies")
	}
	return t.p.FrameData(current, index)
}

func (t *Transaction) CompleteCopy() (*types.FrameProof12714, error) {
	if len(t.stripped) != 0 {
		return nil, ErrMissingWitness
	}
	raw, err := t.p.Encode()
	if err != nil {
		return nil, err
	}
	return types.DecodeProof12714(raw)
}

func (t *Transaction) IdentifyingHash() (types.Hash, error) {
	if len(t.stripped) != 0 {
		return types.Hash{}, ErrMissingWitness
	}
	if t.revision != Proof040 {
		return types.Hash{}, ErrUndefinedIdentity
	}
	sig, err := t.SigningHash()
	if err != nil {
		return types.Hash{}, err
	}
	var digests []byte
	for _, f := range t.p.Frames {
		if f.Mode == types.ModeProof12714 {
			digests = append(digests, crypto.Keccak256(f.Data[64:])...)
		}
	}
	witness := crypto.Keccak256(digests)
	preimage, err := rlp.EncodeToBytes([][]byte{sig[:], witness})
	if err != nil {
		return types.Hash{}, err
	}
	return types.BytesToHash(crypto.Keccak256([]byte{types.FrameTxType}, preimage)), nil
}

func (t *Transaction) eligible(i int, verifier types.Address) bool {
	if verifier.IsZero() || i < 0 || i >= len(t.p.Frames) {
		return false
	}
	f := t.p.Frames[i]
	return f.Mode == types.ModeProof12714 && f.Target != nil && *f.Target == verifier && f.Flags&(types.ProofReadFlag12714|types.ProofCommitFlag12714) == 0 && len(f.Data) == 64+leanvm.SignatureBytes && f.Limits.Execution >= VerifierCallGas
}

func (t *Transaction) claim(i int) (leanvm.Claim, error) {
	c, err := t.p.Claim(i)
	if err != nil {
		return leanvm.Claim{}, err
	}
	if c.Message == (types.Hash{}) {
		c.Message, err = t.SigningHash()
		if err != nil {
			return leanvm.Claim{}, err
		}
	}
	return leanvm.Claim{Key: c.Key, Message: c.Message}, nil
}

func (t *Transaction) Dependencies(verifier types.Address) ([]leanvm.Claim, error) {
	var cs []leanvm.Claim
	for i := range t.p.Frames {
		if t.eligible(i, verifier) {
			c, err := t.claim(i)
			if err != nil {
				return nil, err
			}
			cs = append(cs, c)
		}
	}
	return leanvm.CanonicalClaims(cs)
}

// CheckPublicMempoolDependencyLimit checks only MAX_SIGS_PER_TX after claim
// resolution and deduplication. It does not establish pool validity, which also
// requires EIP-8141 validation, code/state checks and authenticated witnesses.
// Block construction and format decoding deliberately do not call this policy.
func (t *Transaction) CheckPublicMempoolDependencyLimit(verifier types.Address) error {
	if t == nil || t.revision != Aggregation870 || verifier.IsZero() {
		return ErrComposition
	}
	cs, err := t.Dependencies(verifier)
	if err != nil {
		return err
	}
	if len(cs) > MaxPublicMempoolDependencies {
		return errors.New("public mempool distinct dependency limit exceeded")
	}
	return nil
}

// Strip only constructs the draft representation; it does NOT authenticate it.
// VerifyBlockProof must verify the exact selected statement before any use.
func (t *Transaction) Strip(indices []int, verifier types.Address) (*Transaction, error) {
	if t.revision != Aggregation870 {
		return nil, ErrComposition
	}
	raw, err := t.Encode()
	if err != nil {
		return nil, err
	}
	out, err := Decode(raw, t.revision, Block, verifier)
	if err != nil {
		return nil, err
	}
	for _, i := range indices {
		if !out.eligible(i, verifier) {
			return nil, fmt.Errorf("frame %d not aggregatable", i)
		}
		out.stripped[i] = leanvm.SignatureBytes
		clear(out.p.Frames[i].Data[64:])
	}
	return out, nil
}

func (t *Transaction) Encode() ([]byte, error) {
	raw, err := t.p.Encode()
	if err != nil {
		return nil, err
	}
	if len(t.stripped) == 0 {
		return raw, nil
	}
	var fields []rlp.RawValue
	var frames [][]rlp.RawValue
	if err := rlp.DecodeBytes(raw[1:], &fields); err != nil {
		return nil, err
	}
	if err := rlp.DecodeBytes(fields[3], &frames); err != nil {
		return nil, err
	}
	for i, n := range t.stripped {
		frames[i][5], err = rlp.EncodeToBytes([]any{t.p.Frames[i].Data[:64], n})
		if err != nil {
			return nil, err
		}
	}
	fields[3], err = rlp.EncodeToBytes(frames)
	if err != nil {
		return nil, err
	}
	payload, err := rlp.EncodeToBytes(fields)
	if err != nil {
		return nil, err
	}
	return append([]byte{types.FrameTxType}, payload...), nil
}

// CompleteEncodedLength is derivable without restoring signatures. It is the
// core envelope length; callers must separately add the selected pooled sidecar.
func (t *Transaction) CompleteEncodedLength() (int, error) {
	raw, err := t.p.Encode()
	return len(raw), err
}

func BlockDependencies(txs []*Transaction, verifier types.Address) ([]leanvm.Claim, error) {
	set := make(map[leanvm.Claim]struct{})
	for _, t := range txs {
		if t == nil || t.revision != Aggregation870 {
			return nil, ErrComposition
		}
		for i := range t.stripped {
			if !t.eligible(i, verifier) {
				return nil, errors.New("invalid stripped frame before commitments")
			}
			c, err := t.claim(i)
			if err != nil {
				return nil, err
			}
			set[c] = struct{}{}
			if len(set) > leanvm.MaxClaims {
				return nil, errors.New("block dependency bound exceeded")
			}
		}
	}
	out := make([]leanvm.Claim, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	return leanvm.CanonicalClaims(out)
}

func DependencyBytes(cs []leanvm.Claim) ([]byte, error) {
	canonical, err := leanvm.CanonicalClaims(cs)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(canonical)*96)
	for _, c := range canonical {
		var scheme [32]byte
		scheme[31] = 0x10
		out = append(out, scheme[:]...)
		out = append(out, c.Message[:]...)
		out = append(out, c.Key[:]...)
	}
	return out, nil
}

func DependencyHash(cs []leanvm.Claim) (types.Hash, error) {
	canonical, err := leanvm.CanonicalClaims(cs)
	if err != nil {
		return types.Hash{}, err
	}
	var statement []byte
	for _, c := range canonical {
		statement = append(statement, c.Message[:]...)
		statement = append(statement, c.Key[:]...)
	}
	return types.BytesToHash(crypto.Keccak256(statement)), nil
}

// ParseDependencies admits only the canonical 96-byte leanSPHINCS list. It
// does not establish that this is the statement of any transaction or block.
func ParseDependencies(raw []byte) ([]leanvm.Claim, error) {
	if len(raw)%96 != 0 || len(raw)/96 > leanvm.MaxClaims {
		return nil, errors.New("dependency encoding bound")
	}
	cs := make([]leanvm.Claim, len(raw)/96)
	for i := range cs {
		item := raw[i*96 : (i+1)*96]
		if !bytes.Equal(item[:31], make([]byte, 31)) || item[31] != 0x10 {
			return nil, errors.New("unsupported or reserved dependency scheme")
		}
		copy(cs[i].Message[:], item[32:64])
		copy(cs[i].Key[:], item[64:])
	}
	canonical, err := DependencyBytes(cs)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(canonical, raw) {
		return nil, errors.New("dependencies must be sorted and distinct")
	}
	return cs, nil
}

func VerifyBlockProof(b *leanvm.Backend, txs []*Transaction, verifier types.Address, proof []byte) error {
	cs, err := BlockDependencies(txs, verifier)
	if err != nil {
		return err
	}
	if len(proof) > leanvm.MaxProofBytes {
		return leanvm.ErrProofSize
	}
	if len(cs) == 0 {
		if len(proof) != 0 {
			return errors.New("nonempty proof without stripped frames")
		}
		return nil
	}
	return b.Verify(proof, cs)
}
