package txpool

import (
	"errors"
	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
	"testing"
)

func TestPublicBundleAtomicInstall(t *testing.T) {
	pool, db := mode5Pool(t)
	var group []*dep.VerifiedWrapper
	var ids []types.Hash
	for i := byte(1); i <= 2; i++ {
		tx := mode5PoolTx(t, pool, db, i, i, false)
		w, err := dep.VerifyWrapper(t.Context(), mode5PoolWrapper(t, tx), pool.frameConfig.FrameExtensions(pool.frameTime), nil, mode5Fault{verify: func() error { return nil }})
		if err != nil {
			t.Fatal(err)
		}
		group = append(group, w)
		ids = append(ids, tx.Hash())
	}
	failed := errors.New("disk")
	commits := 0
	pool.SetDependency8288Persistence(func(records []dep.StoredWrapper) error {
		commits++
		if len(records) != 2 {
			t.Fatal("partial journal")
		}
		if commits == 1 {
			return failed
		}
		return nil
	})
	if _, e := pool.installVerifiedGroup(t.Context(), group, pool.headGeneration+1, true); !errors.Is(e, ErrDependencyHeadChanged) {
		t.Fatal(e)
	}
	if _, e := pool.installVerifiedGroup(t.Context(), group, pool.headGeneration, true); !errors.Is(e, failed) || pool.Count() != 0 {
		t.Fatal(e)
	}
	if _, e := pool.installVerifiedGroup(t.Context(), group, pool.headGeneration, true); e != nil || pool.Count() != 2 || commits != 2 {
		t.Fatal(e)
	}
	for i, id := range ids {
		if pool.lookup.mode5Wrappers[id] != group[i] {
			t.Fatal("lost origin")
		}
	}
}
