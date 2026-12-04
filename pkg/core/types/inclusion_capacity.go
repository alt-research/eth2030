package types

import (
	"fmt"
	"math"
)

// EIP-7805 at fa75b0dd: these are omission-capacity constants, not block limits.
const (
	ILTransactionFramingBytes uint64 = 4
	MaxILPayloadSize          uint64 = 8*1024*1024 - 4096
)

// IsFOCILExcluded implements step 2 of the base EIP-7805 omission predicate.
// Exclusion changes neither ordinary pool admission nor block validity.
func IsFOCILExcluded(tx *Transaction) bool {
	return tx == nil || tx.Type() == BlobTxType || tx.Type() == FrameTxType || len(tx.BlobHashes()) != 0
}

// InclusionPayloadSize measures the complete payload using canonical EIP-2718
// transaction bytes, the final RLP BAL and non-empty EIP-7685 requests. Callers
// must supply authenticated final data, including post-transaction system work.
func InclusionPayloadSize(txs []*Transaction, blockAccessList []byte, requests [][]byte) (uint64, error) {
	size := uint64(len(blockAccessList))
	add := func(n uint64) error {
		if n > math.MaxUint64-size {
			return fmt.Errorf("inclusion payload size overflow")
		}
		size += n
		return nil
	}
	for _, tx := range txs {
		if tx == nil {
			return 0, fmt.Errorf("nil payload transaction")
		}
		raw, err := tx.EncodeRLP()
		if err != nil {
			return 0, err
		}
		if err := add(uint64(len(raw)) + ILTransactionFramingBytes); err != nil {
			return 0, err
		}
	}
	for _, request := range requests {
		if len(request) > 1 {
			if err := add(uint64(len(request))); err != nil {
				return 0, err
			}
		}
	}
	return size, nil
}

// FitsInclusionPayload checks one missing candidate against the unchanged
// finished payload. Equality fits; this never reserves bytes for other ILs.
func FitsInclusionPayload(payloadSize, transactionBytes uint64) bool {
	return payloadSize <= MaxILPayloadSize &&
		MaxILPayloadSize-payloadSize >= ILTransactionFramingBytes &&
		transactionBytes <= MaxILPayloadSize-payloadSize-ILTransactionFramingBytes
}
