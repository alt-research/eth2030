package backend

import (
	"bytes"
	"fmt"
	"math/big"
	"testing"

	coreconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/txpool"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestNativeGetILDiversityAndEntropyFailure(t *testing.T) {
	node := newTestBackendNode(t)
	db := state.NewMemoryStateDB()
	pool := txpool.New(txpool.DefaultConfig(), db)
	cfg := *coreconfig.TestConfig
	cfg.ChainID = big.NewInt(1337)
	pool.SetForkRules(&cfg, 100)
	pool.SetBaseFee(big.NewInt(1000000000))
	canonical := make(map[string]bool)
	for i := 1; i <= 64; i++ {
		key, err := gethcrypto.HexToECDSA(fmt.Sprintf("%064x", i))
		if err != nil {
			t.Fatal(err)
		}
		from := gethcrypto.PubkeyToAddress(key.PublicKey)
		db.AddBalance(types.Address(from), big.NewInt(1000000000000000000))
		signed, err := gethtypes.SignTx(gethtypes.NewTx(&gethtypes.DynamicFeeTx{ChainID: cfg.ChainID, Gas: 100000, GasFeeCap: big.NewInt(2000000000), GasTipCap: big.NewInt(1000000000), To: &from, Data: bytes.Repeat([]byte{byte(i)}, 300)}), gethtypes.LatestSignerForChainID(cfg.ChainID), key)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := signed.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		tx, err := types.DecodeTxRLP(raw)
		if err != nil {
			t.Fatal(err)
		}
		if err := pool.AddRemote(tx); err != nil {
			t.Fatal(err)
		}
		canonical[string(raw)] = true
	}
	node.txPool = pool
	backend := NewEngineBackend(node)
	t.Cleanup(backend.Close)
	var entropy []byte
	for i := byte(1); i <= 16; i++ {
		seed := [32]byte{i}
		entropy = append(entropy, seed[:]...)
	}
	backend.ilEntropy = bytes.NewReader(entropy)
	union := make(map[string]bool)
	for i := 0; i < 16; i++ {
		list := backend.GetInclusionList()
		size := 0
		for _, raw := range list.Transactions {
			if !canonical[string(raw)] {
				t.Fatal("GetIL changed independently signed canonical bytes")
			}
			size += len(raw)
			union[string(raw)] = true
		}
		if size > eips.MaxBytesPerInclusionList || len(list.Transactions) == 0 {
			t.Fatal("native selection lost byte bound or all candidates")
		}
	}
	if len(union) < 56 {
		t.Fatal("native backend still shares a fixed fee-order subset", len(union))
	}
	// Exhaustion is deterministic and must not fall back to correlated ordering.
	list := backend.GetInclusionList()
	if list.Transactions == nil || len(list.Transactions) != 0 {
		t.Fatal("entropy failure did not return an explicit empty local list")
	}
	if len(pool.PendingFlat()) != 64 {
		t.Fatal("local selection mutated the pool")
	}
}
