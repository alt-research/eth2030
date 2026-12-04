//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import (
	"bytes"
	"encoding/json"
	"github.com/eth2030/eth2030/pqlab/crypto"
	"os"
	"path/filepath"
	"testing"
)

func TestPQBundleReadmissionControls(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	r, proof, pruned, err := generate(b, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(b, r, proof, pruned); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	changes := map[string]func(*bundle){
		"inflated-scope": func(r *bundle) { r.Scope = "devnet-qualified" },
		"activation":     func(r *bundle) { r.ActivationBlocked = false },
		"backend":        func(r *bundle) { r.BackendRevision = "latest" },
		"protocol":       func(r *bundle) { r.Protocol = 2 },
		"core":           func(r *bundle) { r.ProofRevision = r.AggregationRevision },
		"cases":          func(r *bundle) { r.Cases = nil },
		"dropped-case":   func(r *bundle) { r.Cases = r.Cases[:1] },
		"duplicate-case": func(r *bundle) { r.Cases[1] = r.Cases[0] },
		"key":            func(r *bundle) { r.Cases[0].Key = "0x" + string(bytes.Repeat([]byte("00"), 32)) },
		"signinghash":    func(r *bundle) { r.Cases[0].SigningHash = r.Cases[0].Complete040ID },
		"identity":       func(r *bundle) { r.Cases[0].Complete040ID = r.Cases[0].SigningHash },
		"stripped":       func(r *bundle) { r.Cases[0].Stripped = r.Cases[0].Raw },
		"bad-raw":        func(r *bundle) { r.Cases[0].Raw = "0x06c0" },
		"proof-digest":   func(r *bundle) { r.ProofSHA256 = "invalid" },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			var q bundle
			if err := json.Unmarshal(encoded, &q); err != nil {
				t.Fatal(err)
			}
			change(&q)
			if err := verify(b, q, proof, pruned); err == nil {
				t.Fatal("false bundle qualified")
			}
		})
	}
	for _, which := range []string{"aggregate", "pruned"} {
		t.Run(which+"-valid-digest-bad-proof", func(t *testing.T) {
			q := r
			p1, p2 := bytes.Clone(proof), bytes.Clone(pruned)
			if which == "aggregate" {
				p1[len(p1)/2] ^= 1
				q.ProofSHA256 = sum(p1)
			} else {
				p2[len(p2)/2] ^= 1
				q.PrunedSHA256 = sum(p2)
			}
			if err := verify(b, q, p1, p2); err == nil {
				t.Fatal("digest-only proof acceptance")
			}
		})
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(path, []byte("12345"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readBounded(path, 4); err == nil {
		t.Fatal("read budget bypassed")
	}
	if _, _, _, err := generate(b, 0, true); err == nil {
		t.Fatal("empty experiment")
	}
	if err := run([]string{}); err == nil {
		t.Fatal("missing output mode")
	}
}
