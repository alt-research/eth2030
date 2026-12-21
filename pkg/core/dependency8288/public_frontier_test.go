package dependency8288

import (
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestPublicPairNonContiguousFrontier(t *testing.T) {
	w, txs, a, floor, res := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	r.tree.pair.lowCapacity = true
	ages := map[types.Hash]time.Duration{}
	pick := func(gas uint64, ms int) map[types.Hash]bool {
		return r.PlanPublicTimed(w, txs, uint64(time.Now().Unix()+4), gas, time.Now().Add(time.Duration(ms)*time.Millisecond), ages)
	}
	gas := 47*floor + res
	if len(pick(gas, 2200)) != 32 {
		t.Fatal("unverified frontier")
	}
	r.tree.nodes = []v6.Artifact{{Claims: publicUnion([]v6.Artifact{a[0], a[3]}), Proof: make([]byte, 183000)}}
	if got := pick(gas, 2200); len(got) != 48 || !got[w[0].ids[0]] || !got[w[3].ids[0]] || !got[w[1].ids[0]] {
		t.Fatal("missed feasible pair", len(got))
	}
	r.tree.economy.observe(48, 200000)
	if got := pick(gas, 2200); len(got) != 32 {
		t.Fatal("paid for an expensive singleton", len(got))
	}
	r.tree.economy = new(economicState)
	if len(pick(gas, 1600)) != 0 || len(pick(gas-1, 2200)) == 48 {
		t.Fatal("unfunded alternative")
	}
	for _, id := range w[0].ids {
		ages[id] = 6 * time.Second
	}
	if got := pick(gas, 900); len(got) != 32 || !got[w[3].ids[0]] {
		t.Fatal("lost exact pair", len(got))
	}
	r.tree.pair.probing = true
	if got := pick(gas, 2200); len(got) != 32 {
		t.Fatal("probe must stay local", len(got))
	}
	r.tree.pair.probing = false
	for _, id := range w[1].ids {
		ages[id] = 5 * time.Second
	}
	for _, id := range w[2].ids {
		ages[id] = 4 * time.Second
	}
	if got := pick(gas, 2200); len(got) != 48 || !got[w[0].ids[0]] || !got[w[1].ids[0]] {
		t.Fatal("due prefix displaced", len(got))
	}
	txs = txs[:63]
	if got := pick(gas, 2200); len(got) > 32 {
		t.Fatal("reorg resurrected a missing claim", len(got))
	}
}

func TestPublicPairExactBeatsNewerSuperset(t *testing.T) {
	w, txs, a, _, _ := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	r.tree.pair.probing = true
	pair := []v6.Artifact{a[0], a[3]}
	exact := v6.Artifact{Claims: publicUnion(pair), Proof: make([]byte, 183000)}
	r.tree.nodes = []v6.Artifact{{Claims: publicUnion(a), Proof: make([]byte, 210000)}, exact}
	if got := r.tree.compact(pair, true); len(got) != 1 || len(got[0].Claims) != len(exact.Claims) {
		t.Fatal("exact cached pair shadowed")
	}
	ages := map[types.Hash]time.Duration{}
	for _, id := range w[0].ids {
		ages[id] = 7 * time.Second
	}
	// All four leaves are still live but only two can fit in this payload.
	got := r.PlanPublicTimed(w, txs, uint64(time.Now().Unix()+4), 1800000, time.Now().Add(800*time.Millisecond), ages)
	if len(got) != 32 || !got[w[3].ids[0]] {
		t.Fatal("exact-only probe lost a verified pair", len(got))
	}
}

func TestPublicPairCompareAllResiduals(t *testing.T) {
	w, txs, a, floor, res := economicGasFixture(t)
	r := &Runner{tree: testPairTree(t)}
	r.tree.pair.lowCapacity = true
	r.tree.nodes = []v6.Artifact{{Claims: publicUnion(a[:2]), Proof: make([]byte, 183000)}}
	// The first triple fits, but leaves the largest proof behind. The
	// equal-cost second triple must win unless it displaces a due ID.
	w[3].public.child.Proof = make([]byte, 181000)
	ages := map[types.Hash]time.Duration{}
	pick := func() map[types.Hash]bool {
		return r.PlanPublicTimed(w, txs, uint64(time.Now().Unix()+4), 47*floor+res, time.Now().Add(2300*time.Millisecond), ages)
	}
	if got := pick(); len(got) != 48 || !got[w[3].ids[0]] || got[w[2].ids[0]] {
		t.Fatal("left expensive tail", len(got))
	}
	for i := 0; i < 3; i++ {
		for _, id := range w[i].ids {
			ages[id] = time.Duration(7-i) * time.Second
		}
	}
	if got := pick(); len(got) != 48 || !got[w[2].ids[0]] || got[w[3].ids[0]] {
		t.Fatal("displaced due leaf", len(got))
	}
}
