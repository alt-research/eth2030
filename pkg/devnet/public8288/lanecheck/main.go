// Command lanecheck requests one recursive v6 proof through public-01's
// beta/1 Sidecar. It uses public fixture bytes and never opens a wallet or EL.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	v6 "github.com/eth2030/eth2030/core/public8288"
)

const service = "020d0412c51e32bd374d0659f29e8b89d0728979"

func arg(args []string, name string) string {
	i := slices.Index(args, name)
	if i < 0 || i+1 >= len(args) || slices.Contains(args[i+1:], name) {
		return ""
	}
	return args[i+1]
}

// Check both ends of the planned route. The operator must also correlate the
// result with the running coordinator's journal and physical GPU UUID.
func route(raw []byte, run string) (v6.Config, error) {
	var p struct {
		Service  string
		Checked  bool   `json:"certificates_checked"`
		Runtime  string `json:"runtime_dir"`
		Services []struct {
			GPU  string `json:"CUDA_VISIBLE_DEVICES"`
			Argv []string
		}
		Builders map[string]struct {
			Flags  []string `json:"el_flags"`
			Relays [][]string
		}
	}
	var cfg v6.Config
	if err := json.Unmarshal(raw, &p); err != nil {
		return cfg, err
	}
	beta := p.Builders["beta"]
	if !filepath.IsAbs(run) || p.Runtime != filepath.Join(run, "rt") || !p.Checked || p.Service != service || len(p.Services) != 2 || len(beta.Relays) != 2 {
		return cfg, errors.New("expected the certificate-checked public-01 plan under the active run directory")
	}
	socket := filepath.Join(p.Runtime, "beta", "1.sock")
	lane := p.Services[1]
	relay := beta.Relays[1]
	get := func(k string) string { return arg(beta.Flags, "--public8288."+k) }
	if lane.GPU != "1" || arg(lane.Argv, "--backend") != "cuda" || arg(lane.Argv, "--profiles") != "6" ||
		arg(lane.Argv, "--listen") != "127.0.0.1:9446" || arg(relay, "--upstream") != "127.0.0.1:9446" ||
		arg(relay, "--socket") != socket || get("socket") != socket || get("backend") != "cuda" {
		return cfg, errors.New("expected beta/1 -> 127.0.0.1:9446 -> profile 6 CUDA device 1")
	}
	region, err := hex.DecodeString(get("region"))
	if err != nil || len(region) != 32 || [32]byte(region) == [32]byte{} {
		return cfg, errors.New("invalid beta region")
	}
	generation, err := strconv.ParseUint(get("generation"), 10, 64)
	mode := get("session")
	if err != nil || generation == 0 || mode == "" || !v6.ValidSession(mode) {
		return cfg, errors.New("invalid beta generation or session")
	}
	return v6.Config{Package: filepath.Join(run, "build", "n.nupkg"), Socket: socket, Backend: "cuda", Session: mode,
		Region: [32]byte(region), Generation: generation, Scope: sha256.Sum256([]byte("public-01/lanecheck/v6")), SingleAttemptAGG3: true}, nil
}

func probe(ctx context.Context, prove func(context.Context, []byte, []byte, []v6.Artifact) ([]byte, v6.Stats, error)) error {
	claims, proof, err := v6.ReadinessVector()
	if err != nil {
		return err
	}
	// Drop the first of 16 claims. An identical selection would return the
	// original proof locally. Prove verifies the child and result independently.
	out, stats, err := prove(ctx, claims[72:], nil, []v6.Artifact{{Claims: claims, Proof: proof}})
	if err != nil {
		return err
	}
	if stats.Trees <= 0 || stats.LocalHit || stats.SmallCPU || stats.Uploaded != 0 || len(out) == 0 {
		return errors.New("missing recursive GPU work")
	}
	fmt.Printf("lane=1 verified=true claims=15 trees=%d proof_bytes=%d proof_sha256=%x\n", stats.Trees, len(out), sha256.Sum256(out))
	return nil
}

func check(run string) error {
	raw, err := os.ReadFile(filepath.Join(run, "plan", "plan.json"))
	if err != nil {
		return err
	}
	cfg, err := route(raw, run)
	if err != nil {
		return err
	}
	info, err := os.Lstat(cfg.Socket)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return errors.New("beta/1 is not a Unix socket")
	}
	c, err := v6.New(cfg)
	if err != nil {
		return err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return probe(ctx, c.Prove)
}

func main() {
	run := flag.String("run", "/srv/p0/run-01", "active RC3 build, plan and Sidecars directory")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := check(*run); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
