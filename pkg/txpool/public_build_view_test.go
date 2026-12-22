package txpool

import (
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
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

func TestPublicRelayOrderLiveAdmission(t *testing.T) {
	pool := &TxPool{lookup: newTxLookup()}
	a, b, c := new(dependency8288.VerifiedWrapper), new(dependency8288.VerifiedWrapper), new(dependency8288.VerifiedWrapper)
	groups := map[*dependency8288.VerifiedWrapper][]types.Hash{a: {{1}, {2}}, b: {{3}}, c: {{4}}}
	now := time.Now()
	for index, id := range []types.Hash{{1}, {3}, {4}, {2}} {
		pool.lookup.markPublicAdmission([]types.Hash{id}, now.Add(time.Duration(index)*time.Millisecond))
	}
	for range 32 {
		order := pool.PublicRelayOrder(groups)
		if len(order) != 3 || order[0] != a || order[1] != b || order[2] != c {
			t.Fatal("relay lost admission priority")
		}
	}
	groups[a] = groups[a][1:]
	order := pool.PublicRelayOrder(groups)
	if order[0] != b || order[1] != c || order[2] != a {
		t.Fatal("partial origin inherited mined age")
	}
}
