package ethapi

import (
	"encoding/json"
	"math/big"
	"reflect"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	testutil "github.com/eth2030/eth2030/rpc/internal/testutil"
)

type hashLogBackend struct {
	*testutil.MockBackend
	orphan *types.Header
}

func (b *hashLogBackend) HeaderByHash(hash types.Hash) *types.Header {
	if b.orphan.Hash() == hash {
		return b.orphan
	}
	return b.MockBackend.HeaderByHash(hash)
}

func TestGetLogsBindsExactCanonicalOrOrphanHash(t *testing.T) {
	b := testutil.NewMockBackend()
	canonical := b.Headers[42]
	orphan := canonical.Copy()
	orphan.Extra = []byte("other branch")
	b.Headers[41] = &types.Header{Number: big.NewInt(41)}
	for _, header := range []*types.Header{b.Headers[41], canonical, orphan} {
		hash := header.Hash()
		b.Logs[hash] = []*types.Log{{BlockHash: hash, BlockNumber: header.Number.Uint64(), Data: []byte{byte(header.Time)}}}
	}
	api := NewEthAPI(&hashLogBackend{b, orphan}, nil)
	for _, header := range []*types.Header{canonical, orphan} {
		response := api.HandleRequest(&Request{Method: "eth_getLogs", Params: []json.RawMessage{mustJSON(map[string]any{"blockHash": header.Hash().Hex()})}})
		if response.Error != nil {
			t.Fatal(response.Error)
		}
		logs := response.Result.([]*RPCLog)
		if len(logs) != 1 || logs[0].BlockHash != header.Hash().Hex() {
			t.Fatalf("hash-selected logs leaked another block: %+v", logs)
		}
	}
	missing := api.HandleRequest(&Request{Method: "eth_getLogs", Params: []json.RawMessage{mustJSON(map[string]any{"blockHash": types.Hash{}.Hex()})}})
	if missing.Error == nil || missing.Error.Code != -32000 || missing.Error.Data != (types.Hash{}).Hex() {
		t.Fatalf("unknown block must not look like an empty matching block: %+v", missing)
	}
}

func TestFeeHistoryRewardsUseSettlementAndGasWeights(t *testing.T) {
	b := testutil.NewMockBackend()
	header := b.Headers[42]
	header.GasUsed = 100
	header.BaseFee = big.NewInt(10)
	transactions := []*types.Transaction{types.NewTransaction(&types.LegacyTx{GasPrice: big.NewInt(12)}), types.NewTransaction(&types.FrameTx{})}
	b.Blocks[42] = types.NewBlock(header, &types.Body{Transactions: transactions})
	b.Receipts[header.Hash()] = []*types.Receipt{{GasUsed: 20, EffectiveGasPrice: big.NewInt(12)}, {GasUsed: 80, EffectiveGasPrice: big.NewInt(19)}}
	api := NewEthAPI(b, nil)
	before := header.Hash()
	row, err := api.feeHistoryRewards(42, []float64{0, 20, 21, 100})
	if err != nil || !reflect.DeepEqual(row, []string{"0x2", "0x2", "0x9", "0x9"}) {
		t.Fatalf("weighted real tips: %v %v", row, err)
	}
	if b.Receipts[before][1].EffectiveGasPrice.Cmp(big.NewInt(19)) != 0 || header.Hash() != before {
		t.Fatal("read-only fee query changed header or receipt")
	}
	b.Blocks[42] = types.NewBlock(header, &types.Body{})
	row, err = api.feeHistoryRewards(42, []float64{0, 50, 100})
	if err != nil || !reflect.DeepEqual(row, []string{"0x0", "0x0", "0x0"}) {
		t.Fatalf("empty block must return zero rewards: %v %v", row, err)
	}
	b.Blocks[42] = types.NewBlock(header, &types.Body{Transactions: transactions})
	delete(b.Receipts, before)
	if _, err = api.feeHistoryRewards(42, []float64{50}); err == nil {
		t.Fatal("missing receipts were replaced with invented rewards")
	}
}
