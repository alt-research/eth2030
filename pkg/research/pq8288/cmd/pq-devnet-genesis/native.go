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
	if o.transactions == 0 {
		o.transactions = 1
	}
	if o.transactions > 256 {
		return errors.New("at most 256 pre-signed workload transactions")
	}
	if o.wallets == 0 {
		o.wallets = 1
	}
	if o.wallets > 16 || o.wallets > o.transactions {
		return errors.New("require 1 to 16 wallets, with at least one transaction per wallet")
	}
	if o.eligibleExit && o.transactions < 2 {
		return errors.New("eligible exit requires a separately delayed final transaction")
	}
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
	walletKeys := []*leanpq.SphincsSecretKey{wallet}
	walletSenders := []types.Address{sender}
	walletPublic := [][32]byte{public}
	for index := uint64(1); index < o.wallets; index++ {
		key, err := leanpq.GenerateSphincsSecretKey()
		if err != nil {
			return err
		}
		defer key.Close()
		public, err := key.PublicKey()
		if err != nil {
			return err
		}
		var address types.Address
		if _, err := rand.Read(address[:]); err != nil {
			return err
		}
		alloc[address] = config.GenesisAccount{Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(25), nil), Code: bytes.Clone(code), Storage: map[types.Hash]types.Hash{{}: types.Hash(public)}}
		walletKeys, walletSenders, walletPublic = append(walletKeys, key), append(walletSenders, address), append(walletPublic, public)
	}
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
	walletFrameCount := len(transaction.Frames)
	var expectedRequests [][]byte
	var exitFrame *types.Frame8141
	var exitRequest []byte
	var exitPublic string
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
			frame := types.Frame8141{Mode: types.ModeSender, Target: &address, Value: big.NewInt(1), Limits: types.FrameGasLimits{Execution: 500000, State: 1000000}, Data: append(bytes.Clone(record), signature[:]...)}
			request := append([]byte{byte(role + 7)}, record...)
			if role == 2 && o.eligibleExit {
				// This isolated validator never proposes or attests. Its only
				// XMSS signature is the durably reserved exit above; no VC gets
				// this disposable key. The run must disclose its offline duties.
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
				exitPublic = "0x" + hex.EncodeToString(public[:])
				credentials := make([]byte, 32)
				credentials[0], credentials[31] = 1, 0xee
				validator, err := json.Marshal(map[string]any{"pubkey": exitPublic, "vrf_root": "0x" + hex.EncodeToString(root[:]), "withdrawal_credentials": "0x" + hex.EncodeToString(credentials), "balance": uint64(32000000000)})
				if err != nil {
					return err
				}
				keys.Validators = append(keys.Validators, validator)
				exitFrame, exitRequest = &frame, request
			} else {
				transaction.Frames = append(transaction.Frames, frame)
				expectedRequests = append(expectedRequests, request)
			}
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
	first := map[string]any{"raw": "0x" + hex.EncodeToString(wire), "id": tx.Hash(), "sender": sender, "app": app, "expected_storage_value": "0x07", "expected_requests": expectedRequests}
	if err := save(o.output, "transaction.json", first); err != nil {
		return err
	}
	// SLH-DSA is stateless: each distinct nonce gets its own genuine signature.
	// The three one-time XMSS request signatures occur only in transaction zero.
	if o.transactions > 1 {
		workload := []map[string]any{first}
		for nonce := uint64(1); nonce < o.transactions; nonce++ {
			next := *transaction
			walletIndex := nonce % o.wallets
			next.Nonce, next.Sender = nonce/o.wallets, walletSenders[walletIndex]
			next.Frames = append([]types.Frame8141(nil), transaction.Frames[:walletFrameCount]...)
			next.Frames[0].Data = bytes.Clone(transaction.Frames[0].Data)
			copy(next.Frames[0].Data[:32], walletPublic[walletIndex][:])
			requests := [][]byte{}
			if exitFrame != nil && nonce == o.transactions-1 {
				next.Frames = append(next.Frames, *exitFrame)
				requests = append(requests, exitRequest)
			}
			message, err := next.SigningHash()
			if err != nil {
				return err
			}
			signature, err := walletKeys[walletIndex].Sign([32]byte(message))
			if err != nil {
				return err
			}
			copy(next.Frames[0].Data[64:], signature[:])
			wire, err := next.Encode()
			if err != nil {
				return err
			}
			tx := types.NewFrameTransaction12714(&next)
			if err := tx.BindPQ8288(); err != nil {
				return err
			}
			workload = append(workload, map[string]any{"raw": "0x" + hex.EncodeToString(wire), "id": tx.Hash(), "sender": next.Sender, "app": app, "expected_storage_value": "0x07", "expected_requests": requests})
		}
		if err := save(o.output, "transactions.json", workload); err != nil {
			return err
		}
	}
	receipt := map[string]any{"profile": cfg.PQ8288, "genesis_hash": block.Hash(), "genesis_state_root": root, "validator_count": len(keys.Validators), "genesis_time": o.genesisTime, "note": "Public bootstrap artifacts; consensus keys remain never-signed. Disposable request keys are distinct and never loaded by a VC."}
	if o.wallets > 1 {
		receipt["wallet_senders"] = walletSenders
	}
	if exitPublic != "" {
		receipt["exit_validator_pubkey"], receipt["exit_transaction_index"] = exitPublic, o.transactions-1
		receipt["exit_validator_index"] = len(keys.Validators) - 1
		receipt["exit_only_validator_never_signs_consensus"] = true
	}
	return save(o.output, "receipt.json", receipt)
}
