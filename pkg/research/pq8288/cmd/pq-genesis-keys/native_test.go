//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	leanpq "leanvm.org/go"
)

func TestFreshSDKKeysEncryptedIdentityAndRealVRFArtifact(t *testing.T) {
	out := filepath.Join(t.TempDir(), "fresh")
	if err := generate(options{output: out, count: 2, chainID: 1337}); err != nil {
		t.Fatal(err)
	}
	password, err := os.ReadFile(filepath.Join(out, "password.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		NeverSigned bool `json:"never_signed"`
		Validators  []struct {
			Pubkey  string
			VRFRoot string `json:"vrf_root"`
		}
	}
	publicJSON, err := os.ReadFile(filepath.Join(out, "public.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(publicJSON, &manifest); err != nil {
		t.Fatal(err)
	}
	if !manifest.NeverSigned || len(manifest.Validators) != 2 {
		t.Fatal("fresh output manifest")
	}
	artifact, err := os.ReadFile(filepath.Join(out, "validators.vrf"))
	if err != nil || len(artifact) != 2*1028 {
		t.Fatal("VRF artifact length", err)
	}
	for index, path := range []string{"vc-1/keystore-0.json", "vc-2/keystore-1.json"} {
		encoded, err := os.ReadFile(filepath.Join(out, path))
		if err != nil {
			t.Fatal(err)
		}
		account, public := decryptGenerated(t, encoded, string(password))
		seed := expand(account, "leanXMSS key")
		key, err := leanpq.XmssSecretKeyFromSeed(seed)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := key.PublicKey()
		key.Close()
		if err != nil || actual != public || "0x"+hex.EncodeToString(public[:]) != manifest.Validators[index].Pubkey {
			t.Fatal("encrypted seed did not generate registered key", err)
		}
		vrf, err := leanpq.VrfKeyFromSeed(expand(account, "VRF key"), 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		root, err := vrf.Root()
		if err != nil {
			t.Fatal(err)
		}
		proof, err := vrf.Proof(0)
		vrf.Close()
		if err != nil {
			t.Fatal(err)
		}
		record := artifact[index*1028 : (index+1)*1028]
		if !bytes.Equal(root[:], record[:32]) || !bytes.Equal(record[32:36], []byte{0, 0, 0, 0}) || !bytes.Equal(proof[32:], record[36:]) {
			t.Fatal("VRF identity/branch differs from independently restored seed")
		}
		if err := leanpq.VrfVerify(root, 0, proof); err != nil {
			t.Fatal(err)
		}
	}
	if err := generate(options{output: out, count: 2, chainID: 1337}); err == nil {
		t.Fatal("used output directory accepted")
	}
}
