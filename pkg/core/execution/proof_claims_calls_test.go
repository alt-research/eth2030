package execution

import (
	"bytes"
	"fmt"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gas"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
	gethcommon "github.com/ethereum/go-ethereum/common"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestProofClaimsDelegationAndOrdinarySettlement(t *testing.T) {
	for i, target := range types.ProofClaimsVerifierAddresses() {
		for _, occupied := range []bool{false, true} {
			for _, legacy := range []bool{false, true} {
				t.Run(fmt.Sprintf("ordinary-%d-occupied-%t-legacy-%t", i, occupied, legacy), func(t *testing.T) {
					p, db, cfg, h := proofFixture12714(t)
					cfg.Proof12714Revision, cfg.Proof12714Verifiers = types.ProofClaimsRevision, config.ProofClaimsVerifiers()
					value := new(big.Int)
					if occupied {
						// Direct dispatch ignores code, including a delegation indicator.
						db.SetCode(target, types.AddressToDelegation(types.Address{19: 0x91}))
						db.AddBalance(target, big.NewInt(7))
						value.SetUint64(3)
					}
					key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
					to := gethcommon.Address(target)
					var data gethtypes.TxData = &gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Gas: 100000, GasFeeCap: big.NewInt(3), GasTipCap: big.NewInt(2), To: &to, Value: value}
					if legacy {
						data = &gethtypes.LegacyTx{Gas: 100000, GasPrice: big.NewInt(3), To: &to, Value: value}
					}
					signed, err := gethtypes.SignTx(gethtypes.NewTx(data), gethtypes.NewLondonSigner(cfg.ChainID), key)
					if err != nil {
						t.Fatal(err)
					}
					raw, _ := signed.MarshalBinary()
					tx, err := types.DecodeTxRLP(raw)
					if err != nil {
						t.Fatal(err)
					}
					before := new(big.Int).Set(db.GetBalance(p.Sender))
					balance, code := new(big.Int).Set(db.GetBalance(target)), append([]byte(nil), db.GetCode(target)...)
					tracker := bal.NewTracker()
					r, used, err := ApplyTransactionWithBAL(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit), tracker)
					if err != nil || r == nil {
						t.Fatal("valid ordinary transaction rejected at validation", err)
					}
					if r.Status != 0 || used != 100000 || r.GasUsed != used || db.GetNonce(p.Sender) != 1 {
						t.Fatal("exceptional call settlement", r.Status, used, db.GetNonce(p.Sender))
					}
					if new(big.Int).Sub(before, db.GetBalance(p.Sender)).Cmp(new(big.Int).SetUint64(used*3)) != 0 || db.GetBalance(target).Cmp(balance) != 0 || !bytes.Equal(db.GetCode(target), code) {
						t.Fatal("fees, value rollback or verifier code changed")
					}
					found := false
					for _, entry := range tracker.Build(1).Entries {
						if entry.Address == target {
							found = true
						}
					}
					if !found {
						t.Fatal("paid ordinary destination missing from BAL")
					}
				})
			}
		}
	}
	for _, name := range []string{"ordinary-empty-code", "body-empty-code", "verify-needs-approval", "proof-delegator-prohibited"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			cfg.Proof12714Revision, cfg.Proof12714Verifiers = types.ProofClaimsRevision, config.ProofClaimsVerifiers()
			verifier := cfg.Proof12714Verifiers.Secp256k1
			p.Frames[0].Target, p.Frames[1].Data = &verifier, nil
			delegator := types.HexToAddress("0x9333")
			db.SetCode(delegator, types.AddressToDelegation(verifier))
			// Even occupied protocol addresses resolve to empty delegated code.
			db.SetCode(verifier, []byte{0xfe})
			db.AddBalance(verifier, big.NewInt(7))
			if name == "ordinary-empty-code" {
				key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
				to, value := gethcommon.Address(delegator), big.NewInt(3)
				signed, err := gethtypes.SignTx(gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Gas: 100000, GasFeeCap: big.NewInt(3), GasTipCap: big.NewInt(2), To: &to, Value: value}), gethtypes.NewLondonSigner(cfg.ChainID), key)
				if err != nil {
					t.Fatal(err)
				}
				raw, _ := signed.MarshalBinary()
				tx, err := types.DecodeTxRLP(raw)
				if err != nil {
					t.Fatal(err)
				}
				tracker := bal.NewTracker()
				r, used, err := ApplyTransactionWithBAL(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit), tracker)
				intrinsic, intrinsicErr := gas.CalculateAmsterdamIntrinsic(p.Sender, &delegator, value, nil, nil, 0)
				if err != nil || intrinsicErr != nil || r == nil {
					t.Fatal("ordinary delegated transaction rejected", err, intrinsicErr)
				}
				if r.Status != 1 || used != max(intrinsic.Gas+vm.AmsterdamColdAccount, intrinsic.Floor) || db.GetBalance(delegator).Cmp(value) != 0 || db.GetBalance(verifier).Cmp(big.NewInt(7)) != 0 {
					t.Fatal("ordinary delegated call did not execute empty code with paid resolution", r.Status, used, intrinsic)
				}
				found := false
				for _, entry := range tracker.Build(1).Entries {
					if entry.Address == verifier {
						found = true
					}
				}
				if !found {
					t.Fatal("ordinary delegation target missing from BAL")
				}
				return
			}
			switch name {
			case "body-empty-code":
				p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &delegator, Value: big.NewInt(3), Limits: types.FrameGasLimits{Execution: 10000}}, types.Frame8141{Mode: types.ModeSender, Target: &delegator, Limits: types.FrameGasLimits{Execution: 10000}})
			case "verify-needs-approval":
				db.SetCode(p.Sender, types.AddressToDelegation(verifier))
				p.Frames[1].Limits.Execution = 10000
			case "proof-delegator-prohibited":
				p.Frames[0].Target = &delegator
				p.Frames[0].Limits.Execution = 10000
			}
			root := db.GetRoot()
			tracker := bal.NewTracker()
			r, _, err := ApplyTransactionWithBAL(cfg, db, h, signProof12714(t, p), new(gaspool.GasPool).AddGas(h.GasLimit), tracker)
			if name != "body-empty-code" {
				if err == nil || db.GetRoot() != root {
					t.Fatal("delegation acquired proof/default authority", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if r.FrameResults8141[2].Status != 1 || r.FrameResults8141[3].Status != 1 || r.FrameResults8141[2].GasUsed.Execution != 6000 || r.FrameResults8141[3].GasUsed.Execution != 200 || db.GetBalance(delegator).Cmp(big.NewInt(3)) != 0 || db.GetBalance(verifier).Cmp(big.NewInt(7)) != 0 {
				t.Fatal("delegation did not execute empty code with ordinary cold/warm charges", r.FrameResults8141)
			}
			found := false
			for _, entry := range tracker.Build(1).Entries {
				if entry.Address == verifier {
					found = true
				}
			}
			if !found {
				t.Fatal("paid delegation target absent from BAL")
			}
		})
	}
}
