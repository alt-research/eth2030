package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/types"
)

const (
	chainID      = 8288002
	service      = "020d0412c51e32bd374d0659f29e8b89d0728979"
	walletPrefix = "0x6026601f5f396008b060265260465f6181a3b46019575f5ffd5b60035f5faa2420"
)

var extensions = types.FrameExtensions{ProofClaimsRevision: types.Public8288Revision, Dependency8288: true, Proof12714: true, ProofClaims: true, ReservedNonceKeys8141: true}

func manifest(path, digest string) (types.Hash, error) {
	var zero types.Hash
	b, err := os.ReadFile(path)
	if err != nil {
		return zero, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
		return zero, errors.New("release manifest digest mismatch")
	}
	var m struct {
		Schema      int
		Profile     string
		Network     uint64 `json:"network_id"`
		Service     string `json:"cuda_service"`
		Genesis     string `json:"el_genesis"`
		Fork        string `json:"gloas_fork_version"`
		ProfileHash string `json:"profile_sha256"`
	}
	if json.Unmarshal(b, &m) != nil || m.Schema != 1 || m.Network != chainID || m.Profile != dep.PublicProfile || m.Service != service || m.Fork != "0x82880006" || m.ProfileHash != "fffa3553087ae2f87ca80205f4ab5b0c0ecd8ddd37fa2ae2db37ee6d3ddc94f5" {
		return zero, errors.New("wrong RC3 release profile")
	}
	h, err := data(m.Genesis, 32)
	if err != nil {
		return zero, errors.New("invalid release genesis")
	}
	return types.BytesToHash(h), nil
}

// Take the route from the operator's authenticated, certificate-checked tenant
// plan. A sender opens its own client session and never owns the Sidecar.
func route(path, tenant, pkg string, genesis types.Hash) (v6.Config, error) {
	var cfg v6.Config
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	var plan struct {
		Service  string
		Checked  bool `json:"certificates_checked"`
		Builders map[string]struct {
			Flags []string `json:"el_flags"`
		}
	}
	if json.Unmarshal(b, &plan) != nil || plan.Service != service || !plan.Checked {
		return cfg, errors.New("expected a certificate-checked RC3 plan.json")
	}
	flags := plan.Builders[tenant].Flags
	get := func(k string) string {
		name := "--public8288." + k
		i := slices.Index(flags, name)
		if i < 0 || i+1 >= len(flags) || slices.Contains(flags[i+1:], name) {
			return ""
		}
		return flags[i+1]
	}
	region, err := data("0x"+get("region"), 32)
	if err != nil {
		return cfg, errors.New("missing tenant or invalid region")
	}
	generation, err := strconv.ParseUint(get("generation"), 10, 64)
	session, socket := get("session"), get("socket")
	if err != nil || generation == 0 || get("backend") != "cuda" || session == "" || !v6.ValidSession(session) || !filepath.IsAbs(socket) {
		return cfg, errors.New("invalid CUDA tenant route")
	}
	if info, err := os.Stat(socket); err != nil || info.Mode()&os.ModeSocket == 0 {
		return cfg, fmt.Errorf("missing Sidecar socket %s", socket)
	}
	cfg = v6.Config{Package: pkg, Session: session, Backend: "cuda", Generation: generation, Socket: socket, Scope: genesis, SingleAttemptAGG3: true}
	copy(cfg.Region[:], region)
	return cfg, nil
}

// The zero message in the 90-byte dependency resolves to this transaction's
// signing hash. The funded wallet executes HASCLAIM and approves its own fee.
func candidate(w wallet, nonce uint64, maxFee *big.Int) (*types.Transaction, error) {
	if len(w.Public) != 36 || nonce == ^uint64(0) {
		return nil, errors.New("invalid key or exhausted nonce")
	}
	var row types.PublicDependency
	row[18], row[19], row[20], row[21] = 0x81, 0xa3, 36, 32
	copy(row[22:], w.Public)
	return types.NewPublic8288Transaction(&types.FrameProof12714{
		Sender: w.Address, Nonce: nonce, ChainID: big.NewInt(chainID),
		Frames: []types.Frame8141{
			{Mode: 5, Data: row[:], Limits: types.FrameGasLimits{Execution: types.DependencyExecutionGas8288}},
			{Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
		},
		Fees: types.FrameFeeBudget{MaxFee: new(big.Int).Set(maxFee), MaxPriorityFeePerGas: big.NewInt(1)},
	})
}

func prove(ctx context.Context, runner *dep.Runner, pkg string, ws []wallet, txs []*types.Transaction) ([]byte, []types.Hash, error) {
	for i := 1; i < len(ws); i++ {
		if bytes.Compare(ws[i-1].Public, ws[i].Public) >= 0 {
			return nil, nil, errors.New("noncanonical wallet order")
		}
	}
	signatures, err := native(ctx, pkg, ws, txs)
	if err != nil {
		return nil, nil, err
	}
	input, err := dep.EncodePublicWrapper(txs, signatures, nil)
	if err != nil {
		return nil, nil, err
	}
	verified, err := dep.VerifyWrapper(ctx, input, extensions, nil, runner)
	if err != nil {
		return nil, nil, fmt.Errorf("individual verification: %w", err)
	}
	proof, err := runner.AggregatePublic(ctx, txs, extensions, []*dep.VerifiedWrapper{verified})
	if err != nil {
		return nil, nil, fmt.Errorf("v6 aggregation: %w", err)
	}
	wire, err := dep.EncodePublicWrapper(txs, nil, proof)
	if err != nil {
		return nil, nil, err
	}
	wrapped, err := dep.VerifyWrapper(ctx, wire, extensions, nil, runner)
	if err != nil {
		return nil, nil, fmt.Errorf("Mode 1 verification: %w", err)
	}
	if !slices.Equal(verified.IDs(), wrapped.IDs()) {
		return nil, nil, errors.New("proof changed transaction IDs")
	}
	return wire, wrapped.IDs(), nil
}

func walletCode(w wallet) string { return walletPrefix + hex.EncodeToString(w.Public) }
