package framewallet_test

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/framewallet"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestMigrationRetiresECDSAAndPreservesAssets(t *testing.T) {
	key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	sender := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
	zero := uint64(0)
	cfg := *config.TestConfigHogota
	cfg.ChainID = big.NewInt(1337)
	cfg.Proof12714Time, cfg.EIP8298Time, cfg.EIP8298DeferredTime = &zero, &zero, &zero
	cfg.Proof12714Revision, cfg.EIP8298Revision = types.ProofClaimsRevision, config.DeferredAdoptionRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	db := state.NewMemoryStateDB()
	db.AddBalance(sender, big.NewInt(1000000000000))
	delegate, template := types.Address{18: 0x91, 19: 1}, types.Address{18: 0x91, 19: 2}
	bootstrap, err := framewallet.MigrationRuntime(template)
	if err != nil {
		t.Fatal(err)
	}
	db.SetCode(delegate, bootstrap)
	db.SetCode(template, framewallet.Runtime())
	db.SetCode(sender, types.AddressToDelegation(delegate))
	assetSlot, asset := types.Hash{31: 100}, types.Hash{31: 99}
	db.SetState(sender, assetSlot, asset)
	primary, recovery := types.Hash{31: 11}, types.Hash{31: 12}
	data, err := framewallet.MigrationData(primary, recovery)
	if err != nil {
		t.Fatal(err)
	}
	h := &types.Header{Number: big.NewInt(1), Time: 1000, GasLimit: 10000000, BaseFee: big.NewInt(1)}
	p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: sender,
		Fees: types.FrameFeeBudget{MaxFee: big.NewInt(10000000), MaxPriorityFeePerGas: big.NewInt(2)},
		Frames: []types.Frame8141{
			{Mode: types.ModeProof12714, Target: &cfg.Proof12714Verifiers.Secp256k1, Data: make([]byte, 129), Limits: types.FrameGasLimits{Execution: 3100}},
			{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 20000}},
			{Mode: types.ModeSender, Data: data, Limits: types.FrameGasLimits{Execution: 50000, State: 250000}},
		}}
	copy(p.Frames[0].Data[12:32], sender[:])
	sign := func() *types.Transaction {
		digest, err := p.SigningHash()
		if err != nil {
			t.Fatal(err)
		}
		sig, err := gethcrypto.Sign(digest[:], key)
		if err != nil {
			t.Fatal(err)
		}
		p.Frames[0].Data[64] = sig[64]
		copy(p.Frames[0].Data[65:], sig[:64])
		return types.NewFrameTransactionClaims(p)
	}
	before := new(big.Int).Set(db.GetBalance(sender))
	r, _, err := execution.ApplyTransaction(&cfg, db, h, sign(), new(gaspool.GasPool).AddGas(h.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if r.FrameResults8141[2].Status != types.FrameStatusSuccess {
		t.Fatalf("migration body failed: %+v", r.FrameResults8141)
	}
	if !bytes.Equal(db.GetCode(sender), framewallet.Runtime()) || db.GetState(sender, types.Hash{}) != primary || db.GetState(sender, types.Hash{31: 1}) != recovery || db.GetState(sender, assetSlot) != asset || db.GetNonce(sender) != 1 {
		t.Fatal("migration did not preserve the account and its selected PQ authorities")
	}
	if db.GetBalance(sender).Sign() <= 0 || db.GetBalance(sender).Cmp(before) >= 0 {
		t.Fatal("migration fee or balance preservation")
	}
	p.Nonce = 1
	p.Frames = p.Frames[:2]
	root, balance := db.GetRoot(), new(big.Int).Set(db.GetBalance(sender))
	if _, _, err := execution.ApplyTransaction(&cfg, db, h, sign(), new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
		t.Fatal("retired ECDSA claim approved immutable PQ wallet")
	}
	if db.GetRoot() != root || db.GetBalance(sender).Cmp(balance) != 0 || db.GetNonce(sender) != 1 {
		t.Fatal("retired-key attempt changed assets, fees or nonce")
	}
}

func TestWalletRejectsUnusablePrimaryAndTemplate(t *testing.T) {
	if _, err := framewallet.SponsorRuntime(types.Hash{}); err == nil {
		t.Fatal("zero sponsor key")
	}
	if _, err := framewallet.RotatePrimary(types.Hash{}); err == nil {
		t.Fatal("zero primary")
	}
	if _, err := framewallet.MigrationData(types.Hash{}, types.Hash{}); err == nil {
		t.Fatal("zero migration primary")
	}
	if _, err := framewallet.MigrationRuntime(types.Address{}); err == nil {
		t.Fatal("zero migration template")
	}
}
