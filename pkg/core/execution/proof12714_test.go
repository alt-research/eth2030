package execution

import (
	"bytes"
	"fmt"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/framepay"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

func proofFixture12714(t *testing.T) (*types.FrameProof12714, *state.MemoryStateDB, *config.ChainConfig, *types.Header) {
	t.Helper()
	_, db, _, header := frameExecutionFixture(t)
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Verifiers = &config.Proof12714VerifierConfig{Secp256k1: types.Address{18: 0x10, 19: 1}, P256: types.Address{18: 0x10, 19: 2}, LeanSPHINCS: types.Address{18: 0x10, 19: 3}}
	key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	sender := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
	p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(10000000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: []types.Frame8141{
		{Mode: types.ModeProof12714, Target: &cfg.Proof12714Verifiers.Secp256k1, Data: make([]byte, 129), Limits: types.FrameGasLimits{Execution: 3100}},
		{Mode: types.ModeVerify, Flags: 3, Data: []byte{0}, Limits: types.FrameGasLimits{Execution: 1000}},
	}}
	copy(p.Frames[0].Data[12:32], sender[:])
	return p, db, &cfg, header
}
func signProof12714(t *testing.T, p *types.FrameProof12714) *types.Transaction {
	t.Helper()
	h, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(p.Frames) && p.Frames[i].Mode == types.ModeProof12714; i++ {
		f := &p.Frames[i]
		if len(f.Data) != 129 {
			continue
		}
		for _, keyText := range []string{"0000000000000000000000000000000000000000000000000000000000000001", "0000000000000000000000000000000000000000000000000000000000000002"} {
			key, _ := gethcrypto.HexToECDSA(keyText)
			a := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
			if !bytes.Equal(f.Data[12:32], a[:]) {
				continue
			}
			msg := h[:]
			if !bytes.Equal(f.Data[32:64], make([]byte, 32)) {
				msg = f.Data[32:64]
			}
			sig, err := gethcrypto.Sign(msg, key)
			if err != nil {
				t.Fatal(err)
			}
			f.Data[64] = sig[64]
			copy(f.Data[65:], sig[:64])
		}
	}
	raw, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := types.DecodeTxRLP(raw)
	if err != nil {
		t.Fatal(err)
	}
	return tx
}
func TestProof12714NativeDefaultPrefixReplayAndSelection(t *testing.T) {
	p, db, cfg, h := proofFixture12714(t)
	tx := signProof12714(t, p)
	root := db.GetRoot()
	prefix, err := ValidateFrame8141Dependencies(cfg, db, h, tx, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if prefix.Payer != p.Sender || db.GetRoot() != root {
		t.Fatal("prefix mutated canonical state")
	}
	off := *cfg
	off.Proof12714Time = nil
	off.Proof12714Verifiers = nil
	if _, _, err := ApplyTransaction(&off, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
		t.Fatal("unselected proof accepted")
	}
	before := new(big.Int).Set(db.GetBalance(p.Sender))
	receipt, used, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if receipt.FrameResults8141[0].GasUsed.Execution != 3100 || receipt.Payer != p.Sender || db.GetNonce(p.Sender) != 1 {
		t.Fatalf("bad receipt %+v", receipt)
	}
	if new(big.Int).Sub(before, db.GetBalance(p.Sender)).Cmp(new(big.Int).SetUint64(used*3)) != 0 {
		t.Fatal("incorrect proof fee")
	}
	if _, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
		t.Fatal("replay accepted")
	}
}
func TestProof12714NativeInvalidClaimsRollback(t *testing.T) {
	for _, name := range []string{"bad-signature", "bad-index", "wrong-key", "explicit-message", "wrong-verifier", "proof-gas", "scope"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			switch name {
			case "bad-index":
				p.Frames[1].Data[0] = 1
			case "wrong-key":
				key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000002")
				a := gethcrypto.PubkeyToAddress(key.PublicKey)
				copy(p.Frames[0].Data[12:32], a[:])
			case "explicit-message":
				p.Frames[0].Data[32] = 1
			case "wrong-verifier":
				a := types.Address{19: 0x90}
				p.Frames[0].Target = &a
				db.SetCode(a, []byte{0})
			case "proof-gas":
				p.Frames[0].Limits.Execution = 3099
			case "scope":
				p.Frames[1].Flags = 0
			}
			tx := signProof12714(t, p)
			if name == "bad-signature" {
				p.Frames[0].Data[65] ^= 1
				tx = types.NewFrameTransaction12714(p)
			}
			root := db.GetRoot()
			gp := new(gaspool.GasPool).AddGas(h.GasLimit)
			if _, _, err := ApplyTransaction(cfg, db, h, tx, gp); err == nil {
				t.Fatal("invalid proof/authority accepted")
			}
			if db.GetRoot() != root || gp.Gas() != h.GasLimit || db.GetNonce(p.Sender) != 0 {
				t.Fatal("invalid transaction changed state or capacity")
			}
		})
	}
}
func TestProof12714NativePureContextAndColdEntry(t *testing.T) {
	forbidden := []byte{0x30, 0x31, 0x32, 0x33, 0x3a, 0x3b, 0x3c, 0x3f, 0x40, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x4b, 0x54, 0x55, 0x5c, 0x5d, 0xa0, 0xa7, 0xaa, 0xb0, 0xb1, 0xb2, 0xb3, 0xb4, 0xf0, 0xf1, 0xf2, 0xf4, 0xf5, 0xff}
	for _, op := range forbidden {
		t.Run(types.BytesToHash([]byte{op}).Hex(), func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			a := types.Address{19: 0x90}
			db.SetCode(a, []byte{op, 0})
			p.Frames = append([]types.Frame8141{{Mode: types.ModeProof12714, Target: &a, Data: append([]byte{1}, make([]byte, 63)...), Limits: types.FrameGasLimits{Execution: 10000}}}, p.Frames...)
			p.Frames[2].Data[0] = 1
			if _, _, err := ApplyTransaction(cfg, db, h, signProof12714(t, p), new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
				t.Fatalf("forbidden opcode %x accepted", op)
			}
		})
	}
	for _, test := range []struct {
		name string
		code []byte
		gas  uint64
		ok   bool
	}{
		{"success-zero-return", []byte{0x5f, 0x5f, 0xf3}, 3004, true},
		{"cold-oog", []byte{0}, 2999, false},
		{"push-data-not-opcode", []byte{0x60, 0x54, 0x50, 0}, 3005, true},
		{"revert", []byte{0x5f, 0x5f, 0xfd}, 10000, false},
		{"empty", nil, 10000, false},
		{"delegation", types.AddressToDelegation(types.Address{19: 0x91}), 10000, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			a := types.Address{19: 0x90}
			db.SetCode(a, test.code)
			db.AddAddressToAccessList(a)
			p.Frames = append([]types.Frame8141{{Mode: types.ModeProof12714, Target: &a, Data: append([]byte{1}, make([]byte, 63)...), Limits: types.FrameGasLimits{Execution: test.gas}}}, p.Frames...)
			p.Frames[2].Data[0] = 1
			r, _, err := ApplyTransaction(cfg, db, h, signProof12714(t, p), new(gaspool.GasPool).AddGas(h.GasLimit))
			if (err == nil) != test.ok {
				t.Fatalf("err %v", err)
			}
			if test.ok && r.FrameResults8141[0].GasUsed.Execution != test.gas {
				t.Fatal("proof was refunded")
			}
		})
	}
}
func TestProof12714NativeSponsorshipPaidBodyFailure(t *testing.T) {
	p, db, cfg, h := proofFixture12714(t)
	key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000002")
	sponsor := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
	db.AddBalance(sponsor, big.NewInt(1000000000))
	sf := p.Frames[0]
	sf.Data = make([]byte, 129)
	copy(sf.Data[12:32], sponsor[:])
	verify := p.Frames[1]
	verify.Flags = 2
	bad := types.Address{19: 0x90}
	db.SetCode(bad, []byte{0x5f, 0x5f, 0xfd})
	p.Frames = []types.Frame8141{p.Frames[0], sf, verify, {Mode: types.ModeVerify, Target: &sponsor, Flags: 1, Data: []byte{1}, Limits: types.FrameGasLimits{Execution: 4000}}, {Mode: types.ModeSender, Target: &bad, Limits: types.FrameGasLimits{Execution: 5000}}}
	before := new(big.Int).Set(db.GetBalance(sponsor))
	senderBefore := new(big.Int).Set(db.GetBalance(p.Sender))
	tx := signProof12714(t, p)
	r, used, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if r.Payer != sponsor || r.FrameResults8141[4].Status != 0 || db.GetNonce(p.Sender) != 1 {
		t.Fatalf("bad paid revert %+v", r)
	}
	if db.GetBalance(p.Sender).Cmp(senderBefore) != 0 || new(big.Int).Sub(before, db.GetBalance(sponsor)).Cmp(new(big.Int).SetUint64(used*3)) != 0 {
		t.Fatal("wrong payer charge")
	}
}

func TestProof12714CanonicalPaymasterAndHelperIdentity(t *testing.T) {
	for _, kind := range []string{"valid", "missing-helper", "changed-helper", "old-runtime", "bad-index", "wrong-owner", "withdrawal"} {
		t.Run(kind, func(t *testing.T) {
			p, db, cfg, h := proofFixture12714(t)
			key, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000002")
			owner := types.Address(gethcrypto.PubkeyToAddress(key.PublicKey))
			payer := types.Address{19: 0x90}
			db.SetCode(payer, framepay.RuntimeProof12714())
			db.SetCode(framepay.ProofHelper12714, framepay.HelperProof12714())
			db.SetState(payer, types.Hash{}, types.BytesToHash(owner[:]))
			db.AddBalance(payer, big.NewInt(1000000000))
			sf := p.Frames[0]
			sf.Data = make([]byte, 129)
			copy(sf.Data[12:32], owner[:])
			verify := p.Frames[1]
			verify.Flags = 2
			p.Frames = []types.Frame8141{p.Frames[0], sf, verify, {Mode: types.ModeVerify, Target: &payer, Flags: 1, Data: []byte{1}, Limits: types.FrameGasLimits{Execution: 30000}}}
			switch kind {
			case "missing-helper":
				db.SetCode(framepay.ProofHelper12714, nil)
			case "changed-helper":
				db.SetCode(framepay.ProofHelper12714, []byte{0})
			case "old-runtime":
				db.SetCode(payer, framepay.Runtime12041())
			case "bad-index":
				p.Frames[3].Data[0] = 2
			case "wrong-owner":
				db.SetState(payer, types.Hash{}, types.Hash{31: 99})
			case "withdrawal":
				db.SetState(payer, types.Hash{31: 2}, types.Hash{31: 42})
			}
			tx := signProof12714(t, p)
			root := db.GetRoot()
			prefix, err := ValidateFrame8141Dependencies(cfg, db, h, tx, nil, false)
			want := kind == "valid" || kind == "withdrawal"
			if (err == nil) != want {
				t.Fatalf("prefix %v", err)
			}
			if db.GetRoot() != root {
				t.Fatal("paymaster simulation changed state")
			}
			if want {
				if prefix.Payer != payer {
					t.Fatal("wrong payer")
				}
				found := false
				for dep := range prefix.Dependencies {
					if dep.Address == framepay.ProofHelper12714 {
						found = true
					}
				}
				if !found {
					t.Fatal("helper dependency missing")
				}
				r, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
				if err != nil || r.Payer != payer {
					t.Fatal("canonical helper did not approve", err)
				}
			}
		})
	}
}

func TestProof12714PaymasterWithdrawalDelayAndDirectHelper(t *testing.T) {
	p, db, cfg, h := proofFixture12714(t)
	payer, to := types.Address{19: 0x90}, types.Address{19: 0x95}
	db.SetCode(payer, framepay.RuntimeProof12714())
	db.SetCode(framepay.ProofHelper12714, framepay.HelperProof12714())
	db.SetState(payer, types.Hash{}, types.BytesToHash(p.Sender[:]))
	db.AddBalance(payer, big.NewInt(1000000))
	db.AddBalance(to, big.NewInt(1))
	invoke := func(target types.Address, data []byte, ok bool) {
		t.Helper()
		p.Nonce = db.GetNonce(p.Sender)
		p.Frames = p.Frames[:2]
		p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &target, Data: data, Limits: types.FrameGasLimits{Execution: 70000, State: 400000}})
		tx := signProof12714(t, p)
		db.SetTxContext(tx.Hash(), 0)
		r, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
		if err != nil {
			t.Fatal(err)
		}
		if (r.FrameResults8141[2].Status == 1) != ok {
			t.Fatalf("bad admin/helper result %+v", r.FrameResults8141)
		}
	}
	request := append([]byte{}, gethcrypto.Keccak256([]byte("requestWithdrawal(address,uint256)"))[:4]...)
	args := make([]byte, 64)
	copy(args[12:32], to[:])
	big.NewInt(400000).FillBytes(args[32:])
	request = append(request, args...)
	invoke(payer, request, true)
	if framepay.Proof12714.PendingWithdrawal(db, payer).Int64() != 400000 || db.GetState(payer, types.Hash{31: 3}) != types.BytesToHash(new(big.Int).SetUint64(h.Time+43200).Bytes()) {
		t.Fatal("wrong 12-hour withdrawal layout")
	}
	execute := gethcrypto.Keccak256([]byte("executeWithdrawal()"))[:4]
	invoke(payer, execute, false)
	h.Time += 43200
	invoke(payer, execute, true)
	if framepay.Proof12714.PendingWithdrawal(db, payer).Sign() != 0 || db.GetBalance(to).Int64() != 400001 {
		t.Fatal("withdrawal did not settle exactly once")
	}
	invoke(payer, execute, false)
	invoke(framepay.ProofHelper12714, make([]byte, 96), false)
	db.SetState(payer, types.Hash{}, types.Hash{31: 1})
	invoke(payer, request, false)
}

func TestProof12714NativeIntrospectionAndDataVisibility(t *testing.T) {
	for _, readable := range []bool{false, true} {
		for _, copyData := range []bool{false, true} {
			t.Run(fmt.Sprintf("read_%v_copy_%v", readable, copyData), func(t *testing.T) {
				p, db, cfg, h := proofFixture12714(t)
				if readable {
					p.Frames[0].Flags = types.ProofReadFlag12714
				}
				p.Frames[1].Limits.Execution = 20000
				code := []byte{0x60, 11, 0xb0, 0x60, 1, 0x14} // TXPARAM counts proof frames.
				require := func(c []byte) []byte {
					dest := len(c) + 6
					return append(c, 0x60, byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
				}
				code = require(code)
				if copyData {
					code = append(code, 0x5f, 0x60, 32, 0x5f, 0x5f, 0xb2, 0x5f, 0x51)
				} else {
					code = append(code, 0x5f, 0x5f, 0xb1)
				}
				code = append(code, 0x73)
				code = append(code, p.Sender[:]...)
				code = require(append(code, 0x14))
				code = append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
				db.SetCode(p.Sender, code)
				tx := signProof12714(t, p)
				_, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit))
				if (err == nil) != readable {
					t.Fatalf("visibility %v", err)
				}
			})
		}
	}
}

func TestProof12714RecentRootBodyDoesNotAcquirePrefixException(t *testing.T) {
	p, db, cfg, h := proofFixture12714(t)
	target := types.RecentRootAddress
	// This address remains ordinary EVM code outside a VERIFY prefix. It need
	// not match a protocol verifier runtime to execute a paid body operation.
	db.SetCode(target, []byte{0x60, 1, 0x5f, 0x55, 0x00})
	p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeSender, Target: &target, Limits: types.FrameGasLimits{Execution: 20000, State: 100000}})
	tx := signProof12714(t, p)
	if _, err := ValidateFrame8141Dependencies(cfg, db, h, tx, nil, false); err != nil {
		t.Fatal("ordinary body incorrectly isolated", err)
	}
	if db.GetState(target, types.Hash{}) != (types.Hash{}) {
		t.Fatal("prefix executed the body")
	}
	if _, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err != nil {
		t.Fatal(err)
	}
	if db.GetState(target, types.Hash{}) != (types.Hash{31: 1}) {
		t.Fatal("ordinary paid body did not execute")
	}
	p.Nonce = 1
	p.Frames = p.Frames[:2]
	p.Frames = append(p.Frames[:1], append([]types.Frame8141{{Mode: types.ModeVerify, Target: &target, Limits: types.FrameGasLimits{Execution: 5000}}}, p.Frames[1:]...)...)
	if _, err := ValidateFrame8141Dependencies(cfg, db, h, signProof12714(t, p), nil, false); err == nil {
		t.Fatal("unselected recent-root prefix admitted")
	}
}
