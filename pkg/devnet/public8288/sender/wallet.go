package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/eth2030/eth2030/core/types"
	"golang.org/x/crypto/scrypt"
	"golang.org/x/sys/unix"
)

//go:embed sign.py
var helper string

type wallet struct {
	Address types.Address
	Seed    []byte
	Public  []byte
}

type submission struct {
	IDs    []types.Hash
	Nonces []uint64
	Wire   []byte
}

type state struct {
	Wallets  []wallet
	Manifest string
	Pending  *submission
	// Prepared locally only. This is never a broadcast or a reason to advance Next.
	Staged      *submission `json:",omitempty"`
	LastAttempt int64       `json:",omitempty"`
	Next        []uint64
}

func hexData(b []byte) string { return "0x" + hex.EncodeToString(b) }

func data(s string, n int) ([]byte, error) {
	if len(s) != 2+2*n || !strings.HasPrefix(s, "0x") || strings.ToLower(s) != s {
		return nil, errors.New("expected fixed-length lowercase 0x data")
	}
	b, err := hex.DecodeString(s[2:])
	if err != nil || bytes.Equal(b, make([]byte, n)) {
		return nil, errors.New("invalid or zero data")
	}
	return b, nil
}

// Sign only the canonical transaction hash. Native handles exist for one invocation.
func native(ctx context.Context, pkg string, wallets []wallet, txs []*types.Transaction) ([][]byte, error) {
	mode, width := "derive", 36
	if txs != nil {
		mode, width = "sign", 36+5646
	}
	if len(wallets) == 0 || len(wallets) > 16 || txs != nil && len(txs) != len(wallets) {
		return nil, errors.New("invalid signer batch")
	}
	var input bytes.Buffer
	for i, w := range wallets {
		if len(w.Seed) != 32 {
			return nil, errors.New("invalid seed length")
		}
		input.Write(w.Seed)
		if txs != nil {
			hash := txs[i].SigningHash()
			input.Write(hash[:])
		}
	}
	defer clear(input.Bytes())
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "-IB", "-c", helper, pkg, mode)
	cmd.Stdin = &input
	out, err := cmd.Output()
	if err != nil || len(out) != width*len(wallets) {
		return nil, fmt.Errorf("native %s failed (check python3 and pinned n.nupkg): %v", mode, err)
	}
	sigs := make([][]byte, len(wallets))
	for i := range wallets {
		row := out[i*width:][:width]
		if txs == nil {
			wallets[i].Public = bytes.Clone(row[:36])
		} else if !bytes.Equal(row[:36], wallets[i].Public) {
			return nil, errors.New("signer key mismatch")
		}
		sigs[i] = row[36:]
	}
	return sigs, nil
}

func secret(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 4<<20 {
		return nil, fmt.Errorf("expected a private regular file (0600): %s", path)
	}
	return os.ReadFile(path)
}

func provision(ctx context.Context, pkg, importPath string, count int, wei string) (*state, []byte, error) {
	amount, ok := new(big.Int).SetString(wei, 10)
	if !ok || amount.Sign() < 1 || amount.BitLen() > 256 || amount.String() != wei {
		return nil, nil, errors.New("invalid funding amount in decimal wei")
	}
	var ws []wallet
	if importPath != "" {
		buf, err := secret(importPath)
		if err != nil {
			return nil, nil, err
		}
		defer clear(buf)
		var rows []struct{ Address, Seed string }
		if json.Unmarshal(buf, &rows) != nil {
			return nil, nil, errors.New("expected a JSON array of address and seed pairs")
		}
		for _, row := range rows {
			a, err := data(row.Address, 20)
			if err != nil {
				return nil, nil, errors.New("invalid import address")
			}
			seed, err := data(row.Seed, 32)
			if err != nil {
				return nil, nil, errors.New("invalid import seed")
			}
			ws = append(ws, wallet{Address: types.BytesToAddress(a), Seed: seed})
		}
	} else {
		if count < 1 || count > 16 {
			return nil, nil, errors.New("expected 1..16 wallets")
		}
		ws = make([]wallet, count)
		for i := range ws {
			ws[i].Seed = make([]byte, 32)
			rand.Read(ws[i].Seed)
			rand.Read(ws[i].Address[:])
		}
	}
	if _, err := native(ctx, pkg, ws, nil); err != nil {
		return nil, nil, err
	}
	// Every row starts with the same verifier and lengths. This is the P0 union order.
	slices.SortFunc(ws, func(a, b wallet) int { return bytes.Compare(a.Public, b.Public) })
	funding := map[string]map[string]string{}
	for i, w := range ws {
		addr := hexData(w.Address[:])
		n := new(big.Int).SetBytes(w.Address[:])
		if n.BitLen() <= 64 && (n.Uint64() <= 0xffff || n.Uint64() >= 0x82880002 && n.Uint64() < 0x82880012 || n.Uint64() >= 0xa0000000 && n.Uint64() < 0xa0008000) || addr >= "0xfffffffffffffffffffffffffffffffffffffffe" {
			return nil, nil, errors.New("reserved operator address")
		}
		if funding[addr] != nil || i > 0 && bytes.Equal(w.Public, ws[i-1].Public) {
			return nil, nil, errors.New("repeated address or public key")
		}
		funding[addr] = map[string]string{"balance": wei, "public_key": hexData(w.Public)}
	}
	raw, err := json.MarshalIndent(funding, "", "  ")
	return &state{Wallets: ws}, raw, err
}

const magic = "public8288-sender-v1\n"

type vault struct {
	dir  string
	salt []byte
	aead cipher.AEAD
	lock *os.File
}

func openVault(dir, passfile string, create bool) (*vault, *state, error) {
	password, err := secret(passfile)
	if err != nil {
		return nil, nil, err
	}
	defer clear(password)
	password = bytes.TrimRight(password, "\r\n")
	if len(password) < 16 {
		return nil, nil, errors.New("use at least 16 bytes of random password material")
	}
	if create {
		if err = os.Mkdir(dir, 0700); err != nil {
			return nil, nil, err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, nil, errors.New("expected private wallet directory (0700)")
	}
	lock, err := os.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	ok := false
	defer func() {
		if !ok {
			lock.Close()
		}
	}()
	if err = unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return nil, nil, fmt.Errorf("exclusive wallet lock: %w", err)
	}
	salt := make([]byte, 16)
	var payload []byte
	if create {
		rand.Read(salt)
	} else {
		raw, err := secret(filepath.Join(dir, "wallet.enc"))
		if err != nil {
			return nil, nil, err
		}
		if len(raw) < len(magic)+16+12+16 || string(raw[:len(magic)]) != magic {
			return nil, nil, errors.New("invalid wallet header")
		}
		copy(salt, raw[len(magic):])
		payload = raw[len(magic)+16:]
	}
	key, err := scrypt.Key(password, salt, 1<<16, 8, 1, 32)
	if err != nil {
		return nil, nil, err
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, nil, err
	}
	v := &vault{dir, salt, aead, lock}
	st := new(state)
	if !create {
		plain, err := aead.Open(nil, nil, payload, []byte(magic))
		if err != nil {
			return nil, nil, errors.New("wallet authentication failed")
		}
		defer clear(plain)
		if json.Unmarshal(plain, st) != nil || len(st.Wallets) < 1 || len(st.Wallets) > 16 {
			return nil, nil, errors.New("invalid wallet contents")
		}
	}
	ok = true
	return v, st, nil
}

// The lock is on the directory, so replacing wallet.enc cannot release it.
func (v *vault) save(st *state) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	defer clear(raw)
	encrypted := v.aead.Seal(append([]byte(magic), v.salt...), nil, raw, []byte(magic))
	f, err := os.CreateTemp(v.dir, ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(encrypted); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), filepath.Join(v.dir, "wallet.enc")); err != nil {
		return err
	}
	return v.lock.Sync()
}
