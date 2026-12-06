package execution

import (
	"math"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/bal"
	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/gaspool"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func bogota3Fixture(t *testing.T, keys ...int64) (*types.FrameProof12714, *state.MemoryStateDB, *config.ChainConfig, *types.Header) {
	t.Helper()
	p, db, cfg, h := proofFixture12714(t)
	z := uint64(0)
	cfg.Proof12714Revision, cfg.Proof12714Verifiers = types.LatestProofClaimsRevision, config.ProofClaimsVerifiers()
	cfg.EIP8250Time, cfg.EIP7906Time = &z, &z
	p.Frames[0].Mode, p.Frames[0].Target = 3, &cfg.Proof12714Verifiers.Secp256k1
	p.Frames[1].Data = nil
	p.Frames[1].Limits.State = uint64(len(keys)) * types.KeyedNonceFirstUseStateGas8250
	var nonceKeys []*big.Int
	for _, k := range keys {
		nonceKeys = append(nonceKeys, big.NewInt(k))
	}
	native := types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: p.ChainID, Sender: p.Sender, NonceKeys: nonceKeys, Frames: p.Frames, Fees: p.Fees})
	p = native.Inner().(*types.FrameTx8141).ProofProfile12714()
	db.SetNonce(types.NonceManager8250, 1)
	db.SetCode(types.NonceManager8250, types.NonceManagerCode8250)
	slot := uint64(10)
	h.SlotNumber = &slot
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	return p, db, cfg, h
}

// Require a truthy EVM stack top, using a calculated jump destination.
func bogota3Require(code []byte) []byte {
	dest := len(code) + 8
	return append(code, 0x61, byte(dest>>8), byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x00, 0x5b)
}

func TestBogota3RealProofKeyedAssertionRollback(t *testing.T) {
	for _, name := range []string{"success", "revert", "exception", "approve", "static-write", "bad-proof"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, h := bogota3Fixture(t, 42)
			body, assertion := types.Address{18: 0x90, 19: 1}, types.Address{18: 0x90, 19: 2}
			db.SetCode(body, []byte{0x60, 7, 0x5f, 0x55, 0x5f, 0x5f, 0xa0, 0})
			// The final diff has the body slot and the consumed NONCE_MANAGER slot.
			code := bogota3Require([]byte{0x5f, 0x60, 1, 0xb6, 0x60, 2, 0x14})
			switch name {
			case "revert":
				code = []byte{0x5f, 0x5f, 0xfd}
			case "exception":
				code = []byte{0xfe}
			case "approve":
				code = []byte{0x5f, 0x5f, 0x60, 3, 0xaa}
			case "static-write":
				code = []byte{0x60, 8, 0x5f, 0x55}
			}
			db.SetCode(assertion, code)
			p.Frames = append(p.Frames, types.Frame8141{Mode: 2, Target: &body, Limits: types.FrameGasLimits{Execution: 30000, State: 97920}}, types.Frame8141{Mode: 4, Target: &assertion, Limits: types.FrameGasLimits{Execution: 10000}}, types.Frame8141{Mode: 4, Target: &assertion, Limits: types.FrameGasLimits{Execution: 10000}})
			tx := signProof12714(t, p)
			if name == "bad-proof" {
				p.Frames[0].Data[65] ^= 1
				tx = types.NewFrameTransaction12714(p)
			}
			cfg.BindProofTransaction(tx, h.Time)
			db.SetTxContext(tx.Hash(), 0)
			before := db.GetRoot()
			balance := new(big.Int).Set(db.GetBalance(p.Sender))
			gp := new(gaspool.GasPool).AddGas(h.GasLimit)
			tracker := bal.NewTracker()
			r, used, err := ApplyTransactionWithBAL(cfg, db, h, tx, gp, tracker)
			if name == "bad-proof" {
				if err == nil || r != nil || db.GetRoot() != before || gp.Gas() != h.GasLimit {
					t.Fatal("invalid proof leaked state or capacity", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want, _ := p.IdentifyingHash()
			if r.TxHash != want || tx.Hash() != want {
				t.Fatal("receipt identity changed")
			}
			key := types.NonceSlot8250(p.Sender, big.NewInt(42))
			if db.GetState(types.NonceManager8250, key) != (types.Hash{31: 1}) || db.GetNonce(p.Sender) != 0 {
				t.Fatal("wrong replay domain")
			}
			if r.FrameResults8141[1].GasUsed.State != 97920 {
				t.Fatal("key first-use state gas missing")
			}
			if new(big.Int).Sub(balance, db.GetBalance(p.Sender)).Cmp(new(big.Int).Mul(new(big.Int).SetUint64(used), big.NewInt(3))) != 0 {
				t.Fatal("fee settlement changed")
			}
			if name == "success" {
				if db.GetState(body, types.Hash{}) != (types.Hash{31: 7}) || r.FrameResults8141[3].Status != 1 || r.FrameResults8141[4].Status != 1 || len(r.Logs) != 1 {
					t.Fatal("successful assertion lost body", r)
				}
			} else {
				if !db.GetState(body, types.Hash{}).IsZero() || len(r.Logs) != 0 || r.FrameResults8141[3].Status != 0 || r.FrameResults8141[4].Status != 2 || r.FrameResults8141[2].GasUsed.State != 0 || gp.StateGas() != h.GasLimit-97920 {
					t.Fatal("ASSERT rollback lost prefix or body refund", r)
				}
			}
			if _, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
				t.Fatal("replay accepted")
			}
			found := false
			for _, e := range tracker.Build(1).Entries {
				if e.Address == types.NonceManager8250 {
					found = len(e.StorageChanges) == 1
				}
			}
			if !found {
				t.Fatal("nonce consumption missing from BAL")
			}
		})
	}
}

func TestBogota3RealProofRecentRootValidationAndReorg(t *testing.T) {
	for _, name := range []string{"valid", "expiry-root", "orphaned", "stale", "future", "wrong-code", "duplicate", "out-of-order", "proof-budget"} {
		t.Run(name, func(t *testing.T) {
			p, db, cfg, h := bogota3Fixture(t, 42)
			ref := types.RecentRootReference{Source: types.Hash{31: 1}, Slot: 9, Root: types.Hash{31: 7}}
			db.SetCode(types.RecentRootAddress, types.RecentRootCode)
			db.SetNonce(types.RecentRootAddress, 1)
			db.SetState(types.RecentRootAddress, ref.StorageKey(), ref.EntryHash())
			root := types.Frame8141{Mode: 1, Target: &types.RecentRootAddress, Data: ref.AppendTo(nil), Limits: types.FrameGasLimits{Execution: 20000}}
			p.Frames = append(p.Frames[:1], append([]types.Frame8141{root}, p.Frames[1:]...)...)
			switch name {
			case "expiry-root":
				db.SetCode(types.FrameExpiryVerifier, types.FrameExpiryCode)
				p.Frames = append(p.Frames[:1], append([]types.Frame8141{{Mode: 1, Target: &types.FrameExpiryVerifier, Data: []byte{0, 0, 0, 0, 0, 0, 0xff, 0xff}, Limits: types.FrameGasLimits{Execution: 4000}}}, p.Frames[1:]...)...)
			case "orphaned":
				db.SetState(types.RecentRootAddress, ref.StorageKey(), types.Hash{})
			case "stale":
				s := ref.Slot + 8192
				h.SlotNumber = &s
			case "future":
				s := ref.Slot
				h.SlotNumber = &s
			case "wrong-code":
				db.SetCode(types.RecentRootAddress, []byte{0})
			case "duplicate":
				p.Frames = append(p.Frames[:2], append([]types.Frame8141{root}, p.Frames[2:]...)...)
			case "out-of-order":
				p.Frames[1], p.Frames[2] = p.Frames[2], p.Frames[1]
			case "proof-budget":
				p.Frames[0].Limits.Execution = 80000
			}
			tx := signProof12714(t, p)
			before := db.GetRoot()
			validation, err := ValidateFrame8141Dependencies(cfg, db, h, tx, nil, false)
			valid := name == "valid" || name == "expiry-root"
			if (err == nil) != valid {
				t.Fatal("unexpected public validity", err)
			}
			if db.GetRoot() != before {
				t.Fatal("simulation mutated state")
			}
			if !valid {
				return
			}
			if validation.Payer != p.Sender {
				t.Fatal("wrong payer")
			}
			sawRoot, sawNonce := false, false
			for dep := range validation.Dependencies {
				if dep.Address == types.RecentRootAddress && dep.Slot == ref.StorageKey() {
					sawRoot = true
				}
				if dep.Address == types.NonceManager8250 && dep.Slot == types.NonceSlot8250(p.Sender, big.NewInt(42)) {
					sawNonce = true
				}
			}
			if !sawRoot || !sawNonce {
				t.Fatal("missing public dependencies", validation.Dependencies)
			}
			if _, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBogota3KeyedIntrospectionAndSingleUse(t *testing.T) {
	for _, single := range []bool{false, true} {
		t.Run(map[bool]string{false: "sequential", true: "single-use"}[single], func(t *testing.T) {
			p, db, cfg, h := bogota3Fixture(t, 42, 43)
			db.SetNonce(p.Sender, 7)
			profile := p // Encoding remains the authoritative source for the nonce sequence.
			if single {
				wire, _ := p.Encode()
				var f []rlp.RawValue
				if err := rlp.DecodeBytes(wire[1:], &f); err != nil {
					t.Fatal(err)
				}
				f[2], _ = rlp.EncodeToBytes(uint64(math.MaxUint64))
				raw, _ := rlp.EncodeToBytes(f)
				var err error
				profile, err = types.DecodeProofClaimsAtRevision(append([]byte{6}, raw...), types.LatestProofClaimsRevision)
				if err != nil {
					t.Fatal(err)
				}
			}
			body := types.Address{18: 0x90, 19: 3}
			var code []byte
			for i, selector := range []byte{1, 8, 12, 13, 14, 15} {
				code = append(code, 0x60, selector, 0xb0, 0x60, byte(i), 0x55)
			}
			db.SetCode(body, code)
			profile.Frames = append(profile.Frames, types.Frame8141{Mode: 2, Target: &body, Limits: types.FrameGasLimits{Execution: 100000, State: 600000}})
			tx := signProof12714(t, profile)
			digest := tx.SigningHash()
			if _, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err != nil {
				t.Fatal(err)
			}
			seq := uint64(0)
			consumed := uint64(1)
			if single {
				seq = math.MaxUint64
				consumed = seq
			}
			keys := []*big.Int{big.NewInt(42), big.NewInt(43)}
			want := []types.Hash{types.BytesToHash(new(big.Int).SetUint64(seq).Bytes()), digest, types.Hash{31: 7}, types.Hash{31: 2}, types.NonceKeysHash8250(keys), types.Hash{31: 42}}
			for i, w := range want {
				if got := db.GetState(body, types.Hash{31: byte(i)}); got != w {
					t.Fatal("TXPARAM mismatch", i, got, w)
				}
			}
			for _, key := range keys {
				if db.GetState(types.NonceManager8250, types.NonceSlot8250(p.Sender, key)) != types.BytesToHash(new(big.Int).SetUint64(consumed).Bytes()) {
					t.Fatal("wrong key consumption")
				}
			}
			if db.GetNonce(p.Sender) != 7 {
				t.Fatal("legacy nonce changed")
			}
			if _, _, err := ApplyTransaction(cfg, db, h, tx, new(gaspool.GasPool).AddGas(h.GasLimit)); err == nil {
				t.Fatal("used key accepted")
			}
		})
	}
}
