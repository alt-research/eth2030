package chain

import (
	"bytes"
	"encoding/json"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/types"
)

func TestMerged7805ValidatedFinalRequestsStorage(t *testing.T) {
	cfg := *config.TestConfig
	zero := uint64(0)
	cfg.AmsterdamTime, cfg.TerminalTotalDifficulty = &zero, new(big.Int)
	db := rawdb.NewMemoryDB()
	st := newBuilderRequestTestState()
	// A real final system call emits one 76-byte withdrawal request.
	st.SetCode(types.WithdrawalRequestAddress, []byte{0x60, 76, 0x5f, 0xf3})
	genesis := makeGenesis(30_000_000, big.NewInt(1))
	bc, err := NewBlockchain(&cfg, genesis, st, db)
	if err != nil {
		t.Fatal(err)
	}
	builder := block.NewBlockBuilder(&cfg, bc, overlayTestPool(nil))
	child, result, err := builder.BuildBlockWithResult(genesis.Header(), &block.BuildBlockAttributes{Timestamp: 12, GasLimit: genesis.GasLimit()})
	if err != nil {
		t.Fatal(err)
	}
	if err := bc.InsertBlock(child); err != nil {
		t.Fatal(err)
	}
	got, available, err := bc.BlockExecutionRequests(child.Hash())
	want := result.Requests.Encode()
	if err != nil || !available || len(got) != 1 || len(got[0]) != 77 || !bytes.Equal(got[0], want[0]) {
		t.Fatal("final requests were not authenticated and persisted", got, available, err)
	}
	// Reads must not expose mutable stored buffers.
	got[0][1] ^= 1
	again, _, err := bc.BlockExecutionRequests(child.Hash())
	if err != nil || !bytes.Equal(again[0], want[0]) {
		t.Fatal("request read aliased stored data", err)
	}
	corrupt := bytes.Clone(want[0])
	corrupt[1] ^= 1
	wire, err := json.Marshal([][]byte{corrupt})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Put(executionRequestsKey(child.Hash()), wire); err != nil {
		t.Fatal(err)
	}
	if _, _, err := bc.BlockExecutionRequests(child.Hash()); err == nil {
		t.Fatal("corrupt requests were accepted")
	}
	if err := db.Delete(executionRequestsKey(child.Hash())); err != nil {
		t.Fatal(err)
	}
	if _, available, err := bc.BlockExecutionRequests(child.Hash()); err != nil || available {
		t.Fatal("missing requests became an empty authenticated list", available, err)
	}
}
