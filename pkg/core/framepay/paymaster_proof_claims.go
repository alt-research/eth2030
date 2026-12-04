package framepay

import (
	"bytes"
	_ "embed"
	"github.com/eth2030/eth2030/core/types"
)

// Explicit private artifact assignment, not an official deployment address.
var ProofClaimsSecp = types.ProofClaimsVerifierAddresses()[0]

var ProofClaimsHelper = types.HexToAddress("0x7411")

//go:embed contracts/proof-claims/paymaster.hex
var proofClaimsPaymasterHex string

//go:embed contracts/proof-claims/helper.hex
var proofClaimsHelperHex string

func RuntimeProofClaims() []byte     { return decodeArtifact(proofClaimsPaymasterHex) }
func HelperProofClaims() []byte      { return decodeArtifact(proofClaimsHelperHex) }
func IsProofClaims(code []byte) bool { return bytes.Equal(code, RuntimeProofClaims()) }
func (p Profile) HelperAddress() types.Address {
	if p == ProofClaims {
		return ProofClaimsHelper
	}
	return ProofHelper12714
}
func (p Profile) HelperMatches(code []byte) bool {
	if p == ProofClaims {
		return bytes.Equal(code, HelperProofClaims())
	}
	return bytes.Equal(code, HelperProof12714())
}
