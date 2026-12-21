package execution

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/framepay"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
)

// Genuine SECP PROOF authority in the native IL profile isolates the dynamic
// consensus-prefix rule from dependency SDK proving, which has separate tests.
func TestNativeILConsensusPrefixStopsAtSurvivingPayerWithoutPublicGrammar(t *testing.T) {
	for _, scenario := range []string{"multiple-defaults", "ordinary-revert", "ordinary-exception", "prepayment-state", "atomic-revert", "sender-between-approvals", "high-declared-work", "verify-failure", "missing-payer", "post-payment-verify"} {
		t.Run(scenario, func(t *testing.T) {
			p, db, cfg, header := proofFixture12714(t)
			zero := uint64(0)
			cfg.Proof12714Revision, cfg.Proof12714Verifiers = types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
			cfg.EIP8250Time, cfg.EIP7906Time, cfg.EIP8141ReservedNonceKeysTime = &zero, &zero, &zero
			cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &zero,
				SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol,
				VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex),
				Requests:     config.PQRequestsNativeProfile, InclusionLists: config.NativePQInclusionListsProfile}
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			var err error
			p, err = p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			p, err = p.WithReservedNonceKeys8141()
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[0].Mode, p.Frames[0].Target = p.ProofMode(), &cfg.Proof12714Verifiers.Secp256k1
			p.Frames[1].Data, p.Frames[1].Limits.Execution = nil, 20000
			wallet := []byte{0x60, 8, 0xb0, 0x7f}
			wallet = append(wallet, p.Frames[0].Data[:32]...)
			wallet = append(wallet, 0x73)
			wallet = append(wallet, cfg.Proof12714Verifiers.Secp256k1[:]...)
			wallet = append(wallet, 0xb4)
			dest := len(wallet) + 6
			wallet = append(wallet, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x60, 3, 0x60, 0x0a, 0xb0, 0xb3, 0x5f, 0x5f, 0xaa)
			db.SetCode(p.Sender, wallet)
			helper, failed, observer, body := types.HexToAddress("0x9211"), types.HexToAddress("0x9212"), types.HexToAddress("0x9213"), types.HexToAddress("0x9214")
			db.SetNonce(helper, 1)
			db.SetCode(helper, []byte{0x60, 1, 0x5f, 0x55, 0})
			db.SetCode(failed, []byte{0x5f, 0x5f, 0xfd})
			db.SetCode(body, []byte{0xfe})
			defaults := []types.Frame8141{
				{Mode: types.ModeDefault, Target: &helper, Limits: types.FrameGasLimits{Execution: 30000, State: 100000}},
				{Mode: types.ModeDefault, Target: &helper, Limits: types.FrameGasLimits{Execution: 30000, State: 100000}},
			}
			payer := p.Sender
			switch scenario {
			case "ordinary-revert":
				defaults[0].Target = &failed
			case "ordinary-exception":
				db.SetCode(failed, []byte{0xfe})
				defaults[0].Target = &failed
			case "sender-between-approvals":
				executionApproval := p.Frames[1]
				executionApproval.Flags = types.FrameApproveExecution
				defaults = []types.Frame8141{executionApproval,
					{Mode: types.ModeSender, Target: &helper, Limits: types.FrameGasLimits{Execution: 30000, State: 100000}},
				}
				p.Frames[1].Flags, p.Frames[1].Target = types.FrameApprovePayment, &observer
				db.SetCode(observer, []byte{0x60, 1, 0x5f, 0x5f, 0xaa})
				db.AddBalance(observer, big.NewInt(1000000000))
				payer = observer
			case "prepayment-state", "atomic-revert":
				// The read must see simulated prefix writes, or their atomic rollback.
				expected := byte(1)
				if scenario == "atomic-revert" {
					defaults[0].Flags = types.FrameAtomicBatch
					defaults[1].Target = &failed
					expected = 0
				}
				// Nonempty calldata reads; empty calldata writes. Public validation
				// cannot grant this arbitrary external prefix write exception.
				db.SetCode(helper, []byte{0x36, 0x60, 10, 0x57, 0x60, 1, 0x5f, 0x55, 0x00, 0x00, 0x5b, 0x5f, 0x54, 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3})
				// STATICCALL(helper, memory[32:33]) exposes the helper's storage.
				readCode := []byte{0x60, 32, 0x5f, 0x60, 1, 0x60, 32, 0x73}
				readCode = append(readCode, helper[:]...)
				readCode = append(readCode, 0x5a, 0xfa, 0x50, 0x5f, 0x51, 0x60, expected, 0x14)
				jump := len(readCode) + 6
				readCode = append(readCode, 0x60, byte(jump), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0)
				db.SetCode(observer, readCode)
				defaults = append(defaults, types.Frame8141{Mode: types.ModeVerify, Target: &observer, Limits: types.FrameGasLimits{Execution: 10000}})
			case "high-declared-work":
				defaults[0].Limits.Execution = 150000
			case "verify-failure":
				defaults = append(defaults, types.Frame8141{Mode: types.ModeVerify, Target: &failed, Limits: types.FrameGasLimits{Execution: 10000}})
			case "missing-payer":
				db.SetCode(p.Sender, []byte{0})
			}
			frames := append([]types.Frame8141{p.Frames[0]}, defaults...)
			frames = append(frames, p.Frames[1], types.Frame8141{Mode: types.ModeDefault, Target: &body, Limits: types.FrameGasLimits{Execution: 10000}})
			if scenario == "post-payment-verify" {
				frames = append(frames, types.Frame8141{Mode: types.ModeVerify, Target: &failed, Limits: types.FrameGasLimits{Execution: 10000}})
			}
			p.Frames = frames
			tx := signProof12714(t, p)
			root, balance := db.GetRoot(), new(big.Int).Set(db.GetBalance(p.Sender))
			result, err := ValidateFrame8141DependenciesWithContext(cfg, db, header, tx, nil, framepay.NoPaymaster, FrameValidationContext{InclusionPrefix: true})
			valid := scenario != "verify-failure" && scenario != "missing-payer" && scenario != "post-payment-verify"
			if (err == nil) != valid {
				t.Fatalf("prefix valid=%v error=%v", valid, err)
			}
			if db.GetRoot() != root || db.GetBalance(p.Sender).Cmp(balance) != 0 || db.GetNonce(p.Sender) != 0 {
				t.Fatal("prefix changed canonical state/payment/nonce")
			}
			if scenario == "post-payment-verify" && !errors.Is(err, dependency8288.ErrUnavailable) {
				t.Fatal("body-dependent validity became an exemption or false complete prefix", err)
			}
			if !valid {
				return
			}
			if result.Payer != payer {
				t.Fatal("prefix payer missing")
			}
			if _, read := result.Dependencies[FrameDependency{Address: body, Kind: FrameCodeDependency}]; read {
				t.Fatal("post-payment execution body was evaluated")
			}
			if _, err := ValidateFrame8141Dependencies(cfg, db, header, tx, nil, false); err == nil {
				t.Fatal("general consensus prefix weakened public admission")
			}
			if _, _, err := ApplyTransaction(cfg, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit)); err != nil {
				t.Fatal("consensus-valid prefix fixture rejected in complete execution", err)
			}
		})
	}
}
