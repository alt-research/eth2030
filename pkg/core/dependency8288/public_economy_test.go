package dependency8288

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

func TestEconomicFrontier(t *testing.T) {
	opts := []economicChoice{
		{origins: 2, claims: 32, work: 2, proofBytes: 183000, cost: 1550 * time.Millisecond},
		{origins: 3, claims: 48, work: 3, proofBytes: 193000, cost: 1820 * time.Millisecond},
		{origins: 4, claims: 64, work: 4, proofBytes: 210000, cost: 2050 * time.Millisecond},
		{origins: 5, claims: 65, work: 5, proofBytes: 224000, cost: 2200 * time.Millisecond},
	}
	for _, tc := range []struct {
		ms   int
		aged bool
		want int
	}{
		{1549, true, 0}, {1550, false, 0}, {1550, true, 2}, {1819, false, 0}, {1820, false, 3}, {2050, false, 4}, {2400, false, 4},
	} {
		if got := chooseEconomic(opts, time.Duration(tc.ms)*time.Millisecond, tc.aged); got.origins != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestEconomicWaitAndFeedback(t *testing.T) {
	s := new(economicState)
	live := map[types.Hash][]types.PublicDependency{{1}: nil}
	for _, tc := range []struct {
		stamp uint64
		aged  bool
	}{{100, false}, {100, false}, {111, false}, {112, true}, {90, false}, {101, false}} {
		if _, aged := s.snapshot(live, tc.stamp); aged != tc.aged {
			t.Fatal(tc)
		}
	}
	s.snapshot(nil, 102)
	s.observe(32, 163000)
	s.observe(32, 167000)
	s.observe(32, MaxProofBytes+1)
	sizes, aged := s.snapshot(live, 151)
	if aged || sizes[sizeBucket(32)] != 164000 {
		t.Fatal(aged, sizes)
	}
	rows := make(map[types.PublicDependency]bool)
	for i := range 32 {
		rows[types.PublicDependency{byte(i)}] = true
	}
	tree := new(publicTree)
	a := tree.estimate(treeFixture(2), nil, rows, [6]int{}, 2)
	b := tree.estimate(treeFixture(2), nil, rows, sizes, 2)
	if a.saved() >= 0 || b.saved() <= 0 || a.claims != 32 {
		t.Fatal(a, b)
	}
}

func TestEconomicPreparedCoverage(t *testing.T) {
	var rows []types.PublicDependency
	selected := map[types.PublicDependency]bool{}
	for i := range 64 {
		row := types.PublicDependency{18: 0x81, 19: 0xa3, 20: 36, 21: 32, 22: byte(i + 1)}
		rows = append(rows, row)
		selected[row] = true
	}
	claims, err := v6.Project(types.PublicUnion(rows))
	if err != nil {
		t.Fatal(err)
	}
	var children []v6.Artifact
	var raw []byte
	for i := range 4 {
		children = append(children, v6.Artifact{Claims: claims[i*16*72 : (i+1)*16*72], Proof: []byte{1}})
	}
	for d := claims; len(d) > 0; d = d[72:] {
		raw = append(raw, d[:72]...)
		raw = append(raw, make([]byte, 5646)...)
	}
	root := v6.Artifact{Claims: claims, Proof: make([]byte, 211111)}
	tree := publicTree{nodes: []v6.Artifact{root}}
	for _, direct := range []bool{false, true} {
		branch, records := children, []byte(nil)
		if direct {
			branch, records = nil, raw
		}
		choice := tree.estimate(branch, records, selected, [6]int{}, 4)
		if choice.work != 1 || choice.proofBytes != len(root.Proof) || choice.covered != 64 || !choice.fits(250*time.Millisecond) || choice.fits(249*time.Millisecond) {
			t.Fatal(choice)
		}
		delete(selected, rows[0])
		if c := tree.estimate(branch, records, selected, [6]int{}, 4); c.fits(250*time.Millisecond) || c.claims != 63 {
			t.Fatal("prune budget", c)
		}
		selected[rows[0]] = true
	}
}

func TestEconomicColdFanIn(t *testing.T) {
	for _, count := range []int{17, 31, 32, 48, 64} {
		tree := &publicTree{economy: new(economicState)}
		var fan []int
		leaves := treeFixture(count)
		_, err := tree.prepare(context.Background(), nil, leaves, func(_ context.Context, out, raw []byte, in []v6.Artifact) ([]byte, v6.Stats, error) {
			if len(in) > 16 || !bytes.Equal(publicUnion(in), out) {
				t.Fatal("invalid subtree")
			}
			fan = append(fan, len(in))
			return []byte{1}, v6.Stats{Trees: 1}, nil
		})
		if err != nil || len(fan) != (count-1+14)/15 || !bytes.Equal(tree.nodes[0].Claims, publicUnion(leaves)) {
			t.Fatal(count, err, fan)
		}
		if count == 64 && !slices.Equal(fan, []int{4, 16, 16, 16, 16}) {
			t.Fatal(fan)
		}
	}
}

func TestEconomicColdAndRecovery(t *testing.T) {
	tree := &publicTree{economy: new(economicState)}
	now := time.Unix(100, 0)
	tree.economy.backoff(now)
	if !tree.economy.cooling(now.Add(7*time.Second)) || tree.economy.cooling(now.Add(8*time.Second)) {
		t.Fatal("cooldown boundary")
	}
	cold := tree.estimate(treeFixture(5), nil, nil, [6]int{}, 5)
	if cold.fits(2450*time.Millisecond) || !cold.fits(3200*time.Millisecond) {
		t.Fatal(cold)
	}
}
