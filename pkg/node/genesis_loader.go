package node

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"

	coreconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/types"
)

// genesisJSON is the JSON-decodable representation of a genesis.json file
// as produced by Kurtosis devnet tooling (compatible with geth genesis format).
type genesisJSON struct {
	Config     chainConfigJSON             `json:"config"`
	Nonce      uint64JSON                  `json:"nonce"`
	Timestamp  uint64JSON                  `json:"timestamp"`
	ExtraData  hexBytes                    `json:"extraData"`
	GasLimit   uint64JSON                  `json:"gasLimit"`
	Difficulty *bigIntJSON                 `json:"difficulty"`
	MixHash    hashJSON                    `json:"mixHash"`
	Coinbase   addressJSON                 `json:"coinbase"`
	Alloc      map[string]allocAccountJSON `json:"alloc"`
	BaseFee    *bigIntJSON                 `json:"baseFeePerGas"`
}

// chainConfigJSON is the JSON-decodable form of coreconfig.ChainConfig.
type chainConfigJSON struct {
	GlamsterdamTime          *uint64     `json:"glamsterdamTime"`
	HegotaTime               *uint64     `json:"hegotaTime"`
	ExperimentalLegacyFrames bool        `json:"experimentalLegacyFrames"`
	ExperimentalAATx         bool        `json:"experimentalAATx"`
	ExperimentalLocalTx      bool        `json:"experimentalLocalTx"`
	DepositContractAddress   addressJSON `json:"depositContractAddress"`
	RequireRequestPredeploys bool        `json:"requireRequestPredeploys"`

	ChainID *bigIntJSON `json:"chainId"`

	HomesteadBlock      *bigIntJSON `json:"homesteadBlock"`
	EIP150Block         *bigIntJSON `json:"eip150Block"`
	EIP155Block         *bigIntJSON `json:"eip155Block"`
	EIP158Block         *bigIntJSON `json:"eip158Block"`
	ByzantiumBlock      *bigIntJSON `json:"byzantiumBlock"`
	ConstantinopleBlock *bigIntJSON `json:"constantinopleBlock"`
	PetersburgBlock     *bigIntJSON `json:"petersburgBlock"`
	IstanbulBlock       *bigIntJSON `json:"istanbulBlock"`
	BerlinBlock         *bigIntJSON `json:"berlinBlock"`
	LondonBlock         *bigIntJSON `json:"londonBlock"`

	TerminalTotalDifficulty *bigIntJSON `json:"terminalTotalDifficulty"`

	ShanghaiTime                 *uint64                              `json:"shanghaiTime"`
	CancunTime                   *uint64                              `json:"cancunTime"`
	PragueTime                   *uint64                              `json:"pragueTime"`
	AmsterdamTime                *uint64                              `json:"amsterdamTime"`
	GlamsterdanTime              *uint64                              `json:"glamsterdanTime"`
	EIP8141ReservedNonceKeysTime *uint64                              `json:"eip8141ReservedNonceKeysTime"`
	EIP8250Time                  *uint64                              `json:"eip8250Time"`
	EIP8151Time                  *uint64                              `json:"eip8151Time"`
	EIP8298Time                  *uint64                              `json:"eip8298Time"`
	EIP7906Time                  *uint64                              `json:"eip7906Time"`
	EIP8504Time                  *uint64                              `json:"eip8504Time"`
	EIP8298DeferredTime          *uint64                              `json:"eip8298DeferredTime"`
	EIP8298Revision              string                               `json:"eip8298Revision"`
	PQ8288                       *coreconfig.PQ8288Config             `json:"pq8288"`
	Dependency8288               *coreconfig.Dependency8288Config     `json:"dependency8288"`
	BogotaDevnet3                string                               `json:"bogotaDevnet3"`
	Proof12714Revision           string                               `json:"proof12714Revision"`
	Proof12714Time               *uint64                              `json:"proof12714Time"`
	Proof12714Verifiers          *coreconfig.Proof12714VerifierConfig `json:"proof12714Verifiers"`
	HogotaTime                   *uint64                              `json:"hogotaTime"`
	BogotaTime                   *uint64                              `json:"bogotaTime"`
	SSZBlockTime                 *uint64                              `json:"sszBlockTime"`
	IPlusTime                    *uint64                              `json:"iPlusTime"`
	OsakaTime                    *uint64                              `json:"osakaTime"`
	BPO1Time                     *uint64                              `json:"bpo1Time"`
	BPO2Time                     *uint64                              `json:"bpo2Time"`
	BlobScheduleConfig           *coreconfig.BlobScheduleConfig       `json:"blobSchedule"`
	PQRegistration               *coreconfig.PQRegistrationConfig     `json:"pqRegistration"`
	PQDraft                      *pqDraftJSON                         `json:"pqDraft"`
	BinaryOverlayTime            *uint64                              `json:"binaryOverlayTime"`
	BinaryConversionTime         *uint64                              `json:"binaryConversionTime"`
	BinaryConversionStride       int                                  `json:"binaryConversionStride"`
	EIP7864FinalHashTime         *uint64                              `json:"eip7864FinalHashTime"`
}

type pqDraftJSON struct {
	Time       *uint64            `json:"time"`
	SigRecover pqDraftAddressJSON `json:"sigRecover"`
	MLDSA      pqDraftAddressJSON `json:"mldsa"`
	MLDSAETH   pqDraftAddressJSON `json:"mldsaEth"`
}

type pqDraftAddressJSON types.Address

func (a *pqDraftAddressJSON) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	raw, err := hex.DecodeString(strings.TrimPrefix(value, "0x"))
	if err != nil || len(raw) != len(types.Address{}) {
		return fmt.Errorf("pqDraft: expected an exact 20-byte hex address")
	}
	copy(a[:], raw)
	return nil
}

// allocAccountJSON is an account in the genesis alloc.
type allocAccountJSON struct {
	Balance string            `json:"balance"`
	Code    hexBytes          `json:"code"`
	Nonce   uint64JSON        `json:"nonce"`
	Storage map[string]string `json:"storage"`
}

// bigIntJSON wraps big.Int for JSON decoding from a decimal or hex string.
type bigIntJSON struct{ *big.Int }

func (b *bigIntJSON) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// Also handle plain number.
		var n json.Number
		if err2 := json.Unmarshal(data, &n); err2 != nil {
			return fmt.Errorf("bigIntJSON: %w", err)
		}
		b.Int = new(big.Int)
		_, ok := b.Int.SetString(n.String(), 10)
		if !ok {
			return fmt.Errorf("bigIntJSON: invalid number %s", n)
		}
		return nil
	}
	b.Int = new(big.Int)
	if len(s) >= 2 && s[:2] == "0x" {
		_, ok := b.Int.SetString(s[2:], 16)
		if !ok {
			return fmt.Errorf("bigIntJSON: invalid hex %s", s)
		}
	} else {
		_, ok := b.Int.SetString(s, 10)
		if !ok {
			return fmt.Errorf("bigIntJSON: invalid decimal %s", s)
		}
	}
	return nil
}

// uint64JSON decodes a decimal or hex-string uint64.
type uint64JSON uint64

func (u *uint64JSON) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// Plain number.
		var n uint64
		if err2 := json.Unmarshal(data, &n); err2 != nil {
			return fmt.Errorf("uint64JSON: %w", err)
		}
		*u = uint64JSON(n)
		return nil
	}
	if len(s) >= 2 && s[:2] == "0x" {
		n := new(big.Int)
		n.SetString(s[2:], 16)
		*u = uint64JSON(n.Uint64())
	} else {
		n := new(big.Int)
		n.SetString(s, 10)
		*u = uint64JSON(n.Uint64())
	}
	return nil
}

// addressJSON decodes a 0x-prefixed 20-byte hex string into types.Address.
type addressJSON struct{ types.Address }

func (a *addressJSON) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("addressJSON: %w", err)
	}
	if len(s) >= 2 && s[:2] == "0x" {
		s = s[2:]
	}
	b := make([]byte, 20)
	if _, err := fmt.Sscanf(s, "%x", &b); err != nil {
		return fmt.Errorf("addressJSON: invalid address %q", s)
	}
	copy(a.Address[:], b)
	return nil
}

// hashJSON decodes a 0x-prefixed 32-byte hex string into types.Hash.
type hashJSON struct{ types.Hash }

func (h *hashJSON) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("hashJSON: %w", err)
	}
	if len(s) >= 2 && s[:2] == "0x" {
		s = s[2:]
	}
	b := make([]byte, 32)
	if _, err := fmt.Sscanf(s, "%x", &b); err != nil {
		return fmt.Errorf("hashJSON: invalid hash %q", s)
	}
	copy(h.Hash[:], b)
	return nil
}

// hexBytes decodes a 0x-prefixed hex string into []byte.
type hexBytes []byte

func (h *hexBytes) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	if len(s) < 2 || s[:2] != "0x" {
		*h = []byte(s)
		return nil
	}
	b, err := hex.DecodeString(s[2:])
	if err != nil {
		return fmt.Errorf("invalid genesis hex bytes: %w", err)
	}
	*h = b
	return nil
}

// loadGenesisFile reads a genesis.json file and converts it to a coreconfig.Genesis.
// Fork override timestamps from config are applied on top of the file values.
func loadGenesisFile(cfg *Config) (*coreconfig.Genesis, error) {
	data, err := os.ReadFile(cfg.GenesisPath)
	if err != nil {
		return nil, fmt.Errorf("read genesis file %s: %w", cfg.GenesisPath, err)
	}

	var gj genesisJSON
	if err := json.Unmarshal(data, &gj); err != nil {
		return nil, fmt.Errorf("decode genesis file: %w", err)
	}

	chainCfg := &coreconfig.ChainConfig{}
	if gj.Config.ChainID != nil {
		chainCfg.ChainID = gj.Config.ChainID.Int
	}
	if gj.Config.HomesteadBlock != nil {
		chainCfg.HomesteadBlock = gj.Config.HomesteadBlock.Int
	}
	if gj.Config.EIP150Block != nil {
		chainCfg.EIP150Block = gj.Config.EIP150Block.Int
	}
	if gj.Config.EIP155Block != nil {
		chainCfg.EIP155Block = gj.Config.EIP155Block.Int
	}
	if gj.Config.EIP158Block != nil {
		chainCfg.EIP158Block = gj.Config.EIP158Block.Int
	}
	if gj.Config.ByzantiumBlock != nil {
		chainCfg.ByzantiumBlock = gj.Config.ByzantiumBlock.Int
	}
	if gj.Config.ConstantinopleBlock != nil {
		chainCfg.ConstantinopleBlock = gj.Config.ConstantinopleBlock.Int
	}
	if gj.Config.PetersburgBlock != nil {
		chainCfg.PetersburgBlock = gj.Config.PetersburgBlock.Int
	}
	if gj.Config.IstanbulBlock != nil {
		chainCfg.IstanbulBlock = gj.Config.IstanbulBlock.Int
	}
	if gj.Config.BerlinBlock != nil {
		chainCfg.BerlinBlock = gj.Config.BerlinBlock.Int
	}
	if gj.Config.LondonBlock != nil {
		chainCfg.LondonBlock = gj.Config.LondonBlock.Int
	}
	if gj.Config.TerminalTotalDifficulty != nil {
		chainCfg.TerminalTotalDifficulty = gj.Config.TerminalTotalDifficulty.Int
	}
	chainCfg.ShanghaiTime = gj.Config.ShanghaiTime
	chainCfg.CancunTime = gj.Config.CancunTime
	chainCfg.PragueTime = gj.Config.PragueTime
	chainCfg.DepositContractAddress = gj.Config.DepositContractAddress.Address
	chainCfg.RequireRequestPredeploys = gj.Config.RequireRequestPredeploys
	chainCfg.AmsterdamTime = gj.Config.AmsterdamTime
	chainCfg.GlamsterdanTime, err = resolveForkAliases("glamsterdam", gj.Config.GlamsterdamTime, gj.Config.GlamsterdanTime)
	if err != nil {
		return nil, err
	}
	chainCfg.EIP8250Time, chainCfg.EIP8151Time = gj.Config.EIP8250Time, gj.Config.EIP8151Time
	chainCfg.EIP8141ReservedNonceKeysTime = gj.Config.EIP8141ReservedNonceKeysTime
	chainCfg.EIP8298Time, chainCfg.EIP7906Time, chainCfg.EIP8504Time = gj.Config.EIP8298Time, gj.Config.EIP7906Time, gj.Config.EIP8504Time
	chainCfg.EIP8298DeferredTime = gj.Config.EIP8298DeferredTime
	chainCfg.EIP8298Revision = gj.Config.EIP8298Revision
	chainCfg.PQRegistration = gj.Config.PQRegistration
	chainCfg.PQ8288 = gj.Config.PQ8288
	chainCfg.Dependency8288 = gj.Config.Dependency8288
	chainCfg.BogotaDevnet3 = gj.Config.BogotaDevnet3
	chainCfg.Proof12714Revision = gj.Config.Proof12714Revision
	chainCfg.Proof12714Time, chainCfg.Proof12714Verifiers = gj.Config.Proof12714Time, gj.Config.Proof12714Verifiers
	chainCfg.HogotaTime, err = resolveForkAliases("bogota", gj.Config.BogotaTime, gj.Config.HegotaTime, gj.Config.HogotaTime)
	if err != nil {
		return nil, err
	}
	chainCfg.ExperimentalLegacyFrames = gj.Config.ExperimentalLegacyFrames
	chainCfg.ExperimentalAATx = gj.Config.ExperimentalAATx
	chainCfg.ExperimentalLocalTx = gj.Config.ExperimentalLocalTx
	chainCfg.SSZBlockTime = gj.Config.SSZBlockTime
	chainCfg.IPlusTime = gj.Config.IPlusTime
	chainCfg.OsakaTime = gj.Config.OsakaTime
	chainCfg.BPO1Time = gj.Config.BPO1Time
	chainCfg.BPO2Time = gj.Config.BPO2Time
	chainCfg.BlobScheduleConfig = gj.Config.BlobScheduleConfig
	chainCfg.EIP7864FinalHashTime = gj.Config.EIP7864FinalHashTime
	chainCfg.BinaryOverlayTime = gj.Config.BinaryOverlayTime
	chainCfg.BinaryConversionTime = gj.Config.BinaryConversionTime
	chainCfg.BinaryConversionStride = gj.Config.BinaryConversionStride
	if draft := gj.Config.PQDraft; draft != nil {
		chainCfg.PQDraft = &coreconfig.PQDraftConfig{
			Time: draft.Time, SigRecover: types.Address(draft.SigRecover),
			MLDSA: types.Address(draft.MLDSA), MLDSAETH: types.Address(draft.MLDSAETH),
		}
	}

	// Apply fork override timestamps from CLI flags.
	applyForkOverrides(chainCfg, cfg)
	if err := chainCfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid genesis fork schedule: %w", err)
	}

	// Resolve network ID.
	networkID := cfg.NetworkID
	if networkID == 0 && chainCfg.ChainID != nil {
		networkID = chainCfg.ChainID.Uint64()
	}
	_ = networkID // passed to node later; stored in Config

	// Parse genesis alloc.
	alloc := make(coreconfig.GenesisAlloc, len(gj.Alloc))
	for addrStr, acc := range gj.Alloc {
		var addr types.Address
		if len(addrStr) >= 2 && addrStr[:2] == "0x" {
			addrStr = addrStr[2:]
		}
		addrBytes := make([]byte, 20)
		if _, err := fmt.Sscanf(addrStr, "%x", &addrBytes); err == nil {
			copy(addr[:], addrBytes)
		}
		bal := parseBalance(acc.Balance)

		// Parse storage slots (hex string -> hex string).
		var storage map[types.Hash]types.Hash
		if len(acc.Storage) > 0 {
			storage = make(map[types.Hash]types.Hash, len(acc.Storage))
			for slotStr, valStr := range acc.Storage {
				slot := types.HexToHash(slotStr)
				val := types.HexToHash(valStr)
				storage[slot] = val
			}
		}

		alloc[addr] = coreconfig.GenesisAccount{
			Balance: bal,
			Code:    acc.Code,
			Nonce:   uint64(acc.Nonce),
			Storage: storage,
		}
	}

	difficulty := new(big.Int)
	if gj.Difficulty != nil {
		difficulty = gj.Difficulty.Int
	}

	var baseFee *big.Int
	if gj.BaseFee != nil {
		baseFee = gj.BaseFee.Int
	}

	genesis := &coreconfig.Genesis{
		Config:     chainCfg,
		Nonce:      uint64(gj.Nonce),
		Timestamp:  uint64(gj.Timestamp),
		ExtraData:  gj.ExtraData,
		GasLimit:   uint64(gj.GasLimit),
		Difficulty: difficulty,
		MixHash:    gj.MixHash.Hash,
		Coinbase:   gj.Coinbase.Address,
		Alloc:      alloc,
		BaseFee:    baseFee,
	}
	if err := genesis.ValidatePQGenesisRequests(); err != nil {
		return nil, err
	}
	return genesis, nil
}

// parseBalance parses a balance string that may be decimal ("12345") or
// 0x-prefixed hex ("0x2FAF080"). Returns zero for empty or invalid input.
func parseBalance(s string) *big.Int {
	n := new(big.Int)
	if s == "" {
		return n
	}
	if len(s) >= 2 && (s[:2] == "0x" || s[:2] == "0X") {
		n.SetString(s[2:], 16)
	} else {
		n.SetString(s, 10)
	}
	return n
}

// applyForkOverrides overwrites ChainConfig fork timestamps with CLI override
// values when set.
func applyForkOverrides(c *coreconfig.ChainConfig, cfg *Config) {
	if cfg.GlamsterdamOverride != nil {
		c.GlamsterdanTime = cfg.GlamsterdamOverride
	}
	if cfg.HogotaOverride != nil {
		c.HogotaTime = cfg.HogotaOverride
	}
	if cfg.IPlusOverride != nil {
		c.IPlusTime = cfg.IPlusOverride
	}
}

// resolveForkAliases preserves old genesis files but rejects ambiguous schedules.
func resolveForkAliases(name string, times ...*uint64) (*uint64, error) {
	var selected *uint64
	for _, value := range times {
		if value == nil {
			continue
		}
		if selected != nil && *selected != *value {
			return nil, fmt.Errorf("conflicting %s fork timestamps", name)
		}
		v := *value
		selected = &v
	}
	return selected, nil
}
