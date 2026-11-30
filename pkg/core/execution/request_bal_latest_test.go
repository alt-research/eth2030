package execution

import (
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

// EIP-7928 records queue slots under the ordinary read/write rules: an
// unchanged or restored write is a read, never a fabricated storage diff.
func TestLatest7928RequestQueueBALUsesStandardStorageRules(t *testing.T) {
	cfg := *config.TestConfig
	cfg.AmsterdamTime = nil
	db := state.NewMemoryStateDB()
	// slot 0: unchanged SSTORE; slot 1: actual change; slot 2: temporary
	// change restored; slot 3: metadata read; slot 4: queue-data read.
	code, err := hex.DecodeString("5f5f55600160015560096002555f600255600354506004545000")
	if err != nil {
		t.Fatal(err)
	}
	addresses := []types.Address{types.WithdrawalRequestAddress, types.ConsolidationRequestAddress}
	for _, address := range addresses {
		db.SetNonce(address, 1)
		db.SetCode(address, code)
	}
	list := new(bal.BlockAccessList)
	header := &types.Header{Number: big.NewInt(1), Time: 100, GasLimit: 30000000, BaseFee: big.NewInt(1)}
	_, err = FinalizeBlockExecution(&cfg, nil, db, header, nil, []*types.Receipt{{}, {}}, list)
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range addresses {
		found := false
		for _, entry := range list.Entries {
			if entry.Address != address {
				continue
			}
			found = true
			if entry.AccessIndex != 3 || len(entry.StorageChanges) != 1 || entry.StorageChanges[0].Slot != (types.Hash{31: 1}) || entry.StorageChanges[0].NewValue != (types.Hash{31: 1}) || !entry.StorageChanges[0].OldValue.IsZero() {
				t.Fatalf("wrong post-execution storage changes: %+v", entry)
			}
			reads := map[types.Hash]bool{}
			for _, read := range entry.StorageReads {
				reads[read.Slot] = true
				if !read.Value.IsZero() {
					t.Fatal("read not reconciled to pre-state", read)
				}
			}
			if len(reads) != 4 {
				t.Fatal("missing or duplicated unchanged/queue reads", entry.StorageReads)
			}
			for _, slot := range []byte{0, 2, 3, 4} {
				if !reads[types.Hash{31: slot}] {
					t.Fatal("missing read slot", slot)
				}
			}
		}
		if !found {
			t.Fatal("queue omitted from BAL", address)
		}
	}
}
