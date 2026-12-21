package txpool

import (
	"testing"

	"github.com/eth2030/eth2030/core/dependency8288"
)

func TestPublicBuildViewOutcomes(t *testing.T) {
	pool, _, frame := framePoolFixture(t)
	tx := signPoolFrame(t, frame, 1)
	if err := pool.AddRemote(tx); err != nil {
		t.Fatal(err)
	}
	id := tx.Hash()
	origin := new(dependency8288.VerifiedWrapper)
	pool.lookup.mode5Wrappers[id] = origin
	view, record, flush := pool.PublicBuildView()
	record(id, false)
	record(id, true)
	record(id, false)
	if pool.lookup.frameBuildFailures[id] != 0 {
		t.Fatal("premature publication")
	}
	flush()
	flush()
	if pool.lookup.frameBuildFailures[id] != 1 {
		t.Fatal("did not flush exactly once in order")
	}
	_, record, flush = pool.PublicBuildView()
	record(id, true)
	pool.lookup.mode5Wrappers[id] = new(dependency8288.VerifiedWrapper)
	flush()
	if view.lookup.mode5Wrappers[id] != origin || pool.lookup.frameBuildFailures[id] != 1 {
		t.Fatal("replaced input inherited feedback")
	}
	_, record, flush = pool.PublicBuildView()
	record(id, true)
	pool.headGeneration++
	flush()
	if pool.lookup.frameBuildFailures[id] != 1 {
		t.Fatal("applied stale branch outcome")
	}
	_, record, flush = pool.PublicBuildView()
	record(id, true)
	flush()
	if pool.lookup.frameBuildFailures[id] != 0 {
		t.Fatal("live approval did not clear failures")
	}
}
