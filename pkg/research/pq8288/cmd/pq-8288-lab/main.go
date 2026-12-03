// pq-8288-lab generates and independently re-admits an opt-in I0-I2 artifact
// bundle. It does not submit transactions or launch/activate a network.
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"time"

	shared "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/pqlab/crypto"
	lab "github.com/eth2030/eth2030/pqlab/draft"
)

type observation struct {
	Raw, Stripped, Key, SigningHash, Complete040ID string
}
type bundle struct {
	Schema                                                        int
	Scope                                                         string
	ProofRevision, AggregationRevision, BackendRevision, Bindings string
	Protocol                                                      uint32
	GOOS, GOARCH                                                  string
	ActivationBlocked                                             bool
	Cases                                                         []observation
	ProofSHA256, PrunedSHA256                                     string
	DurationsNS                                                   map[string]int64
}

var verifiers = shared.Verifiers{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: types.HexToAddress("0x1003")}

func toHex(b []byte) string { return "0x" + hex.EncodeToString(b) }
func unhex(s string) ([]byte, error) {
	if len(s) < 2 || s[:2] != "0x" {
		return nil, errors.New("expected hex DATA")
	}
	return hex.DecodeString(s[2:])
}
func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func generate(b *leanvm.Backend, n int, deterministic bool) (bundle, []byte, []byte, error) {
	r := bundle{Schema: 1, Scope: "I0-I2-components-only", ProofRevision: string(lab.Proof040), AggregationRevision: string(lab.Aggregation870), BackendRevision: leanvm.Revision, Bindings: leanvm.BindingsVersion, Protocol: leanvm.ProtocolVersion, GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, ActivationBlocked: true, DurationsNS: make(map[string]int64)}
	if n < 1 || n > leanvm.MaxSigningInputs {
		return r, nil, nil, leanvm.ErrBudget
	}
	signatures := make([]leanvm.SignedMessage, 0, n)
	var transactions []*lab.Transaction
	start := time.Now()
	for i := 0; i < n; i++ {
		var seed [32]byte
		if deterministic {
			seed = sha256.Sum256([]byte(fmt.Sprintf("ETH2030 PUBLIC FIXTURE ONLY %d", i)))
		} else {
			if _, err := rand.Read(seed[:]); err != nil {
				return r, nil, nil, err
			}
		}
		probe, err := b.SignFixture(seed, [32]byte{})
		if err != nil {
			return r, nil, nil, err
		}
		data := make([]byte, 64+leanvm.SignatureBytes)
		copy(data, probe.Claim.Key[:])
		p := &types.FrameProof12714{ChainID: big.NewInt(1337), Sender: types.Address{0: 0xab, 18: byte(i >> 8), 19: byte(i)}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{
			{Mode: 4, Target: &verifiers.LeanSPHINCS, Data: data, Limits: types.FrameGasLimits{Execution: 13300}},
			{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}},
		}}
		h, err := p.SigningHash()
		if err != nil {
			return r, nil, nil, err
		}
		sig, err := b.SignFixture(seed, h)
		if err != nil {
			return r, nil, nil, err
		}
		copy(p.Frames[0].Data[64:], sig.Signature)
		x, err := lab.New(p, lab.Proof040)
		if err != nil {
			return r, nil, nil, err
		}
		if err := x.AuthorizePQ(verifiers, sig.Claim.Key); err != nil {
			return r, nil, nil, err
		}
		id, err := x.IdentifyingHash()
		if err != nil {
			return r, nil, nil, err
		}
		raw, err := x.Encode()
		if err != nil {
			return r, nil, nil, err
		}
		a, err := lab.New(p, lab.Aggregation870)
		if err != nil {
			return r, nil, nil, err
		}
		stripped, err := a.Strip([]int{0}, verifiers.LeanSPHINCS)
		if err != nil {
			return r, nil, nil, err
		}
		wire, err := stripped.Encode()
		if err != nil {
			return r, nil, nil, err
		}
		r.Cases = append(r.Cases, observation{Raw: toHex(raw), Stripped: toHex(wire), Key: toHex(sig.Claim.Key[:]), SigningHash: h.Hex(), Complete040ID: id.Hex()})
		signatures = append(signatures, sig)
		transactions = append(transactions, stripped)
	}
	r.DurationsNS["fresh_signing_and_go_policy"] = time.Since(start).Nanoseconds()
	start = time.Now()
	aggregate, err := b.Prove(nil, signatures, nil)
	if err != nil {
		return r, nil, nil, err
	}
	r.DurationsNS["aggregate_proving"] = time.Since(start).Nanoseconds()
	start = time.Now()
	if err := lab.VerifyBlockProof(b, transactions, verifiers.LeanSPHINCS, aggregate.Proof); err != nil {
		return r, nil, nil, err
	}
	r.DurationsNS["aggregate_verification"] = time.Since(start).Nanoseconds()
	selected, err := lab.BlockDependencies(transactions[:1], verifiers.LeanSPHINCS)
	if err != nil {
		return r, nil, nil, err
	}
	start = time.Now()
	pruned, err := b.Prove([]leanvm.Artifact{aggregate}, nil, selected)
	if err != nil {
		return r, nil, nil, err
	}
	r.DurationsNS["recursive_pruning"] = time.Since(start).Nanoseconds()
	r.ProofSHA256 = sum(aggregate.Proof)
	r.PrunedSHA256 = sum(pruned.Proof)
	return r, aggregate.Proof, pruned.Proof, nil
}

// verify re-derives all claims/hashes/encodings and performs real cryptographic
// checks; it does not trust the producer's timing, scope or PASS assertions.
func verify(b *leanvm.Backend, r bundle, proof, pruned []byte) error {
	if r.Schema != 1 || r.Scope != "I0-I2-components-only" || !r.ActivationBlocked || r.ProofRevision != string(lab.Proof040) || r.AggregationRevision != string(lab.Aggregation870) || r.BackendRevision != leanvm.Revision || r.Bindings != leanvm.BindingsVersion || r.Protocol != leanvm.ProtocolVersion {
		return errors.New("unlocked or inflated bundle scope")
	}
	if len(r.Cases) < 1 || len(r.Cases) > leanvm.MaxSigningInputs || sum(proof) != r.ProofSHA256 || sum(pruned) != r.PrunedSHA256 {
		return errors.New("bundle count/proof digest")
	}
	var transactions []*lab.Transaction
	seen := make(map[leanvm.Claim]bool)
	for _, row := range r.Cases {
		raw, err := unhex(row.Raw)
		if err != nil {
			return err
		}
		x, err := lab.Decode(raw, lab.Proof040, lab.Complete, types.Address{})
		if err != nil {
			return err
		}
		h, err := x.SigningHash()
		if err != nil || h.Hex() != row.SigningHash {
			return errors.New("signing hash")
		}
		id, err := x.IdentifyingHash()
		if err != nil || id.Hex() != row.Complete040ID {
			return errors.New("complete040 identity")
		}
		pk, err := unhex(row.Key)
		if err != nil || len(pk) != 32 {
			return errors.New("public key")
		}
		if err := x.AuthorizePQ(verifiers, [32]byte(pk)); err != nil {
			return err
		}
		p, err := x.CompleteCopy()
		if err != nil {
			return err
		}
		// Schema 1 records the generator's single transaction-bound PQ claim.
		// This is an evidence format restriction, not an EIP validity rule.
		if len(p.Frames) != 2 {
			return errors.New("schema 1 requires one PROOF followed by one VERIFY")
		}
		f, v := p.Frames[0], p.Frames[1]
		if f.Mode != types.ModeProof12714 || f.Flags != 0 || f.Target == nil || *f.Target != verifiers.LeanSPHINCS || f.Limits.Execution < lab.VerifierCallGas || len(f.Data) != 64+leanvm.SignatureBytes || !bytes.Equal(f.Data[:32], pk) || !bytes.Equal(f.Data[32:64], make([]byte, 32)) || v.Mode != types.ModeVerify || v.Flags != 3 || v.Target != nil || len(v.Data) != 0 {
			return errors.New("schema 1 fresh PQ frame shape")
		}
		claim := leanvm.Claim{Key: [32]byte(pk), Message: h}
		if seen[claim] {
			return errors.New("duplicate fresh PQ case")
		}
		seen[claim] = true
		a, err := lab.New(p, lab.Aggregation870)
		if err != nil {
			return err
		}
		s, err := a.Strip([]int{0}, verifiers.LeanSPHINCS)
		if err != nil {
			return err
		}
		expected, err := s.Encode()
		if err != nil {
			return err
		}
		wire, err := unhex(row.Stripped)
		if err != nil || !bytes.Equal(wire, expected) {
			return errors.New("stripped encoding")
		}
		xs, err := lab.Decode(wire, lab.Aggregation870, lab.Block, verifiers.LeanSPHINCS)
		if err != nil {
			return err
		}
		sh, _ := xs.SigningHash()
		if sh != h {
			return errors.New("stripped signing hash")
		}
		g1, _ := x.GasBudget()
		g2, _ := xs.GasBudget()
		if g1 != g2 {
			return errors.New("stripped gas budget")
		}
		if _, err := xs.IdentifyingHash(); !errors.Is(err, lab.ErrMissingWitness) {
			return errors.New("identity gate opened")
		}
		transactions = append(transactions, xs)
	}
	if err := lab.VerifyBlockProof(b, transactions, verifiers.LeanSPHINCS, proof); err != nil {
		return err
	}
	if err := lab.VerifyBlockProof(b, transactions[:1], verifiers.LeanSPHINCS, pruned); err != nil {
		return err
	}
	if len(transactions) > 1 {
		if err := lab.VerifyBlockProof(b, transactions[:1], verifiers.LeanSPHINCS, proof); err == nil {
			return errors.New("superset accepted as subset")
		}
		if err := lab.VerifyBlockProof(b, transactions, verifiers.LeanSPHINCS, pruned); err == nil {
			return errors.New("missing claim accepted")
		}
	}
	return nil
}

func readBounded(path string, n int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, n+1))
	if e == nil && int64(len(b)) > n {
		e = errors.New("artifact size budget")
	}
	return b, e
}

func run(args []string) error {
	f := flag.NewFlagSet("pq-8288-lab", flag.ContinueOnError)
	out := f.String("out", "", "new output directory")
	dir := f.String("verify", "", "re-admit an existing bundle directory")
	n := f.Int("claims", 2, "fresh PQ transactions (1..256; local job bound)")
	deterministic := f.Bool("public-fixture", false, "use public deterministic seeds; never use for funds")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || (*out == "") == (*dir == "") {
		return errors.New("choose exactly one of -out DIR or -verify DIR")
	}
	b, err := leanvm.New(2)
	if err != nil {
		return err
	}
	if *dir != "" {
		data, err := readBounded(filepath.Join(*dir, "bundle.json"), 16<<20)
		if err != nil {
			return err
		}
		r, err := decodeBundle(data)
		if err != nil {
			return err
		}
		proof, err := readBounded(filepath.Join(*dir, "aggregate.proof"), leanvm.MaxProofBytes)
		if err != nil {
			return err
		}
		pruned, err := readBounded(filepath.Join(*dir, "pruned.proof"), leanvm.MaxProofBytes)
		if err != nil {
			return err
		}
		if err := verify(b, r, proof, pruned); err != nil {
			return err
		}
		fmt.Printf("Verified %d fresh PQ cases and real exact-set/pruned aggregates; activation remains blocked\n", len(r.Cases))
		return nil
	}
	// Refuse overwriting historical evidence.
	if err := os.Mkdir(*out, 0755); err != nil {
		return err
	}
	r, proof, pruned, err := generate(b, *n, *deterministic)
	if err != nil {
		return err
	}
	if err := verify(b, r, proof, pruned); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	for name, contents := range map[string][]byte{"bundle.json": append(data, '\n'), "aggregate.proof": proof, "pruned.proof": pruned} {
		if err := os.WriteFile(filepath.Join(*out, name), contents, 0644); err != nil {
			return err
		}
	}
	fmt.Printf("Generated and re-admitted %d fresh PQ cases; aggregate=%d bytes, pruned=%d bytes; activation remains blocked\n", len(r.Cases), len(proof), len(pruned))
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
