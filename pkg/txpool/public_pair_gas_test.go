package txpool

import (
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func TestP5WaveGas(t *testing.T) {
	pool := &TxPool{lookup: newTxLookup(), config: Config{BlockGasLimit: 3000000}}
	var ids []types.Hash
	for i := 1; i <= 64; i++ {
		row := types.PublicDependency{18: 0x81, 19: 0xa3, 20: 36, 21: 32, 22: byte(i)}
		tx, err := types.NewPublic8288Transaction(&types.FrameProof12714{Sender: types.Address{19: byte(i)}, ChainID: big.NewInt(8288002), Frames: []types.Frame8141{
			{Mode: 5, Data: row[:], Limits: types.FrameGasLimits{Execution: types.DependencyExecutionGas8288}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}}},
			Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}})
		if err != nil {
			t.Fatal(err)
		}
		pool.lookup.Add(tx)
		ids = append(ids, tx.Hash())
	}
	if pool.pairedWaveFits(ids) || !pool.pairedWaveFits(ids[:48]) {
		t.Fatal("wrong capacity")
	}
	pool.config.BlockGasLimit = 3300000
	if !pool.pairedWaveFits(ids) {
		t.Fatal("missed large wave")
	}
	delete(pool.lookup.all, ids[9])
	if pool.pairedWaveFits(ids) {
		t.Fatal("displaced")
	}
}
