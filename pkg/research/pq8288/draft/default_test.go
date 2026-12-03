package pq8288

import (
	shared "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
	crypto "github.com/ethereum/go-ethereum/crypto"
	"testing"
)

func TestLatestDefaultAuthorizationUsesEmptyDataAndResolvedClaim(t *testing.T) {
	v := shared.Verifiers{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: labVerifier}
	key, err := crypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"valid", "old-index", "scope", "wrong-key", "explicit-message", "entry-gas"} {
		t.Run(name, func(t *testing.T) {
			p := fixture()
			p.Sender = types.Address(crypto.PubkeyToAddress(key.PublicKey))
			p.Frames[0].Target = &v.Secp256k1
			p.Frames[0].Limits.Execution = 3100
			p.Frames[0].Data = make([]byte, 129)
			copy(p.Frames[0].Data[12:32], p.Sender[:])
			switch name {
			case "old-index":
				p.Frames[1].Data = []byte{0}
			case "scope":
				p.Frames[1].Flags = 0
			case "wrong-key":
				p.Frames[0].Data[31] ^= 1
			case "explicit-message":
				p.Frames[0].Data[63] = 1
			case "entry-gas":
				p.Frames[0].Limits.Execution = 3099
			}
			h, err := p.SigningHash()
			if err != nil {
				t.Fatal(err)
			}
			msg := h[:]
			if name == "explicit-message" {
				msg = p.Frames[0].Data[32:64]
			}
			sig, err := crypto.Sign(msg, key)
			if err != nil {
				t.Fatal(err)
			}
			p.Frames[0].Data[64] = sig[64]
			copy(p.Frames[0].Data[65:], sig[:64])
			x := mustNew(t, p, Proof040)
			err = x.DefaultAuthorization(1, v)
			if (err == nil) != (name == "valid") {
				t.Fatal(name, err)
			}
		})
	}
}
