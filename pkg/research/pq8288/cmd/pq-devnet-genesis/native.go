//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/pqrequests"
	"github.com/eth2030/eth2030/core/types"
	leanpq "leanvm.org/go"
)

func save(directory, name string, value any) error {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(directory, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(append(encoded, '\n'))
	return errors.Join(writeErr, f.Sync(), f.Close())
}

func emptyListRoot(depth int) string {
	var root [32]byte
	for i := 0; i < depth; i++ {
		root = sha256.Sum256(append(append([]byte{}, root[:]...), root[:]...))
	}
	return "0x" + hex.EncodeToString(sha256Bytes(append(root[:], make([]byte, 32)...)))
}
func sha256Bytes(input []byte) []byte { hash := sha256.Sum256(input); return hash[:] }

func generate(o options) error {
	file, err := os.Open(o.keys)
	if err != nil {
		return err
	}
	defer file.Close()
	var keys struct {
		ChainID     uint64            `json:"chain_id"`
		NeverSigned bool              `json:"never_signed"`
		Validators  []json.RawMessage `json:"validators"`
	}
	data, err := io.ReadAll(io.LimitReader(file, 1<<20))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	if !keys.NeverSigned || keys.ChainID == 0 || keys.ChainID >= 1<<31 || len(keys.Validators) == 0 {
		return errors.New("require fresh public PQ key manifest")
	}
	if err := os.Mkdir(o.output, 0700); err != nil {
		return err
	}
	cfg := *config.TestConfigHogota
	cfg.ChainID = new(big.Int).SetUint64(keys.ChainID)
	zero := uint64(0)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.PQ8288 = &config.PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &zero, Requests: config.PQRequestsGenesisProfile}
	alloc := config.ExecutionRequestContractAlloc()
	alloc[eips.BeaconRootAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.BeaconRootsRuntime()}
	alloc[eips.HistoryStorageAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.HistoryStorageRuntime()}
	alloc[types.BuilderDepositRequestAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.BuilderDepositRuntime()}
	inhibitor := types.Hash{}
	for i := range inhibitor {
		inhibitor[i] = 255
	}
	alloc[types.BuilderExitRequestAddress] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: eips.BuilderExitRuntime(), Storage: map[types.Hash]types.Hash{{}: inhibitor}}
	for address, account := range config.PQGenesisRequestContractAlloc() {
		alloc[address] = account
	}
	wallet, err := leanpq.GenerateSphincsSecretKey()
	if err != nil {
		return err
	}
	defer wallet.Close()
	public, err := wallet.PublicKey()
	if err != nil {
		return err
	}
	var sender, app types.Address
	if _, err := rand.Read(sender[:]); err != nil {
		return err
	}
	if _, err := rand.Read(app[:]); err != nil {
		return err
	}
	verifier := cfg.Proof12714Verifiers.LeanSPHINCS
	// Trusted key at slot zero, canonical signing hash TXPARAM(8), HASCLAIM,
	// then explicit sender/payment approval. Same production opcodes as native acceptance.
	code := append([]byte{0x60, 8, 0xb0, 0x5f, 0x54, 0x73}, verifier[:]...)
	code = append(code, 0xb4)
	code = append(code, 0x60, byte(len(code)+6), 0x57, 0x5f, 0x5f, 0xfd, 0x5b, 0x60, 3, 0x5f, 0x5f, 0xaa)
	alloc[sender] = config.GenesisAccount{Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(25), nil), Code: code, Storage: map[types.Hash]types.Hash{{}: types.Hash(public)}}
	alloc[app] = config.GenesisAccount{Balance: new(big.Int), Code: []byte{0x60, 7, 0x5f, 0x55, 0}}
	transaction := &types.FrameProof12714{ChainID: cfg.ChainID, Sender: sender, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(2)}, Frames: []types.Frame8141{
		{Mode: types.ModeProofClaims75fa, Target: &verifier, Data: make([]byte, 64+7740), Limits: types.FrameGasLimits{Execution: 13300}},
		{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
		{Mode: types.ModeSender, Target: &app, Limits: types.FrameGasLimits{Execution: 30000, State: 200000}},
	}}
	transaction, err = transaction.WithProofClaimsRevision(types.LatestProofClaimsRevision)
	if err != nil {
		return err
	}
	var expectedRequests [][]byte
	for role, address := range types.PQGenesisRequestAddresses() {
		key, err := leanpq.GenerateXmssSecretKey()
		if err != nil {
			return err
		}
		err = func() error {
			defer key.Close()
			public, err := key.PublicKey()
			if err != nil {
				return err
			}
			record := make([]byte, [3]int{96, 64, 32}[role])
			copy(record, public[:])
			if len(record) >= 64 {
				record[32] = 1
				record[63] = 0xee
			}
			if len(record) >= 96 {
				var seed [32]byte
				if _, err := rand.Read(seed[:]); err != nil {
					return err
				}
				vrf, err := leanpq.VrfKeyFromSeed(seed, 0, 1<<20)
				clear(seed[:])
				if err != nil {
					return err
				}
				defer vrf.Close()
				root, err := vrf.Root()
				if err != nil {
					return err
				}
				copy(record[64:], root[:])
			}
			message, err := pqrequests.PQGenesisOwnershipMessage(cfg.ChainID, address, record)
			if err != nil {
				return err
			}
			// These disposable request keys are separate from all consensus keys.
			// Persist the one reserved message before signing once at leaf zero.
			if err := save(o.output, fmt.Sprintf("request-history-%d.json", role), map[string]any{"pubkey": "0x" + hex.EncodeToString(public[:]), "leaf": 0, "message": message, "purpose": "private bootstrap request; key never imported by a VC"}); err != nil {
				return err
			}
			signature, err := key.Sign([32]byte(message), 0)
			if err != nil {
				return err
			}
			transaction.Frames = append(transaction.Frames, types.Frame8141{Mode: types.ModeSender, Target: &address, Value: big.NewInt(1), Limits: types.FrameGasLimits{Execution: 500000, State: 1000000}, Data: append(bytes.Clone(record), signature[:]...)})
			expectedRequests = append(expectedRequests, append([]byte{byte(role + 7)}, record...))
			return nil
		}()
		if err != nil {
			return err
		}
	}
	copy(transaction.Frames[0].Data, public[:])
	message, err := transaction.SigningHash()
	if err != nil {
		return err
	}
	signature, err := wallet.Sign([32]byte(message))
	if err != nil {
		return err
	}
	copy(transaction.Frames[0].Data[64:], signature[:])
	wire, err := transaction.Encode()
	if err != nil {
		return err
	}
	tx := types.NewFrameTransaction12714(transaction)
	if err := tx.BindPQ8288(); err != nil {
		return err
	}
	genesis := &config.Genesis{Config: &cfg, GasLimit: 30000000, Difficulty: new(big.Int), BaseFee: big.NewInt(1), Alloc: alloc}
	if err := config.ValidateGenesis(genesis); err != nil {
		return err
	}
	root := config.ComputeGenesisStateRoot(alloc)
	block := genesis.ToBlock().WithHeader(func() *types.Header { h := genesis.ToBlock().Header(); h.Root = root; return h }())
	// SetupGenesisBlock computes the same root while preserving the available
	// empty dependency proof. The public hash must be the actual native genesis.
	if block.Header().Root != root {
		return errors.New("genesis state construction failed")
	}
	accounts := make(map[string]any)
	for address, account := range alloc {
		storage := make(map[string]string)
		for k, v := range account.Storage {
			storage[k.Hex()] = v.Hex()
		}
		accounts[address.Hex()] = map[string]any{"balance": account.Balance.String(), "nonce": account.Nonce, "code": "0x" + hex.EncodeToString(account.Code), "storage": storage}
	}
	if err := save(o.output, "el-genesis.json", map[string]any{"config": &cfg, "timestamp": "0x0", "gasLimit": "0x1c9c380", "difficulty": "0x0", "baseFeePerGas": "0x1", "alloc": accounts}); err != nil {
		return err
	}
	h := block.Header()
	header := map[string]any{"parent_hash": h.ParentHash, "fee_recipient": h.Coinbase, "state_root": root, "receipts_root": h.ReceiptHash, "logs_bloom": "0x" + hex.EncodeToString(make([]byte, 256)), "prev_randao": h.MixDigest, "block_number": "0", "gas_limit": "30000000", "gas_used": "0", "timestamp": "0", "extra_data": "0x", "base_fee_per_gas": "1", "block_hash": block.Hash(), "transactions_root": emptyListRoot(20), "withdrawals_root": emptyListRoot(4), "blob_gas_used": "0", "excess_blob_gas": "0"}
	if err := save(o.output, "cl-input.json", map[string]any{"genesis_time": o.genesisTime, "eth1_block_hash": block.Hash(), "execution_payload_header": header, "validators": keys.Validators}); err != nil {
		return err
	}
	if err := save(o.output, "transaction.json", map[string]any{"raw": "0x" + hex.EncodeToString(wire), "id": tx.Hash(), "sender": sender, "app": app, "expected_storage_value": "0x07", "expected_requests": expectedRequests}); err != nil {
		return err
	}
	return save(o.output, "receipt.json", map[string]any{"profile": cfg.PQ8288, "genesis_hash": block.Hash(), "genesis_state_root": root, "validator_count": len(keys.Validators), "genesis_time": o.genesisTime, "note": "Public bootstrap artifacts; consensus keys remain never-signed. Disposable request keys are distinct and never loaded by a VC."})
}
