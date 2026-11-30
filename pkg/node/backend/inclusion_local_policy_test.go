package backend

import (
	"bytes"
	"fmt"
	"io"
	"math/big"
	"runtime"
	"sync"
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
	t.Run("short reads fill a complete seed", func(t *testing.T) {
		seed := bytes.Repeat([]byte{0x5a}, 32)
		backend.ilEntropy = &oneByteEntropyReader{Reader: bytes.NewReader(seed)}
		got := backend.GetInclusionList()
		backend.ilEntropy = bytes.NewReader(seed)
		want := backend.GetInclusionList()
		if len(got.Transactions) == 0 || fmt.Sprint(got.Transactions) != fmt.Sprint(want.Transactions) {
			t.Fatal("short entropy read selected with a partially filled seed")
		}
		backend.ilEntropy = bytes.NewReader(entropy[:31])
		if got := backend.GetInclusionList(); got.Transactions == nil || len(got.Transactions) != 0 {
			t.Fatal("partial entropy failure produced an inclusion list")
		}
	})
	t.Run("concurrent requests consume independent complete seeds", func(t *testing.T) {
		backend.ilEntropy = &oneByteEntropyReader{Reader: bytes.NewReader(entropy)}
		start := make(chan struct{})
		results := make(chan [][]byte, 16)
		var wg sync.WaitGroup
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				results <- backend.GetInclusionList().Transactions
			}()
		}
		close(start)
		wg.Wait()
		close(results)
		got := make(map[string]int)
		for list := range results {
			got[fmt.Sprint(list)]++
		}
		want := make(map[string]int)
		backend.ilEntropy = bytes.NewReader(entropy)
		for i := 0; i < 16; i++ {
			want[fmt.Sprint(backend.GetInclusionList().Transactions)]++
		}
		if len(got) < 2 || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatal("concurrent GetIL mixed entropy between requests")
		}
	})
}

type oneByteEntropyReader struct{ io.Reader }

func (r *oneByteEntropyReader) Read(p []byte) (int, error) {
	// Force interleaving so removing the request-wide entropy lock is detected
	// even without the race detector, rather than depending on timing luck.
	runtime.Gosched()
	if len(p) > 1 {
		p = p[:1]
	}
	return r.Reader.Read(p)
}
