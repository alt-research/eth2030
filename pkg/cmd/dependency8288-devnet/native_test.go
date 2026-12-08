//go:build dependency8288_native

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/txpool"
)

func TestNativeFreshOfflineWalletToPoolAndActualExecution(t *testing.T) {
	signer, worker := os.Getenv("DEPENDENCY8288_OFFLINE_SIGNER"), os.Getenv("DEPENDENCY8288_WORKER")
	if signer == "" || worker == "" {
		t.Fatal("genuine offline helper and verifier inputs mandatory")
	}
	digest := func(path string) string {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(raw)
		return hex.EncodeToString(hash[:])
	}
	sha := digest(signer)
	directory := t.TempDir()
	wallet := filepath.Join(directory, "wallet")
	var output bytes.Buffer
	if err := run(t.Context(), []string{"keygen", "--signer", signer, "--signer-sha256", sha, "--out", wallet}, &output); err != nil {
		t.Fatal(err)
	}
	if err := createWallet(t.Context(), signer, sha, wallet); err == nil {
		t.Fatal("used wallet directory overwritten")
	}
	var public walletPublic
	if err := readJSON(filepath.Join(wallet, "public.json"), &public); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(wallet, "wallet.seed"))
	if err != nil || info.Mode().Perm() != 0600 || info.Size() != 32 {
		t.Fatal("fresh private seed protection", err)
	}
	if bytes.Contains(output.Bytes(), []byte("seed")) {
		t.Fatal("secret metadata printed")
	}
	in := publicFixture()
	for i := range in.Wallets {
		in.Wallets[i].PublicKey = public.PublicKey
	}
	publicPath := filepath.Join(directory, "public.json")
	if err := save(publicPath, in); err != nil {
		t.Fatal(err)
	}
	bootstrap := filepath.Join(directory, "bootstrap")
	if err := run(t.Context(), []string{"genesis", "--input", publicPath, "--out", bootstrap, "--genesis-time", "123456789"}, &output); err != nil {
		t.Fatal(err)
	}
	g, err := buildGenesis(in)
	if err != nil {
		t.Fatal(err)
	}
	runner, err := dependency8288.NewPersistentRunner(worker, digest(worker), [32]byte(types.HexToHash(dependency8288.VerificationKeyHex)), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	if err := runner.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	for index, w := range in.Wallets {
		for _, keyed := range []bool{false, true} {
			t.Run(w.Kind+map[bool]string{false: "-scalar", true: "-keyed"}[keyed], func(t *testing.T) {
				target := types.Address{0: 0x66, 19: byte(index + 1)}
				spec := transactionSpec{Kind: w.Kind, Sender: w.Address, Nonce: 1, Calls: []callSpec{{Mode: types.ModeSender, Target: &target, Value: "7", Data: "0x", ExecutionGas: 30000, StateGas: 200000}}}
				if keyed {
					spec.Nonce = 0
					spec.NonceKeys = []string{"42"}
				}
				dir := t.TempDir()
				input := filepath.Join(dir, "transaction-input.json")
				out := filepath.Join(dir, "signed.json")
				if err := save(input, spec); err != nil {
					t.Fatal(err)
				}
				args := []string{"sign", "--signer", signer, "--signer-sha256", sha, "--wallet", wallet, "--genesis", filepath.Join(bootstrap, "el-genesis.json"), "--input", input, "--out", out}
				if err := run(t.Context(), args, &output); err != nil {
					t.Fatal(err)
				}
				var signed struct {
					Transaction string
					Wrapper     string
					ID          types.Hash
					Signature   dependency8288.Signature
				}
				raw, err := os.ReadFile(out)
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(raw, &signed); err != nil {
					t.Fatal(err)
				}
				if err := runner.VerifyDirect(t.Context(), signed.Signature.Claim, signed.Signature.Signature); err != nil {
					t.Fatal("fresh genuine signature", err)
				}
				wrong := signed.Signature.Claim
				wrong.Message[0] ^= 1
				if err := runner.VerifyDirect(t.Context(), wrong, signed.Signature.Signature); !errors.Is(err, dependency8288.ErrRejected) {
					t.Fatal("changed transaction authority accepted", err)
				}
				wire, err := hex.DecodeString(signed.Transaction[2:])
				if err != nil {
					t.Fatal(err)
				}
				proof, err := types.DecodeProofClaimsAtRevision(wire, types.LatestProofClaimsRevision)
				if err != nil {
					t.Fatal(err)
				}
				tx := types.NewFrameTransaction12714(proof)
				g.Config.BindProofTransaction(tx, 0)
				if tx.Hash() != signed.ID {
					t.Fatal("signed and decoded identity differ")
				}
				db := state.NewMemoryStateDB()
				g.SetupGenesisBlock(db)
				pool := txpool.New(txpool.DefaultConfig(), db)
				pool.SetForkRules(g.Config, 0)
				pool.SetBaseFee(big.NewInt(1))
				var coverage *dependency8288.Verified
				if w.Kind == "dependency" {
					wrapper, err := hex.DecodeString(signed.Wrapper[2:])
					if err != nil {
						t.Fatal(err)
					}
					v, err := pool.AdmitDependencyWrapper(t.Context(), wrapper, runner)
					if err != nil {
						t.Fatal("actual authenticated public pool", err)
					}
					coverage = v.Coverage()
				} else if err := pool.AddRemote(tx); err != nil {
					t.Fatal("actual PROOF/HASCLAIM pool", err)
				}
				if db.GetNonce(w.Address) != 1 || db.GetBalance(target).Sign() != 0 {
					t.Fatal("public validation consumed live state")
				}
				slot := uint64(1)
				header := &types.Header{Number: big.NewInt(1), Time: 123456800, BaseFee: big.NewInt(1), GasLimit: 30_000_000, SlotNumber: &slot}
				receipt, _, err := execution.ApplyTransactionWithDependency8288(t.Context(), g.Config, nil, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit), nil, nil, coverage, runner)
				if err != nil || receipt == nil || receipt.Status != 1 || db.GetBalance(target).Cmp(big.NewInt(7)) != 0 {
					t.Fatal("real wallet signature/transfer execution", receipt, err)
				}
				if keyed {
					if db.GetNonce(w.Address) != 1 || db.GetState(types.NonceManager8250, types.NonceSlot8250(w.Address, big.NewInt(42))) == (types.Hash{}) {
						t.Fatal("keyed nonce accounting")
					}
				} else if db.GetNonce(w.Address) != 2 {
					t.Fatal("scalar nonce accounting")
				}
				if err := run(t.Context(), args, &output); err == nil {
					t.Fatal("signed public artifact overwritten")
				}
			})
		}
	}
}
