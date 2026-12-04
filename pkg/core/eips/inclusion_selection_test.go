package eips

import (
	"bytes"
	"fmt"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func diverseILTransaction(sender byte, nonce uint64, size int) *types.Transaction {
	tx := types.NewTransaction(&types.LegacyTx{Nonce: nonce, Gas: 1000000, GasPrice: big.NewInt(1), To: &types.Address{19: 99}, Value: new(big.Int), Data: bytes.Repeat([]byte{sender}, size), V: big.NewInt(27), R: big.NewInt(1), S: big.NewInt(1)})
	tx.SetSender(types.Address{19: sender})
	return tx
}

func TestDiverseILSelectionCoverageAndNoncePrefixes(t *testing.T) {
	var pending []*types.Transaction
	for sender := byte(1); sender <= 64; sender++ {
		for nonce := uint64(42); nonce < 45; nonce++ {
			pending = append(pending, diverseILTransaction(sender, nonce, 300))
		}
	}
	union := make(map[types.Hash]bool)
	first := 0
	for node := byte(1); node <= 16; node++ {
		seed := [32]byte{node}
		selected, size := SelectDiverseTransactionsForInclusionList(pending, MaxBytesPerInclusionList, seed)
		if size > MaxBytesPerInclusionList || len(selected) == 0 {
			t.Fatal("byte limit or empty selection", size)
		}
		next := make(map[byte]uint64)
		actual := 0
		for _, raw := range selected {
			tx, err := types.DecodeTxRLP(raw)
			if err != nil {
				t.Fatal(err)
			}
			sender := tx.Data()[0]
			want, ok := next[sender]
			if !ok {
				want = 42
			}
			if tx.Nonce() != want {
				t.Fatal("nonce predecessor missing", sender, tx.Nonce(), want)
			}
			next[sender] = want + 1
			actual += len(raw)
			union[tx.Hash()] = true
		}
		if actual != size {
			t.Fatal("noncanonical byte accounting")
		}
		if node == 1 {
			first = len(selected)
			// Different input slice order must not become shared ordering bias.
			reversed := append([]*types.Transaction(nil), pending...)
			for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
				reversed[i], reversed[j] = reversed[j], reversed[i]
			}
			again, _ := SelectDiverseTransactionsForInclusionList(reversed, MaxBytesPerInclusionList, seed)
			if fmt.Sprint(selected) != fmt.Sprint(again) {
				t.Fatal("seeded queue order depends on map/input order")
			}
		}
	}
	if len(union) < 56 || len(union) < first*2 {
		t.Fatal("sixteen fixed-seed views did not improve independent coverage", len(union), first)
	}
	t.Logf("16 local seeded views: first=%d transactions, union=%d", first, len(union))
}

func TestDiverseILSelectionBlocksNonceGapsAndOversizedHeads(t *testing.T) {
	head := diverseILTransaction(1, 0, MaxBytesPerInclusionList+1)
	successor := diverseILTransaction(1, 1, 0)
	other := diverseILTransaction(2, 0, 0)
	gap := diverseILTransaction(2, 2, 0)
	unknown := diverseILTransaction(3, 0, 0)
	unknown = types.NewTransaction(unknown.Inner())
	blob := types.NewTransaction(&types.BlobTx{BlobHashes: []types.Hash{{31: 1}}})
	for _, limit := range []int{-1, 0, MaxBytesPerInclusionList} {
		selected, size := SelectDiverseTransactionsForInclusionList([]*types.Transaction{head, successor, other, gap, other, nil, unknown, blob}, limit, [32]byte{1})
		if limit <= 0 {
			if len(selected) != 0 || size != 0 {
				t.Fatal("nonpositive budget admitted entries")
			}
			continue
		}
		if len(selected) != 1 || !bytes.Equal(selected[0], encodeTx(t, other)) || size != len(selected[0]) {
			t.Fatal("blocked/unknown/duplicate/blob entry selected", len(selected), size)
		}
	}
}

func TestDiverseILSelectionExcludesKeyedFrames(t *testing.T) {
	ordinary := diverseILTransaction(1, 0, MaxBytesPerInclusionList+1)
	keyed := types.NewFrameTransaction8250(&types.FrameTx8250Delta{ChainID: big.NewInt(1), Sender: types.Address{19: 1}, NonceKeys: []*big.Int{big.NewInt(7)}, NonceSeq: 8, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(100)}, Frames: []types.Frame8141{{Mode: types.ModeVerify, Flags: 3}}})
	selected, _ := SelectDiverseTransactionsForInclusionList([]*types.Transaction{ordinary, keyed}, MaxBytesPerInclusionList, [32]byte{1})
	if len(selected) != 0 {
		t.Fatal("base FOCIL selected a keyed Frame")
	}
	// The legacy pool helper shares the exclusion and canonical byte budget.
	// An oversized entry must not suppress a later ordinary transaction.
	small := diverseILTransaction(2, 0, 8)
	pool := &mockTxPool{txs: []*types.Transaction{ordinary, keyed, small}}
	il := GetInclusionListFromPool(pool, state.NewMemoryStateDB(), nil)
	want, err := small.EncodeRLP()
	if err != nil || len(il.Transactions) != 1 || !bytes.Equal(il.Transactions[0], want) {
		t.Fatal("legacy pool helper did not filter Frames/oversized entries", err)
	}
}

func TestDiverseILSelectionRoundRobinBeforeSuccessors(t *testing.T) {
	var pending []*types.Transaction
	for sender := byte(1); sender <= 4; sender++ {
		for nonce := uint64(3); nonce <= 5; nonce++ {
			pending = append(pending, diverseILTransaction(sender, nonce, 8))
		}
	}
	selected, _ := SelectDiverseTransactionsForInclusionList(pending, MaxBytesPerInclusionList, [32]byte{1})
	if len(selected) != 12 {
		t.Fatal("small sender queues were truncated")
	}
	for round := 0; round < 3; round++ {
		seen := make(map[byte]bool)
		for _, raw := range selected[round*4 : round*4+4] {
			tx, err := types.DecodeTxRLP(raw)
			if err != nil || tx.Nonce() != uint64(3+round) || seen[tx.Data()[0]] {
				t.Fatal("one sender monopolized selection before other heads", round, err)
			}
			seen[tx.Data()[0]] = true
		}
	}
}
