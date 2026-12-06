//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"os"
	"path/filepath"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
	leanpq "leanvm.org/go"
)

func save(dir, name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, e := f.Write(append(b, '\n'))
	return errors.Join(e, f.Sync(), f.Close())
}

func require(code []byte) []byte {
	dest := len(code) + 7
	return append(code, 0x61, byte(dest>>8), byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
}

func walletCode(verifier types.Address) []byte {
	code := append([]byte{0x60, 8, 0xb0, 0x5f, 0x54, 0x73}, verifier[:]...)
	code = require(append(code, 0xb4))
	return append(code, 0x60, 3, 0x5f, 0x5f, 0xaa)
}

type stimulus struct {
	Name            string        `json:"name"`
	Raw             string        `json:"raw"`
	ID              types.Hash    `json:"id"`
	Sender          types.Address `json:"sender"`
	Keys            []*big.Int    `json:"keys"`
	Sequence        uint64        `json:"sequence"`
	Accepted        bool          `json:"accepted"`
	AppValue        uint64        `json:"app_value"`
	AssertionStatus uint64        `json:"assertion_status"`
}

func generate(out string, rootSlot uint64) error {
	if rootSlot == 0 {
		return errors.New("root slot must be positive")
	}
	if err := leanpq.Setup(2); err != nil {
		return err
	}
	key, err := leanpq.GenerateSphincsSecretKey()
	if err != nil {
		return err
	}
	defer key.Close()
	pk, err := key.PublicKey()
	if err != nil {
		return err
	}
	verifiers := types.ProofClaimsVerifierAddresses()
	sender := types.Address(gethcrypto.Keccak256(pk[:])[12:])
	app, assertion, exception := types.HexToAddress("0xb03001"), types.HexToAddress("0xb03002"), types.HexToAddress("0xb03003")
	ecdsaKey, err := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
	if err != nil {
		return err
	}
	secpSender := types.Address(gethcrypto.PubkeyToAddress(ecdsaKey.PublicKey))
	curve := elliptic.P256()
	d := big.NewInt(7)
	x, y := curve.ScalarBaseMult(d.Bytes())
	p256key := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y}, D: d}
	pub := make([]byte, 64)
	x.FillBytes(pub[:32])
	y.FillBytes(pub[32:])
	var p256pk types.Hash
	copy(p256pk[12:], gethcrypto.Keccak256(pub)[12:])
	p256sender := types.Address(gethcrypto.Keccak256(pub)[12:])
	cfg := *config.TestConfigHogota
	cfg.ChainID = big.NewInt(1337)
	zero := uint64(0)
	cfg.Proof12714Time, cfg.Proof12714Revision, cfg.Proof12714Verifiers = &zero, types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
	cfg.EIP8250Time, cfg.EIP7906Time = &zero, &zero
	cfg.BogotaDevnet3 = config.BogotaDevnet3Revision
	if err := cfg.Validate(); err != nil {
		return err
	}
	alloc := config.ExecutionRequestContractAlloc()
	alloc[eips.BeaconRootAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.BeaconRootsRuntime()}
	alloc[eips.HistoryStorageAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.HistoryStorageRuntime()}
	alloc[types.BuilderDepositRequestAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.BuilderDepositRuntime()}
	var inhibitor types.Hash
	for i := range inhibitor {
		inhibitor[i] = 255
	}
	alloc[types.BuilderExitRequestAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.BuilderExitRuntime(), Storage: map[types.Hash]types.Hash{{}: inhibitor}}
	funds := new(big.Int).Exp(big.NewInt(10), big.NewInt(25), nil)
	alloc[sender] = config.GenesisAccount{Balance: new(big.Int).Set(funds), Code: walletCode(verifiers[2]), Storage: map[types.Hash]types.Hash{{}: types.Hash(pk)}}
	alloc[p256sender] = config.GenesisAccount{Balance: new(big.Int).Set(funds), Code: walletCode(verifiers[1]), Storage: map[types.Hash]types.Hash{{}: p256pk}}
	alloc[secpSender] = config.GenesisAccount{Balance: new(big.Int).Set(funds)}
	alloc[types.NonceManager8250] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: types.NonceManagerCode8250}
	alloc[types.RecentRootAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: types.RecentRootCode}
	alloc[types.FrameExpiryVerifier] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: types.FrameExpiryCode}
	alloc[app] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: []byte{0x5f, 0x35, 0x5f, 0x55, 0x5f, 0x5f, 0xa0, 0}}
	alloc[assertion] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: append(require([]byte{0x5f, 0x60, 1, 0xb6, 0x5f, 0x35, 0x14}), 0)}
	alloc[exception] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: []byte{0xfe}}
	names := []string{"secp-legacy", "keyed-store", "keyed-next", "single-use", "assert-revert", "assert-exception", "publish-root", "recent-root", "expiry-root", "p256", "final-keyed", "bad-proof", "wrong-key", "underfunded-proof", "proof-budget", "expired", "wrong-root", "non-suffix", "six-field-envelope"}
	rows := make([]stimulus, 0, len(names))
	appValue := uint64(0)
	for index, name := range names {
		keys := []*big.Int{big.NewInt(int64(index + 40))}
		seq := uint64(0)
		who := sender
		verifier := verifiers[2]
		public := types.Hash(pk)
		proofBytes := 7740
		proofGas := uint64(13300)
		if name == "secp-legacy" || name == "six-field-envelope" {
			keys = nil
			who = secpSender
			public = types.Hash{}
			copy(public[12:], who[:])
			proofBytes = 65
			proofGas = 3100
			verifier = verifiers[0]
		}
		if name == "p256" {
			who = p256sender
			public = p256pk
			proofBytes = 128
			proofGas = 7000
			verifier = verifiers[1]
		}
		if name == "keyed-store" || name == "keyed-next" {
			keys = []*big.Int{big.NewInt(42)}
		}
		if name == "keyed-next" {
			seq = 1
		}
		if name == "single-use" {
			keys = []*big.Int{big.NewInt(43), big.NewInt(44)}
			seq = math.MaxUint64
		}
		// Keep independent replay domains for every remaining accepted stimulus.
		if index >= 4 && name != "six-field-envelope" {
			keys = []*big.Int{big.NewInt(int64(index + 100))}
		}
		if name == "six-field-envelope" {
			seq = 1 // The accepted legacy-domain transaction consumed sequence 0.
		}
		data := make([]byte, 64+proofBytes)
		copy(data, public[:])
		value := uint64(index + 1)
		bodyData := make([]byte, 32)
		binary.BigEndian.PutUint64(bodyData[24:], value)
		frames := []types.Frame8141{{Mode: 3, Target: &verifier, Data: data, Limits: types.FrameGasLimits{Execution: proofGas}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000, State: uint64(len(keys)) * 97920}}, {Mode: 2, Target: &app, Data: bodyData, Limits: types.FrameGasLimits{Execution: 50000, State: 200000}}}
		assertData := make([]byte, 32)
		assertData[31] = byte(len(keys) + 1)
		assertFrame := types.Frame8141{Mode: 4, Target: &assertion, Data: assertData, Limits: types.FrameGasLimits{Execution: 10000}}
		if name == "assert-revert" {
			assertData[31] = 99
		}
		if name == "assert-exception" {
			assertFrame.Target = &exception
		}
		if name == "publish-root" {
			frames[2].Target = &types.RecentRootAddress
			frames[2].Data = make([]byte, 64)
			frames[2].Data[63] = 42
		}
		if name == "recent-root" || name == "expiry-root" || name == "wrong-root" {
			ref := types.RecentRootReference{Source: types.RecentRootSource(sender, types.Hash{}), Slot: rootSlot, Root: types.Hash{31: 42}}
			if name == "wrong-root" {
				ref.Root[31] = 43
			}
			frames = append(frames[:1], append([]types.Frame8141{{Mode: 1, Target: &types.RecentRootAddress, Data: ref.AppendTo(nil), Limits: types.FrameGasLimits{Execution: 15000}}}, frames[1:]...)...)
		}
		if name == "expiry-root" || name == "expired" {
			expiry := make([]byte, 8)
			if name != "expired" {
				binary.BigEndian.PutUint64(expiry, math.MaxUint64)
			}
			frames = append(frames[:1], append([]types.Frame8141{{Mode: 1, Target: &types.FrameExpiryVerifier, Data: expiry, Limits: types.FrameGasLimits{Execution: 5000}}}, frames[1:]...)...)
		}
		frames = append(frames, assertFrame)
		if name == "assert-revert" || name == "assert-exception" {
			frames = append(frames, assertFrame)
		}
		if name == "underfunded-proof" {
			frames[0].Limits.Execution--
		}
		if name == "proof-budget" {
			frames[0].Limits.Execution = 60000
		}
		if name == "non-suffix" {
			frames = append(frames, frames[2])
		}
		makeTx := func() (*types.Transaction, error) {
			fees := types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(2)}
			if name == "six-field-envelope" {
				p := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: who, Nonce: seq, Frames: frames, Fees: fees}
				p, err := p.WithProofClaimsRevision(types.LatestProofClaimsRevision)
				if err != nil {
					return nil, err
				}
				return types.NewFrameTransactionClaims(p), nil
			}
			return types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: who, NonceKeys: keys, NonceSeq: seq, Frames: frames, Fees: fees}), nil
		}
		tx, err := makeTx()
		if err != nil {
			return err
		}
		p := tx.Inner().(*types.FrameTx8141).ProofProfile12714()
		hash, err := p.SigningHash()
		if err != nil {
			return err
		}
		switch name {
		case "secp-legacy", "six-field-envelope":
			sig, err := gethcrypto.Sign(hash[:], ecdsaKey)
			if err != nil {
				return err
			}
			data[64] = sig[64]
			copy(data[65:], sig[:64])
		case "p256":
			r, s, err := ecdsa.Sign(rand.Reader, p256key, hash[:])
			if err != nil {
				return err
			}
			if s.Cmp(new(big.Int).Rsh(new(big.Int).Set(curve.Params().N), 1)) > 0 {
				s.Sub(curve.Params().N, s)
			}
			r.FillBytes(data[64:96])
			s.FillBytes(data[96:128])
			copy(data[128:], pub)
		default:
			sig, err := key.Sign([32]byte(hash))
			if err != nil {
				return err
			}
			copy(data[64:], sig[:])
		}
		if name == "bad-proof" {
			data[len(data)-1] ^= 1
		}
		if name == "wrong-key" {
			data[0] ^= 1
		}
		// The constructor owns its inputs; rebuild from the newly signed frames.
		frames[0].Data = bytes.Clone(data)
		tx, err = makeTx()
		if err != nil {
			return err
		}
		if err := tx.BindProofClaimsAtRevision(types.LatestProofClaimsRevision); err != nil {
			return err
		}
		raw, err := tx.EncodeRLP()
		if err != nil {
			return err
		}
		accepted := index < 11
		assertStatus := uint64(1)
		if name == "assert-revert" || name == "assert-exception" {
			assertStatus = 0
		}
		if accepted && assertStatus == 1 && name != "publish-root" {
			appValue = value
		}
		rows = append(rows, stimulus{Name: name, Raw: "0x" + hex.EncodeToString(raw), ID: tx.Hash(), Sender: who, Keys: keys, Sequence: seq, Accepted: accepted, AppValue: appValue, AssertionStatus: assertStatus})
	}
	accounts := map[string]any{}
	for addr, a := range alloc {
		storage := map[string]string{}
		for k, v := range a.Storage {
			storage[k.Hex()] = v.Hex()
		}
		accounts[addr.Hex()] = map[string]any{"balance": a.Balance.String(), "nonce": a.Nonce, "code": "0x" + hex.EncodeToString(a.Code), "storage": storage}
	}
	genesis := &config.Genesis{Config: &cfg, GasLimit: 30000000, Difficulty: new(big.Int), BaseFee: big.NewInt(1), Alloc: alloc}
	if err := config.ValidateGenesis(genesis); err != nil {
		return err
	}
	root := config.ComputeGenesisStateRoot(alloc)
	header := genesis.ToBlock().Header()
	header.Root = root
	block := genesis.ToBlock().WithHeader(header)
	if err := os.Mkdir(out, 0700); err != nil {
		return err
	}
	if err := save(out, "el-genesis.json", map[string]any{"config": cfg, "timestamp": "0x0", "gasLimit": "0x1c9c380", "difficulty": "0x0", "baseFeePerGas": "0x1", "alloc": accounts}); err != nil {
		return err
	}
	if err := save(out, "transactions.json", rows); err != nil {
		return err
	}
	return save(out, "manifest.json", map[string]any{"profile": "bogota-devnet3-proof-keyed-assert-recent-v1", "genesis_hash": block.Hash(), "genesis_state_root": root, "sender": sender, "public_key": types.Hash(pk), "app": app, "root_source": types.RecentRootSource(sender, types.Hash{}), "root_slot": rootSlot, "sdk": "17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b", "proof_revision": types.LatestProofClaimsRevision, "private_aggregation": false, "secret_keys_exported": false})
}
