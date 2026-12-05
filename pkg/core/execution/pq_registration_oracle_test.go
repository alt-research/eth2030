package execution

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	bridge "github.com/eth2030/eth2030/geth"
	common "github.com/ethereum/go-ethereum/common"
	gethcore "github.com/ethereum/go-ethereum/core"
	gethvm "github.com/ethereum/go-ethereum/core/vm"
	"github.com/holiman/uint256"
)

func TestPQRegistrationRealPoPMatchesIndependentEVM(t *testing.T) {
	f, decode := loadRegistrationPoP(t)
	for _, role := range []string{"validator", "builder"} {
		t.Run(role, func(t *testing.T) {
			cfg, db, h := pqRegistrationFixture(t)
			cfg.GlamsterdanTime = nil
			cfg.ChainID = new(big.Int).SetBytes(decode(f.ChainID))
			address := cfg.PQRegistration.ValidatorAddress
			material := decode(f.XMSSPubkey)
			if role == "validator" {
				material = append(material, bytes.Repeat([]byte{0x42}, 32)...)
			} else {
				address = cfg.PQRegistration.BuilderAddress
			}
			calldata := append(append(decode(f.BLSPubkey), material...), decode(f.Signature)...)
			sender := types.HexToAddress("0x123456")
			balance := big.NewInt(1000000000000000000)
			db.AddBalance(sender, balance)
			pre := make(map[string]bridge.PreAccount)
			for _, a := range []types.Address{sender, cfg.PQRegistration.ValidatorAddress, cfg.PQRegistration.BuilderAddress, types.BuilderDepositRequestAddress, types.BuilderExitRequestAddress} {
				pre[a.Hex()] = bridge.PreAccount{Balance: new(big.Int).Set(db.GetBalance(a)), Nonce: db.GetNonce(a), Code: bytes.Clone(db.GetCode(a)), Storage: db.StorageSnapshot(a)}
			}
			reference, err := bridge.MakePreState(pre)
			if err != nil {
				t.Fatal(err)
			}
			defer reference.Close()
			gc := bridge.AmsterdamFixtureConfig()
			gc.ChainID = cfg.ChainID
			random := common.Hash{}
			context := gethvm.BlockContext{CanTransfer: gethcore.CanTransfer, Transfer: gethcore.Transfer, BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee, Difficulty: new(big.Int), Random: &random, CostPerStateByte: 1530}
			gevm := gethvm.NewEVM(context, reference.StateDB, gc, gethvm.Config{})
			for _, step := range []string{"accept", "drain"} {
				caller := sender
				input := calldata
				value := big.NewInt(500000000000000)
				if step == "drain" {
					caller = types.SystemAddress
					input = nil
					value = new(big.Int)
				}
				reference.StateDB.Prepare(gevm.GetRules(), common.Address(caller), common.Address{}, nil, gethvm.ActivePrecompiles(gevm.GetRules()), nil)
				gevm.SetTxContext(gethvm.TxContext{Origin: common.Address(caller), GasPrice: new(uint256.Int)})
				expected, _, err := gevm.Call(common.Address(caller), common.Address(address), input, gethvm.NewGasBudget(30000000, systemStateGas), uint256.MustFromBig(value))
				if err != nil {
					t.Fatalf("independent %s: %v", step, err)
				}
				evm := vm.NewEVMWithState(vm.BlockContext{BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee}, vm.TxContext{Origin: caller, GasPrice: new(big.Int)}, vm.Config{}, db)
				if _, err := ConfigureBlockEVM(cfg, h, evm); err != nil {
					t.Fatal(err)
				}
				db.FinalizePreState()
				actual, _, err := evm.Call(caller, address, input, 30000000, value)
				if err != nil || !bytes.Equal(actual, expected) {
					t.Fatalf("%s output differs: %v", step, err)
				}
				reference.StateDB.Finalise(gevm.GetRules())
				db.Finalise(true)
				actualRoot := db.GetRoot()
				expectedRoot := types.Hash(reference.StateDB.IntermediateRoot(gevm.GetRules()))
				if actualRoot != expectedRoot {
					t.Fatalf("%s state differs: native=%s independent=%s", step, actualRoot, expectedRoot)
				}
			}
		})
	}
}

func TestPQRegistrationActualConstructors(t *testing.T) {
	cfg, db, h := pqRegistrationFixture(t)
	caller := types.HexToAddress("0xfeed")
	for _, contract := range []struct{ init, runtime []byte }{{eips.PQValidatorRegistrationInitCode(), eips.PQValidatorRegistrationRuntime()}, {eips.PQBuilderRegistrationInitCode(), eips.PQBuilderRegistrationRuntime()}} {
		evm := vm.NewEVMWithState(vm.BlockContext{BlockNumber: h.Number, Time: h.Time, GasLimit: h.GasLimit, BaseFee: h.BaseFee}, vm.TxContext{Origin: caller, GasPrice: new(big.Int)}, vm.Config{}, db)
		if _, err := ConfigureBlockEVM(cfg, h, evm); err != nil {
			t.Fatal(err)
		}
		db.FinalizePreState()
		code, address, _, err := evm.Create(caller, contract.init, 30000000, new(big.Int))
		if err != nil || !bytes.Equal(code, contract.runtime) || !bytes.Equal(db.GetCode(address), contract.runtime) {
			t.Fatalf("canonical constructor failed: %v", err)
		}
		fee, err := callBuilderContract(t, db, cfg, h, caller, address, nil, new(big.Int))
		if err != nil || new(big.Int).SetBytes(fee).Cmp(big.NewInt(500000000000000)) != 0 {
			t.Fatalf("constructor did not initialize prefork fee: %x %v", fee, err)
		}
	}
}
