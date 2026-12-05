package execution

import (
	"bytes"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func pqRegistrationFixture(t *testing.T) (*config.ChainConfig, *state.MemoryStateDB, *types.Header) {
	t.Helper()
	cfg := *config.TestConfig
	at := uint64(100)
	cfg.PQRegistration = &config.PQRegistrationConfig{Profile: config.PQRegistrationHeze2f, Time: &at,
		ValidatorAddress: types.HexToAddress("0x8483000000000000000000000000000000000001"),
		BuilderAddress:   types.HexToAddress("0x8483000000000000000000000000000000000002")}
	db := newBuilderRequestTestState()
	if err := eips.ApplyPQRegistrationGenesis(db, cfg.PQRegistration.ValidatorAddress, cfg.PQRegistration.BuilderAddress); err != nil {
		t.Fatal(err)
	}
	h := builderRequestHeader()
	h.Time = at
	return &cfg, db, h
}

func TestPQRegistrationMandatoryQueuesAndAtomicFinalization(t *testing.T) {
	for _, profile := range []string{config.PQRegistrationHeze2f, config.PQRegistrationDraftEdba} {
		for _, queue := range []string{"validator", "builder"} {
			for _, failure := range []string{"missing", "revert"} {
				t.Run(fmt.Sprintf("%s/%s/%s", profile, queue, failure), func(t *testing.T) {
					cfg, db, h := pqRegistrationFixture(t)
					cfg.PQRegistration.Profile = profile
					address := cfg.PQRegistration.ValidatorAddress
					if queue == "builder" {
						address = cfg.PQRegistration.BuilderAddress
					}
					if failure == "missing" {
						db.SetCode(address, nil)
					} else {
						db.SetCode(address, []byte{0x5f, 0x5f, 0xfd})
					}
					before := db.GetRoot()
					h.Time = 99
					if _, err := ProcessRequests(cfg, db, h); err != nil {
						t.Fatal(err)
					}
					if db.GetState(cfg.PQRegistration.ValidatorAddress, types.Hash{}) == (types.Hash{}) {
						t.Fatal("prefork queue drained")
					}
					// Snapshot after the successful pre-fork builder calls.
					before = db.GetRoot()
					h.Time = 100
					recipient := types.HexToAddress("0xabcd")
					_, err := FinalizeBlockExecution(cfg, nil, db, h, []*types.Withdrawal{{Address: recipient, Amount: 123}}, nil, nil)
					v, b, _ := cfg.PQRegistration.RequestTypes()
					kind := v
					if queue == "builder" {
						kind = b
					}
					if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("request type %d", kind)) {
						t.Fatalf("invalid block accepted: %v", err)
					}
					if db.GetRoot() != before || db.GetBalance(recipient).Sign() != 0 {
						t.Fatalf("withdrawal or earlier queue change survived failure: root=%s before=%s balance=%s validator=%v builder=%v", db.GetRoot(), before, db.GetBalance(recipient), db.StorageSnapshot(cfg.PQRegistration.ValidatorAddress), db.StorageSnapshot(cfg.PQRegistration.BuilderAddress))
					}
				})
			}
		}
	}
}

func TestPQRegistrationRealContractsFeeAndInhibitor(t *testing.T) {
	cfg, db, h := pqRegistrationFixture(t)
	sender := types.HexToAddress("0x123456")
	db.AddBalance(sender, big.NewInt(1000000000000000000))
	for _, address := range []types.Address{cfg.PQRegistration.ValidatorAddress, cfg.PQRegistration.BuilderAddress} {
		out, err := callBuilderContract(t, db, cfg, h, sender, address, nil, new(big.Int))
		if err != nil || new(big.Int).SetBytes(out).Cmp(big.NewInt(500000000000000)) != 0 {
			t.Fatalf("prefork fee %x %v", out, err)
		}
		before := db.GetRoot()
		for _, input := range [][]byte{nil, {1}, make([]byte, 2484), make([]byte, 2516)} {
			if _, err := callBuilderContract(t, db, cfg, h, sender, address, input, big.NewInt(500000000000000)); err == nil {
				t.Fatalf("invalid calldata/proof accepted: %d", len(input))
			}
			if db.GetRoot() != before {
				t.Fatal("reverted registration altered state")
			}
		}
		// A prefork count never increases the initial post-fork fee.
		db.SetState(address, types.BytesToHash([]byte{1}), types.BytesToHash([]byte{255, 255}))
	}
	h.GasLimit = 1 // System execution is independent of block gas accounting.
	if reqs, err := ProcessRequests(cfg, db, h); err != nil || len(reqs) != 0 {
		t.Fatalf("activation: %v %v", reqs, err)
	}
	if h.GasUsed != 0 {
		t.Fatal("protocol gas charged to block")
	}
	for _, address := range []types.Address{cfg.PQRegistration.ValidatorAddress, cfg.PQRegistration.BuilderAddress} {
		fee, err := callBuilderContract(t, db, cfg, h, sender, address, nil, new(big.Int))
		if err != nil || new(big.Int).SetBytes(fee).Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("first call did not discard prefork excess: %x %v", fee, err)
		}
		evm, err := newSystemEVM(cfg, nil, db, h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = executeSystemCall(evm, db, address, []byte{1}, nil); err != nil {
			t.Fatal(err)
		}
		if _, err = callBuilderContract(t, db, cfg, h, sender, address, nil, new(big.Int)); err == nil {
			t.Fatal("inhibited fee getter accepted")
		}
		if _, err = executeSystemCall(evm, db, address, nil, nil); err != nil {
			t.Fatal(err)
		}
		fee, err = callBuilderContract(t, db, cfg, h, sender, address, nil, new(big.Int))
		if err != nil || !bytes.Equal(fee, types.BytesToHash([]byte{1}).Bytes()) {
			t.Fatalf("reenable: %x %v", fee, err)
		}
	}
}

// This prestate models records already admitted by the contract. Actual PoP
// admission is tested separately: this test isolates the specified FIFO layout
// and 1,024-record system-call cap without reusing any signing leaf.
func seedPQRegistrationQueue(db state.StateDB, address types.Address, size, count int) []byte {
	records := make([]byte, 0, size*count)
	stride := (size-20+31)/32 + 1
	for i := 0; i < count; i++ {
		record := make([]byte, size)
		for j := range record {
			record[j] = byte(i*7 + j)
		}
		records = append(records, record...)
		base := uint64(4 + i*stride)
		db.SetState(address, types.BytesToHash(new(big.Int).SetUint64(base).Bytes()), types.BytesToHash(record[:20]))
		for j := 20; j < size; j += 32 {
			end := j + 32
			if end > size {
				end = size
			}
			var slot types.Hash
			copy(slot[:], record[j:end])
			db.SetState(address, types.BytesToHash(new(big.Int).SetUint64(base+1+uint64((j-20)/32)).Bytes()), slot)
		}
	}
	db.SetState(address, types.BytesToHash([]byte{3}), types.BytesToHash(new(big.Int).SetInt64(int64(count)).Bytes()))
	return records
}
func TestPQRegistrationBothProfilesFIFOAndDrainCap(t *testing.T) {
	for _, profile := range []string{config.PQRegistrationHeze2f, config.PQRegistrationDraftEdba} {
		t.Run(profile, func(t *testing.T) {
			cfg, db, h := pqRegistrationFixture(t)
			cfg.PQRegistration.Profile = profile
			validator := seedPQRegistrationQueue(db, cfg.PQRegistration.ValidatorAddress, 132, 1025)
			builder := seedPQRegistrationQueue(db, cfg.PQRegistration.BuilderAddress, 100, 1025)
			h.GasLimit = 1
			reqs, err := ProcessRequests(cfg, db, h)
			v, b, _ := cfg.PQRegistration.RequestTypes()
			if err != nil || len(reqs) != 2 {
				t.Fatalf("first drain: %v count=%d", err, len(reqs))
			}
			if reqs[0].Type != v || reqs[1].Type != b || !bytes.Equal(reqs[0].Data, validator[:1024*132]) || !bytes.Equal(reqs[1].Data, builder[:1024*100]) {
				t.Fatal("profile tags, FIFO or cap differ")
			}
			reqs, err = ProcessRequests(cfg, db, h)
			if err != nil || len(reqs) != 2 || !bytes.Equal(reqs[0].Data, validator[1024*132:]) || !bytes.Equal(reqs[1].Data, builder[1024*100:]) {
				t.Fatalf("second drain: %v", err)
			}
			reqs, err = ProcessRequests(cfg, db, h)
			if err != nil || len(reqs) != 0 {
				t.Fatalf("empty queue: %v", err)
			}
		})
	}
}
