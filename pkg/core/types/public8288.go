package types

import (
	"bytes"
	"errors"
	"io"
	"math"
	"slices"

	"github.com/ethereum/go-ethereum/rlp"
	"golang.org/x/crypto/sha3"
)

// Public8288Revision selects the P0 extension of EIP-8141 at this commit.
// The high bit of the local authority distinguishes two mode-3 encodings.
const Public8288Revision = "17e50434e1fa956e166e6904da52d7d704b8ed87"
const publicAuthority = 0x100 | uint32(ModeProofClaims75fa)

type PublicDependency [90]byte

// NewPublic8288Transaction builds the reserved-key, seven-field envelope.
// Its FrameProof12714 input supplies fields, not a preselected nonce profile.
func NewPublic8288Transaction(p *FrameProof12714) (*Transaction, error) {
	if p == nil {
		return nil, errors.New("missing P0 fields")
	}
	fields := *p
	fields.nonce8250 = true
	return NewFrameTransactionClaimsAtRevision(&fields, Public8288Revision)
}

func (tx *FrameTx8141) IsPublic8288() bool {
	return tx != nil && tx.proofModeAuthority != nil && tx.proofModeAuthority.Load() == publicAuthority
}

func PublicClaimLength(d []byte) (int, error) {
	if len(d) >= 2 {
		k, m := int(d[0]), int(d[1])
		if k >= 32 && k <= 64 && m >= 32 && m <= 64 && len(d) >= 2+k+m && len(bytes.Trim(d[2:2+k], "\x00")) != 0 {
			return 2 + k + m, nil
		}
	}
	return 0, errors.New("invalid EIP-8141 length-delimited claim")
}

func (p *FrameProof12714) SigningHash40() (out [40]byte, err error) {
	if p == nil || !p.public8288 {
		return out, errors.New("40-byte signing hash requires P0")
	}
	frames := make([]any, len(p.Frames))
	for i, f := range p.Frames {
		if f.Mode != ModeProofClaims75fa {
			frames[i] = f
			continue
		}
		n, e := PublicClaimLength(f.Data)
		if e != nil {
			return out, e
		}
		frames[i] = []any{f.Mode, f.Flags, addressPtrToBytes(f.Target), f.Limits, proof12714Zero(f.Value), []any{f.Data[:n], uint64(len(f.Data) - n)}}
	}
	h := sha3.NewLegacyKeccak256()
	h.Write([]byte{FrameTxType})
	if e := rlp.Encode(h, p.payloadFields(frames)); e != nil {
		return out, e
	}
	_, err = io.ReadFull(h.(io.Reader), out[:])
	return
}

func (p *FrameProof12714) PublicClaim(i int, h [40]byte) (Address, []byte, []byte, error) {
	if p == nil || !p.public8288 || i < 0 || i >= len(p.Frames) || p.Frames[i].Mode != ModeProofClaims75fa {
		return Address{}, nil, nil, errors.New("not a P0 proof")
	}
	f := p.Frames[i]
	a := p.Sender
	if f.Target != nil {
		a = *f.Target
	}
	n, err := PublicClaimLength(f.Data)
	if err != nil {
		return a, nil, nil, err
	}
	claim := bytes.Clone(f.Data[:n])
	m := claim[2+int(claim[0]):]
	if (len(m) == 32 || len(m) == 40) && len(bytes.Trim(m, "\x00")) == 0 {
		copy(m, h[:])
	}
	return a, claim, f.Data[n:], nil
}

func (p *FrameProof12714) validatePublicFrame(i int) error {
	f := p.Frames[i]
	if f.Flags != 0 || f.Limits.State != 0 || i > 0 && p.Frames[i-1].Mode != ModeProofClaims75fa && (f.Mode != ModeDependency8288 || p.Frames[i-1].Mode != ModeDependency8288) {
		return errors.New("invalid P0 frame prefix")
	}
	if f.Mode == ModeDependency8288 {
		if f.Target != nil {
			return errors.New("dependency target must be absent")
		}
		return validatePublicDependencies(f)
	}
	a, c, sig, e := p.PublicClaim(i, [40]byte{})
	if e != nil {
		return e
	}
	v := ProofClaimsVerifierAddresses()
	if a == v[2] && (c[0] != 36 || c[1] != 32 || len(sig) != 5646 || f.Limits.Execution < 21300) || a == v[0] && (c[0] != 32 || c[1] != 32 || len(sig) != 65 || f.Limits.Execution < 3100) {
		return errors.New("invalid P0 protocol proof width or budget")
	}
	return nil
}

// ResolvePublicDependency always works on a value copy. Frame introspection
// continues to expose the original, possibly zero, message.
func ResolvePublicDependency(row PublicDependency, h Hash) PublicDependency {
	if Hash(row[58:]) == (Hash{}) {
		copy(row[58:], h[:])
	}
	return row
}

func validatePublicDependencies(f Frame8141) error {
	n := len(f.Data) / 90
	if n < 1 || n > MaxDependenciesPerFrame8288 || len(f.Data)%90 != 0 || f.Limits.Execution != uint64(n)*DependencyExecutionGas8288 {
		return errors.New("invalid P0 dependency count or budget")
	}
	for d := f.Data; len(d) > 0; d = d[90:] {
		if Address(d[:20]) != ProofClaimsVerifierAddresses()[2] || d[20] != 36 || d[21] != 32 || len(bytes.Trim(d[22:58], "\x00")) == 0 {
			return errors.New("invalid P0 dependency")
		}
	}
	return nil
}

// PublicDependencies retains occurrence order. Only proof projection deduplicates.
func (tx *FrameTx8141) PublicDependencies() ([]PublicDependency, error) {
	if !tx.IsPublic8288() {
		return nil, errors.New("P0 profile required")
	}
	h, e := tx.SigningHash()
	if e != nil {
		return nil, e
	}
	var out []PublicDependency
	for _, f := range tx.Frames {
		if f.Mode != ModeDependency8288 {
			continue
		}
		if err := validatePublicDependencies(f); err != nil {
			return nil, err
		}
		for d := f.Data; len(d) > 0; d = d[90:] {
			out = append(out, ResolvePublicDependency(PublicDependency(d[:90]), h))
		}
	}
	return out, nil
}
func PublicUnion(rows []PublicDependency) []byte {
	slices.SortFunc(rows, func(a, b PublicDependency) int { return bytes.Compare(a[:], b[:]) })
	var entries []byte
	for _, r := range slices.Compact(rows) {
		entries = append(entries, r[:]...)
	}
	return entries
}

func (p *FrameProof12714) publicGas() (b FrameGasBudget, err error) {
	if len(p.Frames) == 0 || len(p.Frames) > frame8141MaxFrames {
		return b, errors.New("invalid P0 frame count")
	}
	invalid := errors.New("P0 frame gas overflow or execution cap")
	b.Intrinsic = 12000 + 475*uint64(len(p.Frames))
	b.CalldataFloor = 12000
	var exec uint64
	for _, f := range p.Frames {
		if len(f.Data) > frame8141ExecutionGasCap/64 || f.Limits.Execution > frame8141ExecutionGasCap || math.MaxUint64-b.StateReservation < f.Limits.State {
			return b, invalid
		}
		b.StateReservation += f.Limits.State
		exec += f.Limits.Execution
		raw, e := rlp.EncodeToBytes(f)
		if e != nil {
			return b, e
		}
		b.CalldataFloor += 64 * uint64(len(raw))
		end := len(f.Data)
		if f.Mode == ModeProofClaims75fa {
			end, e = PublicClaimLength(f.Data)
			if e != nil {
				return b, e
			}
		}
		if f.Mode == ModeDependency8288 {
			if e = validatePublicDependencies(f); e != nil {
				return b, e
			}
			charge := DependencyProofGas8288 * uint64(len(f.Data)/90)
			b.Intrinsic += charge
			b.CalldataFloor += charge
		}
		for i, v := range f.Data {
			if i >= end || v != 0 {
				b.Intrinsic += 16
			} else {
				b.Intrinsic += 4
			}
		}
		if proof12714Zero(f.Value).Sign() > 0 && f.Target != nil && *f.Target != p.Sender {
			b.Intrinsic += 6000
		}
	}
	b.ExecutionReservation = max(b.Intrinsic+exec, b.CalldataFloor)
	if b.ExecutionReservation > frame8141ExecutionGasCap || math.MaxUint64-b.StateReservation < b.ExecutionReservation {
		return b, invalid
	}
	b.MaxGas = b.ExecutionReservation + b.StateReservation
	return b, nil
}
