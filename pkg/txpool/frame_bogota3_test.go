package txpool

import (
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/execution"
	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestBogota3PoolProofKeyedRootRevalidation(t *testing.T) {
	for _, legacyRead := range []bool{false, true} {
		t.Run(map[bool]string{false: "keys-only", true: "legacy-read"}[legacyRead], func(t *testing.T) {
			pool, db, base := framePoolFixture(t)
			cfg := *config.TestConfigHogota
			zero, activation := uint64(0), uint64(100)
			cfg.Proof12714Time, cfg.Proof12714Revision, cfg.Proof12714Verifiers = &zero, types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
			cfg.EIP8250Time, cfg.EIP7906Time = &activation, &zero
			pool.SetForkRules(&cfg, 100)
			slot := uint64(1)
			pool.Reset(db, &types.Header{Time: 100, Number: big.NewInt(1), SlotNumber: &slot, GasLimit: 30000000, BaseFee: big.NewInt(1)})
			db.SetNonce(types.NonceManager8250, 1)
			db.SetCode(types.NonceManager8250, types.NonceManagerCode8250)
			db.SetNonce(base.Sender, 55)
			if legacyRead {
				db.SetCode(base.Sender, []byte{0x60, 0x0c, 0xb0, 0x50, 0x60, 3, 0x5f, 0x5f, 0xaa})
			}
			ref := types.RecentRootReference{Slot: 1, Root: types.Hash{31: 7}}
			db.SetCode(types.RecentRootAddress, types.RecentRootCode)
			db.SetState(types.RecentRootAddress, ref.StorageKey(), ref.EntryHash())
			makeTx := func(key int64, fee, tip int64) *types.Transaction {
				data := make([]byte, 129)
				copy(data[12:32], base.Sender[:])
				frames := []types.Frame8141{{Mode: 3, Target: &cfg.Proof12714Verifiers.Secp256k1, Data: data, Limits: types.FrameGasLimits{Execution: 3100}}, {Mode: 1, Target: &types.RecentRootAddress, Data: ref.AppendTo(nil), Limits: types.FrameGasLimits{Execution: 20000}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000, State: 97920}}, {Mode: 4, Limits: types.FrameGasLimits{Execution: 1000}}}
				tx := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: cfg.ChainID, Sender: base.Sender, NonceKeys: []*big.Int{big.NewInt(key)}, Frames: frames, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(fee), MaxPriorityFeePerGas: big.NewInt(tip)}})
				p := tx.Inner().(*types.FrameTx8141).ProofProfile12714()
				digest, _ := p.SigningHash()
				private, _ := gethcrypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
				sig, err := gethcrypto.Sign(digest[:], private)
				if err != nil {
					t.Fatal(err)
				}
				p.Frames[0].Data[64] = sig[64]
				copy(p.Frames[0].Data[65:], sig[:64])
				return types.NewFrameTransaction12714(p)
			}
			first := makeTx(42, 2000000, 2)
			if err := pool.AddRemote(first); err != nil {
				t.Fatal(err)
			}
			legacyDep := execution.FrameDependency{Address: base.Sender, Kind: execution.FrameNonceDependency}
			rootDep := execution.FrameDependency{Address: types.RecentRootAddress, Kind: execution.FrameStorageDependency, Slot: ref.StorageKey()}
			nonceDep := execution.FrameDependency{Address: types.NonceManager8250, Kind: execution.FrameStorageDependency, Slot: types.NonceSlot8250(base.Sender, big.NewInt(42))}
			v := pool.lookup.frameValidations[first.Hash()]
			if _, ok := v.Dependencies[legacyDep]; ok != legacyRead {
				t.Fatal("legacy nonce dependency differs")
			}
			for _, dep := range []execution.FrameDependency{rootDep, nonceDep} {
				if _, ok := v.Dependencies[dep]; !ok {
					t.Fatal("missing composition dependency", dep)
				}
			}
			if err := pool.AddRemote(makeTx(43, 4000000, 4)); err == nil {
				t.Fatal("disjoint key replaced pending sender")
			}
			next := makeTx(42, 4000000, 4)
			if err := pool.AddRemote(next); err != nil {
				t.Fatal(err)
			}
			if pool.Get(first.Hash()) != nil || pool.PendingCount() != 1 || pool.QueuedCount() != 0 {
				t.Fatal("replacement identity corrupted")
			}
			before := pool.lookup.frameValidations[next.Hash()]
			db.SetNonce(base.Sender, 56)
			pool.Reset(db)
			if pool.Get(next.Hash()) == nil || (pool.lookup.frameValidations[next.Hash()] != before) != legacyRead {
				t.Fatal("legacy dependency revalidation differs")
			}
			db.SetState(types.RecentRootAddress, ref.StorageKey(), types.Hash{})
			pool.Reset(db)
			if pool.Count() != 0 || len(pool.lookup.frameDependencies) != 0 {
				t.Fatal("orphaned recent root retained")
			}
			db.SetState(types.RecentRootAddress, ref.StorageKey(), ref.EntryHash())
			if err := pool.AddRemote(next); err != nil {
				t.Fatal("restored root readmission", err)
			}
			db.SetState(types.NonceManager8250, nonceDep.Slot, types.Hash{31: 1})
			pool.Reset(db)
			if pool.Count() != 0 {
				t.Fatal("consumed key retained")
			}
			db.SetState(types.NonceManager8250, nonceDep.Slot, types.Hash{})
			if err := pool.AddRemote(next); err != nil {
				t.Fatal(err)
			}
			pool.SetForkRules(&cfg, 99)
			pool.Reset(db)
			if pool.Count() != 0 {
				t.Fatal("fork rollback retained keyed PROOF")
			}
		})
	}
}
