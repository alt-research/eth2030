package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/framewallet"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/core/vm"
)

const consensusProfile = "eip8288-7188434f-pq780d3d1f-il-v1"

type publicValidator struct {
	PublicKey             types.Hash `json:"pubkey"`
	VRFRoot               types.Hash `json:"vrf_root"`
	WithdrawalCredentials types.Hash `json:"withdrawal_credentials"`
	Balance               uint64     `json:"balance"`
}
type publicWallet struct {
	Address     types.Address `json:"address"`
	PublicKey   types.Hash    `json:"public_key"`
	RecoveryKey types.Hash    `json:"recovery_key"`
	Kind        string        `json:"kind"` // dependency or proof; their immutable code differs.
}
type publicInput struct {
	Profile    string            `json:"profile"`
	SDK        string            `json:"sdk_revision"`
	ChainID    uint64            `json:"chain_id"`
	Validators []publicValidator `json:"validators"`
	Wallets    []publicWallet    `json:"wallets"`
}

func nativeConfig(chainID uint64) *config.ChainConfig {
	c := *config.TestConfigHogota
	c.ChainID = new(big.Int).SetUint64(chainID)
	z := uint64(0)
	c.Proof12714Time, c.EIP8141ReservedNonceKeysTime, c.EIP8250Time, c.EIP7906Time = &z, &z, &z, &z
	c.Proof12714Revision = types.LatestProofClaimsRevision
	c.Proof12714Verifiers = config.ProofClaimsVerifiers()
	c.DepositContractAddress = types.DepositContractAddress
	c.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &z, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex), Requests: config.PQRequestsNativeProfile, InclusionLists: config.NativePQInclusionListsProfile}
	return &c
}
func buildGenesis(in publicInput) (*config.Genesis, error) {
	if in.Profile != consensusProfile || in.SDK != dependency8288.LeanVMRevision || in.ChainID == 0 || in.ChainID >= 1<<31 || len(in.Validators) < 8 || len(in.Validators) > 4096 || len(in.Wallets) == 0 || len(in.Wallets) > 64 {
		return nil, errors.New("explicit native profile, SDK, chain and bounded funded validator/wallet inputs required")
	}
	seen := make(map[types.Hash]bool)
	for _, v := range in.Validators {
		if v.PublicKey == (types.Hash{}) || v.VRFRoot == (types.Hash{}) || seen[v.PublicKey] || v.Balance < 32_000_000_000 || v.Balance > 2_048_000_000_000 {
			return nil, errors.New("invalid/duplicate native validator key, root or balance")
		}
		seen[v.PublicKey] = true
	}
	cfg := nativeConfig(in.ChainID)
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	alloc := config.ExecutionRequestContractAlloc()
	put := func(address types.Address, code []byte) {
		alloc[address] = config.GenesisAccount{Balance: new(big.Int), Nonce: 1, Code: code}
	}
	put(eips.BeaconRootAddress, eips.BeaconRootsRuntime())
	put(eips.HistoryStorageAddress, eips.HistoryStorageRuntime())
	put(types.BuilderDepositRequestAddress, eips.BuilderDepositRuntime())
	put(types.BuilderExitRequestAddress, eips.BuilderExitRuntime())
	var inhibitor types.Hash
	for i := range inhibitor {
		inhibitor[i] = 255
	}
	exit := alloc[types.BuilderExitRequestAddress]
	exit.Storage = map[types.Hash]types.Hash{{}: inhibitor}
	alloc[types.BuilderExitRequestAddress] = exit
	for address, account := range config.NativePQGenesisRequestContractAlloc() {
		alloc[address] = account
	}
	put(types.NonceManager8250, types.NonceManagerCode8250)
	put(types.RecentRootAddress, types.RecentRootCode)
	put(types.FrameExpiryVerifier, types.FrameExpiryCode)
	precompiles := vm.SelectPrecompiles(vm.ForkRules{IsHomestead: true, IsByzantium: true, IsIstanbul: true, IsBerlin: true, IsCancun: true, IsPrague: true, IsOsaka: true, IsAmsterdam: true, IsGlamsterdan: true})
	for _, w := range in.Wallets {
		_, collision := alloc[w.Address]
		if _, exists := precompiles[w.Address]; exists {
			collision = true
		}
		if collision || w.Address == (types.Address{}) || w.PublicKey == (types.Hash{}) || (w.Kind != "dependency" && w.Kind != "proof") {
			return nil, errors.New("wallet address/key/kind is invalid or collides with another account")
		}
		for _, address := range []types.Address{cfg.Proof12714Verifiers.Secp256k1, cfg.Proof12714Verifiers.P256, cfg.Proof12714Verifiers.LeanSPHINCS, types.PQGenesisXMSSVerifierAddress(), types.SystemAddress} {
			if address == w.Address {
				return nil, errors.New("wallet collides with a protocol address")
			}
		}
		code := framewallet.DependencyRuntime8288()
		if w.Kind == "proof" {
			code = framewallet.Runtime()
		}
		alloc[w.Address] = config.GenesisAccount{Balance: new(big.Int).Exp(big.NewInt(10), big.NewInt(25), nil), Nonce: 1, Code: code, Storage: map[types.Hash]types.Hash{{}: w.PublicKey, {31: 1}: w.RecoveryKey}}
	}
	g := &config.Genesis{Config: cfg, GasLimit: 30_000_000, Difficulty: new(big.Int), BaseFee: big.NewInt(1), Alloc: alloc}
	if err := config.ValidateGenesis(g); err != nil {
		return nil, err
	}
	return g, nil
}
func emptyListRoot(depth int) types.Hash {
	var root [32]byte
	for i := 0; i < depth; i++ {
		var pair [64]byte
		copy(pair[:32], root[:])
		copy(pair[32:], root[:])
		root = sha256.Sum256(pair[:])
	}
	var pair [64]byte
	copy(pair[:32], root[:])
	return types.Hash(sha256.Sum256(pair[:]))
}
func generateGenesis(input, output string, genesisTime uint64) error {
	var in publicInput
	if err := readJSON(input, &in); err != nil {
		return err
	}
	g, err := buildGenesis(in)
	if err != nil {
		return err
	}
	if err := os.Mkdir(output, 0700); err != nil {
		return err
	}
	block := g.SetupGenesisBlock(state.NewMemoryStateDB())
	h := block.Header()
	if h.Root != config.ComputeGenesisStateRoot(g.Alloc) {
		return errors.New("actual genesis allocation/root disagree")
	}
	accounts := make(map[string]any)
	for address, account := range g.Alloc {
		storage := make(map[string]string)
		for k, v := range account.Storage {
			storage[k.Hex()] = v.Hex()
		}
		accounts[address.Hex()] = map[string]any{"balance": account.Balance.String(), "nonce": fmt.Sprintf("0x%x", account.Nonce), "code": "0x" + hex.EncodeToString(account.Code), "storage": storage}
	}
	if err := save(filepath.Join(output, "el-genesis.json"), map[string]any{"config": g.Config, "timestamp": "0x0", "gasLimit": "0x1c9c380", "difficulty": "0x0", "baseFeePerGas": "0x1", "alloc": accounts}); err != nil {
		return err
	}
	header := map[string]any{"parent_hash": h.ParentHash, "fee_recipient": h.Coinbase, "state_root": h.Root, "receipts_root": h.ReceiptHash, "logs_bloom": "0x" + hex.EncodeToString(make([]byte, 256)), "prev_randao": h.MixDigest, "block_number": "0", "gas_limit": "30000000", "gas_used": "0", "timestamp": "0", "extra_data": "0x", "base_fee_per_gas": "1", "block_hash": block.Hash(), "transactions_root": emptyListRoot(20), "withdrawals_root": emptyListRoot(4), "blob_gas_used": "0", "excess_blob_gas": "0"}
	if err := save(filepath.Join(output, "cl-input.json"), map[string]any{"genesis_time": genesisTime, "eth1_block_hash": block.Hash(), "execution_payload_header": header, "validators": in.Validators}); err != nil {
		return err
	}
	return save(filepath.Join(output, "receipt.json"), map[string]any{"profile": consensusProfile, "sdk_revision": dependency8288.LeanVMRevision, "source": commit, "chain_id": in.ChainID, "genesis_time": genesisTime, "el_block_hash": block.Hash(), "el_state_root": h.Root, "validators": len(in.Validators), "wallets": in.Wallets, "dependency_proof_hash": h.DependencyProofHash, "block_deps_hash": h.BlockDepsHash})
}
