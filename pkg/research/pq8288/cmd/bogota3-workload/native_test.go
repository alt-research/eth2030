//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/node"
)

func TestBogota3ActualSDKAllSchemesAndStatefulComposition(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "bootstrap")
	if err := generate(out, 7); err != nil {
		t.Fatal(err)
	}
	if err := generate(out, 7); err == nil {
		t.Fatal("overwrote existing workload")
	}
	cfg := node.DefaultConfig()
	cfg.DataDir = filepath.Join(root, "node")
	cfg.MaxPeers = 0
	cfg.GenesisPath = filepath.Join(out, "el-genesis.json")
	n, err := node.New(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer n.Stop()
	var rows []stimulus
	b, err := os.ReadFile(filepath.Join(out, "transactions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		GenesisHash types.Hash    `json:"genesis_hash"`
		App         types.Address `json:"app"`
	}
	b, err = os.ReadFile(filepath.Join(out, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	bc := n.Blockchain()
	if !bc.Config().IsBogotaDevnet3(0) {
		t.Fatal("native genesis did not select Frames-only profile")
	}
	if bc.CurrentBlock().Hash() != manifest.GenesisHash {
		t.Fatal("actual genesis hash differs")
	}
	db := bc.State().Dup()
	passed, rejected := 0, 0
	for _, row := range rows {
		t.Run(row.Name, func(t *testing.T) {
			wire, err := hex.DecodeString(row.Raw[2:])
			if err != nil {
				t.Fatal(err)
			}
			tx, err := types.DecodeBlockTransaction(wire)
			if err != nil {
				t.Fatal(err)
			}
			header := bc.CurrentBlock().Header()
			header.Number = big.NewInt(int64(passed + 1))
			header.Time = uint64(passed + 1)
			slot := uint64(passed + 1)
			header.SlotNumber = &slot
			bc.Config().BindProofTransaction(tx, header.Time)
			if tx.Hash() != row.ID {
				t.Fatal("advertised official identity differs")
			}
			before := db.GetRoot()
			_, prefixErr := execution.ValidateFrame8141Dependencies(bc.Config(), db, header, tx, nil, false)
			if db.GetRoot() != before {
				t.Fatal("prefix mutated canonical state")
			}
			if !row.Accepted {
				if prefixErr == nil {
					t.Fatal("invalid stimulus admitted")
				}
				copyState := db.Dup()
				copyState.SetTxContext(tx.Hash(), 0)
				root := copyState.GetRoot()
				gp := new(gaspool.GasPool).AddGas(header.GasLimit)
				if row.Name == "six-field-envelope" {
					standalone := *bc.Config()
					standalone.BogotaDevnet3 = ""
					standalone.EIP8250Time = nil
					if err := standalone.Validate(); err != nil {
						t.Fatal(err)
					}
					control := copyState.Dup()
					if _, _, err := execution.ApplyTransaction(&standalone, control, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit)); err != nil {
						t.Fatal("six-field control is invalid before nonce replacement", err)
					}
				}
				_, _, err := execution.ApplyTransaction(bc.Config(), copyState, header, tx, gp)
				if row.Name == "proof-budget" {
					if err != nil {
						t.Fatal("public work budget incorrectly became consensus rejection", err)
					}
				} else if err == nil || copyState.GetRoot() != root || gp.Gas() != header.GasLimit {
					t.Fatal("invalid block transaction did not reject atomically", err)
				}
				rejected++
				return
			}
			if prefixErr != nil {
				t.Fatal(prefixErr)
			}
			db.SetTxContext(tx.Hash(), 0)
			receipt, _, err := execution.ApplyTransaction(bc.Config(), db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit))
			if err != nil {
				t.Fatal(err)
			}
			if receipt.TxHash != row.ID || db.GetState(manifest.App, types.Hash{}) != types.BytesToHash(new(big.Int).SetUint64(row.AppValue).Bytes()) {
				t.Fatal("receipt/application state differs", receipt)
			}
			for i, frame := range tx.Inner().(*types.FrameTx8141).Frames {
				if frame.Mode != types.ModeAssertClaims7906 {
					continue
				}
				if receipt.FrameResults8141[i].Status != row.AssertionStatus {
					t.Fatal("first assertion status differs")
				}
				if row.AssertionStatus == 0 && receipt.FrameResults8141[len(receipt.FrameResults8141)-1].Status != types.FrameStatusSkipped {
					t.Fatal("remaining assertion not skipped after failure")
				}
				break
			}
			if _, _, err := execution.ApplyTransaction(bc.Config(), db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit)); err == nil {
				t.Fatal("replay accepted")
			}
			if requests, err := execution.ProcessRequests(bc.Config(), db, header, receipt); err != nil || len(requests) != 0 {
				t.Fatal("actual request system-call processing failed", err)
			}
			passed++
		})
	}
	if passed != 11 || rejected != 8 {
		t.Fatal("incomplete workload", passed, rejected)
	}
}
