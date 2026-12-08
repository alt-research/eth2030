package execution

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
)

// Exercise real PROOF verification and HASCLAIM over the seven-field signature
// hash. The reserved wire field must not silently enable EIP-8250 execution.
func TestReservedNonceKeys8141RealProofAccountNonceAndRollback(t *testing.T) {
	for _, scenario := range []string{"valid", "body-revert", "bad-signature", "pre-activation", "historical-layout", "keyed-selector-13", "keyed-selector-14", "keyed-selector-15", "keyed-selector-16"} {
		t.Run(scenario, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			zero := uint64(0)
			cfg.Proof12714Revision = types.LatestProofClaimsRevision
			cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
			cfg.EIP8141ReservedNonceKeysTime = &zero
			cfg.EIP8250Time = nil
			var err error
			p, err = p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[0].Mode, p.Frames[0].Target = p.ProofMode(), &cfg.Proof12714Verifiers.Secp256k1
			p.Frames[1].Data, p.Frames[1].Limits.Execution = nil, 20000
			if scenario != "historical-layout" {
				p, err = p.WithReservedNonceKeys8141()
				if err != nil {
					t.Fatal(err)
				}
			}
			// HASCLAIM(trusted verifier, key, TXPARAM(signature_hash)).
			code := []byte{0x60, 8, 0xb0, 0x7f}
			code = append(code, p.Frames[0].Data[:32]...)
			code = append(code, 0x73)
			code = append(code, cfg.Proof12714Verifiers.Secp256k1[:]...)
			code = append(code, 0xb4)
			dest := len(code) + 6
			code = append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
			for selector := 13; selector <= 16; selector++ {
				if scenario == fmt.Sprintf("keyed-selector-%d", selector) {
					code = append(code, 0x60, byte(selector), 0xb0, 0x50)
				}
			}
			code = append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
			db.SetCode(p.Sender, code)
			body := types.HexToAddress("0x9111")
			if scenario == "body-revert" {
				db.SetCode(body, []byte{0x60, 7, 0x5f, 0x55, 0x5f, 0x5f, 0xfd})
				p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &body, Limits: types.FrameGasLimits{Execution: 30000, State: 97920}})
			}
			tx := signProof12714(t, p)
			if scenario == "bad-signature" {
				p.Frames[0].Data[65] ^= 1
				tx = types.NewFrameTransaction12714(p)
			}
			if scenario == "pre-activation" {
				cfg.EIP8141ReservedNonceKeysTime = nil
			}
			root, before := db.GetRoot(), new(big.Int).Set(db.GetBalance(p.Sender))
			gp := new(gaspool.GasPool).AddGas(h.GasLimit)
			r, used, err := ApplyTransaction(cfg, db, h, tx, gp)
			valid := scenario == "valid" || scenario == "body-revert"
			if (err == nil) != valid {
				t.Fatalf("valid=%v error=%v", valid, err)
			}
			if !valid {
				if db.GetRoot() != root || db.GetNonce(p.Sender) != 0 || gp.Gas() != h.GasLimit {
					t.Fatal("invalid transaction changed state or gas capacity")
				}
				return
			}
			id, err := p.IdentifyingHash()
			if err != nil {
				t.Fatal(err)
			}
			if r.TxHash != id || tx.Hash() != id || db.GetNonce(p.Sender) != 1 || r.FrameResults8141[0].GasUsed.Execution != 3100 {
				t.Fatal("canonical identity, proof cost or account nonce mismatch")
			}
			if new(big.Int).Sub(before, db.GetBalance(p.Sender)).Cmp(new(big.Int).SetUint64(used*3)) != 0 {
				t.Fatal("incorrect fee settlement")
			}
			if scenario == "body-revert" && (r.FrameResults8141[2].Status != 0 || db.GetState(body, types.Hash{}) != (types.Hash{})) {
				t.Fatal("paid body failure did not roll back storage")
			}
			if _, _, err := ApplyTransaction(cfg, db, h, tx, gp); err == nil {
				t.Fatal("account nonce replay accepted")
			}
		})
	}
}
