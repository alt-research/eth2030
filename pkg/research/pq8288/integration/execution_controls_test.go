//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
)

var executionSeed = [32]byte{0x65}

func resignExecution(t *testing.T, b *leanvm.Backend, p *types.FrameProof12714, seed [32]byte) leanvm.SignedMessage {
	t.Helper()
	key, err := b.SignFixture(seed, [32]byte{})
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data, key.Claim.Key[:])
	hash, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := b.SignFixture(seed, hash)
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data[64:], signed.Signature)
	return signed
}

func freshExecution(t *testing.T, b *leanvm.Backend) (*types.FrameProof12714, *state.MemoryStateDB, *config.ChainConfig, *types.Header, types.Address) {
	t.Helper()
	p, db, cfg, header := proofFixture12714(t)
	app := types.Address{19: 0x93}
	p.Frames[0] = types.Frame8141{Mode: types.ModeProof12714, Target: &cfg.Proof12714Verifiers.LeanSPHINCS, Data: make([]byte, 64+leanvm.SignatureBytes), Limits: types.FrameGasLimits{Execution: 13300}}
	p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &app, Limits: types.FrameGasLimits{Execution: 30000, State: 200000}})
	signed := resignExecution(t, b, p, executionSeed)
	db.SetCode(p.Sender, historicalPQWallet(cfg.Proof12714Verifiers.LeanSPHINCS))
	db.SetState(p.Sender, types.Hash{}, types.Hash(signed.Claim.Key))
	db.SetCode(app, []byte{0x60, 7, 0x5f, 0x55, 0})
	return p, db, cfg, header, app
}

func TestPQExecutionAuthorizationFailuresAreAtomic(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"signature", "wrong-authority", "explicit-unrelated-message", "unsigned-body-change", "wrong-chain", "future-nonce", "insufficient-proof-gas", "missing-approval", "inactive-profile", "block-capacity", "state-capacity", "insufficient-escrow"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, header, _ := freshExecution(t, b)
			capacity := header.GasLimit
			switch name {
			case "signature":
				p.Frames[0].Data[700] ^= 1
			case "wrong-authority":
				// A cryptographically valid proof from a different key must not
				// authorize the account's trusted key or execute its body.
				signed := resignExecution(t, b, p, [32]byte{0x66})
				if err := b.VerifySignature(signed); err != nil {
					t.Fatal(err)
				}
			case "explicit-unrelated-message":
				msg := [32]byte{0x42}
				copy(p.Frames[0].Data[32:64], msg[:])
				signed, err := b.SignFixture(executionSeed, msg)
				if err != nil {
					t.Fatal(err)
				}
				copy(p.Frames[0].Data[64:], signed.Signature)
				if err := b.VerifySignature(signed); err != nil {
					t.Fatal(err)
				}
			case "unsigned-body-change":
				p.Frames[2].Data = []byte{1}
			case "wrong-chain":
				p.ChainID = big.NewInt(1338)
				resignExecution(t, b, p, executionSeed)
			case "future-nonce":
				p.Nonce = 1
				resignExecution(t, b, p, executionSeed)
			case "insufficient-proof-gas":
				p.Frames[0].Limits.Execution = 13299
				resignExecution(t, b, p, executionSeed)
			case "missing-approval":
				db.SetCode(p.Sender, []byte{0})
			case "inactive-profile":
				cfg.Proof12714Time = nil
				cfg.Proof12714Verifiers = nil
			case "block-capacity":
				capacity = 1
			case "insufficient-escrow":
				db.SubBalance(p.Sender, db.GetBalance(p.Sender))
			}
			root, balance, nonce := db.GetRoot(), db.GetBalance(p.Sender), db.GetNonce(p.Sender)
			gp := new(gaspool.GasPool).AddGas(capacity)
			stateCapacity := capacity
			if name == "state-capacity" {
				if err := gp.ReserveFrame(0, capacity-1); err != nil {
					t.Fatal(err)
				}
				stateCapacity = 1
			}
			receipt, _, err := execution.ApplyTransaction(cfg, db, header, types.NewFrameTransaction12714(p), gp)
			if err == nil || receipt != nil {
				t.Fatalf("invalid PQ authorization returned receipt=%v err=%v", receipt, err)
			}
			if db.GetRoot() != root || db.GetNonce(p.Sender) != nonce || db.GetBalance(p.Sender).Cmp(balance) != 0 || gp.Gas() != capacity || gp.StateGas() != stateCapacity {
				t.Fatal("rejected PQ transaction leaked state, nonce, fees or block capacity")
			}
		})
	}
}

func TestPQExecutionBodyRevertChargesAndNextNonce(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, db, cfg, header, app := freshExecution(t, b)
	// Store and emit a log, then revert: neither effect may survive, while the
	// valid transaction consumes its nonce and pays for proof verification.
	db.SetCode(app, []byte{0x60, 7, 0x5f, 0x55, 0x5f, 0x5f, 0xa0, 0x5f, 0x5f, 0xfd})
	before := db.GetBalance(p.Sender)
	tx := types.NewFrameTransaction12714(p)
	db.SetTxContext(tx.Hash(), 0)
	receipt, _, err := execution.ApplyTransaction(cfg, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if db.GetNonce(p.Sender) != 1 || db.GetState(app, types.Hash{}) != (types.Hash{}) || len(receipt.Logs) != 0 || len(db.GetLogs(tx.Hash())) != 0 || receipt.FrameResults8141[2].Status != types.ReceiptStatusFailed || receipt.FrameResults8141[2].GasUsed.State != 0 {
		t.Fatal("body revert leaked storage/logs/state gas or rolled back valid authorization nonce")
	}
	if receipt.Payer != p.Sender || receipt.FrameResults8141[0].GasUsed.Execution != 13300 || db.GetBalance(p.Sender).Cmp(before) >= 0 {
		t.Fatal("reverting body bypassed proof charge or payment")
	}
	paid := new(big.Int).Sub(before, db.GetBalance(p.Sender))
	wantPaid := new(big.Int).Mul(new(big.Int).SetUint64(receipt.GasUsed), big.NewInt(3))
	wantTip := new(big.Int).Mul(new(big.Int).SetUint64(receipt.GasUsed), big.NewInt(2))
	if receipt.EffectiveGasPrice.Cmp(big.NewInt(3)) != 0 || paid.Cmp(wantPaid) != 0 || db.GetBalance(header.Coinbase).Cmp(wantTip) != 0 {
		t.Fatal("PQ proof/body failure settlement changed payer charge or proposer tip")
	}
	root := db.GetRoot()
	if _, _, err := execution.ApplyTransaction(cfg, db, header, tx, new(gaspool.GasPool).AddGas(header.GasLimit)); err == nil || db.GetRoot() != root {
		t.Fatal("reverted-but-valid PQ transaction was replayed")
	}
	db.SetCode(app, []byte{0x60, 8, 0x5f, 0x55, 0})
	p.Nonce = 1
	resignExecution(t, b, p, executionSeed)
	if _, _, err := execution.ApplyTransaction(cfg, db, header, types.NewFrameTransaction12714(p), new(gaspool.GasPool).AddGas(header.GasLimit)); err != nil {
		t.Fatal(err)
	}
	if db.GetNonce(p.Sender) != 2 || db.GetState(app, types.Hash{}) != (types.Hash{31: 8}) {
		t.Fatal("fresh PQ authorization after body failure did not execute")
	}
}
