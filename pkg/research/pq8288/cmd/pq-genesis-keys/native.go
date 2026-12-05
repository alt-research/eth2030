//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	leanpq "leanvm.org/go"
)

func generate(o options) error {
	if err := os.Mkdir(o.output, 0700); err != nil {
		return err
	}
	var root [64]byte
	var passwordBytes [32]byte
	defer clear(root[:])
	defer clear(passwordBytes[:])
	if _, err := rand.Read(root[:]); err != nil {
		return err
	}
	if _, err := rand.Read(passwordBytes[:]); err != nil {
		return err
	}
	password := hex.EncodeToString(passwordBytes[:])
	var definitions [2][]map[string]any
	for pair := range definitions {
		if err := os.Mkdir(filepath.Join(o.output, fmt.Sprintf("vc-%d", pair+1)), 0700); err != nil {
			return err
		}
	}
	passwordPath := filepath.Join(o.output, "password.txt")
	if err := writeNew(passwordPath, []byte(password)); err != nil {
		return err
	}
	var validators []map[string]any
	var vrfState []byte
	for index := 0; index < o.count; index++ {
		account, err := accountSeed(root[:], o.chainID, uint32(index))
		if err != nil {
			return err
		}
		err = func() error {
			defer clear(account[:])
			xmssSeed, vrfSeed := expand(account, "leanXMSS key"), expand(account, "VRF key")
			defer clear(xmssSeed[:])
			defer clear(vrfSeed[:])
			xmss, err := leanpq.XmssSecretKeyFromSeed(xmssSeed)
			if err != nil {
				return err
			}
			defer xmss.Close()
			public, err := xmss.PublicKey()
			if err != nil {
				return err
			}
			// Genuine SDK range tree: outside [0,2^20), SDK surrogate commitments
			// cannot be opened. This matches Lighthouse's supported VRF horizon.
			vrf, err := leanpq.VrfKeyFromSeed(vrfSeed, 0, 1<<20)
			if err != nil {
				return err
			}
			defer vrf.Close()
			vrfRoot, err := vrf.Root()
			if err != nil {
				return err
			}
			proof, err := vrf.Proof(0)
			if err != nil {
				return err
			}
			if err := leanpq.VrfVerify(vrfRoot, 0, proof); err != nil {
				return err
			}
			for slot := uint32(1); slot < 3; slot++ {
				p, err := vrf.Proof(slot)
				if err != nil {
					return err
				}
				if err := leanpq.VrfVerify(vrfRoot, uint64(slot), p); err != nil {
					return err
				}
			}
			path := fmt.Sprintf("m/5326/3600/%d/0/%d", o.chainID, index)
			keystore, err := encryptAccount(account, public, password, path)
			if err != nil {
				return err
			}
			pubkey := "0x" + hex.EncodeToString(public[:])
			pair := index / (o.count / 2)
			keyPath := filepath.Join(o.output, fmt.Sprintf("vc-%d", pair+1), fmt.Sprintf("keystore-%d.json", index))
			if err := writeNew(keyPath, keystore); err != nil {
				return err
			}
			definitions[pair] = append(definitions[pair], map[string]any{"enabled": true, "xmss_public_key": pubkey, "voting_keystore_path": keyPath, "voting_keystore_password_path": passwordPath})
			vrfState = append(vrfState, vrfRoot[:]...)
			vrfState = append(vrfState, 0, 0, 0, 0)
			vrfState = append(vrfState, proof[32:]...)
			credentials := make([]byte, 32)
			credentials[0] = 1
			credentials[31] = 0xee
			validators = append(validators, map[string]any{"pubkey": pubkey, "vrf_root": "0x" + hex.EncodeToString(vrfRoot[:]), "withdrawal_credentials": "0x" + hex.EncodeToString(credentials), "balance": uint64(32000000000)})
			return nil
		}()
		if err != nil {
			return fmt.Errorf("validator %d: %w", index, err)
		}
	}
	for pair, defs := range definitions {
		encoded, err := json.MarshalIndent(defs, "", "  ")
		if err != nil {
			return err
		}
		if err := writeNew(filepath.Join(o.output, fmt.Sprintf("vc-%d", pair+1), "pq_validator_definitions.yml"), encoded); err != nil {
			return err
		}
	}
	if err := writeNew(filepath.Join(o.output, "validators.vrf"), vrfState); err != nil {
		return err
	}
	manifest := map[string]any{"chain_id": o.chainID, "never_signed": true, "vrf_slots_start": 0, "vrf_slots_end": 1 << 20, "sdk": "leanvm.org/go@v0.19.2", "validators": validators}
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return writeNew(filepath.Join(o.output, "public.json"), encoded)
}
