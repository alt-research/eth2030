package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	v6 "github.com/eth2030/eth2030/core/public8288"
)

func TestLaneBinding(t *testing.T) {
	const plan = `{
 "service":"` + service + `","certificates_checked":true,"runtime_dir":"/run/rt",
 "services":[{},{"CUDA_VISIBLE_DEVICES":"1","argv":["--backend","cuda","--profiles","6","--listen","127.0.0.1:9446"]}],
 "builders":{"beta":{"relays":[[],["--socket","/run/rt/beta/1.sock","--upstream","127.0.0.1:9446"]],
 "el_flags":["--public8288.socket","/run/rt/beta/1.sock","--public8288.backend","cuda","--public8288.session","pip3",
 "--public8288.region","0202020202020202020202020202020202020202020202020202020202020202","--public8288.generation","2"]}}}`
	cfg, err := route([]byte(plan), "/run")
	if err != nil || cfg.Socket != "/run/rt/beta/1.sock" || cfg.Region[31] != 2 || cfg.Generation != 2 || cfg.CacheDir != "" || !cfg.SingleAttemptAGG3 {
		t.Fatalf("bad configuration: %+v %v", cfg, err)
	}
	for _, m := range [][2]string{{"true", "false"}, {service, "stale"}, {"9446", "9445"}, {"1.sock", "0.sock"}, {`"1"`, `"0"`}, {"cuda", "cpu"}, {"pip3", "invalid"}, {"--public8288.generation", "--public8288.socket"}, {"02020202", "zz"}} {
		if _, err := route([]byte(strings.ReplaceAll(plan, m[0], m[1])), "/run"); err == nil {
			t.Errorf("accepted replacement %q", m)
		}
	}
	if _, err := route([]byte(plan), "/wrong"); err == nil {
		t.Error("wrong run directory")
	}
}

func TestOneStrictSubset(t *testing.T) {
	claims, proof, err := v6.ReadinessVector()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		stats v6.Stats
		err   error
		ok    bool
	}{
		{"remote", v6.Stats{Trees: 2}, nil, true},
		{"no work", v6.Stats{}, nil, false},
		{"local cache", v6.Stats{Trees: 1, LocalHit: true}, nil, false},
		{"fallback", v6.Stats{Trees: 1, SmallCPU: true}, nil, false},
		{"records", v6.Stats{Trees: 1, Uploaded: 1}, nil, false},
		{"timeout", v6.Stats{}, context.DeadlineExceeded, false},
		{"invalid proof", v6.Stats{Trees: 1}, v6.ErrInvalidOutput, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := probe(t.Context(), func(_ context.Context, output, records []byte, children []v6.Artifact) ([]byte, v6.Stats, error) {
				calls++
				if !bytes.Equal(output, claims[72:]) || len(records) != 0 || len(children) != 1 || !bytes.Equal(claims, children[0].Claims) || !bytes.Equal(proof, children[0].Proof) {
					t.Fatal("unexpected proof request")
				}
				return []byte{1}, tc.stats, tc.err
			})
			if calls != 1 || (err == nil) != tc.ok || tc.err != nil && !errors.Is(err, tc.err) {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}
