package proof12714

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"errors"
	"math/big"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto/leansphincs"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

type Scheme string

const (
	Secp256k1   Scheme = "secp256k1"
	P256        Scheme = "p256"
	LeanSPHINCS Scheme = "leansphincs"
)

// Verifiers requires explicit experiment-only addresses: the proposal leaves
// all three addresses TBD. This type never installs node precompiles.
type Verifiers struct{ Secp256k1, P256, LeanSPHINCS types.Address }

func (v Verifiers) Validate() error {
	seen := make(map[types.Address]bool)
	for _, a := range []types.Address{v.Secp256k1, v.P256, v.LeanSPHINCS} {
		if a.IsZero() || seen[a] {
			return errors.New("verifier addresses must be explicit, distinct and nonzero")
		}
		// EIP-1352's precompile range, excluding EIP-7587's RIP range.
		for _, b := range a[:18] {
			if b != 0 {
				return errors.New("verifier address outside precompile range")
			}
		}
		n := uint16(a[18])<<8 | uint16(a[19])
		if n < 0x200 {
			return errors.New("verifier address collides with existing or RIP precompile space")
		}
		seen[a] = true
	}
	return nil
}

func (v Verifiers) Scheme(address types.Address) (Scheme, error) {
	if err := v.Validate(); err != nil {
		return "", err
	}
	switch address {
	case v.Secp256k1:
		return Secp256k1, nil
	case v.P256:
		return P256, nil
	case v.LeanSPHINCS:
		return LeanSPHINCS, nil
	}
	return "", errors.New("contract/custom verifier requires the pure EVM path; not covered by builtin verification")
}

func Gas(scheme Scheme) (uint64, error) {
	switch scheme {
	case Secp256k1:
		return 3000, nil
	case P256:
		return 6900, nil
	case LeanSPHINCS:
		return 13200, nil
	}
	return 0, errors.New("unknown verifier scheme")
}

// VerifyBuiltin implements only the named verifier precompile. gasUsed excludes
// the frame's entry access charge: it is not the full PROOF-frame gas charge.
// A failed call consumes all supplied gas, including malformed input failures.
func VerifyBuiltin(scheme Scheme, input []byte, gas uint64) (output []byte, gasUsed uint64, err error) {
	cost, err := Gas(scheme)
	if err != nil {
		return nil, gas, err
	}
	valid := false
	if gas >= cost {
		switch scheme {
		case Secp256k1:
			if len(input) == 129 {
				r, s := new(big.Int).SetBytes(input[65:97]), new(big.Int).SetBytes(input[97:])
				if gethcrypto.ValidateSignatureValues(input[64], r, s, true) {
					sig := append(append([]byte{}, input[65:]...), input[64])
					pub, e := gethcrypto.SigToPub(input[32:64], sig)
					if e == nil {
						a := gethcrypto.PubkeyToAddress(*pub)
						var word [32]byte
						copy(word[12:], a[:])
						valid = string(word[:]) == string(input[:32])
					}
				}
			}
		case P256:
			if len(input) == 192 {
				r, s := new(big.Int).SetBytes(input[64:96]), new(big.Int).SetBytes(input[96:128])
				x, y := new(big.Int).SetBytes(input[128:160]), new(big.Int).SetBytes(input[160:192])
				c := elliptic.P256()
				n := c.Params().N
				var key [32]byte
				copy(key[12:], gethcrypto.Keccak256(input[128:])[12:])
				valid = r.Sign() > 0 && r.Cmp(n) < 0 && s.Sign() > 0 && s.Cmp(new(big.Int).Rsh(new(big.Int).Set(n), 1)) <= 0 && c.IsOnCurve(x, y) && string(key[:]) == string(input[:32]) && ecdsa.Verify(&ecdsa.PublicKey{Curve: c, X: x, Y: y}, input[32:64], r, s)
			}
		case LeanSPHINCS:
			valid = len(input) == 7804 && leansphincs.Verify(input[:32], input[32:64], input[64:])
		}
	}
	if !valid {
		return nil, gas, errors.New("verifier exceptional halt: invalid proof, input or gas")
	}
	out := make([]byte, 32)
	out[31] = 1
	return out, cost, nil
}

type ProofResult struct {
	Index             int    `json:"index"`
	Scheme            Scheme `json:"scheme"`
	PrecompileGasUsed uint64 `json:"precompile_gas_used"`
}

// VerifyBuiltins checks claims only. It does not approve a sender, validate a
// payment prefix, execute a transaction or return a consensus validity verdict.
func VerifyBuiltins(tx *types.FrameProof12714, v Verifiers) ([]ProofResult, error) {
	if err := tx.Validate(); err != nil {
		return nil, err
	}
	if err := v.Validate(); err != nil {
		return nil, err
	}
	h, err := tx.SigningHash()
	if err != nil {
		return nil, err
	}
	results := make([]ProofResult, 0)
	for i, f := range tx.Frames {
		if f.Mode != types.ModeProof12714 {
			break
		}
		claim, _ := tx.Claim(i)
		scheme, err := v.Scheme(claim.Verifier)
		if err != nil {
			return nil, err
		}
		_, used, err := VerifyBuiltin(scheme, claim.Input(h), f.Limits.Execution)
		if err != nil {
			return nil, err
		}
		results = append(results, ProofResult{Index: i, Scheme: scheme, PrecompileGasUsed: used})
	}
	return results, nil
}
