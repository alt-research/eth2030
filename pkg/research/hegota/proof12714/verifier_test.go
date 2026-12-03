package proof12714

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestSecpVerifierBindsKeyMessageAndCanonicalEncoding(t *testing.T) {
	key, e := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	if e != nil {
		t.Fatal(e)
	}
	msg := gethcrypto.Keccak256([]byte("PROOF verifier control"))
	sig, e := gethcrypto.Sign(msg, key)
	if e != nil {
		t.Fatal(e)
	}
	input := make([]byte, 129)
	addr := gethcrypto.PubkeyToAddress(key.PublicKey)
	copy(input[12:], addr[:])
	copy(input[32:], msg)
	input[64] = sig[64]
	copy(input[65:], sig[:64])
	checkVerifierSuccess(t, Secp256k1, input, 3000)
	for _, index := range []int{0, 31, 32, 63, 64, 65, 96, 97, 128} {
		bad := bytes.Clone(input)
		bad[index] ^= 0x80
		checkVerifierFailure(t, Secp256k1, bad, 9000)
	}
	high := bytes.Clone(input)
	s := new(big.Int).SetBytes(high[97:])
	s.Sub(gethcrypto.S256().Params().N, s)
	s.FillBytes(high[97:])
	high[64] ^= 1
	checkVerifierFailure(t, Secp256k1, high, 9000)
	for _, v := range []byte{2, 27, 28, 255} {
		bad := bytes.Clone(input)
		bad[64] = v
		checkVerifierFailure(t, Secp256k1, bad, 9000)
	}
	for n := 0; n < len(input); n++ {
		checkVerifierFailure(t, Secp256k1, input[:n], 9000)
	}
	checkVerifierFailure(t, Secp256k1, append(bytes.Clone(input), 0), 9000)
	checkVerifierFailure(t, Secp256k1, input, 2999)
}

func TestP256VerifierBindsKeyMessageAndLowS(t *testing.T) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	msg := gethcrypto.Keccak256([]byte("P256 PROOF control"))
	r, s, e := ecdsa.Sign(rand.Reader, key, msg)
	if e != nil {
		t.Fatal(e)
	}
	n := elliptic.P256().Params().N
	half := new(big.Int).Rsh(new(big.Int).Set(n), 1)
	if s.Cmp(half) > 0 {
		s.Sub(n, s)
	}
	input := make([]byte, 192)
	r.FillBytes(input[64:96])
	s.FillBytes(input[96:128])
	key.X.FillBytes(input[128:160])
	key.Y.FillBytes(input[160:])
	copy(input[12:32], gethcrypto.Keccak256(input[128:])[12:])
	copy(input[32:64], msg)
	checkVerifierSuccess(t, P256, input, 6900)
	for _, at := range []int{0, 31, 32, 63, 64, 95, 96, 127, 128, 159, 160, 191} {
		bad := bytes.Clone(input)
		bad[at] ^= 0x80
		checkVerifierFailure(t, P256, bad, 12000)
	}
	high := bytes.Clone(input)
	new(big.Int).Sub(n, s).FillBytes(high[96:128])
	checkVerifierFailure(t, P256, high, 12000)
	checkVerifierFailure(t, P256, input[:191], 12000)
	checkVerifierFailure(t, P256, append(bytes.Clone(input), 0), 12000)
	checkVerifierFailure(t, P256, input, 6899)
	for _, at := range []int{64, 96} {
		bad := bytes.Clone(input)
		clear(bad[at : at+32])
		checkVerifierFailure(t, P256, bad, 12000)
		n.FillBytes(bad[at : at+32])
		checkVerifierFailure(t, P256, bad, 12000)
	}
}

func TestLeanSPHINCSIndependentEthLibCases(t *testing.T) {
	raw, e := os.ReadFile("../../../crypto/leansphincs/testdata/ethlib-verify.json")
	if e != nil {
		t.Fatal(e)
	}
	var corpus struct {
		Cases []struct {
			Name      string
			PublicKey string `json:"public_key"`
			Message   string
			Signature string
			Expected  *bool
		}
	}
	if e = json.Unmarshal(raw, &corpus); e != nil {
		t.Fatal(e)
	}
	if len(corpus.Cases) != 26 {
		t.Fatal("incomplete independent corpus")
	}
	for _, v := range corpus.Cases {
		t.Run(v.Name, func(t *testing.T) {
			pk, msg, sig := unhex(t, v.PublicKey), unhex(t, v.Message), unhex(t, v.Signature)
			// Malformed components cannot be normalized into a valid precompile input.
			input := append(append(bytes.Clone(pk), msg...), sig...)
			if v.Expected != nil && *v.Expected {
				checkVerifierSuccess(t, LeanSPHINCS, input, 13200)
				checkVerifierFailure(t, LeanSPHINCS, input, 13199)
			} else {
				checkVerifierFailure(t, LeanSPHINCS, input, 20000)
			}
		})
	}
}

func checkVerifierSuccess(t *testing.T, s Scheme, input []byte, cost uint64) {
	t.Helper()
	out, used, e := VerifyBuiltin(s, input, cost+1000)
	if e != nil || used != cost || len(out) != 32 || out[31] != 1 || !bytes.Equal(out[:31], make([]byte, 31)) {
		t.Fatalf("success result %x gas=%d error=%v", out, used, e)
	}
}
func checkVerifierFailure(t *testing.T, s Scheme, input []byte, gas uint64) {
	t.Helper()
	out, used, e := VerifyBuiltin(s, input, gas)
	if e == nil || used != gas || len(out) != 0 {
		t.Fatalf("failure accepted/undercharged gas=%d error=%v", used, e)
	}
}

func TestExplicitAddressesAndUnsupportedContractVerifier(t *testing.T) {
	v := Verifiers{Secp256k1: types.BytesToAddress([]byte{0x10, 1}), P256: types.BytesToAddress([]byte{0x10, 2}), LeanSPHINCS: types.BytesToAddress([]byte{0x10, 3})}
	if e := v.Validate(); e != nil {
		t.Fatal(e)
	}
	bad := []Verifiers{{}, {Secp256k1: v.Secp256k1, P256: v.Secp256k1, LeanSPHINCS: v.LeanSPHINCS}, {Secp256k1: types.BytesToAddress([]byte{1}), P256: v.P256, LeanSPHINCS: v.LeanSPHINCS}, {Secp256k1: types.BytesToAddress([]byte{1, 0}), P256: v.P256, LeanSPHINCS: v.LeanSPHINCS}, {Secp256k1: types.BytesToAddress([]byte{1, 0, 0}), P256: v.P256, LeanSPHINCS: v.LeanSPHINCS}}
	for _, b := range bad {
		if b.Validate() == nil {
			t.Fatal("invalid local address profile accepted")
		}
	}
	tx := sample()
	target := types.BytesToAddress([]byte{0x20, 0})
	tx.Frames[0].Target = &target
	if _, e := VerifyBuiltins(tx, v); e == nil {
		t.Fatal("unknown contract verifier became success")
	}
	if _, _, e := VerifyBuiltin("unknown", nil, 10000); e == nil {
		t.Fatal("unknown scheme accepted")
	}
}

func TestBuiltinClaimsDoNotGrantAccountAuthorization(t *testing.T) {
	// A valid signature under another account is a valid proof of that claim;
	// the eventual account executor must check trusted verifier, key and message.
	key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	tx := sample()
	tx.Sender = types.BytesToAddress([]byte{9})
	a := gethcrypto.PubkeyToAddress(key.PublicKey)
	copy(tx.Frames[0].Data[:32], make([]byte, 32))
	copy(tx.Frames[0].Data[12:32], a[:])
	tx.Frames[0].Data = append(tx.Frames[0].Data[:64], make([]byte, 65)...)
	h, _ := tx.SigningHash()
	sig, _ := gethcrypto.Sign(h[:], key)
	tx.Frames[0].Data[64] = sig[64]
	copy(tx.Frames[0].Data[65:], sig[:64])
	v := Verifiers{Secp256k1: *tx.Frames[0].Target, P256: types.BytesToAddress([]byte{0x10, 2}), LeanSPHINCS: types.BytesToAddress([]byte{0x10, 3})}
	results, e := VerifyBuiltins(tx, v)
	if e != nil || len(results) != 1 {
		t.Fatal(e)
	}
	claim, _ := tx.Claim(0)
	if bytes.Equal(claim.Key[12:], tx.Sender[:]) {
		t.Fatal("control does not test a foreign key")
	}
	tx.Frames[1].Data = []byte{1}
	if _, e = VerifyBuiltins(tx, v); e == nil {
		t.Fatal("changed signed envelope retained proof validity")
	}
}
