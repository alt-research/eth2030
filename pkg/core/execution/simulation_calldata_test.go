package execution

import (
	"bytes"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func TestCallCalldataHeaderRoundTrip(t *testing.T) {
	// public-01 omits the Engine's reconstructed calldata fields from header RLP.
	if types.EIP7706HashFields {
		t.Fatal("expected Lighthouse-compatible header encoding")
	}
	cfg := *config.TestConfigGlamsterdan
	h := &types.Header{Number: big.NewInt(19741), Time: 1798024895, Difficulty: new(big.Int), GasLimit: 30000000, BaseFee: big.NewInt(1), CalldataGasUsed: new(uint64), CalldataExcessGas: new(uint64)}
	wire, err := h.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := types.DecodeHeaderRLP(wire)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.CalldataExcessGas != nil || h.Hash() != decoded.Hash() {
		t.Fatal("fixture did not reproduce header field loss")
	}
	id := types.Address{19: 4}
	const limit = 100000
	for _, fork := range []string{"legacy", "amsterdam"} {
		cfg.AmsterdamTime = nil
		if fork == "amsterdam" {
			cfg.AmsterdamTime = new(uint64)
		}
		t.Run(fork, func(t *testing.T) {
			for _, tc := range []struct {
				name                       string
				price, value, balance      int64
				dynamic, estimate, invalid bool
			}{
				{name: "default"},
				{name: "zero caps", dynamic: true},
				{name: "estimate", estimate: true},
				{name: "value", value: 1, invalid: true},
				{name: "paid", price: 1, invalid: true},
				{name: "priced cap", price: 1, dynamic: true, invalid: true},
				{name: "exact gas", price: 1, balance: limit},
			} {
				t.Run(tc.name, func(t *testing.T) {
					var used uint64
					for i, header := range []*types.Header{h, decoded} {
						db := state.NewMemoryStateDB()
						msg := &config.Message{To: &id, GasLimit: limit, GasPrice: big.NewInt(tc.price), Value: big.NewInt(tc.value), Data: []byte{0x12, 0x34}}
						if tc.dynamic {
							msg.TxType = types.DynamicFeeTxType
							msg.GasFeeCap = big.NewInt(tc.price)
							msg.GasTipCap = new(big.Int)
						}
						if tc.balance > 0 {
							db.AddBalance(msg.From, big.NewInt(tc.balance))
						}
						res, err := SimulateMessageWithConfig(&cfg, nil, db, header, msg, new(gaspool.GasPool).AddGas(limit), SimulationConfig{TransactionRules: tc.estimate})
						if tc.invalid {
							if !errors.Is(err, ErrInsufficientBalance) {
								t.Fatalf("header %d: expected balance check, got %v", i, err)
							}
							continue
						}
						if err != nil {
							t.Fatalf("header %d: %v", i, err)
						}
						if res.Err != nil || !bytes.Equal(res.ReturnData, msg.Data) || res.UsedGas == 0 || i > 0 && used != res.UsedGas {
							t.Fatalf("header %d: %+v", i, res)
						}
						used = res.UsedGas
					}
				})
			}
			for _, validate := range []bool{true, false} {
				db := state.NewMemoryStateDB()
				db.AddBalance(types.Address{}, big.NewInt(limit))
				msg := &config.Message{To: &id, GasLimit: limit, GasPrice: big.NewInt(1), Value: new(big.Int), Data: []byte{0x12, 0x34}}
				gp := new(gaspool.GasPool).AddGas(limit)
				var err error
				if validate {
					_, err = SimulateMessageWithConfig(&cfg, nil, db, h, msg, gp, SimulationConfig{Validation: true, TransactionRules: true})
				} else {
					_, err = ApplyMessage(&cfg, nil, db, h, msg, gp)
				}
				if !errors.Is(err, ErrInsufficientBalance) {
					t.Fatalf("validation=%v: calldata charge missing: %v", validate, err)
				}
			}
		})
	}
	if h.CalldataExcessGas == nil || h.CalldataGasUsed == nil {
		t.Fatal("mutated original header")
	}
}

// A chain that commits the fields can price an explicit call, but the
// no-fee call path must still work for unfunded readers.
func TestCallCalldataCommittedFees(t *testing.T) {
	old := types.EIP7706HashFields
	types.EIP7706HashFields = true
	defer func() { types.EIP7706HashFields = old }()
	cfg := *config.TestConfigGlamsterdan
	cfg.AmsterdamTime = new(uint64)
	h := &types.Header{Number: big.NewInt(1), Time: 1, Difficulty: new(big.Int), GasLimit: 30000000, BaseFee: big.NewInt(1), CalldataGasUsed: new(uint64), CalldataExcessGas: new(uint64)}
	addr := types.Address{19: 4}
	for _, price := range []int64{0, 1} {
		db := state.NewMemoryStateDB()
		if price != 0 {
			db.AddBalance(types.Address{}, big.NewInt(100000))
		}
		msg := &config.Message{To: &addr, GasLimit: 100000, GasPrice: big.NewInt(price), Value: new(big.Int), Data: []byte{0x12, 0x34}}
		res, err := SimulateMessageWithConfig(&cfg, nil, db, h, msg, new(gaspool.GasPool).AddGas(msg.GasLimit), SimulationConfig{})
		if price == 0 {
			if err != nil || res.Err != nil || !bytes.Equal(res.ReturnData, msg.Data) {
				t.Fatalf("free call: %+v %v", res, err)
			}
		} else if !errors.Is(err, ErrInsufficientBalance) {
			t.Fatalf("missing committed fee: %v", err)
		}
	}
}
