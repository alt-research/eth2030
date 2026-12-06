package types

import (
	"bytes"
	"errors"
	"fmt"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"sort"
)

// PQ8288GenesisRevision is the explicitly selected private fresh-genesis rule:
// complete and stripped transactions use their canonical signature hash as ID.
// Merged PROOF's witness-bound identity remains unchanged in other profiles.
const PQ8288GenesisRevision = "pq8288-87000095-sighash-v1"
const PQ8288MaxDependencies = 87381
const PQ8288MaxProofBytes = 1 << 20
const PQ8288SignatureBytes = 7740
const PQ8288VerifierCallGas uint64 = 13300

type Dependency8288 struct{ Message, Key Hash }

func copyStripped8288(input map[int]uint64) map[int]uint64 {
	if len(input) == 0 {
		return nil
	}
	out := make(map[int]uint64, len(input))
	for i, n := range input {
		out[i] = n
	}
	return out
}

// BindPQ8288 must be invoked by explicit chain authority before hash lookup.
// Neither decoding nor the presence of stripped data activates it implicitly.
func (tx *Transaction) BindPQ8288() error {
	f, ok := tx.inner.(*FrameTx8141)
	if !ok || !f.proof12714 || f.ProofCount12714() != 0 && f.ProofMode12714() != ModeProofClaims75fa {
		return errors.New("PQ8288 requires latest mode-3 PROOF")
	}
	if _, err := f.ProofProfile12714().SigningHash(); err != nil {
		return err
	}
	tx.pq8288.Store(true)
	return nil
}
func (tx *Transaction) UsesPQ8288() bool             { return tx.pq8288.Load() }
func (p *FrameProof12714) IsStripped8288(i int) bool { _, ok := p.stripped8288[i]; return ok }
func (p *FrameProof12714) eligible8288(i int) bool {
	if p == nil || i < 0 || i >= len(p.Frames) {
		return false
	}
	f := p.Frames[i]
	v := ProofClaimsVerifierAddresses()[2]
	return p.ProofMode() == ModeProofClaims75fa && f.Mode == ModeProofClaims75fa && f.Flags == 0 && f.Target != nil && *f.Target == v && len(f.Data) == 64+PQ8288SignatureBytes && !bytes.Equal(f.Data[:32], make([]byte, 32)) && f.Limits.Execution >= PQ8288VerifierCallGas && f.Limits.State == 0 && proof12714Zero(f.Value).Sign() == 0
}

// StripProofs8288 owns its output. Its zero backing reserves observable length
// for pricing, not witness bytes. Encoders emit only the explicit stripped pair.
func (p *FrameProof12714) StripProofs8288(indices []int) (*FrameProof12714, error) {
	if p == nil || p.nonce8250 || p.ProofMode() != ModeProofClaims75fa {
		return nil, errors.New("PQ8288 requires latest PROOF revision")
	}
	raw, err := p.Encode()
	if err != nil {
		return nil, err
	}
	out, err := DecodeProofClaimsAtRevision(raw, LatestProofClaimsRevision)
	if err != nil {
		return nil, err
	}
	out.stripped8288 = copyStripped8288(p.stripped8288)
	if out.stripped8288 == nil {
		out.stripped8288 = make(map[int]uint64)
	}
	for _, i := range indices {
		if !out.eligible8288(i) {
			return nil, fmt.Errorf("frame %d is not aggregatable", i)
		}
		out.stripped8288[i] = PQ8288SignatureBytes
		clear(out.Frames[i].Data[64:])
	}
	return out, nil
}
func (p *FrameProof12714) StrippedDependencies8288() ([]Dependency8288, error) {
	h, err := p.SigningHash()
	if err != nil {
		return nil, err
	}
	deps := make([]Dependency8288, 0, len(p.stripped8288))
	for i, n := range p.stripped8288 {
		if n != PQ8288SignatureBytes || !p.eligible8288(i) {
			return nil, fmt.Errorf("frame %d is not aggregatable", i)
		}
		f := p.Frames[i]
		var d Dependency8288
		copy(d.Key[:], f.Data[:32])
		copy(d.Message[:], f.Data[32:64])
		if d.Message == (Hash{}) {
			d.Message = h
		}
		deps = append(deps, d)
	}
	return CanonicalDependencies8288(deps)
}
func CanonicalDependencies8288(input []Dependency8288) ([]Dependency8288, error) {
	if len(input) > PQ8288MaxDependencies {
		return nil, errors.New("PQ8288 dependency bound")
	}
	deps := append([]Dependency8288(nil), input...)
	for _, d := range deps {
		if d.Key == (Hash{}) {
			return nil, errors.New("zero PQ8288 key")
		}
	}
	sort.Slice(deps, func(i, j int) bool {
		if n := bytes.Compare(deps[i].Message[:], deps[j].Message[:]); n != 0 {
			return n < 0
		}
		return bytes.Compare(deps[i].Key[:], deps[j].Key[:]) < 0
	})
	n := 0
	for _, d := range deps {
		if n == 0 || deps[n-1] != d {
			deps[n] = d
			n++
		}
	}
	return deps[:n], nil
}
func DependenciesHash8288(deps []Dependency8288) (Hash, error) {
	canonical, err := CanonicalDependencies8288(deps)
	if err != nil {
		return Hash{}, err
	}
	if len(deps) != len(canonical) {
		return Hash{}, errors.New("noncanonical PQ8288 dependencies")
	}
	raw := make([]byte, 0, len(deps)*64)
	for i, d := range deps {
		if d != canonical[i] {
			return Hash{}, errors.New("unsorted PQ8288 dependencies")
		}
		raw = append(raw, d.Message[:]...)
		raw = append(raw, d.Key[:]...)
	}
	return Hash(gethcrypto.Keccak256Hash(raw)), nil
}
func boundedProofList8288(raw []byte, limit int) ([]rlp.RawValue, error) {
	content, rest, err := rlp.SplitList(raw)
	if err != nil || len(rest) != 0 {
		return nil, errors.New("invalid PQ8288 list")
	}
	count, err := rlp.CountValues(content)
	if err != nil || count > limit {
		return nil, errors.New("PQ8288 list item bound")
	}
	var items []rlp.RawValue
	if err := rlp.DecodeBytes(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}
func proofRawFields8288(raw []byte) ([]rlp.RawValue, [][]rlp.RawValue, error) {
	fields, err := boundedProofList8288(raw[1:], 6)
	if err != nil {
		return nil, nil, err
	}
	if len(fields) != 6 {
		return nil, nil, errors.New("PQ8288 envelope arity")
	}
	items, err := boundedProofList8288(fields[3], 64)
	if err != nil {
		return nil, nil, err
	}
	frames := make([][]rlp.RawValue, len(items))
	for i, item := range items {
		frames[i], err = boundedProofList8288(item, 6)
		if err != nil {
			return nil, nil, err
		}
		if len(frames[i]) != 6 {
			return nil, nil, errors.New("PQ8288 frame arity")
		}
	}
	return fields, frames, nil
}
func packProofFields8288(fields []rlp.RawValue, frames [][]rlp.RawValue) ([]byte, error) {
	var err error
	fields[3], err = rlp.EncodeToBytes(frames)
	if err != nil {
		return nil, err
	}
	data, err := rlp.EncodeToBytes(fields)
	return append([]byte{FrameTxType}, data...), err
}
func normalizeStripped8288(raw []byte) ([]byte, map[int]uint64, error) {
	fields, frames, err := proofRawFields8288(raw)
	if err != nil {
		return nil, nil, err
	}
	var stripped map[int]uint64
	for i, f := range frames {
		kind, _, _, err := rlp.Split(f[5])
		if err != nil {
			return nil, nil, err
		}
		if kind != rlp.List {
			continue
		}
		pair, pairErr := boundedProofList8288(f[5], 2)
		if pairErr != nil {
			return nil, nil, pairErr
		}
		if len(pair) != 2 {
			return nil, nil, errors.New("stripped data must be [claim,length]")
		}
		var claim []byte
		var n uint64
		var mode, flags uint8
		if err := rlp.DecodeBytes(pair[0], &claim); err != nil {
			return nil, nil, err
		}
		if err := rlp.DecodeBytes(pair[1], &n); err != nil {
			return nil, nil, err
		}
		if err := rlp.DecodeBytes(f[0], &mode); err != nil {
			return nil, nil, err
		}
		if err := rlp.DecodeBytes(f[1], &flags); err != nil {
			return nil, nil, err
		}
		if mode != ModeProofClaims75fa || flags != 0 || len(claim) != 64 || n != PQ8288SignatureBytes {
			return nil, nil, errors.New("invalid stripped proof fields")
		}
		if stripped == nil {
			stripped = make(map[int]uint64)
		}
		stripped[i] = n
		data := make([]byte, 64+PQ8288SignatureBytes)
		copy(data, claim)
		f[5], err = rlp.EncodeToBytes(data)
		if err != nil {
			return nil, nil, err
		}
	}
	if len(stripped) == 0 {
		return raw, nil, nil
	}
	data, err := packProofFields8288(fields, frames)
	return data, stripped, err
}
func encodeStripped8288(raw []byte, stripped map[int]uint64) ([]byte, error) {
	if len(stripped) == 0 {
		return raw, nil
	}
	fields, frames, err := proofRawFields8288(raw)
	if err != nil {
		return nil, err
	}
	for i, n := range stripped {
		if i < 0 || i >= len(frames) || n != PQ8288SignatureBytes {
			return nil, errors.New("invalid stripped index or length")
		}
		var data []byte
		if err := rlp.DecodeBytes(frames[i][5], &data); err != nil {
			return nil, err
		}
		if len(data) != 64+PQ8288SignatureBytes {
			return nil, errors.New("invalid stripped backing length")
		}
		frames[i][5], err = rlp.EncodeToBytes([]any{data[:64], n})
		if err != nil {
			return nil, err
		}
	}
	return packProofFields8288(fields, frames)
}

// Aggregatable8288 is a structural predicate; actual raw proof verification is
// still mandatory before it may enter a block aggregate.
func (p *FrameProof12714) Aggregatable8288(index int) bool { return p.eligible8288(index) }
