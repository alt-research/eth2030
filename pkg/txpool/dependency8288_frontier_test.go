package txpool

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func frontierIDs(t *testing.T, pool *TxPool) map[types.Hash]bool {
	t.Helper()
	views, _, err := pool.Dependency8288Active()
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[types.Hash]bool)
	for _, view := range views {
		for _, id := range view.IDs() {
			ids[id] = true
		}
	}
	return ids
}

func TestDependency8288FrontierSurvivesArrivalsAndDrainsStandby(t *testing.T) {
	pool, db := mode5Pool(t)
	valid := mode5Fault{verify: func() error { return nil }}
	var initial []*types.Transaction
	for i := byte(1); i <= 8; i++ {
		initial = append(initial, mode5PoolTx(t, pool, db, i, i, false))
	}
	first, err := pool.AdmitDependencyWrapper(t.Context(), mode5PoolWrapper(t, initial...), valid)
	if err != nil {
		t.Fatal(err)
	}
	if len(frontierIDs(t, pool)) != 8 {
		t.Fatal("initial frontier")
	}
	for i := byte(9); i <= 32; i++ {
		tx := mode5PoolTx(t, pool, db, i, i, false)
		tx.Inner().(*types.FrameTx8141).Fees.MaxPriorityFeePerGas = big.NewInt(99)
		if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, tx), valid); err != nil {
			t.Fatal(i, err)
		}
		if !pool.Dependency8288RoundCurrent(first) {
			t.Fatal("arrival invalidated an in-flight proof", i)
		}
	}
	if pool.Count() != 32 || len(frontierIDs(t, pool)) != 8 {
		t.Fatal("standby leaked into frontier")
	}
	if err := pool.PublishDependency8288Round(t.Context(), first, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	pool.Remove(initial[0].Hash())
	if pool.Dependency8288RoundCurrent(first) || len(frontierIDs(t, pool)) != 7 {
		t.Fatal("removed dependency was not pruned first")
	}
	for _, tx := range initial[1:] {
		pool.Remove(tx.Hash())
	}
	second := frontierIDs(t, pool)
	if len(second) != dependency8288.MaxWrapperDependencies {
		t.Fatal("next frontier exceeded/underfilled wrapper limit", len(second))
	}
	for id := range second {
		pool.Remove(id)
	}
	third := frontierIDs(t, pool)
	if len(third) != 8 {
		t.Fatal("standby failed to drain over multiple bounded rounds", len(third))
	}
	for id := range third {
		pool.Remove(id)
	}
	if len(frontierIDs(t, pool)) != 0 || pool.Count() != 0 {
		t.Fatal("dead transactions resurrected")
	}
}

func TestDependency8288FrontierExcludesQueuedAndRevalidatesNonceReorg(t *testing.T) {
	pool, db := mode5Pool(t)
	valid := mode5Fault{verify: func() error { return nil }}
	zero := mode5PoolTx(t, pool, db, 1, 1, false)
	one := mode5PoolTx(t, pool, db, 1, 2, false)
	one.Inner().(*types.FrameTx8141).Nonce = 1
	rawOne := mode5PoolWrapper(t, one)
	if _, err := pool.AddDependencyWrapper(t.Context(), rawOne, valid); err == nil {
		t.Fatal("future public nonce admission policy weakened")
	}
	first, err := pool.AdmitDependencyWrapper(t.Context(), mode5PoolWrapper(t, zero), valid)
	if err != nil {
		t.Fatal(err)
	}
	if len(frontierIDs(t, pool)) != 1 {
		t.Fatal("current nonce omitted")
	}
	// Exercise a retained queue view independently of public admission. Public
	// nonce checks remain stricter; queue membership alone grants no permission.
	sender := zero.Inner().(*types.FrameTx8141).Sender
	pool.mu.Lock()
	delete(pool.pending, sender)
	pool.addQueue(sender, zero)
	pool.mu.Unlock()
	if len(frontierIDs(t, pool)) != 0 || pool.Dependency8288RoundCurrent(first) {
		t.Fatal("queued object entered an active proof")
	}
	pool.Reset(db)
	if len(frontierIDs(t, pool)) != 1 {
		t.Fatal("revalidation failed to promote current nonce")
	}
	db.SetNonce(sender, 1)
	pool.Reset(db)
	if pool.Dependency8288RoundCurrent(first) || pool.Count() != 0 {
		t.Fatal("included replay identity survived")
	}
	if _, err := pool.AddDependencyWrapper(t.Context(), rawOne, valid); err != nil {
		t.Fatal(err)
	}
	if ids := frontierIDs(t, pool); len(ids) != 1 || !ids[one.Hash()] {
		t.Fatal("new canonical nonce lost")
	}
	db.SetNonce(sender, 0)
	pool.Reset(db)
	if len(frontierIDs(t, pool)) != 0 {
		t.Fatal("reorg retained invalid nonce")
	}
	if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, zero), valid); err != nil {
		t.Fatal(err)
	}
	if len(frontierIDs(t, pool)) != 1 {
		t.Fatal("reorg re-admission lost native authority")
	}
}

func TestDependency8288FrontierExpiryAndFeeDemotion(t *testing.T) {
	pool, db := mode5Pool(t)
	valid := mode5Fault{verify: func() error { return nil }}
	a, b := mode5PoolTx(t, pool, db, 1, 1, true), mode5PoolTx(t, pool, db, 2, 2, false)
	if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, a, b), valid); err != nil {
		t.Fatal(err)
	}
	if len(frontierIDs(t, pool)) != 2 {
		t.Fatal("initial")
	}
	pool.SetForkRules(pool.frameConfig, 111)
	pool.Reset(db)
	if ids := frontierIDs(t, pool); len(ids) != 1 || !ids[b.Hash()] {
		t.Fatal("expired dependency survived")
	}
	pool.SetBaseFee(big.NewInt(1000001))
	if len(frontierIDs(t, pool)) != 0 {
		t.Fatal("fee-demoted transaction remained includable")
	}
	pool.SetBaseFee(big.NewInt(1))
	pool.Reset(db)
	if pool.Count() != 0 {
		t.Fatal("invalid fee object unexpectedly resurrected")
	}
	if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, b), valid); err != nil {
		t.Fatal(err)
	}
	if ids := frontierIDs(t, pool); len(ids) != 1 || !ids[b.Hash()] {
		t.Fatal("valid fee recovery re-admission lost authority")
	}
}

func TestDependency8288StandbyRecoveryAndIndependentWrapperLimits(t *testing.T) {
	pool, db := mode5Pool(t)
	valid := mode5Fault{verify: func() error { return nil }}
	var txs []*types.Transaction
	for i := byte(1); i <= 33; i++ {
		tx := mode5PoolTx(t, pool, db, i, i, false)
		txs = append(txs, tx)
		if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, tx), valid); err != nil {
			t.Fatal(i, err)
		}
	}
	w := dependency8288.Wrapper{}
	for _, tx := range txs[:17] {
		raw, err := tx.EncodeRLP()
		if err != nil {
			t.Fatal(err)
		}
		w.Transactions = append(w.Transactions, raw)
		deps, err := tx.Inner().(*types.FrameTx8141).DependenciesDraft8288()
		if err != nil {
			t.Fatal(err)
		}
		w.Dependencies = append(w.Dependencies, deps...)
		w.DirectProofs = append(w.DirectProofs, make([]byte, 7740))
	}
	w.Dependencies = types.SortDependencies8504(w.Dependencies)
	if _, err := dependency8288.EncodeWrapper(w); err == nil {
		t.Fatal("single wrapper17 became valid")
	}
	pool.config.MaxSize = 33
	extra := mode5PoolTx(t, pool, db, 34, 34, false)
	// Admission may apply the ordinary eviction policy, but cannot grow beyond
	// its global retained transaction budget.
	_, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, extra), valid)
	if err != nil && !errors.Is(err, ErrDependencyAdmission) {
		t.Fatal(err)
	}
	if pool.Count() > 33 {
		t.Fatal("retained capacity unbounded")
	}
	records, err := pool.Dependency8288Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, otherDB := mode5Pool(t)
	for _, tx := range append(txs, extra) {
		f := tx.Inner().(*types.FrameTx8141)
		otherDB.AddBalance(f.Sender, big.NewInt(100000000))
		otherDB.SetCode(f.Sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
	}
	for _, record := range records {
		v, err := dependency8288.VerifyWrapper(t.Context(), record.Wrapper, restored.frameConfig.FrameExtensions(100), nil, valid)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range record.ActiveIDs {
			if err := restored.RestoreDependency8288(t.Context(), v, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	if restored.Count() != pool.Count() || len(frontierIDs(t, restored)) > 16 {
		t.Fatal("cold standby recovery lost capacity or wrapper bounds")
	}
}

func TestDependency8288FrontierPrefersAuthenticatedPeerSourcesAndRetainsCountBound(t *testing.T) {
	pool, db := mode5Pool(t)
	valid := mode5Fault{verify: func() error { return nil }}
	for i := byte(1); i <= 16; i++ {
		tx := mode5PoolTx(t, pool, db, i, i, false)
		if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, tx), valid); err != nil {
			t.Fatal(err)
		}
	}
	var peers []*types.Transaction
	for i := byte(17); i <= 20; i++ {
		peers = append(peers, mode5PoolTx(t, pool, db, i, i, false))
	}
	if _, err := pool.AdmitPeerDependencyWrapper(t.Context(), mode5PoolWrapper(t, peers...), valid); err != nil {
		t.Fatal(err)
	}
	ids := frontierIDs(t, pool)
	if len(ids) != 16 {
		t.Fatal("frontier dependency bound")
	}
	for _, tx := range peers {
		if !ids[tx.Hash()] {
			t.Fatal("authenticated aggregate lost priority")
		}
	}
	// Many distinct senders may share one claim. Retained transaction count is
	// still bounded independently of dependency cardinality and pool MaxSize.
	pool, db = mode5Pool(t)
	pool.config.MaxSize = 512
	for i := 0; i < 256; i++ {
		tx := mode5PoolTx(t, pool, db, byte(i), 1, false)
		f := tx.Inner().(*types.FrameTx8141)
		// Keep test senders outside protocol verifier/system addresses.
		f.Sender[17] = 0x55
		db.AddBalance(f.Sender, big.NewInt(100000000))
		db.SetCode(f.Sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
		if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, tx), valid); err != nil {
			t.Fatal(i, err)
		}
	}
	extra := mode5PoolTx(t, pool, db, 0, 1, false)
	f := extra.Inner().(*types.FrameTx8141)
	f.Sender[18] = 0x82
	db.AddBalance(f.Sender, big.NewInt(100000000))
	db.SetCode(f.Sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
	if _, err := pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, extra), valid); !errors.Is(err, ErrDependencyCapacity) || pool.Count() != 256 {
		t.Fatal("standby count unbounded", err, pool.Count())
	}
	if len(frontierIDs(t, pool)) != 256 {
		t.Fatal("shared claim incorrectly capped transaction count at16")
	}
}
