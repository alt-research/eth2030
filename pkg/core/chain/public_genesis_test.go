package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/block"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func TestEconomicGenesisBranchesAndRestart(t *testing.T) {
	db := rawdb.NewMemoryDB()
	mem := state.NewMemoryStateDB()
	addr := types.Address{1}
	mem.SetCode(addr, []byte{1, 2, 3})
	mem.SetNonce(addr, 5)
	h := makeGenesis(30_000_000, big.NewInt(1)).Header()
	h.Root = mem.GetRoot()
	g := types.NewBlock(h, nil)
	for i := 0; i < 2; i++ {
		chain, err := NewBlockchain(config.TestConfig, g, mem.Copy(), db)
		if err != nil {
			t.Fatal(err)
		}
		// Without P2 even an existing history must not change the legacy path.
		if chain.indexedGenesis {
			t.Fatal("implicit history activation")
		}
		if err := chain.indexEconomicGenesis(); err != nil {
			t.Fatal(err)
		}
		left, err := chain.StateAtBlock(g)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := left.(*state.SnapStateDB); !ok {
			t.Fatal("expected indexed state")
		}
		left.SetNonce(addr, 99)
		right, err := chain.StateAtBlockContext(context.Background(), g)
		if err != nil {
			t.Fatal(err)
		}
		if right.GetNonce(addr) != 5 || len(right.GetCode(addr)) != 3 || right.GetRoot() != g.Root() {
			t.Fatal("genesis branch leaked")
		}
		chain.execGenesisState.SetNonce(addr, 33)
		if err := chain.indexEconomicGenesis(); !errors.Is(err, block.ErrInvalidStateRoot) {
			t.Fatal(err)
		}
	}
}
