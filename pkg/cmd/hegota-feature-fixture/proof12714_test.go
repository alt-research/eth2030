package main

import (
	"bytes"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func TestProofDevnetStimuliNativeExecution(t *testing.T) {
	for _, profile := range []string{"proof-immediate", "proof-deferred"} {
		for _, name := range []string{"store", "sponsored-store", "canonical-paymaster", "paid-revert", "atomic-revert", "expiry", "pure-valid", "p256", "lean-kat", "adopt", "bad-signature", "wrong-chain", "insufficient-fee", "no-payment", "expired", "lean-invalid", "pure-forbidden"} {
			t.Run(profile+"/"+name, func(t *testing.T) {
				cfg, db, h := fixtureState(profile)
				zero := uint64(0)
				cfg.Proof12714Time = &zero
				cfg.EIP8298Time = &zero
				if profile == "proof-deferred" {
					cfg.EIP8298DeferredTime = &zero
				}
				cfg.Proof12714Verifiers = &config.Proof12714VerifierConfig{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: types.HexToAddress("0x1003")}
				db.AddBalance(paymaster, new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil))
				db.SetState(paymaster, types.Hash{}, types.BytesToHash(address(2).Bytes()))
				expiry := uint64(200)
				if name == "expired" {
					expiry = 1
				}
				tx, err := fixture(options{name: name, profile: profile, expiry: expiry, value: 42})
				if err != nil {
					t.Fatal(err)
				}
				negative := name == "bad-signature" || name == "wrong-chain" || name == "insufficient-fee" || name == "no-payment" || name == "expired" || name == "pure-forbidden" || name == "lean-invalid"
				_, err = execution.ValidateFrame8141Dependencies(cfg, db, h, tx, nil, false)
				if (err != nil) != negative {
					t.Fatalf("prefix negative=%v err=%v", negative, err)
				}
				if negative {
					return
				}
				db.SetTxContext(tx.Hash(), 0)
				r, _, err := execution.ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
				if err != nil {
					t.Fatal(err)
				}
				if name == "adopt" && (r.FrameResults8141[len(r.FrameResults8141)-1].Status != 1 || !bytes.Equal(db.GetCode(adopter), contracts(profile)[source])) {
					t.Fatal("adoption observation failed", r.FrameResults8141)
				}
				if name == "paid-revert" && r.FrameResults8141[len(r.FrameResults8141)-1].Status != 0 {
					t.Fatal("paid revert missing")
				}
			})
		}
	}
}
