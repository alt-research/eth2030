package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func fixtureState(profile string) (*config.ChainConfig, *state.MemoryStateDB, *types.Header) {
	zero := uint64(0)
	cfg := *config.TestConfig
	cfg.ChainID = big.NewInt(chainID)
	cfg.AmsterdamTime = &zero
	cfg.GlamsterdanTime = &zero
	cfg.HogotaTime = &zero
	cfg.EIP8250Time = nil
	cfg.EIP7906Time = nil
	cfg.EIP8151Time = nil
	cfg.EIP8298Time = nil
	cfg.EIP8504Time = nil
	if profile == "extensions" {
		cfg.EIP7906Time = &zero
		cfg.EIP8151Time = &zero
		cfg.EIP8298Time = &zero
	}
	if profile == "keyed" {
		cfg.EIP8250Time = &zero
	}
	db := state.NewMemoryStateDB()
	for _, key := range []uint64{1, 2} {
		db.AddBalance(address(key), new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil))
	}
	for a, c := range contracts(profile) {
		db.SetNonce(a, 1)
		db.SetCode(a, c)
	}
	db.SetState(reverter, types.Hash{}, types.Hash{31: 7})
	if profile == "local-v1" || profile == "pr12041" {
		db.AddBalance(paymaster, new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil))
		db.SetState(paymaster, types.Hash{}, types.BytesToHash(address(2).Bytes()))
	}
	if profile == "keyed" {
		db.SetNonce(types.NonceManager8250, 1)
		db.SetCode(types.NonceManager8250, types.NonceManagerCode8250)
	}
	slot := uint64(100)
	h := &types.Header{Number: big.NewInt(1), Time: 100, SlotNumber: &slot, GasLimit: 100000000, BaseFee: big.NewInt(1000000000)}
	return &cfg, db, h
}

func TestFeatureStimuliExecuteSelectedRules(t *testing.T) {
	for _, profile := range []string{"base", "extensions", "keyed", "local-v1", "pr12041"} {
		for _, name := range []string{"store", "sponsored-store", "paid-revert", "atomic-revert", "expiry", "assert-events", "assert-revert", "adopt", "recover", "keyed-store", "single-use"} {
			t.Run(profile+"/"+name, func(t *testing.T) {
				cfg, db, h := fixtureState(profile)
				tx, err := fixture(options{name: name, profile: profile, expiry: 200, value: 42})
				if err != nil {
					t.Fatal(err)
				}
				raw, err := tx.EncodeRLP()
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := types.DecodeTxRLP(raw)
				if err != nil {
					t.Fatal(err)
				}
				db.SetTxContext(decoded.Hash(), 0)
				receipt, _, err := execution.ApplyTransaction(cfg, db, h, decoded, new(gaspool.GasPool).AddGas(h.GasLimit))
				if (name == "keyed-store" || name == "single-use") && profile != "keyed" {
					if err == nil {
						t.Fatal("inactive keyed envelope accepted")
					}
					return
				}
				if (name == "assert-events" || name == "assert-revert") && profile != "extensions" {
					if err == nil {
						t.Fatal("inactive ASSERT accepted")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				frames := receipt.FrameResults8141
				if len(frames) == 0 {
					t.Fatal("empty receipt")
				}
				want := uint64(42)
				if name == "paid-revert" || name == "atomic-revert" || name == "assert-revert" || name == "adopt" || name == "recover" {
					want = 0
				}
				if got := new(big.Int).SetBytes(db.GetState(store, types.Hash{}).Bytes()).Uint64(); got != want {
					t.Fatalf("application slot %d want %d, frames %+v", got, want, frames)
				}
				if (name == "paid-revert" || name == "atomic-revert") && db.GetState(reverter, types.Hash{}) != (types.Hash{31: 7}) {
					t.Fatal("reverting contract's own storage did not roll back")
				}
				if name == "adopt" && profile == "extensions" && (frames[len(frames)-1].Status != 1 || db.GetState(adopter, types.Hash{}) != (types.Hash{31: 42})) {
					t.Fatal("same-transaction adopted-code visibility or loaded-code continuity failed", frames)
				}
				if name == "paid-revert" && frames[len(frames)-1].Status != 0 {
					t.Fatal("missing paid failure")
				}
				if name == "atomic-revert" && (frames[1].Status != 1 || frames[1].GasUsed.State != 0 || frames[2].Status != 0 || frames[3].Status != 2 || len(receipt.Logs) != 0) {
					t.Fatal("atomic batch not unrolled", frames)
				}
				if name == "assert-revert" && (frames[1].Status != 1 || frames[1].GasUsed.State != 0 || frames[2].Status != 0 || frames[3].Status != 2 || len(receipt.Logs) != 0) {
					t.Fatal("ASSERT body not unrolled", frames)
				}
				if name == "assert-events" && frames[len(frames)-1].Status != 1 {
					t.Fatal("trace/event assertion failed", frames)
				}
				if name == "adopt" && profile == "extensions" && !bytes.Equal(db.GetCode(adopter), contracts(profile)[source]) {
					t.Fatal("code not adopted")
				}
				if name == "adopt" && profile != "extensions" && frames[len(frames)-1].Status != 0 {
					t.Fatal("inactive SETCODEFROM succeeded")
				}
				if name == "recover" {
					v := db.GetState(recoverer, types.Hash{})
					expected := types.BytesToHash(address(3).Bytes())
					if profile == "extensions" {
						expected = types.Hash{}
					}
					if v != expected {
						t.Fatal("wrong coded-account recovery", v, expected)
					}
				}
				payer := address(1)
				if name == "sponsored-store" || name == "paid-revert" {
					payer = address(2)
					if profile == "local-v1" || profile == "pr12041" {
						payer = paymaster
					}
				}
				if receipt.Payer != payer || receipt.GasUsed == 0 {
					t.Fatal("settlement missing", receipt.Payer)
				}
				if profile == "keyed" && (name == "keyed-store" || name == "single-use") {
					want := uint64(1)
					if name == "single-use" {
						want = math.MaxUint64
					}
					keys := []int64{7, 8}
					if name == "single-use" {
						keys = []int64{17, 18}
					}
					for _, key := range keys {
						got := db.GetState(types.NonceManager8250, types.NonceSlot8250(address(1), big.NewInt(key)))
						if new(big.Int).SetBytes(got.Bytes()).Uint64() != want {
							t.Fatal("nonce domain not consumed")
						}
					}
					if db.GetNonce(address(1)) != 0 {
						t.Fatal("keyed tx changed account nonce")
					}
				}
			})
		}
	}
}

func TestFeatureStimuliRejectInvalidEnvelopes(t *testing.T) {
	for _, profile := range []string{"base", "extensions", "keyed"} {
		for _, name := range []string{"bad-signature", "wrong-chain", "insufficient-fee", "no-payment", "expired"} {
			t.Run(profile+"/"+name, func(t *testing.T) {
				cfg, db, h := fixtureState(profile)
				tx, err := fixture(options{name: name, profile: profile, expiry: 1, value: 42})
				if err != nil {
					t.Fatal(err)
				}
				before := db.GetRoot()
				if _, _, err = execution.ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
					t.Fatal("invalid stimulus executed")
				}
				if db.GetRoot() != before {
					t.Fatal("invalid stimulus changed state")
				}
			})
		}
	}
}

func TestRecentRootStimulusPublishesThenValidatesActualContractStorage(t *testing.T) {
	for _, profile := range []string{"base", "keyed"} {
		t.Run(profile, func(t *testing.T) {
			cfg, db, h := fixtureState(profile)
			publish, err := fixture(options{name: "publish-root", profile: profile})
			if err != nil {
				t.Fatal(err)
			}
			db.SetTxContext(publish.Hash(), 0)
			r, _, err := execution.ApplyTransaction(cfg, db, h, publish, new(gaspool.GasPool).AddGas(h.GasLimit))
			if err != nil || r.FrameResults8141[1].Status != 1 {
				t.Fatal("root publication", r, err)
			}
			reference := types.RecentRootReference{Source: types.RecentRootSource(address(1), types.Hash{}), Slot: 100, Root: types.Hash{31: 42}}
			if db.GetState(types.RecentRootAddress, reference.StorageKey()) != reference.EntryHash() {
				t.Fatal("actual deployed contract did not publish the expected entry")
			}
			slot := uint64(101)
			h.SlotNumber = &slot
			h.Time = 103
			for _, name := range []string{"wrong-root", "recent-root"} {
				tx, err := fixture(options{name: name, profile: profile, nonce: 1, value: 42, rootSlot: 100})
				if err != nil {
					t.Fatal(err)
				}
				db.SetTxContext(tx.Hash(), 0)
				r, _, err = execution.ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
				if name == "wrong-root" {
					if err == nil {
						t.Fatal("false root accepted")
					}
					continue
				}
				if err != nil || len(r.FrameResults8141) != 3 || r.FrameResults8141[0].Status != 1 || db.GetState(store, types.Hash{}) != (types.Hash{31: 42}) {
					t.Fatal("published root not verified", r, err)
				}
			}
		})
	}
}

func TestCanonicalSubmissionSeparatesBlobSidecars(t *testing.T) {
	for _, blob := range []bool{false, true} {
		tx, err := fixture(options{name: "store", profile: "base", value: 42})
		if err != nil {
			t.Fatal(err)
		}
		if blob {
			commitment := make([]byte, 48)
			h := sha256.Sum256(commitment)
			h[0] = 1
			tx.Inner().(*types.FrameTx8141).BlobVersionedHashes = []types.Hash{types.Hash(h)}
			proofs := make([][]byte, types.FrameCellsPerBlob)
			for i := range proofs {
				proofs[i] = make([]byte, 48)
			}
			tx.SetBlobSidecar(&types.BlobSidecarData{Blobs: [][]byte{make([]byte, types.FrameBytesPerBlob)}, Commitments: [][]byte{commitment}, Proofs: proofs})
		}
		raw, err := types.EncodePooledTransaction(tx)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(map[string]string{"raw": "0x" + hex.EncodeToString(raw)})
		result, err := canonicalSubmission(data)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := tx.EncodeRLP()
		if result["raw"] != "0x"+hex.EncodeToString(want) || result["transaction"] != tx.Hash().Hex() {
			t.Fatal("canonical bytes/hash changed")
		}
		if blob == bytes.Equal(want, raw) {
			t.Fatal("sidecar/canonical distinction lost")
		}
	}
	for _, data := range []string{`{}`, `{"raw":"0xzz"}`, `{"raw":"0x06c0"}`, `invalid`} {
		if _, err := canonicalSubmission([]byte(data)); err == nil {
			t.Fatal("invalid pooled input accepted", data)
		}
	}
}
