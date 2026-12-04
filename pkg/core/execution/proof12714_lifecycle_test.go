package execution

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	corconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

// The fixture account authenticates primary/recovery claims. Its only body
// operation is an authenticated state update plus own-code adoption.
func lifecycleWallet12714() []byte {
	require := func(c []byte) []byte {
		dest := len(c) + 6
		return append(c, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
	}
	// Frame mode: VERIFY branches over the state-changing body.
	code := []byte{0x60, 2, 0x60, 10, 0xb0, 0xb3, 0x60, types.ModeVerify, 0x14, 0x60, 0, 0x57}
	code = require(append(code, 0x33, 0x30, 0x14)) // CALLER must be the account itself.
	code = append(code, 0x5f, 0x35, 0x5f, 0x55, 0x60, 32, 0x35, 0x60, 1, 0x55, 0x60, 64, 0x35, 0xa7, 0x50, 0x00)
	code[10] = byte(len(code))
	code = append(code, 0x5b)
	// Claim 0 key selects either primary key (slot 0) or recovery key (slot 3).
	code = append(code, 0x5f, 0x5f, 0xb4, 0x80, 0x5f, 0x54, 0x14, 0x60, 0, 0x57)
	primaryJump := len(code) - 2
	code = require(append(code, 0x60, 3, 0x54, 0x14))
	code = append(code, 0x60, 1, 0x5f, 0xb4, 0x60, 4, 0x54, 0x14, 0x60, 0, 0x56)
	commonJump := len(code) - 2
	code[primaryJump] = byte(len(code))
	code = append(code, 0x5b, 0x50, 0x60, 1, 0x5f, 0xb4, 0x60, 1, 0x54, 0x14)
	code[commonJump] = byte(len(code))
	code = append(code, 0x5b)
	code = require(code)
	code = require(append(code, 0x60, 2, 0x5f, 0xb4, 0x15)) // Require the canonical transaction message.
	return append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
}
func TestProof12714AccountMigrationP256RecoveryAndAuthority(t *testing.T) {
	proofAccountLifecycle(t, false)
}
func TestProofClaimsAccountMigrationP256RecoveryAndAuthority(t *testing.T) {
	proofAccountLifecycle(t, true)
}
func proofAccountLifecycle(t *testing.T, latest bool) {
	proofAccountLifecycleRevision(t, latest, false)
}

func TestLatestAdoptionClaimsMigrationP256RecoveryAndAuthority(t *testing.T) {
	proofAccountLifecycleRevision(t, true, true)
}

func proofAccountLifecycleRevision(t *testing.T, latest, latestAdoption bool) {
	choices := []bool{false, true}
	if latestAdoption {
		choices = []bool{true}
	}
	for _, deferred := range choices {
		t.Run(map[bool]string{false: "immediate", true: "deferred"}[deferred], func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			zero := uint64(0)
			cfg.EIP8298Time = &zero
			if deferred {
				cfg.EIP8298DeferredTime = &zero
			}
			if latestAdoption {
				cfg.EIP8298Revision = corconfig.DeferredAdoptionRevision
			}
			delegate, template := types.Address{19: 0x91}, types.Address{19: 0x92}
			wallet := lifecycleWallet12714()
			if latest {
				cfg.Proof12714Revision = types.ProofClaimsRevision
				cfg.Proof12714Verifiers = corconfig.ProofClaimsVerifiers()
				p.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
				wallet = lifecycleWalletClaims()
			}
			db.SetCode(delegate, wallet)
			db.SetCode(template, wallet)
			db.SetCode(p.Sender, types.AddressToDelegation(delegate))
			db.SetState(p.Sender, types.Hash{}, types.BytesToHash(p.Sender[:]))
			db.SetState(p.Sender, types.Hash{31: 1}, types.BytesToHash(cfg.Proof12714Verifiers.Secp256k1[:]))
			recoveryKey, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000002")
			recovery := types.Address(gethcrypto.PubkeyToAddress(recoveryKey.PublicKey))
			db.SetState(p.Sender, types.Hash{31: 3}, types.BytesToHash(recovery[:]))
			db.SetState(p.Sender, types.Hash{31: 4}, types.BytesToHash(cfg.Proof12714Verifiers.Secp256k1[:]))
			curve := elliptic.P256()
			d := big.NewInt(7)
			x, y := curve.ScalarBaseMult(d.Bytes())
			pq := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y}, D: d}
			pub := make([]byte, 64)
			x.FillBytes(pub[:32])
			y.FillBytes(pub[32:])
			newKey := types.BytesToHash(gethcrypto.Keccak256(pub)[12:])
			migration := make([]byte, 96)
			copy(migration[:32], newKey[:])
			copy(migration[44:64], cfg.Proof12714Verifiers.P256[:])
			copy(migration[76:], template[:])
			p.Frames[1].Limits.Execution = 20000
			p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Data: migration, Limits: types.FrameGasLimits{Execution: 40000, State: 200000}})
			apply := func(tx *types.Transaction) error {
				cfg.BindProofTransaction(tx, h.Time)
				db.SetTxContext(tx.Hash(), 0)
				_, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
				return err
			}
			if err := apply(signProof12714(t, p)); err != nil {
				t.Fatal("migration", err)
			}
			if !bytes.Equal(db.GetCode(p.Sender), wallet) || db.GetState(p.Sender, types.Hash{}) != newKey || db.GetNonce(p.Sender) != 1 {
				t.Fatal("migration did not retain wallet authority/state")
			}
			// A live ECDSA key cannot authorize through the default path after adoption.
			stale := *p
			stale.Nonce = 1
			stale.Frames = append([]types.Frame8141(nil), p.Frames[:2]...)
			if err := apply(signProof12714(t, &stale)); err == nil {
				t.Fatal("retired primary key retained wallet authority")
			}
			p.Nonce = 1
			p.Frames = p.Frames[:2]
			p.Frames[0].Target = &cfg.Proof12714Verifiers.P256
			p.Frames[0].Limits.Execution = 7000
			p.Frames[0].Data = make([]byte, 192)
			copy(p.Frames[0].Data[:32], newKey[:])
			copy(p.Frames[0].Data[128:], pub)
			digest, err := p.SigningHash()
			if err != nil {
				t.Fatal(err)
			}
			r, s, err := ecdsa.Sign(rand.Reader, pq, digest[:])
			if err != nil {
				t.Fatal(err)
			}
			if s.Cmp(new(big.Int).Rsh(new(big.Int).Set(curve.Params().N), 1)) > 0 {
				s.Sub(curve.Params().N, s)
			}
			r.FillBytes(p.Frames[0].Data[64:96])
			s.FillBytes(p.Frames[0].Data[96:128])
			tx := types.NewFrameTransaction12714(p)
			if err := apply(tx); err != nil {
				t.Fatal("new P256 authorization", err)
			}
			if err := apply(tx); err == nil {
				t.Fatal("P256 replay accepted")
			}
			// The independent recovery signer rotates the primary back through wallet code.
			p.Nonce = 2
			p.Frames[0].Target = &cfg.Proof12714Verifiers.Secp256k1
			p.Frames[0].Limits.Execution = 3100
			p.Frames[0].Data = make([]byte, 129)
			copy(p.Frames[0].Data[12:32], recovery[:])
			copy(migration[:32], make([]byte, 32))
			copy(migration[12:32], p.Sender[:])
			copy(migration[44:64], cfg.Proof12714Verifiers.Secp256k1[:])
			p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Data: migration, Limits: types.FrameGasLimits{Execution: 40000, State: 200000}})
			if err := apply(signProof12714(t, p)); err != nil {
				t.Fatal("recovery rotation", err)
			}
			if db.GetState(p.Sender, types.Hash{}) != types.BytesToHash(p.Sender[:]) || db.GetNonce(p.Sender) != 3 {
				t.Fatal("recovery state/nonce wrong")
			}
		})
	}
}

// Both authorities are read from authenticated account storage. No claim index,
// caller-supplied verifier or zero-message sentinel is trusted by the wallet.
func lifecycleWalletClaims() []byte {
	old := lifecycleWallet12714()
	code := append([]byte(nil), old[:int(old[10])+1]...)
	code = append(code, 0x60, 8, 0xb0, 0x5f, 0x54, 0x60, 1, 0x54, 0xb4)
	code = append(code, 0x60, 8, 0xb0, 0x60, 3, 0x54, 0x60, 4, 0x54, 0xb4, 0x17)
	dest := len(code) + 6
	code = append(code, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
	return append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
}
