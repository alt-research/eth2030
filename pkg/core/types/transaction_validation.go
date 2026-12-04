package types

import (
	"errors"
	"math"
)

var (
	ErrNonceMax            = errors.New("sender nonce overflow")
	ErrEmptyAuthorizations = errors.New("set-code transaction requires authorizations")
	ErrBlobTxCreate        = errors.New("blob transaction requires recipient")
	ErrSetCodeTxCreate     = errors.New("set-code transaction requires recipient")
	ErrRecipientLength     = errors.New("invalid transaction recipient length")
)

// ValidateOrdinaryEnvelope applies fork-independent field invariants to the
// standard Ethereum envelopes. Experimental Frame/AA nonce policies remain
// with their own validators, but the MaxUint64 nonce sentinel is rejected for
// every envelope type: it is reserved and must never execute. The sole
// exception is an EIP-8250 keyed-nonce frame, where Nonce carries the replay
// sequence rather than the account nonce and MaxUint64 is a valid sequence.
func ValidateOrdinaryEnvelope(tx *Transaction) error {
	if tx.Nonce() == math.MaxUint64 {
		if frame, ok := tx.Inner().(*FrameTx8141); !ok || frame.NonceProfile8250() == nil {
			return ErrNonceMax
		}
	}
	if tx.Type() > SetCodeTxType {
		return nil
	}
	if tx.Type() == SetCodeTxType && len(tx.AuthorizationList()) == 0 {
		return ErrEmptyAuthorizations
	}
	return nil
}

// DecodeBlockTransaction rejects pooled blob wrappers at consensus ingress.
// Pool/RPC transport keeps using DecodePooledTransaction to retain sidecars.
func DecodeBlockTransaction(raw []byte) (*Transaction, error) {
	tx, err := DecodeTxRLP(raw)
	if err != nil {
		return nil, err
	}
	if tx.BlobSidecar() != nil {
		return nil, errors.New("blob network wrapper is not valid in a block body")
	}
	return tx, nil
}
