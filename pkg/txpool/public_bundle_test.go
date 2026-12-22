package txpool

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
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
	// A peer can change the pool with no new head in between the initial
	// fit check and final installation. Do not overwrite that material.
	if !pool.bundleFitsLocked(group) {
		t.Fatal("empty inventory should fit")
	}
	pool.lookup.mode5Wrappers[ids[0]] = group[1]
	if _, e := pool.installVerifiedGroup(t.Context(), group, pool.headGeneration, true); !errors.Is(e, errBundleChanged) || pool.lookup.mode5Wrappers[ids[0]] != group[1] {
		t.Fatal("same-head competing origin was replaced", e)
	}
	delete(pool.lookup.mode5Wrappers, ids[0])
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

func TestPublicBundleFailedFollowerCannotOvertake(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pool, _ := mode5Pool(t)
		first := make(chan struct{})
		result := make(chan error, 1)
		job, cancel := context.WithCancel(t.Context())
		go func() { result <- pool.admitPublicBundle(job, strings.NewReader("bad"), first) }()
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case <-result:
			t.Fatal("follower released its FIFO barrier before the first job finished")
		default:
		}
		close(first)
		if err := <-result; !errors.Is(err, dep.ErrRejected) || pool.Count() != 0 {
			t.Fatal("invalid follower admission", err)
		}
	})
}
