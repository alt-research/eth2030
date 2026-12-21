package txpool

import "testing"

func TestPreparationIncludesStandbyWithoutChangingFrontier(t *testing.T) {
	pool, db := mode5Pool(t)
	native := mode5Fault{verify: func() error { return nil }}
	first := mode5PoolTx(t, pool, db, 1, 1, false)
	verified, err := pool.AdmitDependencyWrapper(t.Context(), mode5PoolWrapper(t, first), native)
	if err != nil {
		t.Fatal(err)
	}
	if len(frontierIDs(t, pool)) != 1 {
		t.Fatal("initial frontier")
	}
	second := mode5PoolTx(t, pool, db, 2, 2, false)
	if _, err = pool.AddDependencyWrapper(t.Context(), mode5PoolWrapper(t, second), native); err != nil {
		t.Fatal(err)
	}
	views := pool.Dependency8288PreparationViews()
	if len(views) != 2 || !pool.Dependency8288RoundCurrent(verified) || len(frontierIDs(t, pool)) != 1 {
		t.Fatal("preparation changed admission or frontier")
	}
	pool.Remove(second.Hash())
	if len(pool.Dependency8288PreparationViews()) != 1 {
		t.Fatal("removed origin resurrected")
	}
}
