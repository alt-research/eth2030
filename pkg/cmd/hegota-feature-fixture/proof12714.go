package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"os"
	"path/filepath"
)

func proofFixture(o options) (*types.Transaction, error) {
	requested := o.name
	legacy := o
	legacy.profile = "base"
	if requested == "canonical-paymaster" {
		legacy.name = "sponsored-store"
	}
	if requested == "pure-forbidden" || requested == "pure-valid" || requested == "lean-kat" || requested == "lean-invalid" || requested == "p256" {
		legacy.name = "store"
	}
	tx, err := fixture(legacy)
	if err != nil {
		return nil, err
	}
	f := tx.Inner().(*types.FrameTx8141)
	secp := types.HexToAddress("0x1001")
	proofs := make([]types.Frame8141, len(f.Signatures))
	for i, sig := range f.Signatures {
		signer := f.Sender
		if sig.Signer != nil {
			signer = *sig.Signer
		}
		data := make([]byte, 129)
		copy(data[12:32], signer[:])
		proofs[i] = types.Frame8141{Mode: types.ModeProof12714, Target: &secp, Data: data, Limits: types.FrameGasLimits{Execution: 3100}}
	}
	extra := 0
	if requested == "pure-forbidden" || requested == "pure-valid" {
		a := types.HexToAddress("0x7411")
		if requested == "pure-valid" {
			a = types.HexToAddress("0x7412")
		}
		data := make([]byte, 64)
		data[0] = 1
		proofs = append([]types.Frame8141{{Mode: types.ModeProof12714, Target: &a, Data: data, Limits: types.FrameGasLimits{Execution: 6000}}}, proofs...)
		extra = 1
	}
	var p256key *ecdsa.PrivateKey
	if requested == "lean-kat" || requested == "lean-invalid" {
		data, err := readProofKAT()
		if err != nil {
			return nil, err
		}
		var request struct {
			Transaction string `json:"transaction"`
		}
		if err := json.Unmarshal(data, &request); err != nil {
			return nil, err
		}
		raw, err := hex.DecodeString(request.Transaction[2:])
		if err != nil {
			return nil, err
		}
		known, err := types.DecodeProof12714(raw)
		if err != nil {
			return nil, err
		}
		f := known.Frames[0]
		f.Limits.Execution = 13300
		if requested == "lean-invalid" {
			f.Data[len(f.Data)-1] ^= 1
		}
		proofs = append([]types.Frame8141{f}, proofs...)
		extra = 1
	}
	if requested == "p256" {
		curve := elliptic.P256()
		d := big.NewInt(7)
		x, y := curve.ScalarBaseMult(d.Bytes())
		p256key = &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y}, D: d}
		data := make([]byte, 192)
		x.FillBytes(data[128:160])
		y.FillBytes(data[160:])
		copy(data[12:32], gethcrypto.Keccak256(data[128:])[12:])
		a := types.HexToAddress("0x1002")
		proofs = append([]types.Frame8141{{Mode: types.ModeProof12714, Target: &a, Data: data, Limits: types.FrameGasLimits{Execution: 7000}}}, proofs...)
		extra = 1
	}

	verify := 0
	for i := range f.Frames {
		if f.Frames[i].Mode == types.ModeVerify && (f.Frames[i].Flags&3) != 0 {
			f.Frames[i].Data = []byte{byte(verify + extra)}
			verify++
		}
	}
	if requested == "canonical-paymaster" {
		f.Frames[1].Target = &paymaster
		f.Frames[1].Limits.Execution = 30000
	}
	p := &types.FrameProof12714{ChainID: f.ChainID, Nonce: f.Nonce, Sender: f.Sender, Frames: append(proofs, f.Frames...), Fees: f.Fees, BlobVersionedHashes: f.BlobVersionedHashes}
	digest, err := p.SigningHash()
	if err != nil {
		return nil, err
	}
	if p256key != nil {
		r, s, err := ecdsa.Sign(rand.Reader, p256key, digest[:])
		if err != nil {
			return nil, err
		}
		n := p256key.Params().N
		if s.Cmp(new(big.Int).Rsh(new(big.Int).Set(n), 1)) > 0 {
			s.Sub(n, s)
		}
		r.FillBytes(p.Frames[0].Data[64:96])
		s.FillBytes(p.Frames[0].Data[96:128])
	}

	for i := extra; i < len(proofs); i++ {
		key, _ := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", i-extra+1))
		sig, err := gethcrypto.Sign(digest[:], key)
		if err != nil {
			return nil, err
		}
		p.Frames[i].Data[64] = sig[64]
		copy(p.Frames[i].Data[65:], sig[:64])
	}
	if requested == "bad-signature" {
		p.Frames[0].Data[65] ^= 1
	}
	if len(proofs) == 0 {
		return nil, errors.New("proof fixture has no signature")
	}
	return types.NewFrameTransaction12714(p), nil
}

func readProofKAT() ([]byte, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		path := filepath.Join(dir, "specs/hegota/experiments/m0-m1/cases/lean-kat.json")
		if data, err := os.ReadFile(path); err == nil {
			return data, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, errors.New("pinned leanSPHINCS case not found")
		}
		dir = parent
	}
}
