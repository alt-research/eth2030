//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/state"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/pqlab/crypto"
)

func proofFixture12714(t *testing.T) (*types.FrameProof12714, *state.MemoryStateDB, *config.ChainConfig, *types.Header) {
	t.Helper()
	if types.FrameProof12714Revision != "9c7074e01b8698e057aa46363761a902f4e3edd8" {
		t.Fatal("historical execution fixture requires a new review after profile changes")
	}
	db := state.NewMemoryStateDB()
	sender := types.Address{0: 0xab, 19: 1}
	db.AddBalance(sender, big.NewInt(1000000000))
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.ChainID = big.NewInt(1337)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Verifiers = &config.Proof12714VerifierConfig{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: types.HexToAddress("0x1003")}
	p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(10000000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: []types.Frame8141{{}, {Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 20000}}}}
	h := &types.Header{Number: big.NewInt(1), Time: 1000, GasLimit: 10000000, BaseFee: big.NewInt(1), Coinbase: types.HexToAddress("0xfee")}
	return p, db, &cfg, h
}

// historicalPQWallet uses the selected 9c7074e0 PROOFPARAM policy. It must not
// be installed as a latest-040 HASCLAIM wallet or a canonical paymaster.
func historicalPQWallet(verifier types.Address) []byte {
	require := func(code []byte) []byte {
		dest := len(code) + 6
		return append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
	}
	code := require([]byte{0x5f, 0x5f, 0xb4, 0x5f, 0x54, 0x14})
	code = append(code, 0x60, 1, 0x5f, 0xb4, 0x73)
	code = append(code, verifier[:]...)
	code = require(append(code, 0x14))
	code = require(append(code, 0x60, 2, 0x5f, 0xb4, 0x15))
	return append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
}

// This is explicitly the existing 9c7074e0 execution profile, not a silent
// activation of 040e94a4 or 8288. A fresh PQ signature is its sole authority.
func TestProof12714FreshPQPrimaryExecution(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	seed := [32]byte{0x35}
	probe, err := b.SignFixture(seed, [32]byte{})
	if err != nil {
		t.Fatal(err)
	}
	p, db, cfg, h := proofFixture12714(t)
	// Old-profile wallet: trusted key from slot0, trusted verifier hardcoded,
	// canonical-message declaration required, then sender+payment approval.
	db.SetCode(p.Sender, historicalPQWallet(cfg.Proof12714Verifiers.LeanSPHINCS))
	db.SetState(p.Sender, types.Hash{}, types.Hash(probe.Claim.Key))
	app := types.Address{19: 0x93}
	db.SetCode(app, []byte{0x60, 7, 0x5f, 0x55, 0})
	p.Frames[0] = types.Frame8141{Mode: 4, Target: &cfg.Proof12714Verifiers.LeanSPHINCS, Data: make([]byte, 7804), Limits: types.FrameGasLimits{Execution: 13300}}
	copy(p.Frames[0].Data, probe.Claim.Key[:])
	p.Frames[1].Data = nil
	p.Frames[1].Limits.Execution = 20000
	p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &app, Limits: types.FrameGasLimits{Execution: 30000, State: 200000}})
	digest, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := b.SignFixture(seed, digest)
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data[64:], signed.Signature)
	valid := types.NewFrameTransaction12714(p)
	// A mutation cannot leave fees, nonce, storage or block capacity behind.
	badRaw, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	bad, err := types.DecodeProof12714(badRaw)
	if err != nil {
		t.Fatal(err)
	}
	bad.Frames[0].Data[700] ^= 1
	root := db.GetRoot()
	balance := db.GetBalance(p.Sender)
	gp := new(gaspool.GasPool).AddGas(h.GasLimit)
	if _, _, err := execution.ApplyTransaction(cfg, db, h, types.NewFrameTransaction12714(bad), gp); err == nil {
		t.Fatal("mutated PQ signature authorized body")
	}
	if db.GetRoot() != root || gp.Gas() != h.GasLimit || db.GetBalance(p.Sender).Cmp(balance) != 0 {
		t.Fatal("invalid PQ transaction leaked state/fee/capacity")
	}
	db.SetTxContext(valid.Hash(), 0)
	receipt, _, err := execution.ApplyTransaction(cfg, db, h, valid, new(gaspool.GasPool).AddGas(h.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if db.GetNonce(p.Sender) != 1 || db.GetState(app, types.Hash{}) != (types.Hash{31: 7}) {
		t.Fatal("PQ-authorized body not executed")
	}
	if receipt.Payer != p.Sender || receipt.FrameResults8141[0].GasUsed.Execution != 13300 {
		t.Fatal("PQ accounting")
	}
	if _, _, err := execution.ApplyTransaction(cfg, db, h, valid, new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
		t.Fatal("replayed PQ transaction")
	}
	if !bytes.Equal(p.Frames[0].Data[64:], signed.Signature) {
		t.Fatal("execution mutated proof")
	}
}
