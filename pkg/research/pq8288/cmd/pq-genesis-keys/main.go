// pq-genesis-keys constructs fresh private-devnet ERC-8517/8519 validators.
// It never signs, never writes plaintext seeds and refuses an existing output.
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/pbkdf2"
)

type options struct {
	output  string
	count   int
	chainID uint64
}

func accountSeed(seed []byte, chainID uint64, account uint32) ([32]byte, error) {
	var result [32]byte
	if len(seed) < 16 || len(seed) > 64 || chainID == 0 || chainID >= 1<<31 || account >= 1<<31 {
		return result, errors.New("invalid ERC-8517 seed or path")
	}
	mac := hmac.New(sha512.New, []byte("Ethereum PQ seed"))
	mac.Write(seed)
	node := mac.Sum(nil)
	defer clear(node)
	for _, index := range []uint32{5326, 3600, uint32(chainID), 0, account} {
		var input [37]byte
		copy(input[1:33], node[:32])
		binary.BigEndian.PutUint32(input[33:], index+1<<31)
		mac = hmac.New(sha512.New, node[32:])
		mac.Write(input[:])
		next := mac.Sum(nil)
		clear(node)
		node = next
		clear(input[:])
	}
	copy(result[:], node[:32])
	clear(node)
	return result, nil
}

func expand(account [32]byte, info string) [32]byte {
	mac := hmac.New(sha256.New, account[:])
	mac.Write([]byte(info))
	mac.Write([]byte{1})
	var result [32]byte
	copy(result[:], mac.Sum(nil))
	return result
}

// Passwords produced by this command are random ASCII hex, so ERC-2335's NFKD
// and control-character processing is the identity. No general password API.
func encryptAccount(account [32]byte, public [32]byte, password string, path string) ([]byte, error) {
	var salt [32]byte
	var iv [16]byte
	var uuid [16]byte
	for _, out := range [][]byte{salt[:], iv[:], uuid[:]} {
		if _, err := rand.Read(out); err != nil {
			return nil, err
		}
	}
	uuid[6] = (uuid[6] & 15) | 64
	uuid[8] = (uuid[8] & 63) | 128
	key := pbkdf2.Key([]byte(password), salt[:], 262144, 64, sha256.New)
	defer clear(key)
	block, err := aes.NewCipher(key[:32])
	if err != nil {
		return nil, err
	}
	encrypted := make([]byte, 32)
	cipher.NewCTR(block, iv[:]).XORKeyStream(encrypted, account[:])
	checksum := sha256.Sum256(append(append([]byte{}, key[32:]...), encrypted...))
	crypto := map[string]any{
		"kdf":      map[string]any{"function": "pbkdf2", "params": map[string]any{"dklen": 64, "c": 262144, "prf": "hmac-sha256", "salt": hex.EncodeToString(salt[:])}, "message": ""},
		"cipher":   map[string]any{"function": "aes-256-ctr", "params": map[string]any{"iv": hex.EncodeToString(iv[:])}, "message": hex.EncodeToString(encrypted)},
		"checksum": map[string]any{"function": "sha256", "params": map[string]any{}, "message": hex.EncodeToString(checksum[:])},
	}
	return json.MarshalIndent(map[string]any{"version": 5, "scheme": "leanxmss", "path": path, "pubkey": hex.EncodeToString(public[:]), "uuid": fmt.Sprintf("%x-%x-%x-%x-%x", uuid[:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:]), "crypto": crypto}, "", "  ")
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	return errors.Join(writeErr, syncErr, closeErr)
}

func run(args []string) error {
	flags := flag.NewFlagSet("pq-genesis-keys", flag.ContinueOnError)
	var o options
	flags.StringVar(&o.output, "out", "", "new private directory for encrypted keys/public genesis material")
	flags.IntVar(&o.count, "count", 32, "fresh validators, evenly split across two VCs (2..256)")
	flags.Uint64Var(&o.chainID, "chain-id", 1337, "private deposit chain ID (1..2^31-1)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || o.output == "" || o.count < 2 || o.count > 256 || o.count%2 != 0 || o.chainID == 0 || o.chainID >= 1<<31 {
		return errors.New("require a new output directory, even validator count 2..256 and valid chain ID")
	}
	absolute, err := filepath.Abs(o.output)
	if err != nil {
		return err
	}
	o.output = absolute
	return generate(o)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
