// Pinned EIPs PR #12714 semantics; explicit experimental activation only.
package types

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"

	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

const (
	FrameProof12714Profile        = "proof-12714-9c7074e0"
	FrameProof12714Revision       = "9c7074e01b8698e057aa46363761a902f4e3edd8"
	ModeProof12714          uint8 = 4
	ProofCommitFlag12714    uint8 = 8
	ProofReadFlag12714      uint8 = 16
)

// FrameProof12714 is the proposal's six-field envelope, deliberately distinct from
// FrameTx8141's seven-field signature-list envelope and keyed variants.
type FrameProof12714 struct {
	public8288          bool
	nonce8250           bool
	nonceKeys8250       []*big.Int
	assert7906          bool
	dependency8288      bool
	proofMode           uint8
	proofClaims         bool
	stripped8288        map[int]uint64
	ChainID             *big.Int
	Nonce               uint64
	Sender              Address
	Frames              []Frame8141
	Fees                FrameFeeBudget
	BlobVersionedHashes []Hash
}

func DecodeProof12714(raw []byte) (*FrameProof12714, error) {
	if len(raw) == 0 || raw[0] != FrameTxType {
		return nil, errors.New("PROOF experiment requires type 0x06")
	}
	if isProof8250Envelope(raw[1:]) {
		return decodeProof8250(raw[1:])
	}
	if err := preflightProof12714Lists(raw[1:]); err != nil {
		return nil, fmt.Errorf("six-field PROOF envelope: %w", err)
	}
	normalized, stripped, err := normalizeStripped8288(raw)
	if err != nil {
		return nil, err
	}
	var tx FrameProof12714
	if err := rlp.DecodeBytes(normalized[1:], &tx); err != nil {
		return nil, fmt.Errorf("six-field PROOF envelope: %w", err)
	}
	tx.stripped8288 = stripped
	if len(stripped) != 0 {
		tx.proofMode, tx.proofClaims = ModeProofClaims75fa, true
	}
	return &tx, nil
}

// Reject oversized collections before the reflection decoder allocates their
// elements. These are the existing profile limits, not new consensus rules.
func preflightProof12714Lists(raw []byte) error {
	fields, rest, err := rlp.SplitList(raw)
	if err != nil {
		return err
	}
	if len(rest) != 0 {
		return errors.New("trailing envelope data")
	}
	for i := 0; i < 6; i++ {
		_, _, tail, err := rlp.Split(fields)
		if err != nil {
			return err
		}
		if i == 3 || i == 5 {
			limit := frame8141MaxFrames
			if i == 5 {
				limit = FrameMaxBlobs
			}
			items, _, err := rlp.SplitList(fields[:len(fields)-len(tail)])
			if err != nil {
				return err
			}
			for n := 0; len(items) != 0; n++ {
				if n == limit {
					return errors.New("PROOF collection count exceeds existing profile limit")
				}
				_, _, items, err = rlp.Split(items)
				if err != nil {
					return err
				}
			}
		}
		fields = tail
	}
	if len(fields) != 0 {
		return errors.New("expected six envelope fields")
	}
	return nil
}

func (tx *FrameProof12714) Encode() ([]byte, error) {
	if tx == nil {
		return nil, errors.New("nil PROOF transaction")
	}
	payload, err := rlp.EncodeToBytes(tx.payloadFields(tx.Frames))
	if err != nil {
		return nil, err
	}
	return encodeStripped8288(append([]byte{FrameTxType}, payload...), tx.stripped8288)
}

func (tx *FrameProof12714) Hash() (Hash, error) {
	raw, err := tx.Encode()
	if err != nil {
		return Hash{}, err
	}
	return Hash(gethcrypto.Keccak256Hash(raw)), nil
}

// SigningHash changes only the representation of proof data. In particular,
// explicit-message proofs are elided too, and the original bytes stay intact.
func (tx *FrameProof12714) SigningHash() (Hash, error) {
	if tx == nil {
		return Hash{}, errors.New("nil PROOF transaction")
	}
	if tx.public8288 {
		h, e := tx.SigningHash40()
		return Hash(h[:32]), e
	}
	frames := make([]any, len(tx.Frames))
	for i, f := range tx.Frames {
		var data any = f.Data
		if f.Mode == tx.ProofMode() {
			if len(f.Data) < 64 {
				return Hash{}, errors.New("short proof claim")
			}
			elided := []any{f.Data[:64], uint64(len(f.Data) - 64)}
			if f.Flags&ProofCommitFlag12714 != 0 {
				elided = append(elided, gethcrypto.Keccak256(f.Data[64:]))
			}
			data = elided
		}
		var target []byte
		if f.Target != nil {
			target = f.Target[:]
		}
		frames[i] = []any{f.Mode, f.Flags, target, f.Limits, proof12714Zero(f.Value), data}
	}
	payload, err := rlp.EncodeToBytes(tx.payloadFields(frames))
	if err != nil {
		return Hash{}, err
	}
	return Hash(gethcrypto.Keccak256Hash([]byte{FrameTxType}, payload)), nil
}

type ProofClaim12714 struct {
	Verifier Address
	Key      Hash
	Message  Hash // Encoded zero remains zero for introspection.
	Proof    []byte
}

func (tx *FrameProof12714) Claim(index int) (ProofClaim12714, error) {
	if tx == nil || tx.public8288 || index < 0 || index >= len(tx.Frames) || tx.Frames[index].Mode != tx.ProofMode() || len(tx.Frames[index].Data) < 64 {
		return ProofClaim12714{}, errors.New("index does not identify a proof claim")
	}
	f := tx.Frames[index]
	c := ProofClaim12714{Verifier: tx.Sender, Proof: bytes.Clone(f.Data[64:])}
	if f.Target != nil {
		c.Verifier = *f.Target
	}
	copy(c.Key[:], f.Data[:32])
	copy(c.Message[:], f.Data[32:64])
	return c, nil
}

func (c ProofClaim12714) Input(signingHash Hash) []byte {
	msg := c.Message
	if msg == (Hash{}) {
		msg = signingHash
	}
	input := make([]byte, 64, 64+len(c.Proof))
	copy(input, c.Key[:])
	copy(input[32:], msg[:])
	return append(input, c.Proof...)
}

// FrameData applies the proposal's visibility predicate even to empty copies.
// The returned bytes are encoded data, not zero-message-resolved verifier input.
func (tx *FrameProof12714) FrameData(current, index int) ([]byte, error) {
	if tx == nil || current < 0 || current >= len(tx.Frames) || index < 0 || index >= len(tx.Frames) {
		return nil, errors.New("frame index out of bounds")
	}
	f, caller := tx.Frames[index], tx.Frames[current]
	if tx.proofClaims && f.Mode == tx.ProofMode() {
		return nil, errors.New("claims proof data is not readable")
	}
	if caller.Mode == tx.ProofMode() || f.Mode == tx.ProofMode() && (caller.Mode != ModeVerify || f.Flags&ProofReadFlag12714 == 0) {
		return nil, errors.New("proof data is not readable in this frame")
	}
	return bytes.Clone(f.Data), nil
}

func (tx *FrameProof12714) Validate() error {
	if tx == nil {
		return errors.New("nil PROOF transaction")
	}
	if !proof12714Uint256(tx.ChainID) || !proof12714Uint256(tx.Fees.MaxFee) || !proof12714Uint256(tx.Fees.MaxPriorityFeePerGas) || !tx.nonce8250 && tx.Nonce == math.MaxUint64 {
		return errors.New("invalid PROOF nonce, chain ID or fees")
	}
	if tx.nonce8250 {
		if tx.ProofMode() != ModeProofClaims75fa || !tx.proofClaims {
			return errors.New("keyed PROOF requires latest claims revision")
		}
		if err := ValidateNonceKeys8250(tx.nonceKeys8250, tx.Nonce); err != nil {
			return err
		}
	}
	if len(tx.Frames) == 0 || len(tx.Frames) > 64 {
		return errors.New("frame count outside 1..64")
	}
	if len(tx.BlobVersionedHashes) > FrameMaxBlobs {
		return errors.New("blob count exceeds EIP-7594 limit")
	}
	for _, h := range tx.BlobVersionedHashes {
		if h[0] != 1 {
			return errors.New("invalid blob version")
		}
	}
	expiry := false
	proofFlags := uint8(ProofCommitFlag12714 | ProofReadFlag12714)
	if tx.proofClaims {
		proofFlags = ProofCommitFlag12714
	}
	assertionSeen := false
	for i, f := range tx.Frames {
		dependency := f.Mode == ModeDependency8288 && tx.dependency8288 && tx.proofClaims && tx.ProofMode() == ModeProofClaims75fa
		if dependency && !tx.public8288 {
			if err := validateDependencyFrame8288(tx.Frames, i); err != nil {
				return fmt.Errorf("frame%d: %w", i, err)
			}
		}
		assertion := tx.assert7906 && tx.proofClaims && tx.ProofMode() == ModeProofClaims75fa && f.Mode == ModeAssertClaims7906
		if assertionSeen && !assertion {
			return errors.New("ASSERT frames must form a trailing suffix")
		}
		assertionSeen = assertionSeen || assertion
		if !proof12714Uint256(f.Value) || f.Mode != ModeSender && proof12714Zero(f.Value).Sign() != 0 {
			return fmt.Errorf("frame %d: invalid value", i)
		}
		if tx.public8288 && (dependency || f.Mode == tx.ProofMode()) {
			if err := tx.validatePublicFrame(i); err != nil {
				return err
			}
		} else if f.Mode == tx.ProofMode() {
			if i > 0 && tx.Frames[i-1].Mode != tx.ProofMode() || f.Flags & ^proofFlags != 0 || f.Limits.State != 0 || len(f.Data) < 64 {
				return fmt.Errorf("frame %d: invalid proof fields or order", i)
			}
			if bytes.Equal(f.Data[:32], make([]byte, 32)) || f.Flags&ProofCommitFlag12714 != 0 && bytes.Equal(f.Data[32:64], make([]byte, 32)) {
				return errors.New("zero proof key or self-committed canonical proof")
			}
		} else if f.Mode > ModeSender && !assertion && !dependency || f.Flags & ^uint8(7) != 0 && f.Mode != tx.ProofMode() {
			return fmt.Errorf("frame %d: invalid mode or flags", i)
		}
		if f.Flags&FrameApproveExecution != 0 && f.Target != nil && *f.Target != tx.Sender {
			return errors.New("execution approval target is not sender")
		}
		if f.Flags&FrameAtomicBatch != 0 && (f.Mode == ModeVerify || assertion || i+1 == len(tx.Frames) || tx.Frames[i+1].Mode == ModeVerify || tx.assert7906 && tx.Frames[i+1].Mode == ModeAssertClaims7906) {
			return errors.New("invalid atomic batch")
		}
		if (f.Flags&FrameAtomicBatch != 0 || i > 0 && tx.Frames[i-1].Flags&FrameAtomicBatch != 0) && f.Flags&3 != 0 {
			return errors.New("approval inside atomic batch")
		}
		if f.Mode == ModeVerify && f.Target != nil && *f.Target == FrameExpiryVerifier {
			if expiry || f.Flags != 0 || f.Limits.State != 0 || len(f.Data) != 8 {
				return errors.New("invalid expiry frame")
			}
			expiry = true
		}
	}
	_, err := tx.GasBudget()
	return err
}

func (tx *FrameProof12714) GasBudget() (FrameGasBudget, error) {
	var b FrameGasBudget
	if tx == nil {
		return b, errors.New("nil PROOF transaction")
	}
	if tx.public8288 {
		return tx.publicGas()
	}
	if tx.nonce8250 {
		return tx.keyedProfile8250().GasBudget()
	}
	if len(tx.Frames) == 0 || len(tx.Frames) > 64 {
		return b, errors.New("frame count outside 1..64")
	}
	add := func(a, c uint64) uint64 {
		sum, carry := bits.Add64(a, c, 0)
		if carry != 0 {
			return math.MaxUint64
		}
		return sum
	}
	base := uint64(12000) + uint64(len(tx.Frames))*475
	declarations, err := DependencyDeclarations8288(tx.Frames)
	if err != nil {
		return b, err
	}
	base = add(base, declarations*DependencyProofGas8288)
	intrinsic, floor, execution, state := base, base, uint64(0), uint64(0)
	for _, f := range tx.Frames {
		// The floor alone makes larger data invalid. Reject before scanning it.
		if len(f.Data) > (1<<24)/64 {
			return b, errors.New("frame data exceeds EIP-7825 floor capacity")
		}
		tokens := uint64(0)
		for i, v := range f.Data {
			if v != 0 || f.Mode == tx.ProofMode() && i >= 64 {
				tokens += 4
			} else {
				tokens++
			}
		}
		intrinsic = add(intrinsic, tokens*4)
		floor = add(floor, uint64(len(f.Data))*64)
		if proof12714Zero(f.Value).Sign() > 0 && f.Target != nil && *f.Target != tx.Sender {
			intrinsic = add(intrinsic, 6000)
			floor = add(floor, 6000)
		}
		execution = add(execution, f.Limits.Execution)
		state = add(state, f.Limits.State)
		if floor > 1<<24 || add(intrinsic, execution) > 1<<24 {
			return b, errors.New("PROOF execution or calldata floor exceeds EIP-7825 cap")
		}
	}
	reserved := max(add(intrinsic, execution), floor)
	if reserved > 1<<24 || add(execution, state) == math.MaxUint64 || add(reserved, state) == math.MaxUint64 {
		return b, errors.New("PROOF gas overflow or EIP-7825 execution cap")
	}
	return FrameGasBudget{Intrinsic: intrinsic, CalldataFloor: floor, ExecutionReservation: reserved, StateReservation: state, MaxGas: add(reserved, state)}, nil
}

func proof12714Zero(v *big.Int) *big.Int {
	if v == nil {
		return new(big.Int)
	}
	return v
}
func proof12714Uint256(v *big.Int) bool { return v == nil || v.Sign() >= 0 && v.BitLen() <= 256 }
