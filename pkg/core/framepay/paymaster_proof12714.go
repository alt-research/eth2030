package framepay

import (
	"bytes"
	_ "embed"
	"github.com/eth2030/eth2030/core/types"
)

// These immutable addresses identify only the reproducible private experiment.
// The upstream proposal has not selected official assignments.
var ProofHelper12714 = types.HexToAddress("0x7410")
var ProofSecp12714 = types.HexToAddress("0x1001")

//go:embed contracts/proof12714/paymaster.hex
var proofPaymasterHex12714 string

//go:embed contracts/proof12714/helper.hex
var proofHelperHex12714 string

func RuntimeProof12714() []byte     { return decodeArtifact(proofPaymasterHex12714) }
func HelperProof12714() []byte      { return decodeArtifact(proofHelperHex12714) }
func IsProof12714(code []byte) bool { return bytes.Equal(code, RuntimeProof12714()) }
