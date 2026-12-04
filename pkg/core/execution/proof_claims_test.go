package execution

import (
	"fmt"
	"github.com/eth2030/eth2030/bal"
	corconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func TestProofClaimsNativeAuthorizationIdentityAndRollback(t *testing.T) {
	checkProofClaimsNativeAuthorizationRevision(t, types.ProofClaimsRevision)
}

func TestProofClaimsNativeAuthorizationIdentityAndRollbackMode3(t *testing.T) {
	checkProofClaimsNativeAuthorizationRevision(t, types.LatestProofClaimsRevision)
}

func checkProofClaimsNativeAuthorizationRevision(t *testing.T, revision string) {
	for _, name := range []string{"valid", "legacy-index", "bad-signature", "wrong-key", "explicit-foreign-message", "readonly-proof", "underfunded-proof", "precompile-verifier", "body-revert"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			p, err := p.WithProofClaimsRevision(revision)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[0].Mode = p.ProofMode()
			cfg.Proof12714Revision = revision
			cfg.Proof12714Verifiers = corconfig.ProofClaimsVerifiers()
			p.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
			p.Frames[1].Data = nil
			switch name {
			case "legacy-index":
				p.Frames[1].Data = []byte{0}
			case "wrong-key":
				p.Frames[0].Data[12] ^= 1
			case "explicit-foreign-message":
				p.Frames[0].Data[32] = 1
			case "readonly-proof":
				p.Frames[0].Flags = 16
			case "underfunded-proof":
				p.Frames[0].Limits.Execution = 3099
			case "precompile-verifier":
				a := types.Address{19: 4}
				p.Frames[0].Target = &a
			case "body-revert":
				a := types.HexToAddress("0x9111")
				db.SetCode(a, []byte{0x60, 7, 0x5f, 0x55, 0x5f, 0x5f, 0xfd})
				p.Frames = append(p.Frames, types.Frame8141{Mode: 2, Target: &a, Limits: types.FrameGasLimits{Execution: 30000, State: 97920}})
			}
			tx := signProof12714(t, p)
			if name == "bad-signature" {
				p.Frames[0].Data[65] ^= 1
				tx = types.NewFrameTransaction12714(p)
			}
			root := db.GetRoot()
			before := new(big.Int).Set(db.GetBalance(p.Sender))
			gp := new(gaspool.GasPool).AddGas(h.GasLimit)
			receipt, used, err := ApplyTransaction(cfg, db, h, tx, gp)
			valid := name == "valid" || name == "body-revert"
			if (err == nil) != valid {
				t.Fatal("unexpected validity", err)
			}
			if !valid {
				if db.GetRoot() != root || gp.Gas() != h.GasLimit || db.GetNonce(p.Sender) != 0 {
					t.Fatal("invalid transaction leaked state/capacity")
				}
				return
			}
			expected, _ := p.IdentifyingHash()
			if receipt.TxHash != expected || tx.Hash() != expected || receipt.FrameResults8141[0].GasUsed.Execution != 3100 || db.GetNonce(p.Sender) != 1 {
				t.Fatal("identity/proof charge/nonce mismatch")
			}
			if new(big.Int).Sub(before, db.GetBalance(p.Sender)).Cmp(new(big.Int).SetUint64(used*3)) != 0 {
				t.Fatal("fee settlement mismatch")
			}
			if name == "body-revert" && (receipt.FrameResults8141[2].Status != 0 || db.GetState(types.HexToAddress("0x9111"), types.Hash{}) != (types.Hash{})) {
				t.Fatal("paid failure did not roll back body")
			}
			if _, _, err = ApplyTransaction(cfg, db, h, tx, gp); err == nil {
				t.Fatal("replay accepted")
			}
		})
	}
}

func TestProofClaimsNativeTrustedWalletAndBAL(t *testing.T) {
	checkProofClaimsNativeWalletRevision(t, types.ProofClaimsRevision)
}

func TestProofClaimsNativeTrustedWalletAndBALMode3(t *testing.T) {
	checkProofClaimsNativeWalletRevision(t, types.LatestProofClaimsRevision)
}

func checkProofClaimsNativeWalletRevision(t *testing.T, revision string) {
	for _, name := range []string{"trusted", "zero-message", "foreign-verifier", "foreign-key", "upper-verifier", "duplicate-claim"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			p, err := p.WithProofClaimsRevision(revision)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[0].Mode = p.ProofMode()
			cfg.Proof12714Revision = revision
			cfg.Proof12714Verifiers = corconfig.ProofClaimsVerifiers()
			p.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
			p.Frames[1].Data = nil
			p.Frames[1].Limits.Execution = 20000
			key := append([]byte(nil), p.Frames[0].Data[:32]...)
			// Require HASCLAIM(trusted verifier, trusted key, canonical signature hash).
			code := []byte{0x60, 8, 0xb0}
			if name == "zero-message" {
				code = []byte{0x5f}
			}
			code = append(code, 0x7f)
			code = append(code, key...)
			code = append(code, 0x7f)
			word := make([]byte, 32)
			copy(word[12:], cfg.Proof12714Verifiers.Secp256k1[:])
			if name == "upper-verifier" {
				word[0] = 1
			}
			code = append(code, word...)
			code = append(code, 0xb4)
			dest := len(code) + 6
			code = append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x60, 3, 0x5f, 0x5f, 0xaa)
			db.SetCode(p.Sender, code)
			switch name {
			case "foreign-verifier":
				a := types.HexToAddress("0x9191")
				db.SetCode(a, []byte{0})
				p.Frames[0].Target = &a
			case "foreign-key":
				p.Frames[0].Data[31] ^= 1
			case "duplicate-claim":
				f := p.Frames[0]
				p.Frames = append([]types.Frame8141{f}, p.Frames...)
			}
			tx := signProof12714(t, p)
			root := db.GetRoot()
			tracker := bal.NewTracker()
			receipt, _, err := ApplyTransactionWithBAL(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit), tracker)
			valid := name == "trusted" || name == "duplicate-claim"
			if (err == nil) != valid {
				t.Fatal("trusted wallet validity", err)
			}
			if !valid {
				if db.GetRoot() != root {
					t.Fatal("failed authority leaked state")
				}
				return
			}
			if receipt.Payer != p.Sender || db.GetNonce(p.Sender) != 1 {
				t.Fatal("duplicate claim multiplied authority/payment")
			}
			for _, entry := range tracker.Build(1).Entries {
				if entry.Address == cfg.Proof12714Verifiers.Secp256k1 {
					t.Fatal("stateless protocol verifier appeared in BAL")
				}
			}
		})
	}
}

func TestProofClaimsSelfdestructBeneficiaryIsTransferNotClaim(t *testing.T) {
	p, db, cfg, h := proofFixture12714(t)
	cfg.Proof12714Revision = types.ProofClaimsRevision
	cfg.Proof12714Verifiers = corconfig.ProofClaimsVerifiers()
	p.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
	p.Frames[1].Data = nil
	beneficiary := cfg.Proof12714Verifiers.LeanSPHINCS
	source, observer := types.HexToAddress("0x9222"), types.HexToAddress("0x9223")
	db.SetCode(source, append(append([]byte{0x73}, beneficiary[:]...), 0xff))
	db.AddBalance(source, big.NewInt(7))
	code := []byte{0x60, 8, 0xb0, 0x7f}
	code = append(code, p.Frames[0].Data[:32]...)
	code = append(code, 0x73)
	code = append(code, beneficiary[:]...)
	code = append(code, 0xb4, 0x15)
	dest := len(code) + 6
	code = append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x00)
	db.SetCode(observer, code)
	p.Frames = append(p.Frames, types.Frame8141{Mode: 2, Target: &source, Limits: types.FrameGasLimits{Execution: 60000, State: 200000}}, types.Frame8141{Mode: 2, Target: &observer, Limits: types.FrameGasLimits{Execution: 10000}})
	tracker := bal.NewTracker()
	r, _, err := ApplyTransactionWithBAL(cfg, db, h, signProof12714(t, p), new(gaspool.GasPool).AddGas(h.GasLimit), tracker)
	if err != nil {
		t.Fatal(err)
	}
	if db.GetBalance(beneficiary).Cmp(big.NewInt(7)) != 0 || r.FrameResults8141[2].Status != 1 || r.FrameResults8141[3].Status != 1 {
		t.Fatal("beneficiary transfer failed or minted a claim", r.FrameResults8141)
	}
	found := false
	for _, entry := range tracker.Build(1).Entries {
		if entry.Address == beneficiary {
			found = true
		}
	}
	if !found {
		t.Fatal("SELFDESTRUCT beneficiary missing from ordinary BAL accounting")
	}
}

func TestProofClaimsNonProofEntryPreservesAccessBoundary(t *testing.T) {
	for _, gas := range []uint64{2999, 3000} {
		t.Run(fmt.Sprint(gas), func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			cfg.Proof12714Revision = types.ProofClaimsRevision
			cfg.Proof12714Verifiers = corconfig.ProofClaimsVerifiers()
			p.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
			p.Frames[1].Data = nil
			target := cfg.Proof12714Verifiers.P256
			p.Frames = append(p.Frames, types.Frame8141{Mode: 2, Target: &target, Limits: types.FrameGasLimits{Execution: gas}})
			tracker := bal.NewTracker()
			receipt, _, err := ApplyTransactionWithBAL(cfg, db, h, signProof12714(t, p), new(gaspool.GasPool).AddGas(h.GasLimit), tracker)
			if err != nil {
				t.Fatal(err)
			}
			if receipt.FrameResults8141[2].Status != 0 || receipt.FrameResults8141[2].GasUsed.Execution != gas {
				t.Fatal("claim-only target did not halt with full frame charge")
			}
			found := false
			for _, entry := range tracker.Build(1).Entries {
				if entry.Address == target {
					found = true
				}
			}
			if found != (gas >= 3000) {
				t.Fatal("non-PROOF reserved target violated paid entry/BAL boundary", gas, found)
			}
		})
	}
}
