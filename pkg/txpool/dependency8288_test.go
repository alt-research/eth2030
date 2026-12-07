package txpool

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

// Controlled crypto outcomes exercise pool atomicity only. Real SDK wrapper
// verification is required by dependency8288_native, not replaced by this stub.
type mode5Fault struct{ verify func() error }

func (f mode5Fault) Verify(context.Context, []byte, []dependency8288.Claim) error { return f.verify() }
func (f mode5Fault) VerifyHeader(context.Context, []byte, types.Hash) error       { return f.verify() }
func (f mode5Fault) VerifyDirect(context.Context, dependency8288.Claim, []byte) error {
	return f.verify()
}
func (f mode5Fault) Prove(context.Context, []dependency8288.Artifact, []dependency8288.Signature, []dependency8288.Claim) (dependency8288.Artifact, error) {
	return dependency8288.Artifact{}, dependency8288.ErrUnavailable
}

func mode5Pool(t *testing.T) (*TxPool, *state.MemoryStateDB) {
	t.Helper()
	db := state.NewMemoryStateDB()
	cfg := *config.TestConfigHogota
	z := uint64(0)
	cfg.Proof12714Time, cfg.EIP8250Time, cfg.EIP7906Time = &z, &z, &z
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.Dependency8288 = &config.Dependency8288Config{Profile: dependency8288.Profile, Time: &z, SDKRevision: dependency8288.LeanVMRevision, ProofProtocol: dependency8288.ProofProtocol, VerifyingKey: types.HexToHash(dependency8288.VerificationKeyHex)}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	pool := New(DefaultConfig(), db)
	pool.SetForkRules(&cfg, 100)
	pool.SetBaseFee(big.NewInt(1))
	db.SetNonce(types.NonceManager8250, 1)
	db.SetCode(types.NonceManager8250, types.NonceManagerCode8250)
	return pool, db
}
func mode5PoolTx(t *testing.T, pool *TxPool, db *state.MemoryStateDB, senderByte byte, claimByte byte, expiry bool) *types.Transaction {
	t.Helper()
	sender := types.Address{18: 0x81, 19: senderByte}
	db.AddBalance(sender, big.NewInt(100000000))
	// Explicitly permissionless fixture code isolates dependency coverage and
	// payment/state policy. Production wallet authentication is a separate gate.
	db.SetCode(sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
	d := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash{31: claimByte}, VerificationKeyHash: types.Hash{31: 1}}
	frames := []types.Frame8141{{Mode: 5, Data: d.Bytes(), Limits: types.FrameGasLimits{Execution: 3000}}}
	if expiry {
		raw := make([]byte, 8)
		binary.BigEndian.PutUint64(raw, 110)
		frames = append(frames, types.Frame8141{Mode: 1, Target: &types.FrameExpiryVerifier, Data: raw, Limits: types.FrameGasLimits{Execution: 10000}})
		db.SetCode(types.FrameExpiryVerifier, types.FrameExpiryCode)
	}
	frames = append(frames, types.Frame8141{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}})
	return types.NewFrameTransactionProof8250(&types.FrameTx8250Delta{ChainID: pool.chainID, Sender: sender, Frames: frames, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000), MaxPriorityFeePerGas: big.NewInt(1)}})
}
func mode5PoolWrapper(t *testing.T, txs ...*types.Transaction) []byte {
	t.Helper()
	w := dependency8288.Wrapper{}
	for _, tx := range txs {
		if err := tx.BindProofClaimsAtRevision(types.LatestProofClaimsRevision); err != nil {
			t.Fatal(err)
		}
		wire, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		w.Transactions = append(w.Transactions, wire)
		deps, err := tx.Inner().(*types.FrameTx8141).DependenciesDraft8288()
		if err != nil {
			t.Fatal(err)
		}
		w.Dependencies = append(w.Dependencies, deps...)
	}
	w.Dependencies = types.SortDependencies8504(w.Dependencies)
	for range w.Dependencies {
		w.DirectProofs = append(w.DirectProofs, make([]byte, 7740))
	}
	raw, err := dependency8288.EncodeWrapper(w)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestDependency8288PoolAtomicFailureAndRetainedCoverage(t *testing.T) {
	pool, db := mode5Pool(t)
	a := mode5PoolTx(t, pool, db, 1, 1, true)
	b := mode5PoolTx(t, pool, db, 2, 2, false)
	senderB := b.Inner().(*types.FrameTx8141).Sender
	db.SubBalance(senderB, new(big.Int).Set(db.GetBalance(senderB)))
	root := db.GetRoot()
	raw := mode5PoolWrapper(t, a, b)
	valid := mode5Fault{verify: func() error { return nil }}
	if _, err := pool.AddDependencyWrapper(t.Context(), raw, valid); err == nil {
		t.Fatal("insolvent batch accepted")
	}
	if pool.Count() != 0 || len(pool.lookup.mode5Wrappers) != 0 || len(pool.lookup.framePayers) != 0 || pool.lookup.frameDeadlines.Len() != 0 || db.GetRoot() != root {
		t.Fatal("failed wrapper leaked state/reservations/material")
	}
	db.AddBalance(b.Inner().(*types.FrameTx8141).Sender, big.NewInt(100000000))
	if _, err := pool.AddDependencyWrapper(t.Context(), raw, valid); err != nil {
		t.Fatal(err)
	}
	if pool.Count() != 2 || pool.lookup.frameDeadlines.Len() != 1 || pool.Dependency8288Coverage(a.Hash()) == nil || db.GetNonce(a.Inner().(*types.FrameTx8141).Sender) != 0 {
		t.Fatal("owned coverage/expiry missing or prefix changed state")
	}
	pool.Remove(a.Hash())
	if pool.Dependency8288Coverage(a.Hash()) != nil || len(pool.lookup.mode5Wrappers) != 1 || pool.Dependency8288Coverage(b.Hash()) == nil {
		t.Fatal("removal lost shared aggregate coverage or retained dead metadata")
	}
	pool.Reset(db)
	if pool.Count() != 1 {
		t.Fatal("verified coverage lost on head revalidation")
	}
}

func TestDependency8288PeerIngressKeepsSealedSourceAcrossActiveViews(t *testing.T) {
	pool, db := mode5Pool(t)
	tx := mode5PoolTx(t, pool, db, 1, 1, false)
	raw := mode5PoolWrapper(t, tx)
	valid := mode5Fault{verify: func() error { return nil }}
	verified, err := pool.AdmitPeerDependencyWrapper(t.Context(), raw, valid)
	if err != nil || !verified.IsPeerInput() {
		t.Fatal("verified peer ingress lost local source", err)
	}
	active, _, err := pool.Dependency8288Active()
	if err != nil || len(active) != 1 || !active[0].IsPeerInput() {
		t.Fatal("active subset lost peer priority", err)
	}
	complete, err := active[0].CompleteWire()
	if err != nil || !bytes.Equal(complete, raw) {
		t.Fatal("scheduling source changed complete wrapper bytes", err)
	}
	pool.Reset(db)
	active, _, err = pool.Dependency8288Active()
	if err != nil || len(active) != 1 || !active[0].IsPeerInput() {
		t.Fatal("head revalidation changed source or native material", err)
	}
}

func TestDependency8288PoolRejectsRawAndChangedHead(t *testing.T) {
	pool, db := mode5Pool(t)
	tx := mode5PoolTx(t, pool, db, 1, 1, false)
	raw := mode5PoolWrapper(t, tx)
	if err := pool.AddRemote(tx); err == nil {
		t.Fatal("raw mode5 bypassed wrapper authentication")
	}
	backend := mode5Fault{verify: func() error { pool.Reset(db); return nil }}
	if _, err := pool.AddDependencyWrapper(t.Context(), raw, backend); !errors.Is(err, ErrDependencyHeadChanged) {
		t.Fatal("changed head accepted", err)
	}
	if pool.Count() != 0 || len(pool.lookup.mode5Wrappers) != 0 {
		t.Fatal("changed-head material leaked")
	}
	backend.verify = func() error { return dependency8288.ErrUnavailable }
	if _, err := pool.AddDependencyWrapper(t.Context(), raw, backend); !errors.Is(err, dependency8288.ErrUnavailable) {
		t.Fatal("backend outage reclassified", err)
	}
}

func TestDependency8288PoolAllActiveCapacityAndConflict(t *testing.T) {
	pool, db := mode5Pool(t)
	valid := mode5Fault{verify: func() error { return nil }}
	for i := byte(1); i <= 16; i++ {
		tx := mode5PoolTx(t, pool, db, i, i, false)
		if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, tx), valid); err != nil {
			t.Fatal(i, err)
		}
	}
	tx := mode5PoolTx(t, pool, db, 17, 17, false)
	if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, tx), valid); !errors.Is(err, ErrDependencyCapacity) || pool.Count() != 16 {
		t.Fatal("active17 did not apply bounded backpressure", err, pool.Count())
	}
	conflict := mode5PoolTx(t, pool, db, 18, 1, false)
	second := mode5PoolTx(t, pool, db, 18, 2, false)
	second.Inner().(*types.FrameTx8141).Fees.MaxPriorityFeePerGas = big.NewInt(2)
	if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, conflict, second), valid); err == nil || pool.Count() != 16 {
		t.Fatal("conflicting atomic wrapper installed partial state", err)
	}
}

func TestDependency8288PersistenceFailureAndPartialRecovery(t *testing.T) {
	pool, db := mode5Pool(t)
	a := mode5PoolTx(t, pool, db, 1, 1, false)
	b := mode5PoolTx(t, pool, db, 2, 2, false)
	raw := mode5PoolWrapper(t, a, b)
	valid := mode5Fault{verify: func() error { return nil }}
	writes := 0
	failure := errors.New("controlled durable write failure")
	pool.SetDependency8288Persistence(func(records []dependency8288.StoredWrapper) error {
		writes++
		if len(records) != 1 || len(records[0].ActiveIDs) != 2 {
			t.Fatal("wrong proposed durable set")
		}
		return failure
	})
	if _, err := pool.AddDependencyWrapper(t.Context(), raw, valid); !errors.Is(err, failure) || pool.Count() != 0 || len(pool.lookup.mode5Wrappers) != 0 || len(pool.lookup.framePayers) != 0 || writes != 1 {
		t.Fatal("failed durable commit leaked pool state", err)
	}
	pool.SetDependency8288Persistence(nil)
	if _, err := pool.AddDependencyWrapper(t.Context(), raw, valid); err != nil {
		t.Fatal(err)
	}
	pool.Remove(a.Hash())
	snapshot, err := pool.Dependency8288Snapshot()
	if err != nil || len(snapshot) != 1 || len(snapshot[0].ActiveIDs) != 1 || snapshot[0].ActiveIDs[0] != b.Hash() {
		t.Fatal("snapshot lost surviving transaction", err)
	}
	w, err := dependency8288.DecodeWrapper(snapshot[0].Wrapper)
	if err != nil || len(w.Transactions) != 2 || len(w.Dependencies) != 2 {
		t.Fatal("snapshot relabelled the original proof scope", err)
	}
	restored, otherDB := mode5Pool(t)
	_ = mode5PoolTx(t, restored, otherDB, 2, 2, false)
	verified, err := dependency8288.VerifyWrapper(t.Context(), snapshot[0].Wrapper, restored.frameConfig.FrameExtensions(100), nil, valid)
	if err != nil {
		t.Fatal(err)
	}
	if err = restored.RestoreDependency8288(t.Context(), verified, b.Hash()); err != nil || restored.Count() != 1 || restored.Get(a.Hash()) != nil {
		t.Fatal("cold subset recovery differs", err)
	}
	children, direct, err := restored.Dependency8288Inputs([]types.Hash{b.Hash()})
	if err != nil || len(children) != 0 || len(direct) != 2 {
		t.Fatal("original direct coverage was lost before exact pruning", err)
	}
}

func TestDependency8288RoundPublicationGuardsAndDurability(t *testing.T) {
	pool, db := mode5Pool(t)
	a := mode5PoolTx(t, pool, db, 1, 1, false)
	b := mode5PoolTx(t, pool, db, 2, 2, false)
	valid := mode5Fault{verify: func() error { return nil }}
	v, err := pool.AdmitDependencyWrapper(t.Context(), mode5PoolWrapper(t, a, b), valid)
	if err != nil {
		t.Fatal(err)
	}
	active, _, err := pool.Dependency8288Active()
	if err != nil || !dependency8288.SameActive(v, active) {
		t.Fatal("all-active capture omitted a transaction", err)
	}
	published := 0
	publish := func() error { published++; return nil }
	pool.SetDependency8288Persistence(func([]dependency8288.StoredWrapper) error { return errors.New("disk unavailable") })
	// A distinct sealed object forces a durability write.
	v2, err := dependency8288.VerifyWrapper(t.Context(), mode5PoolWrapper(t, a, b), pool.frameConfig.FrameExtensions(100), nil, valid)
	if err != nil {
		t.Fatal(err)
	}
	if err = pool.PublishDependency8288Round(t.Context(), v2, publish); err == nil || published != 0 {
		t.Fatal("failed durability published a round")
	}
	pool.SetDependency8288Persistence(nil)
	pool.Reset(db) // harmless head generation: same exact IDs remain eligible
	if err = pool.PublishDependency8288Round(t.Context(), v2, publish); err != nil || published != 1 {
		t.Fatal("harmless head change invalidated a proof", err)
	}
	pool.Remove(a.Hash())
	if err = pool.PublishDependency8288Round(t.Context(), v2, publish); !errors.Is(err, ErrDependencyHeadChanged) || published != 1 {
		t.Fatal("stale superset was published", err)
	}
	if pool.Dependency8288RoundCurrent(v2) {
		t.Fatal("removed transaction retained active round")
	}
	pool.Remove(b.Hash())
	writes := 0
	pool.SetDependency8288Persistence(func(records []dependency8288.StoredWrapper) error {
		writes++
		if len(records) != 0 {
			t.Fatal("shutdown flush resurrected removed transactions")
		}
		return nil
	})
	if err := pool.FlushDependency8288(); err != nil || writes != 1 {
		t.Fatal("removals were not durably flushed", err)
	}
}
