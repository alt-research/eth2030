package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

type plannerTrace struct {
	Arrivals []struct {
		Sent    int64
		Visible [2]int64
		IDs     []types.Hash
	}
	Slots []struct {
		Cut, Target, Peer, Budget int64
		Node                      int
		Gas                       uint64
	}
}

// Feed verified Mode 1 leaves to the real planner, without a speculative
// cache. Keep RC1 arrival clocks and peer delays fixed. No block execution
// or production proof latency can be inferred from this counterfactual.
func TestPublicPlannerReplay(t *testing.T) {
	path := os.Getenv("P3_PLANNER_CORPUS")
	if path == "" {
		t.Skip("requires sealed public groups and archived planner traces")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	groups := make([]coldGroup, 2048)
	var keys []byte
	for i := range groups {
		g := &groups[i]
		if err := dec.Decode(g); err != nil || g.First != i*groupSize || g.Kind != "leaf" || len(g.Keys) != 36*groupSize {
			t.Fatal(i, err)
		}
		keys = append(keys, g.Keys...)
	}
	txs, err := users(keys)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg := v6.Config{Package: os.Getenv("P3_RECOVERY_PACKAGE"), Backend: "cuda", Socket: filepath.Join(dir, "offline0"), Session: "liv3", Generation: 1, Scope: sha256.Sum256(keys)}
	open := func() *dep.Runner {
		r, err := dep.NewPairedPublicRunner(cfg, filepath.Join(dir, "offline1"), dir)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	verifier := open()
	defer verifier.Close()
	seals, err := admitCold(context.Background(), verifier, groups, txs)
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{"irregular", "sparse", "staggered"} {
		t.Run(pattern, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(os.Getenv("P3_PLANNER_TRACES"), pattern+".planner"))
			if err != nil {
				t.Fatal(err)
			}
			var trace plannerTrace
			if err := json.Unmarshal(data, &trace); err != nil || len(trace.Arrivals) != len(groups) {
				t.Fatal(err)
			}
			for i, a := range trace.Arrivals {
				if !slices.Equal(a.IDs, groups[i].Tx) {
					t.Fatal("wrong corpus", i)
				}
			}
			runners := [2]*dep.Runner{open(), open()}
			defer runners[0].Close()
			defer runners[1].Close()
			done := map[types.Hash]bool{}
			sizes := map[int]int{}
			var peak int64
			late := 0
			for j, b := range trace.Slots {
				if b.Node < 0 || b.Node > 1 || b.Target != int64(j+1)*4000000 || b.Cut >= b.Target || b.Peer < b.Target || b.Gas == 0 {
					t.Fatal("invalid slot", j)
				}
				var inputs []*dep.VerifiedWrapper
				var live []*types.Transaction
				ages := map[types.Hash]time.Duration{}
				sent := map[types.Hash]int64{}
				// Rebase age to the three-second floor without wall clock
				// sleeps. The measured lead determines the original target.
				shift := max(int64(0), 3000000-(b.Target-b.Cut))
				for i, a := range trace.Arrivals {
					age := b.Cut - a.Visible[b.Node]
					if age < 0 {
						continue
					}
					before := len(live)
					for _, tx := range txs[i*groupSize:][:groupSize] {
						id := tx.Hash()
						if !done[id] {
							live = append(live, tx)
							ages[id] = time.Duration(max(int64(0), age-shift)) * time.Microsecond
							sent[id] = a.Sent
						}
					}
					if len(live) > before {
						inputs = append(inputs, seals[i])
					}
				}
				if len(live) == 0 {
					continue
				}
				budget := b.Budget
				if budget == 0 {
					budget = b.Target - b.Cut - 200000
				} // RC1 logged an empty pool.
				now := time.Now()
				chosen := runners[b.Node].PlanPublicTimed(inputs, live, uint64(now.Unix()+4), b.Gas, now.Add(time.Duration(budget)*time.Microsecond), ages)
				sizes[len(chosen)]++
				for id := range chosen {
					at, ok := sent[id]
					if !ok || done[id] {
						t.Fatal("ineligible selection")
					}
					done[id] = true
					delta := b.Peer - at
					peak = max(peak, delta)
					if delta > 12000000 {
						late++
					}
				}
			}
			t.Logf("selected=%d late=%d peak_us=%d sizes=%v", len(done), late, peak, sizes)
			if late != 0 || len(done) != len(txs) {
				t.Fatal("planner missed deadline or left pending users")
			}
		})
	}
}
