package ethapi

import (
	"fmt"
	"math/big"
	"sort"
)

// Historical rewards are gas-weighted effective tips, not fee suggestions.
// Receipt settlement prices also preserve the native Frame fee interpretation.
func (api *EthAPI) feeHistoryRewards(number uint64, percentiles []float64) ([]string, error) {
	row := make([]string, len(percentiles))
	for i := range row {
		row[i] = "0x0"
	}
	header := api.backend.HeaderByNumber(BlockNumber(number))
	if header == nil {
		return nil, fmt.Errorf("fee history header unavailable")
	}
	if api.historyPruned(number) {
		return nil, fmt.Errorf("fee history receipts pruned (EIP-4444)")
	}
	block := api.backend.BlockByNumber(BlockNumber(number))
	if block == nil {
		return nil, fmt.Errorf("fee history block body unavailable")
	}
	txs := block.Transactions()
	if len(txs) == 0 {
		return row, nil
	}
	receipts := api.backend.GetReceipts(header.Hash())
	if len(receipts) != len(txs) {
		return nil, fmt.Errorf("fee history receipts unavailable")
	}
	type weighted struct {
		gas uint64
		tip *big.Int
	}
	values := make([]weighted, len(txs))
	base := header.BaseFee
	if base == nil {
		base = new(big.Int)
	}
	for i, tx := range txs {
		if receipts[i] == nil {
			return nil, fmt.Errorf("fee history receipt unavailable")
		}
		var tip *big.Int
		if receipts[i].EffectiveGasPrice != nil {
			tip = new(big.Int).Sub(receipts[i].EffectiveGasPrice, base)
		} else {
			tip = new(big.Int).Sub(tx.GasFeeCap(), base)
			if cap := tx.GasTipCap(); cap != nil && tip.Cmp(cap) > 0 {
				tip.Set(cap)
			}
		}
		if tip.Sign() < 0 {
			tip.SetUint64(0)
		}
		values[i] = weighted{receipts[i].GasUsed, tip}
	}
	sort.SliceStable(values, func(i, j int) bool { return values[i].tip.Cmp(values[j].tip) < 0 })
	index, used := 0, values[0].gas
	for i, percentile := range percentiles {
		threshold := uint64(float64(header.GasUsed) * percentile / 100)
		for used < threshold && index < len(values)-1 {
			index++
			used += values[index].gas
		}
		row[i] = encodeBigInt(values[index].tip)
	}
	return row, nil
}
