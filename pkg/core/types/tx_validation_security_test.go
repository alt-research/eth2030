package types

import (
	"math"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/rlp"
)

// TestValidateOrdinaryEnvelopeNonceMaxAllTypes verifies the reserved
// MaxUint64 nonce sentinel is rejected for every envelope type, including the
// experimental ones that previously bypassed the check.
func TestValidateOrdinaryEnvelopeNonceMaxAllTypes(t *testing.T) {
	to := BytesToAddress([]byte{0x01})
	txs := map[string]*Transaction{
		"legacy":     NewTransaction(&LegacyTx{Nonce: math.MaxUint64, Gas: 21000, GasPrice: big.NewInt(1), To: &to, Value: new(big.Int)}),
		"dynamicFee": NewTransaction(&DynamicFeeTx{Nonce: math.MaxUint64, Gas: 21000, GasFeeCap: big.NewInt(1), GasTipCap: big.NewInt(1), To: &to, Value: new(big.Int)}),
		"aa":         NewTransaction(&AATx{Nonce: math.MaxUint64, Sender: to, MaxFeePerGas: big.NewInt(1), MaxPriorityFeePerGas: big.NewInt(1), SenderValidationGas: 1, SenderExecutionGas: 1}),
		"local":      NewLocalTx(big.NewInt(1), math.MaxUint64, &to, new(big.Int), 21000, big.NewInt(1), big.NewInt(1), nil, nil),
		"multiDim": NewTransaction(&MultiDimFeeTx{Nonce: math.MaxUint64, GasLimit: 21000, To: &to, Value: new(big.Int),
			MaxFeesPerGas:      [3]*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)},
			PriorityFeesPerGas: [3]*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)}}),
	}
	for name, tx := range txs {
		t.Run(name, func(t *testing.T) {
			if err := ValidateOrdinaryEnvelope(tx); err != ErrNonceMax {
				t.Fatalf("ValidateOrdinaryEnvelope = %v, want ErrNonceMax", err)
			}
		})
	}
}

// TestAATxTotalGasSaturation verifies the per-phase gas sum saturates instead
// of wrapping around and under-reporting the transaction gas limit.
func TestAATxTotalGasSaturation(t *testing.T) {
	tx := &AATx{
		SenderValidationGas:    math.MaxUint64 - 1000,
		PaymasterValidationGas: math.MaxUint64 - 1000,
		SenderExecutionGas:     21000,
		PaymasterPostOpGas:     0,
	}
	if got := tx.totalGas(); got != math.MaxUint64 {
		t.Fatalf("totalGas = %d, want saturated %d", got, uint64(math.MaxUint64))
	}
	// Sanity: a normal sum is exact.
	tx = &AATx{SenderValidationGas: 100, PaymasterValidationGas: 200, SenderExecutionGas: 300, PaymasterPostOpGas: 400}
	want := AABaseCost + 1000
	if got := tx.totalGas(); got != want {
		t.Fatalf("totalGas = %d, want %d", got, want)
	}
}

// TestDecodeMultiDimFeeTxRecipientLength verifies malformed recipient lengths
// are rejected instead of being silently truncated into an address.
func TestDecodeMultiDimFeeTxRecipientLength(t *testing.T) {
	enc := multiDimFeeTxRLP{
		ChainID:            big.NewInt(1),
		Nonce:              1,
		GasLimit:           21000,
		To:                 make([]byte, AddressLength+1),
		Value:              new(big.Int),
		MaxFeesPerGas:      []*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)},
		PriorityFeesPerGas: []*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)},
	}
	payload, err := rlp.EncodeToBytes(enc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeMultiDimFeeTx(payload); err == nil {
		t.Fatal("accepted 21-byte recipient")
	}
}
