//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package integration

import (
	"bytes"
	"errors"
	"math/big"
	"testing"

	shared "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
	lab "github.com/eth2030/eth2030/pqlab/draft"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

var componentVerifiers = shared.Verifiers{Secp256k1: types.HexToAddress("0x1001"), P256: types.HexToAddress("0x1002"), LeanSPHINCS: types.HexToAddress("0x1003")}

func lifecycleTransaction(t *testing.T, b *leanvm.Backend, seed [32]byte, sharedProofs bool) (*types.FrameProof12714, leanvm.SignedMessage) {
	t.Helper()
	probe, err := b.SignFixture(seed, [32]byte{})
	if err != nil {
		t.Fatal(err)
	}
	f := types.Frame8141{Mode: types.ModeProof12714, Target: &componentVerifiers.LeanSPHINCS, Data: make([]byte, 64+leanvm.SignatureBytes), Limits: types.FrameGasLimits{Execution: lab.VerifierCallGas}}
	copy(f.Data, probe.Claim.Key[:])
	p := &types.FrameProof12714{ChainID: big.NewInt(1337), Sender: types.Address{0: 0xab, 19: seed[0]}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(10000000), MaxPriorityFeePerGas: big.NewInt(1)}, Frames: []types.Frame8141{f}}
	if sharedProofs {
		p.Frames = append(p.Frames, f)
		inline, err := b.SignFixture([32]byte{0x79}, [32]byte{0x70})
		if err != nil {
			t.Fatal(err)
		}
		data := append(append(append([]byte{}, inline.Claim.Key[:]...), inline.Claim.Message[:]...), inline.Signature...)
		p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeProof12714, Flags: types.ProofCommitFlag12714, Target: &componentVerifiers.LeanSPHINCS, Data: data, Limits: f.Limits})
	}
	p.Frames = append(p.Frames, types.Frame8141{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 50000}})
	hash, err := p.SigningHash()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := b.SignFixture(seed, hash)
	if err != nil {
		t.Fatal(err)
	}
	copy(f.Data[64:], signed.Signature)
	return p, signed
}

func componentView(t *testing.T, p *types.FrameProof12714, revision lab.Revision) *lab.Transaction {
	t.Helper()
	x, err := lab.New(p, revision)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

// This tests independent latest-040 claim/policy and 8288 aggregation components.
// Passing it is not permission to compose their incompatible transaction IDs
// into node consensus or skip the inline-proof/account-validity obligations.
func TestPQDraftAggregateLifecycleIntegration(t *testing.T) {
	b, err := leanvm.New(2)
	if err != nil {
		t.Fatal(err)
	}
	p, a := lifecycleTransaction(t, b, [32]byte{0x71}, true)
	q, c := lifecycleTransaction(t, b, [32]byte{0x72}, false)
	x, y := componentView(t, p, lab.Proof040), componentView(t, q, lab.Proof040)
	for i, pair := range []struct {
		tx  *lab.Transaction
		key [32]byte
	}{{x, a.Claim.Key}, {y, c.Claim.Key}} {
		if err := pair.tx.AuthorizePQ(componentVerifiers, pair.key); err != nil {
			t.Fatalf("complete transaction %d did not authenticate: %v", i, err)
		}
	}
	xa, ya := componentView(t, p, lab.Aggregation870), componentView(t, q, lab.Aggregation870)
	strip := func(original *lab.Transaction, indices []int, context lab.Context) *lab.Transaction {
		t.Helper()
		s, err := original.Strip(indices, componentVerifiers.LeanSPHINCS)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := s.Encode()
		if err != nil {
			t.Fatal(err)
		}
		out, err := lab.Decode(raw, lab.Aggregation870, context, componentVerifiers.LeanSPHINCS)
		if err != nil {
			t.Fatal(err)
		}
		h1, _ := original.SigningHash()
		h2, _ := out.SigningHash()
		g1, _ := original.GasBudget()
		g2, _ := out.GasBudget()
		full, _ := original.Encode()
		length, _ := out.CompleteEncodedLength()
		if h1 != h2 || g1 != g2 || length != len(full) {
			t.Fatal("transmitted stripping changed signing, pricing or recoverable length")
		}
		for _, i := range indices {
			n, err := out.DataLength(i)
			if err != nil || n != 64+leanvm.SignatureBytes {
				t.Fatal("stripped frame lost observable inline data length", err)
			}
		}
		if _, err := out.IdentifyingHash(); !errors.Is(err, lab.ErrMissingWitness) {
			t.Fatal("stripped identity conflict was silently resolved", err)
		}
		if _, err := out.CompleteCopy(); !errors.Is(err, lab.ErrMissingWitness) {
			t.Fatal("fabricated raw signature from stripped coverage", err)
		}
		if _, err := lab.Decode(raw, lab.Proof040, lab.Complete, componentVerifiers.LeanSPHINCS); err == nil {
			t.Fatal("stripped transport bypassed latest-profile activation gate")
		}
		return out
	}
	xs, ys := strip(xa, []int{0, 1}, lab.PoolAggregate), strip(ya, []int{0}, lab.PoolAggregate)
	txs := []*lab.Transaction{ys, xs}
	deps, err := lab.BlockDependencies(txs, componentVerifiers.LeanSPHINCS)
	if err != nil || len(deps) != 2 {
		t.Fatal("duplicate/committed proof changed aggregate coverage", err)
	}
	wire, err := lab.DependencyBytes(deps)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := lab.ParseDependencies(wire)
	if err != nil || len(parsed) != 2 {
		t.Fatal(err)
	}
	var statement []byte
	for _, claim := range parsed {
		statement = append(statement, claim.Message[:]...)
		statement = append(statement, claim.Key[:]...)
	}
	header, err := lab.DependencyHash(parsed)
	if err != nil || header != types.BytesToHash(gethcrypto.Keccak256(statement)) || header == types.BytesToHash(gethcrypto.Keccak256(wire)) {
		t.Fatal("header dependency commitment confused with transport digest", err)
	}
	child, err := b.Prove(nil, []leanvm.SignedMessage{a}, nil)
	if err != nil {
		t.Fatal(err)
	}
	union, err := b.Prove([]leanvm.Artifact{child}, []leanvm.SignedMessage{c}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Verify(union.Proof, parsed); err != nil {
		t.Fatal("received dependency statement did not verify", err)
	}
	if err := lab.VerifyBlockProof(b, txs, componentVerifiers.LeanSPHINCS, union.Proof); err != nil {
		t.Fatal(err)
	}
	reserved := bytes.Clone(wire)
	reserved[31] = 0x11
	for name, badWire := range map[string][]byte{"reserved-scheme": reserved, "duplicate": append(bytes.Clone(wire), wire[:96]...), "unsorted": append(bytes.Clone(wire[96:]), wire[:96]...)} {
		t.Run(name, func(t *testing.T) {
			if _, err := lab.ParseDependencies(badWire); err == nil {
				t.Fatal("noncanonical dependency transport admitted")
			}
		})
	}
	t.Run("exact-set-and-shared-pruning", func(t *testing.T) {
		if err := lab.VerifyBlockProof(b, []*lab.Transaction{xs}, componentVerifiers.LeanSPHINCS, union.Proof); err == nil {
			t.Fatal("superset accepted after selection changed")
		}
		keep, err := lab.BlockDependencies([]*lab.Transaction{xs}, componentVerifiers.LeanSPHINCS)
		if err != nil || len(keep) != 1 {
			t.Fatal(err)
		}
		pruned, err := b.Prove([]leanvm.Artifact{union}, nil, keep)
		if err != nil {
			t.Fatal(err)
		}
		partial := strip(xa, []int{0}, lab.Block)
		partialWire, _ := partial.Encode()
		if _, err := lab.Decode(partialWire, lab.Aggregation870, lab.PoolAggregate, componentVerifiers.LeanSPHINCS); err == nil {
			t.Fatal("partially stripped transaction admitted as full pool aggregate form")
		}
		for _, selected := range []*lab.Transaction{xs, partial} {
			if err := lab.VerifyBlockProof(b, []*lab.Transaction{selected}, componentVerifiers.LeanSPHINCS, pruned.Proof); err != nil {
				t.Fatal("discarded a claim still needed by a shared/partly-inline proof", err)
			}
		}
		if err := lab.VerifyBlockProof(b, txs, componentVerifiers.LeanSPHINCS, pruned.Proof); err == nil {
			t.Fatal("pruned proof authorized an omitted claim")
		}
		t.Run("inline-obligations-remain-separate", func(t *testing.T) {
			inline, err := y.CompleteCopy()
			if err != nil {
				t.Fatal(err)
			}
			inline.Frames[0].Data[700] ^= 1
			if err := componentView(t, inline, lab.Proof040).AuthorizePQ(componentVerifiers, c.Claim.Key); err == nil {
				t.Fatal("invalid inline proof authorized by aggregate coverage")
			}
			// Aggregate verification intentionally has no inline-proof, account
			// nonce or payment authority. Its success must not be called block
			// validity: the independent inline authorization above still fails.
			if err := lab.VerifyBlockProof(b, []*lab.Transaction{xs, componentView(t, inline, lab.Aggregation870)}, componentVerifiers.LeanSPHINCS, pruned.Proof); err != nil {
				t.Fatal("aggregate relation unexpectedly depended on an inline witness", err)
			}
		})
	})
	t.Run("invalid-coverage-and-availability", func(t *testing.T) {
		bad := bytes.Clone(union.Proof)
		bad[len(bad)/2] ^= 1
		for _, proof := range [][]byte{nil, bad, append([]byte{1}, union.Proof...)} {
			if err := lab.VerifyBlockProof(b, txs, componentVerifiers.LeanSPHINCS, proof); err == nil {
				t.Fatal("missing, mutated or version-prefixed proof accepted")
			}
		}
		if err := lab.VerifyBlockProof(nil, txs, componentVerifiers.LeanSPHINCS, union.Proof); !errors.Is(err, leanvm.ErrUnavailable) {
			t.Fatal("unavailable backend became a consensus validity verdict", err)
		}
		if err := lab.VerifyBlockProof(b, []*lab.Transaction{xa, ya}, componentVerifiers.LeanSPHINCS, nil); err != nil {
			t.Fatal("inline-only relation incorrectly required an aggregate", err)
		}
		if err := lab.VerifyBlockProof(b, []*lab.Transaction{xa, ya}, componentVerifiers.LeanSPHINCS, union.Proof); err == nil {
			t.Fatal("nonempty proof accepted for empty stripped set")
		}
	})
	if !errors.Is(lab.ActivationError(), lab.ErrComposition) {
		t.Fatal("unselected combined fork became activatable")
	}
}
