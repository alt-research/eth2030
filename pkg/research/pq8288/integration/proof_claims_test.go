//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"testing"

	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/pqlab/crypto"
)

// Real leanSPHINCS authorization through the explicitly selected latest node VM.
func TestProofClaimsFreshPQPrimaryExecution(t *testing.T) {
	testProofClaimsFreshPQPrimaryExecution(t, types.ProofClaimsRevision)
}

func TestProofClaimsMode3FreshPQPrimaryExecution(t *testing.T) {
	testProofClaimsFreshPQPrimaryExecution(t, types.LatestProofClaimsRevision)
}

func testProofClaimsFreshPQPrimaryExecution(t *testing.T, revision string) {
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
	cfg.Proof12714Revision = revision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	db.SetCode(p.Sender, latestPQWallet(cfg.Proof12714Verifiers.LeanSPHINCS))
	db.SetState(p.Sender, types.Hash{}, types.Hash(probe.Claim.Key))
	app := types.Address{19: 0x93}
	db.SetCode(app, []byte{0x60, 7, 0x5f, 0x55, 0})
	p.Frames[0] = types.Frame8141{Mode: 4, Target: &cfg.Proof12714Verifiers.LeanSPHINCS, Data: make([]byte, 7804), Limits: types.FrameGasLimits{Execution: 13300}}
	copy(p.Frames[0].Data, probe.Claim.Key[:])
	p.Frames[1].Data = nil
	p.Frames[1].Limits.Execution = 20000
	p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &app, Limits: types.FrameGasLimits{Execution: 30000, State: 200000}})
	p, err = p.WithProofClaimsRevision(revision)
	if err != nil {
		t.Fatal(err)
	}
	p.Frames[0].Mode = p.ProofMode()
	digest, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := b.SignFixture(seed, digest)
	if err != nil {
		t.Fatal(err)
	}
	copy(p.Frames[0].Data[64:], signed.Signature)
	valid := types.NewFrameTransactionClaims(p)
	// A mutation cannot leave fees, nonce, storage or block capacity behind.
	badRaw, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	bad, err := types.DecodeProofClaimsAtRevision(badRaw, revision)
	if err != nil {
		t.Fatal(err)
	}
	bad.Frames[0].Data[700] ^= 1
	root := db.GetRoot()
	balance := db.GetBalance(p.Sender)
	gp := new(gaspool.GasPool).AddGas(h.GasLimit)
	if _, _, err := execution.ApplyTransaction(cfg, db, h, types.NewFrameTransactionClaims(bad), gp); err == nil {
		t.Fatal("mutated PQ signature authorized body")
	}
	if db.GetRoot() != root || gp.Gas() != h.GasLimit || db.GetBalance(p.Sender).Cmp(balance) != 0 {
		t.Fatal("invalid PQ transaction leaked state/fee/capacity")
	}
	t.Run("valid-foreign-key", func(t *testing.T) {
		foreign, err := types.DecodeProofClaimsAtRevision(badRaw, revision)
		if err != nil {
			t.Fatal(err)
		}
		resignExecution(t, b, foreign, [32]byte{0x66})
		foreignPool := new(gaspool.GasPool).AddGas(h.GasLimit)
		if _, _, err = execution.ApplyTransaction(cfg, db, h, types.NewFrameTransactionClaims(foreign), foreignPool); err == nil {
			t.Fatal("valid foreign PQ signature bypassed stored wallet authority")
		}
		if db.GetRoot() != root || foreignPool.Gas() != h.GasLimit || db.GetBalance(p.Sender).Cmp(balance) != 0 {
			t.Fatal("foreign PQ authority leaked state/payment/capacity")
		}
	})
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

func latestPQWallet(verifier types.Address) []byte {
	return latestPQWalletAt(verifier, 0)
}

func latestPQWalletAt(verifier types.Address, offset int) []byte {
	// msg=TXPARAM(8), key=sender slot0, full trusted verifier, then HASCLAIM.
	code := []byte{0x60, 8, 0xb0, 0x5f, 0x54, 0x73}
	code = append(code, verifier[:]...)
	code = append(code, 0xb4)
	dest := len(code) + 6 + offset
	code = append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
	return append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
}

func latestPQAdoptingWallet(verifier, template types.Address) []byte {
	code := []byte{0x60, 2, 0x60, 10, 0xb0, 0xb3, 0x60, types.ModeVerify, 0x14, 0x60, 0, 0x57}
	code = append(code, 0x33, 0x30, 0x14)
	dest := len(code) + 6
	code = append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x73)
	code = append(code, template[:]...)
	code = append(code, 0xa7, 0x50, 0)
	code[10] = byte(len(code))
	code = append(code, 0x5b)
	return append(code, latestPQWalletAt(verifier, len(code))...)
}
