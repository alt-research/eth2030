package backend

import (
	"math/big"
	"testing"

	blockpkg "github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func TestMerged7805FinalBytesAndHistoricalReconstruction(t *testing.T) {
	cfg := *config.TestConfigHogota
	cfg.ChainID = big.NewInt(1337)
	db := state.NewMemoryStateDB()
	eips.ApplyBuilderRequestGenesis(db)
	// No user transaction emits this data: it comes from the final system phase.
	db.SetCode(types.WithdrawalRequestAddress, []byte{0x60, 76, 0x5f, 0xf3})
	store := rawdb.NewMemoryDB()
	genesis := types.NewBlock(&types.Header{Number: new(big.Int), GasLimit: 30_000_000, BaseFee: big.NewInt(1), Root: db.GetRoot()}, &types.Body{})
	bc, err := chain.NewBlockchain(&cfg, genesis, db, store)
	if err != nil {
		t.Fatal(err)
	}
	builder := blockpkg.NewBlockBuilder(&cfg, bc, nil)
	child, result, err := builder.BuildBlockWithResult(genesis.Header(), &blockpkg.BuildBlockAttributes{Timestamp: 12, GasLimit: genesis.GasLimit()})
	if err != nil {
		t.Fatal(err)
	}
	if err := bc.InsertBlock(child); err != nil {
		t.Fatal(err)
	}
	bal, err := result.BlockAccessList.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Requests.Encode()) != 1 || len(result.Requests.Encode()[0]) != 77 {
		t.Fatal("missing final-phase request")
	}
	// Empty transaction list: the independent size is final BAL plus that request.
	want := uint64(len(bal) + 77)
	for _, prune := range []string{"", "execution-requests/", "BAL/"} {
		if prune != "" {
			hash := child.Hash()
			if err := store.Delete(append([]byte(prune), hash[:]...)); err != nil {
				t.Fatal(err)
			}
		}
		end, err := newInclusionEndState(bc, child)
		if err != nil {
			t.Fatal(err)
		}
		got, err := end.payloadSize()
		if err != nil || got != want {
			t.Fatal("lost final bytes or historical reconstruction", prune, got, want, err)
		}
		if bc.CurrentBlock().Root() != child.Root() {
			t.Fatal("capacity replay changed canonical state")
		}
	}
	// Neither unavailable historical data nor a failed replay can become zero bytes.
	hash := genesis.Hash()
	if err := rawdb.DeleteHeader(store, genesis.NumberU64(), hash); err != nil {
		t.Fatal(err)
	}
	// The chain may retain the parent in memory; corrupt retained BAL to require an error.
	hash = child.Hash()
	if err := store.Put(append([]byte("BAL/"), hash[:]...), []byte{0xc1, 0xc0}); err != nil {
		t.Fatal(err)
	}
	end, err := newInclusionEndState(bc, child)
	if err == nil {
		_, err = end.payloadSize()
	}
	if err == nil {
		t.Fatal("corrupt committed payload data became size capacity")
	}
}
