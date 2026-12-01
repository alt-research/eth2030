package proof12714

import shared "github.com/eth2030/eth2030/core/proof12714"

type Scheme = shared.Scheme
type Verifiers = shared.Verifiers
type ProofResult = shared.ProofResult

const (
	Secp256k1   = shared.Secp256k1
	P256        = shared.P256
	LeanSPHINCS = shared.LeanSPHINCS
)

func Gas(s Scheme) (uint64, error) { return shared.Gas(s) }
func VerifyBuiltin(s Scheme, input []byte, gas uint64) ([]byte, uint64, error) {
	return shared.VerifyBuiltin(s, input, gas)
}
func VerifyBuiltins(tx *Transaction, v Verifiers) ([]ProofResult, error) {
	return shared.VerifyBuiltins(tx, v)
}
