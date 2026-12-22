package txpool

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"testing/synctest"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/execution"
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

func TestPublicHeadRefreshAndSameHeightReorg(t *testing.T) {
	pool, db := mode5Pool(t)
	cfg := *pool.frameConfig
	profile := *cfg.Dependency8288
	profile.Profile = dep.PublicProfile
	cfg.Dependency8288 = &profile
	cfg.Proof12714Revision = types.Public8288Revision
	head := &types.Header{Time: 100, Number: big.NewInt(12), GasLimit: 60000000, BaseFee: big.NewInt(1)}
	pool.RefreshForkchoice(&cfg, db, head)
	gen := pool.headGeneration
	pool.RecordBlock(head, nil)
	pool.RefreshForkchoice(&cfg, db, head)
	if pool.headGeneration != gen {
		t.Fatal("duplicate FCU invalidated in-flight work")
	}
	fork := head.Copy()
	fork.Root[0] = 1
	db2 := db.Copy()
	pool.RefreshForkchoice(&cfg, db2, fork)
	if pool.headGeneration != gen+1 || pool.state != db2 {
		t.Fatal("same-height branch reused stale state")
	}
	pool.RefreshForkchoice(&cfg, db, head)
	if pool.headGeneration != gen+2 || pool.state != db {
		t.Fatal("return branch skipped refresh")
	}
	pool.SetBaseFee(big.NewInt(9))
	pool.RefreshForkchoice(&cfg, db, head)
	if pool.baseFee.Cmp(head.BaseFee) != 0 || pool.headGeneration != gen+3 {
		t.Fatal("fee override stayed cached")
	}
}

func TestPublicBundleStagingLimits(t *testing.T) {
	pool, db := mode5Pool(t)
	var group []*dep.VerifiedWrapper
	var total uint64
	for i := byte(1); i <= 3; i++ {
		tx := mode5PoolTx(t, pool, db, i, i, false)
		w, err := dep.VerifyWrapper(t.Context(), mode5PoolWrapper(t, tx), pool.frameConfig.FrameExtensions(pool.frameTime), nil, mode5Fault{verify: func() error { return nil }})
		if err != nil {
			t.Fatal(err)
		}
		group = append(group, w)
		total += transactionPoolBytes(tx)
	}
	prepared, err := prepareGroup(group)
	if err != nil {
		t.Fatal(err)
	}
	pool.config.MaxBytes = total - 1
	if _, err = pool.installPrepared(t.Context(), prepared, pool.headGeneration, true); !errors.Is(err, ErrTxPoolFull) || pool.Count() != 0 {
		t.Fatal("byte cap", err)
	}
	pool.config.MaxBytes = total
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = pool.installPrepared(ctx, prepared, pool.headGeneration, true); !errors.Is(err, context.Canceled) || pool.Count() != 0 {
		t.Fatal("cancel", err)
	}
	if _, err = pool.installPrepared(t.Context(), prepared, pool.headGeneration, true); err != nil || pool.Count() != 3 {
		t.Fatal("exact byte cap", err)
	}
}

func TestBundleIndexSharedResourcesMatchFullScan(t *testing.T) {
	pool, db := mode5Pool(t)
	first := mode5PoolTx(t, pool, db, 1, 1, false)
	second := mode5PoolTx(t, pool, db, 2, 2, false)
	sender := first.FrameSender()
	shared := types.Address{19: 0x77}
	db.AddBalance(shared, big.NewInt(1999999))
	pool.lookup.Add(first)
	pool.lookup.framePayers[first.Hash()] = shared
	idx := &bundleIndex{senders: map[types.Address]bool{sender: true}, payers: map[types.Address]bool{shared: true}, bytes: transactionPoolBytes(first)}
	for _, index := range []*bundleIndex{nil, idx} {
		pool.stageIndex = index
		frame := *second.Inner().(*types.FrameTx8141)
		validation := &execution.FramePrefixValidation{Payer: shared}
		if err := pool.validateFrameResources8141(&frame, validation, true); !errors.Is(err, ErrInsufficientFunds) {
			t.Fatal("lost shared reservation", err)
		}
		validation.Payer = second.FrameSender()
		if err := pool.validateFrameResources8141(&frame, validation, true); err != nil {
			t.Fatal("independent payer", err)
		}
		frame.Sender = sender
		frame.Nonce++
		if err := pool.validateFrameResources8141(&frame, validation, true); err == nil || !strings.Contains(err.Error(), "one pending") {
			t.Fatal("duplicate sender", err)
		}
		pool.config.MaxBytes = transactionPoolBytes(first)
		if !pool.fitsBytes(first, sender) {
			t.Fatal("replacement charged twice")
		}
	}
}
