// Package proof12714 implements the offline, pinned EIPs PR #12714 experiment.
// It is not a node transaction decoder, fork selection or public activation.
package proof12714

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

const (
	Profile          = "proof-12714-9c7074e0"
	Revision         = "9c7074e01b8698e057aa46363761a902f4e3edd8"
	ProofMode  uint8 = 4
	CommitFlag uint8 = 8
	ReadFlag   uint8 = 16
)

// Transaction is the proposal's six-field envelope, deliberately distinct from
// types.FrameTx8141's seven-field signature-list envelope and keyed variants.
type Transaction struct {
	ChainID             *big.Int
	Nonce               uint64
	Sender              types.Address
	Frames              []types.Frame8141
	Fees                types.FrameFeeBudget
	BlobVersionedHashes []types.Hash
}

func Decode(raw []byte) (*Transaction, error) {
	if len(raw) == 0 || raw[0] != types.FrameTxType {
		return nil, errors.New("PROOF experiment requires type 0x06")
	}
	var tx Transaction
	if err := rlp.DecodeBytes(raw[1:], &tx); err != nil {
		return nil, fmt.Errorf("six-field PROOF envelope: %w", err)
	}
	return &tx, nil
}

func (tx *Transaction) Encode() ([]byte, error) {
	if tx == nil {
		return nil, errors.New("nil PROOF transaction")
	}
	payload, err := rlp.EncodeToBytes(tx)
	if err != nil {
		return nil, err
	}
	return append([]byte{types.FrameTxType}, payload...), nil
}

func (tx *Transaction) Hash() (types.Hash, error) {
	raw, err := tx.Encode()
	if err != nil {
		return types.Hash{}, err
	}
	return types.Hash(gethcrypto.Keccak256Hash(raw)), nil
}

// SigningHash changes only the representation of proof data. In particular,
// explicit-message proofs are elided too, and the original bytes stay intact.
func (tx *Transaction) SigningHash() (types.Hash, error) {
	if tx == nil {
		return types.Hash{}, errors.New("nil PROOF transaction")
	}
	frames := make([]any, len(tx.Frames))
	for i, f := range tx.Frames {
		var data any = f.Data
		if f.Mode == ProofMode {
			if len(f.Data) < 64 {
				return types.Hash{}, errors.New("short proof claim")
			}
			elided := []any{f.Data[:64], uint64(len(f.Data) - 64)}
			if f.Flags&CommitFlag != 0 {
				elided = append(elided, gethcrypto.Keccak256(f.Data[64:]))
			}
			data = elided
		}
		var target []byte
		if f.Target != nil {
			target = f.Target[:]
		}
		frames[i] = []any{f.Mode, f.Flags, target, f.Limits, zero(f.Value), data}
	}
	payload, err := rlp.EncodeToBytes([]any{zero(tx.ChainID), tx.Nonce, tx.Sender, frames, tx.Fees, tx.BlobVersionedHashes})
	if err != nil {
		return types.Hash{}, err
	}
	return types.Hash(gethcrypto.Keccak256Hash([]byte{types.FrameTxType}, payload)), nil
}

type Claim struct {
	Verifier types.Address
	Key      types.Hash
	Message  types.Hash // Encoded zero remains zero for introspection.
	Proof    []byte
}

func (tx *Transaction) Claim(index int) (Claim, error) {
	if tx == nil || index < 0 || index >= len(tx.Frames) || tx.Frames[index].Mode != ProofMode || len(tx.Frames[index].Data) < 64 {
		return Claim{}, errors.New("index does not identify a proof claim")
	}
	f := tx.Frames[index]
	c := Claim{Verifier: tx.Sender, Proof: bytes.Clone(f.Data[64:])}
	if f.Target != nil {
		c.Verifier = *f.Target
	}
	copy(c.Key[:], f.Data[:32])
	copy(c.Message[:], f.Data[32:64])
	return c, nil
}

func (c Claim) Input(signingHash types.Hash) []byte {
	msg := c.Message
	if msg == (types.Hash{}) {
		msg = signingHash
	}
	input := make([]byte, 64, 64+len(c.Proof))
	copy(input, c.Key[:])
	copy(input[32:], msg[:])
	return append(input, c.Proof...)
}

// FrameData applies the proposal's visibility predicate even to empty copies.
// The returned bytes are encoded data, not zero-message-resolved verifier input.
func (tx *Transaction) FrameData(current, index int) ([]byte, error) {
	if tx == nil || current < 0 || current >= len(tx.Frames) || index < 0 || index >= len(tx.Frames) {
		return nil, errors.New("frame index out of bounds")
	}
	f, caller := tx.Frames[index], tx.Frames[current]
	if caller.Mode == ProofMode || f.Mode == ProofMode && (caller.Mode != types.ModeVerify || f.Flags&ReadFlag == 0) {
		return nil, errors.New("proof data is not readable in this frame")
	}
	return bytes.Clone(f.Data), nil
}

func (tx *Transaction) Validate() error {
	if tx == nil {
		return errors.New("nil PROOF transaction")
	}
	if !uint256(tx.ChainID) || !uint256(tx.Fees.MaxFee) || !uint256(tx.Fees.MaxPriorityFeePerGas) || tx.Nonce == math.MaxUint64 {
		return errors.New("invalid PROOF nonce, chain ID or fees")
	}
	if len(tx.Frames) == 0 || len(tx.Frames) > 64 {
		return errors.New("frame count outside 1..64")
	}
	if len(tx.BlobVersionedHashes) > types.FrameMaxBlobs {
		return errors.New("blob count exceeds EIP-7594 limit")
	}
	for _, h := range tx.BlobVersionedHashes {
		if h[0] != 1 {
			return errors.New("invalid blob version")
		}
	}
	expiry := false
	for i, f := range tx.Frames {
		if !uint256(f.Value) || f.Mode != types.ModeSender && zero(f.Value).Sign() != 0 {
			return fmt.Errorf("frame %d: invalid value", i)
		}
		if f.Mode == ProofMode {
			if i > 0 && tx.Frames[i-1].Mode != ProofMode || f.Flags & ^uint8(CommitFlag|ReadFlag) != 0 || f.Limits.State != 0 || len(f.Data) < 64 {
				return fmt.Errorf("frame %d: invalid proof fields or order", i)
			}
			if bytes.Equal(f.Data[:32], make([]byte, 32)) || f.Flags&CommitFlag != 0 && bytes.Equal(f.Data[32:64], make([]byte, 32)) {
				return errors.New("zero proof key or self-committed canonical proof")
			}
		} else if f.Mode > types.ModeSender || f.Flags & ^uint8(7) != 0 {
			return fmt.Errorf("frame %d: invalid mode or flags", i)
		}
		if f.Flags&types.FrameApproveExecution != 0 && f.Target != nil && *f.Target != tx.Sender {
			return errors.New("execution approval target is not sender")
		}
		if f.Flags&types.FrameAtomicBatch != 0 && (f.Mode == types.ModeVerify || i+1 == len(tx.Frames) || tx.Frames[i+1].Mode == types.ModeVerify) {
			return errors.New("invalid atomic batch")
		}
		if (f.Flags&types.FrameAtomicBatch != 0 || i > 0 && tx.Frames[i-1].Flags&types.FrameAtomicBatch != 0) && f.Flags&3 != 0 {
			return errors.New("approval inside atomic batch")
		}
		if f.Mode == types.ModeVerify && f.Target != nil && *f.Target == types.FrameExpiryVerifier {
			if expiry || f.Flags != 0 || f.Limits.State != 0 || len(f.Data) != 8 {
				return errors.New("invalid expiry frame")
			}
			expiry = true
		}
	}
	_, err := tx.GasBudget()
	return err
}

func (tx *Transaction) GasBudget() (types.FrameGasBudget, error) {
	var b types.FrameGasBudget
	if tx == nil {
		return b, errors.New("nil PROOF transaction")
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
	intrinsic, floor, execution, state := base, base, uint64(0), uint64(0)
	for _, f := range tx.Frames {
		// The floor alone makes larger data invalid. Reject before scanning it.
		if len(f.Data) > (1<<24)/64 {
			return b, errors.New("frame data exceeds EIP-7825 floor capacity")
		}
		tokens := uint64(0)
		for i, v := range f.Data {
			if v != 0 || f.Mode == ProofMode && i >= 64 {
				tokens += 4
			} else {
				tokens++
			}
		}
		intrinsic = add(intrinsic, tokens*4)
		floor = add(floor, uint64(len(f.Data))*64)
		if zero(f.Value).Sign() > 0 && f.Target != nil && *f.Target != tx.Sender {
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
	return types.FrameGasBudget{Intrinsic: intrinsic, CalldataFloor: floor, ExecutionReservation: reserved, StateReservation: state, MaxGas: add(reserved, state)}, nil
}

func zero(v *big.Int) *big.Int {
	if v == nil {
		return new(big.Int)
	}
	return v
}
func uint256(v *big.Int) bool { return v == nil || v.Sign() >= 0 && v.BitLen() <= 256 }
