package execution

import (
	"context"
	"errors"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	proof "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

// PreflightFrameProtocolClaims checks named stateless proofs before any sender
// state is read (EIP-8141 mempool step 5). Custom verifiers still require pure
// EVM execution. This does not establish nonce, payment or pool validity and is
// never a trusted replacement for execution/import verification.
func PreflightFrameProtocolClaims(cfg *config.ChainConfig, tx *types.Transaction, timestamp uint64, runners ...*dependency8288.Runner) error {
	frame, ok := tx.Inner().(*types.FrameTx8141)
	if !ok || frame.ProofProfile12714() == nil {
		return nil
	}
	if !cfg.IsProof12714(timestamp) {
		return errors.New("PROOF profile is not selected")
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := frame.ValidateStructure8141(cfg.FrameExtensions(timestamp)); err != nil {
		return err
	}
	if frame.IsPublic8288() {
		var r *dependency8288.Runner
		if len(runners) > 0 {
			r = runners[0]
		}
		return r.PreflightPublic(context.Background(), frame)
	}
	p := frame.ProofProfile12714()
	v := cfg.Proof12714Verifiers
	verifiers := proof.Verifiers{Secp256k1: v.Secp256k1, P256: v.P256, LeanSPHINCS: v.LeanSPHINCS}
	digest, err := p.SigningHash()
	if err != nil {
		return err
	}
	for i, f := range p.Frames {
		if f.Mode != p.ProofMode() {
			break
		}
		claim, err := p.Claim(i)
		if err != nil {
			return err
		}
		scheme, err := verifiers.Scheme(claim.Verifier)
		if err != nil {
			continue
		}
		if f.Limits.Execution < 100 {
			return vm.ErrOutOfGas
		}
		if _, _, err := proof.VerifyBuiltin(scheme, claim.Input(digest), f.Limits.Execution-100); err != nil {
			return err
		}
	}
	return nil
}
