//go:build dependency8288_cl

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A separate cross-repository backend: the SDK-only EL job cannot provide a
// current source-built lcli. The paired qualification runs both build tags and
// requires these actual inputs; this test never skips a missing CL executable.
func TestNativeELToCLGenesisHandoff(t *testing.T) {
	lcli, clConfig := os.Getenv("DEPENDENCY8288_LCLI"), os.Getenv("DEPENDENCY8288_CL_CONFIG")
	if lcli == "" || clConfig == "" {
		t.Fatal("actual native lcli and independent CL config mandatory")
	}
	directory := t.TempDir()
	input := filepath.Join(directory, "public.json")
	// Genesis construction uses public material. These synthetic public keys
	// exercise encoding only; signing/finality use fresh keys in the full devnet.
	if err := save(input, publicFixture()); err != nil {
		t.Fatal(err)
	}
	bootstrap := filepath.Join(directory, "bootstrap")
	if err := generateGenesis(input, bootstrap, 123456789); err != nil {
		t.Fatal(err)
	}
	network := filepath.Join(directory, "network")
	if err := os.Mkdir(network, 0700); err != nil {
		t.Fatal(err)
	}
	configBytes, err := os.ReadFile(clConfig)
	if err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string][]byte{"config.yaml": configBytes, "deposit_contract_block.txt": []byte("0\n"), "boot_enr.yaml": []byte("[]\n")} {
		if err := writeNew(filepath.Join(network, name), raw); err != nil {
			t.Fatal(err)
		}
	}
	genesisPath := filepath.Join(network, "genesis.ssz")
	command := exec.CommandContext(t.Context(), lcli, "--spec", "minimal", "--testnet-dir", network, "pq-genesis", "--input", filepath.Join(bootstrap, "cl-input.json"), "--output", genesisPath)
	if raw, err := command.CombinedOutput(); err != nil {
		t.Fatal("actual EL-to-native-CL genesis handoff", err, string(raw))
	}
	stateBytes, err := os.ReadFile(genesisPath)
	if err != nil || len(stateBytes) < 40 || bytes.Equal(stateBytes[8:40], make([]byte, 32)) {
		t.Fatal("actual native genesis missing/nonzero validators root", err)
	}
}
