package types

import (
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/rlp"
)

// ModeAssertClaims7906 is the EIP-7906 assignment accompanying mode-3 PROOF.
// Historical signature-list transactions retain ModeAssert7906 (3).
const ModeAssertClaims7906 uint8 = 4

type proof8250Envelope struct {
	ChainID             *big.Int
	NonceKeys           []*big.Int
	NonceSeq            uint64
	Sender              Address
	Frames              []Frame8141
	Fees                FrameFeeBudget
	BlobVersionedHashes []Hash
}

func (p *FrameProof12714) payloadFields(frames any) []any {
	if p.nonce8250 {
		return []any{proof12714Zero(p.ChainID), p.nonceKeys8250, p.Nonce, p.Sender, frames, p.Fees, p.BlobVersionedHashes}
	}
	return []any{proof12714Zero(p.ChainID), p.Nonce, p.Sender, frames, p.Fees, p.BlobVersionedHashes}
}

func (p *FrameProof12714) keyedProfile8250() *FrameTx8250Delta {
	return &FrameTx8250Delta{proof12714: true, ChainID: p.ChainID, NonceKeys: p.nonceKeys8250,
		NonceSeq: p.Nonce, Sender: p.Sender, Frames: p.Frames, Fees: p.Fees, BlobVersionedHashes: p.BlobVersionedHashes}
}

// NewFrameTransactionProof8250 constructs the latest PROOF replacement envelope.
// It copies all inputs. Chain authority still selects identity and activation.
func NewFrameTransactionProof8250(p *FrameTx8250Delta) *Transaction {
	owned := *p
	owned.proof12714 = true
	return NewFrameTransaction8250(&owned)
}

func isProof8250Envelope(payload []byte) bool {
	fields, rest, err := rlp.SplitList(payload)
	if err != nil || len(rest) != 0 {
		return false
	}
	count, err := rlp.CountValues(fields)
	if err != nil || count != 7 {
		return false
	}
	_, _, tail, err := rlp.Split(fields)
	if err != nil {
		return false
	}
	kind, _, _, err := rlp.Split(tail)
	return err == nil && kind == rlp.List
}

func decodeProof8250(payload []byte) (*FrameProof12714, error) {
	fields, rest, err := rlp.SplitList(payload)
	if err != nil || len(rest) != 0 {
		return nil, errors.New("invalid keyed PROOF envelope")
	}
	for i := 0; i < 7; i++ {
		_, _, tail, err := rlp.Split(fields)
		if err != nil {
			return nil, err
		}
		limit := 0
		switch i {
		case 1:
			limit = MaxNonceKeys8250
		case 4:
			limit = frame8141MaxFrames
		case 6:
			limit = FrameMaxBlobs
		}
		if limit != 0 {
			items, _, err := rlp.SplitList(fields[:len(fields)-len(tail)])
			if err != nil {
				return nil, err
			}
			count, err := rlp.CountValues(items)
			if err != nil || count > limit {
				return nil, errors.New("keyed PROOF collection exceeds existing limit")
			}
		}
		fields = tail
	}
	if len(fields) != 0 {
		return nil, errors.New("expected seven keyed PROOF fields")
	}
	var wire proof8250Envelope
	if err := rlp.DecodeBytes(payload, &wire); err != nil {
		return nil, err
	}
	if err := ValidateNonceKeys8250(wire.NonceKeys, wire.NonceSeq); err != nil {
		return nil, err
	}
	return &FrameProof12714{nonce8250: true, nonceKeys8250: wire.NonceKeys,
		proofMode: ModeProofClaims75fa, proofClaims: true, ChainID: wire.ChainID, Nonce: wire.NonceSeq,
		Sender: wire.Sender, Frames: wire.Frames, Fees: wire.Fees, BlobVersionedHashes: wire.BlobVersionedHashes}, nil
}
