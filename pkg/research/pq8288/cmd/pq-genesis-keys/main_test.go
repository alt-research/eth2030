package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/pbkdf2"
)

func TestERC8517PublishedValidatorDerivation(t *testing.T) {
	seed, err := hex.DecodeString("c55257c360c07c72029aebc1b53c05ed0362ada38ead3e3e9efa3708e53495531f09a6987599d18264c1e1c92f2cf141630c7a3c4ab7c81b2f001698e7463b04")
	if err != nil {
		t.Fatal(err)
	}
	account, err := accountSeed(seed, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(account[:]) != "78897286a417216b2c8fed7023496767bff03e25ce194c3c8123ab1a93feaed1" {
		t.Fatal("ERC-8517 account mismatch")
	}
	xmss, vrf := expand(account, "leanXMSS key"), expand(account, "VRF key")
	if hex.EncodeToString(xmss[:]) != "aa81fb7ad2abaadad451a643181480e0c96b3edbfd71a09aea5fe5032072227e" || hex.EncodeToString(vrf[:]) != "e5048c4e07939596458c5b78ce63143c8ba44d228254ab5d8e8325349d740b42" {
		t.Fatal("ERC-8517 child seed mismatch")
	}
	for _, chain := range []uint64{0, 1 << 31} {
		if _, err := accountSeed(seed, chain, 0); err == nil {
			t.Fatal("invalid chain accepted")
		}
	}
	if _, err := accountSeed(seed, 1, 1<<31); err == nil {
		t.Fatal("invalid account accepted")
	}
	if _, err := accountSeed(seed[:15], 1, 0); err == nil {
		t.Fatal("short root seed accepted")
	}
}

func decryptGenerated(t *testing.T, encoded []byte, password string) ([32]byte, [32]byte) {
	t.Helper()
	var keyStore struct {
		Version              int
		Scheme, Pubkey, Path string
		Crypto               struct {
			KDF struct {
				Function string
				Params   struct {
					DKLen, C  int
					Prf, Salt string
				}
			}
			Cipher struct {
				Function, Message string
				Params            struct{ IV string }
			}
			Checksum struct{ Function, Message string }
		}
	}
	if err := json.Unmarshal(encoded, &keyStore); err != nil {
		t.Fatal(err)
	}
	decode := func(s string) []byte {
		data, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if keyStore.Version != 5 || keyStore.Scheme != "leanxmss" || keyStore.Crypto.KDF.Function != "pbkdf2" || keyStore.Crypto.KDF.Params.DKLen != 64 || keyStore.Crypto.KDF.Params.C != 262144 || keyStore.Crypto.KDF.Params.Prf != "hmac-sha256" || keyStore.Crypto.Cipher.Function != "aes-256-ctr" || keyStore.Crypto.Checksum.Function != "sha256" {
		t.Fatal("incorrect ERC-8519 modules")
	}
	key := pbkdf2.Key([]byte(password), decode(keyStore.Crypto.KDF.Params.Salt), 262144, 64, sha256.New)
	encrypted := decode(keyStore.Crypto.Cipher.Message)
	checksum := sha256.Sum256(append(append([]byte{}, key[32:]...), encrypted...))
	if !bytes.Equal(checksum[:], decode(keyStore.Crypto.Checksum.Message)) {
		t.Fatal("independent password checksum mismatch")
	}
	block, err := aes.NewCipher(key[:32])
	if err != nil {
		t.Fatal(err)
	}
	var account, public [32]byte
	cipher.NewCTR(block, decode(keyStore.Crypto.Cipher.Params.IV)).XORKeyStream(account[:], encrypted)
	copy(public[:], decode(keyStore.Pubkey))
	return account, public
}

func TestERC8519GeneratedCipherAndExclusivePrivateWrites(t *testing.T) {
	account, public := [32]byte{0x81}, [32]byte{0x19}
	encoded, err := encryptAccount(account, public, "0123456789abcdef", "m/5326/3600/1337/0/0")
	if err != nil {
		t.Fatal(err)
	}
	recovered, key := decryptGenerated(t, encoded, "0123456789abcdef")
	if recovered != account || key != public {
		t.Fatal("ERC-8519 round trip")
	}
	if bytes.Contains(encoded, []byte(hex.EncodeToString(account[:]))) {
		t.Fatal("plaintext seed leaked to encrypted output")
	}
	path := filepath.Join(t.TempDir(), "encrypted.json")
	if err := writeNew(path, encoded); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(path, []byte("replaced")); err == nil {
		t.Fatal("existing key overwritten")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatal("key file permissions")
	}
}
