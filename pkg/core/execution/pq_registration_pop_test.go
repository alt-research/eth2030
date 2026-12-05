package execution

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
)

type registrationPoPFixture struct {
	ChainID              string `json:"chain_id"`
	BLSPubkey            string `json:"bls_pubkey"`
	XMSSPubkey           string `json:"xmss_pubkey"`
	Message              string `json:"message"`
	Signature            string `json:"signature"`
	NonzeroLeafSignature string `json:"nonzero_leaf_signature"`
}

func loadRegistrationPoP(t *testing.T) (registrationPoPFixture, func(string) []byte) {
	t.Helper()
	var fixture registrationPoPFixture
	raw, err := os.ReadFile("testdata/eip8483/real-leanxmss-pop.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	decode := func(input string) []byte {
		t.Helper()
		out, err := hex.DecodeString(input)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	return fixture, decode
}
func TestPQRegistrationRealSDKPoPAdmissionAndDequeue(t *testing.T) {
	f, decode := loadRegistrationPoP(t)
	chain, bls, xmss, sig := decode(f.ChainID), decode(f.BLSPubkey), decode(f.XMSSPubkey), decode(f.Signature)
	domain := crypto.Keccak256([]byte("leanXMSS registration proof of possession v1"))
	message := crypto.Keccak256(domain, chain, bls, xmss)
	if !bytes.Equal(message, decode(f.Message)) {
		t.Fatal("SDK signed a different registration context")
	}
	for _, role := range []string{"validator", "builder"} {
		t.Run(role, func(t *testing.T) {
			cfg, db, h := pqRegistrationFixture(t)
			cfg.ChainID = new(big.Int).SetBytes(chain)
			address := cfg.PQRegistration.ValidatorAddress
			pq := bytes.Clone(xmss)
			if role == "builder" {
				address = cfg.PQRegistration.BuilderAddress
			} else {
				pq = append(pq, bytes.Repeat([]byte{0x42}, 32)...)
			}
			input := append(append(bytes.Clone(bls), pq...), sig...)
			sender := types.HexToAddress("0x123456")
			fee := big.NewInt(500000000000000)
			db.AddBalance(sender, new(big.Int).Mul(fee, big.NewInt(4)))
			for _, negative := range []string{"chain", "bls", "xmss", "signature", "nonzero leaf", "short", "long", "underpayment"} {
				t.Run(negative, func(t *testing.T) {
					data := bytes.Clone(input)
					value := new(big.Int).Set(fee)
					switch negative {
					case "chain":
						cfg.ChainID = new(big.Int).Add(new(big.Int).SetBytes(chain), big.NewInt(1))
					case "bls":
						data[0] ^= 1
					case "xmss":
						data[48] ^= 1
					case "signature":
						data[len(data)-1] ^= 1
					case "nonzero leaf":
						copy(data[len(data)-2404:], decode(f.NonzeroLeafSignature))
					case "short":
						data = data[:len(data)-1]
					case "long":
						data = append(data, 0)
					case "underpayment":
						value.Sub(value, big.NewInt(1))
					}
					before := db.GetRoot()
					if _, err := callBuilderContract(t, db, cfg, h, sender, address, data, value); err == nil {
						t.Fatal("invalid proof/context admitted")
					}
					cfg.ChainID = new(big.Int).SetBytes(chain)
					if db.GetRoot() != before {
						t.Fatal("failed PoP changed state")
					}
				})
			}
			if _, err := callBuilderContract(t, db, cfg, h, sender, address, input, fee); err != nil {
				t.Fatalf("real SDK proof rejected: %v", err)
			}
			expected := append(append(sender.Bytes(), bls...), pq...)
			accepted := 0
			for _, log := range db.GetLogs(types.Hash{}) {
				// Other active EIPs can emit value-transfer logs as well.
				if log.Address == address && len(log.Topics) == 0 {
					accepted++
					if !bytes.Equal(log.Data, expected) {
						t.Fatal("anonymous accepted record differs")
					}
				}
			}
			if accepted != 1 {
				t.Fatalf("accepted registration log count: %d", accepted)
			}
			requests, err := ProcessRequests(cfg, db, h)
			kind := byte(5)
			if role == "builder" {
				kind = 6
			}
			if err != nil || len(requests) != 1 || requests[0].Type != kind || !bytes.Equal(requests[0].Data, expected) {
				t.Fatalf("real queue output differs: %v", err)
			}
			if role == "validator" {
				// The normative PoP binds the first 32 bytes, not the VRF root.
				input[80] ^= 1
				if _, err := callBuilderContract(t, db, cfg, h, sender, address, input, big.NewInt(1)); err != nil {
					t.Fatalf("unbound VRF root incorrectly included in PoP: %v", err)
				}
			}
		})
	}
}
