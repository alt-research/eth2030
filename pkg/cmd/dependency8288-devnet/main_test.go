package main

import (
	"bytes"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/framewallet"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func publicFixture() publicInput {
	in := publicInput{Profile: consensusProfile, SDK: dependency8288.LeanVMRevision, ChainID: 8288, Wallets: []publicWallet{{Address: types.Address{0: 0x55, 19: 1}, PublicKey: types.Hash{0: 0x73, 31: 1}, Kind: "dependency"}, {Address: types.Address{0: 0x55, 19: 2}, PublicKey: types.Hash{0: 0x73, 31: 2}, Kind: "proof"}}}
	for i := byte(1); i <= 16; i++ {
		in.Validators = append(in.Validators, publicValidator{PublicKey: types.Hash{31: i}, VRFRoot: types.Hash{0: 0x20, 31: i}, WithdrawalCredentials: types.Hash{0: 1, 31: i}, Balance: 32_000_000_000})
	}
	return in
}
func TestNativeGenesisUsesActualELAllocationAndExplicitProfiles(t *testing.T) {
	in := publicFixture()
	g, err := buildGenesis(in)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Config.IsNativePQInclusionLists(0) || !g.Config.IsNativePQRequests(0) || !g.Config.IsEIP8141ReservedNonceKeys(0) || !g.Config.IsEIP8250(0) || !g.Config.IsEIP7906(0) || g.Config.PQ8288 != nil || g.Config.BogotaDevnet3 != "" {
		t.Fatal("wrong independent genesis rules")
	}
	if !bytes.Equal(g.Alloc[in.Wallets[0].Address].Code, framewallet.DependencyRuntime8288()) || !bytes.Equal(g.Alloc[in.Wallets[1].Address].Code, framewallet.Runtime()) {
		t.Fatal("wallet authentication replaced")
	}
	if g.Alloc[in.Wallets[0].Address].Nonce != 1 || g.Alloc[in.Wallets[0].Address].Storage[types.Hash{}] != in.Wallets[0].PublicKey {
		t.Fatal("wallet nonce/key binding")
	}
	block := g.SetupGenesisBlock(state.NewMemoryStateDB())
	proof, available := block.DependencyProof8288()
	if block.Header().Root != config.ComputeGenesisStateRoot(g.Alloc) || !available || len(proof) != 0 {
		t.Fatal("actual native genesis/root")
	}
	directory := t.TempDir()
	input := filepath.Join(directory, "public.json")
	if err := save(input, in); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(directory, "bootstrap")
	if err := generateGenesis(input, out, 123456789); err != nil {
		t.Fatal(err)
	}
	var actual map[string]json.RawMessage
	raw, err := os.ReadFile(filepath.Join(out, "cl-input.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &actual); err != nil {
		t.Fatal(err)
	}
	var hash types.Hash
	if err = json.Unmarshal(actual["eth1_block_hash"], &hash); err != nil || hash != block.Hash() {
		t.Fatal("CL anchor differs", err)
	}
	var header struct {
		BlockHash types.Hash `json:"block_hash"`
		StateRoot types.Hash `json:"state_root"`
	}
	if err = json.Unmarshal(actual["execution_payload_header"], &header); err != nil || header.BlockHash != hash || header.StateRoot != block.Header().Root {
		t.Fatal("CL header/root differs", err)
	}
	if err := generateGenesis(input, out, 123456789); err == nil {
		t.Fatal("genesis output overwritten")
	}
}
func TestNativeGenesisRejectsWrongIdentityAndCollisions(t *testing.T) {
	cases := []struct {
		name   string
		change func(*publicInput)
	}{
		{"legacy-profile", func(v *publicInput) { v.Profile = "pq8288-87000095-sighash-v1" }},
		{"wrong-sdk", func(v *publicInput) { v.SDK = "old" }},
		{"zero-chain", func(v *publicInput) { v.ChainID = 0 }},
		{"erc8517-chain-bound", func(v *publicInput) { v.ChainID = 1 << 31 }},
		{"insufficient-validators", func(v *publicInput) { v.Validators = v.Validators[:1] }},
		{"duplicate-validator", func(v *publicInput) { v.Validators[1].PublicKey = v.Validators[0].PublicKey }},
		{"zero-vrf", func(v *publicInput) { v.Validators[0].VRFRoot = types.Hash{} }},
		{"unfunded-validator", func(v *publicInput) { v.Validators[0].Balance = 1 }},
		{"wallet-protocol-collision", func(v *publicInput) { v.Wallets[0].Address = types.DepositContractAddress }},
		{"wallet-precompile-collision", func(v *publicInput) { v.Wallets[0].Address = types.Address{19: 1} }},
		{"wallet-verifier-collision", func(v *publicInput) { v.Wallets[0].Address = config.ProofClaimsVerifiers().LeanSPHINCS }},
		{"duplicate-wallet", func(v *publicInput) { v.Wallets[1].Address = v.Wallets[0].Address }},
		{"zero-wallet-key", func(v *publicInput) { v.Wallets[0].PublicKey = types.Hash{} }},
		{"unknown-wallet-kind", func(v *publicInput) { v.Wallets[0].Kind = "permissionless" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := publicFixture()
			c.change(&in)
			if _, err := buildGenesis(in); err == nil {
				t.Fatal("invalid native genesis accepted")
			}
		})
	}
}
func TestNativeOfflineTransactionUsesLatestLayoutAndHash(t *testing.T) {
	cfg := nativeConfig(8288)
	key := types.Hash{0: 0x40, 31: 11}
	sender := types.Address{0: 0x55, 19: 1}
	for _, kind := range []string{"dependency", "proof"} {
		t.Run(kind, func(t *testing.T) {
			in := transactionSpec{Kind: kind, Sender: sender, Nonce: 1}
			assertion := types.Address{0: 0x66, 19: 1}
			in.Assertions = []callSpec{{Mode: types.ModeAssertClaims7906, Target: &assertion, Data: "0x", ExecutionGas: 1000}}
			tx, err := buildTransaction(cfg, in, key)
			if err != nil {
				t.Fatal(err)
			}
			frame := tx.Inner().(*types.FrameTx8141)
			message, err := frame.SigningHash()
			if err != nil {
				t.Fatal(err)
			}
			wire, err := tx.EncodeRLP()
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := types.DecodeProofClaimsAtRevision(wire, types.LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			other, err := decoded.SigningHash()
			if err != nil || other != message {
				t.Fatal("latest seven-field signature hash", err)
			}
			if frame.Frames[0].Flags != 0 {
				t.Fatal("obsolete COMMIT flag returned")
			}
			if !frame.IsAssertionFrame7906(len(frame.Frames)-1) || frame.Frames[len(frame.Frames)-1].Mode != 4 {
				t.Fatal("latest ASSERT mode4 was replaced by old mode3")
			}
			if kind == "dependency" {
				deps, err := frame.DependenciesDraft8288()
				if err != nil || len(deps) != 1 || deps[0].DataHash != message || deps[0].VerificationKeyHash != key {
					t.Fatal("zero-message resolution", err)
				}
			}
			in.Nonce = 2
			changed, err := buildTransaction(cfg, in, key)
			if err != nil {
				t.Fatal(err)
			}
			changedHash, _ := changed.Inner().(*types.FrameTx8141).SigningHash()
			if changedHash == message {
				t.Fatal("nonce not signed")
			}
			in.Nonce = 0
			in.NonceKeys = []string{"0x2a"}
			keyed, err := buildTransaction(cfg, in, key)
			if err != nil {
				t.Fatal(err)
			}
			if !keyed.Inner().(*types.FrameTx8141).HasKeyedNonces() {
				t.Fatal("keyed nonce lost")
			}
		})
	}
}
func TestOfflineTransactionRejectsLegacyAndInvalidFrameShapes(t *testing.T) {
	for _, kind := range []string{"dependency", "proof"} {
		in := transactionSpec{Kind: kind, Sender: types.Address{0: 0x55, 19: 1}, Nonce: 1}
		cfg := nativeConfig(8288)
		cfg.EIP8141ReservedNonceKeysTime = nil
		if _, err := buildTransaction(cfg, in, types.Hash{31: 1}); err == nil {
			t.Fatal("legacy genesis accepted")
		}
		cfg = nativeConfig(8288)
		in.Calls = []callSpec{{Mode: 5, Data: "0x", ExecutionGas: 3000}}
		if _, err := buildTransaction(cfg, in, types.Hash{31: 1}); err == nil {
			t.Fatal("unapproved dependency injected through body")
		}
		in.Calls = nil
		in.NonceKeys = []string{"-1"}
		if _, err := buildTransaction(cfg, in, types.Hash{31: 1}); err == nil {
			t.Fatal("negative nonce key")
		}
	}
	for _, raw := range []string{"-1", "0x", "text", new(big.Int).Lsh(big.NewInt(1), 256).String()} {
		if _, err := unsignedNumber(raw); err == nil {
			t.Fatal("invalid uint256 accepted", raw)
		}
	}
}
func TestProvisioningInputsAreStrictAndOutputIsExclusive(t *testing.T) {
	for _, raw := range []string{`{"unknown":1}`, `{} {}`, `{} garbage`} {
		path := filepath.Join(t.TempDir(), "input")
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		var in publicInput
		if err := readJSON(path, &in); err == nil {
			t.Fatal("invalid JSON accepted")
		}
	}
	path := filepath.Join(t.TempDir(), "output")
	if err := writeNew(path, []byte("original")); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(path, []byte("changed")); err == nil {
		t.Fatal("output overwritten")
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "original" {
		t.Fatal("exclusive write changed output")
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(link, []byte("changed")); err == nil {
		t.Fatal("output symlink followed")
	}
	var output bytes.Buffer
	if err := run(t.Context(), []string{"sign", "--help"}, &output); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"genesis", "--out", path}, &output); err == nil {
		t.Fatal("missing genesis inputs")
	}
}
