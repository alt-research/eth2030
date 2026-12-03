package types

import (
	"math"
	"math/big"
	"testing"
)

func TestMerged7805PayloadByteAccounting(t *testing.T) {
	txs := []*Transaction{
		NewTransaction(&LegacyTx{Gas: 21000, GasPrice: big.NewInt(1)}),
		// Frame exclusion from ILs does not exclude its bytes from a normal block.
		NewTransaction(&FrameTx8141{ChainID: big.NewInt(1), Fees: FrameFeeBudget{MaxFee: big.NewInt(100)}}),
		NewTransaction(&DynamicFeeTx{ChainID: big.NewInt(1), Gas: 21000, GasFeeCap: big.NewInt(2), GasTipCap: big.NewInt(1)}),
	}
	// These are already encoded final BAL/request bytes, not their JSON forms.
	bal := []byte{0xc1, 0xc0}
	requests := [][]byte{nil, {}, {0}, {1, 2, 3}, {2, 4}}
	size, err := InclusionPayloadSize(txs, bal, requests)
	if err != nil {
		t.Fatal(err)
	}
	var want uint64 = 2 + 3 + 2 + 4 + 4 + 4
	for _, tx := range txs {
		raw, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		want += uint64(len(raw))
	}
	if size != want {
		t.Fatal("wrong final payload accounting", size, want)
	}
	if _, err := InclusionPayloadSize([]*Transaction{nil}, nil, nil); err == nil {
		t.Fatal("missing transaction bytes became zero capacity")
	}
}

func TestMerged7805IndependentByteCapacityBoundaries(t *testing.T) {
	const candidate = uint64(8192)
	// Independent EIP-7805 oracle: changing the production limit must not move
	// this test's expected boundary along with it.
	const maximum = uint64(8_384_512)
	at := maximum - candidate - 4
	for _, tc := range []struct {
		size, length uint64
		fits         bool
	}{
		{at - 1, candidate, true}, {at, candidate, true}, {at + 1, candidate, false},
		{maximum, 1, false}, {maximum + 1, 1, false},
		{0, math.MaxUint64, false}, {math.MaxUint64, 1, false},
		// Skipping a larger candidate cannot terminate the check for smaller ones.
		{at, candidate + 1, false}, {at, candidate - 1, true}, {at, candidate, true},
	} {
		if got := FitsInclusionPayload(tc.size, tc.length); got != tc.fits {
			t.Fatalf("size %d candidate %d: got %v want %v", tc.size, tc.length, got, tc.fits)
		}
	}
}

func TestMerged7805ExcludedTransactionClasses(t *testing.T) {
	for _, tx := range []*Transaction{nil, NewTransaction(&BlobTx{}),
		NewTransaction(&FrameTx8141{}),
		NewFrameTransaction8250(&FrameTx8250Delta{})} {
		if !IsFOCILExcluded(tx) {
			t.Fatal("excluded envelope became mandatory")
		}
	}
	if IsFOCILExcluded(NewTransaction(&LegacyTx{})) {
		t.Fatal("ordinary transaction excluded")
	}
}
