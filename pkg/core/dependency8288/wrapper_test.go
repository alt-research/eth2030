package dependency8288

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func extensions() types.FrameExtensions {
	return types.FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: types.LatestProofClaimsRevision, Dependency8288: true}
}
func transaction(t *testing.T, claim Claim, nonce uint64, declarations int) ([]byte, types.Hash, []types.FrameDependency8288) {
	t.Helper()
	dep := types.FrameDependency8288{Scheme: 0x10, DataHash: types.Hash(claim.Message), VerificationKeyHash: types.Hash(claim.Key)}
	p, err := (&types.FrameProof12714{ChainID: big.NewInt(1337), Nonce: nonce, Sender: types.Address{19: 1}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(1000000000000)}, Frames: []types.Frame8141{{Mode: 5, Data: bytes.Repeat(dep.Bytes(), declarations), Limits: types.FrameGasLimits{Execution: 3000 * uint64(declarations)}}, {Mode: 1, Flags: 3, Limits: types.FrameGasLimits{Execution: 10000}}}}).WithProofClaimsRevision(types.LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewFrameTransactionClaims(p)
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	deps, err := tx.Inner().(*types.FrameTx8141).DependenciesDraft8288()
	if err != nil {
		t.Fatal(err)
	}
	return wire, tx.Hash(), deps
}

// Fault backend only tests ownership/shape/error ordering. Genuine crypto
// coverage is mandatory in the separately built native integration campaign.
type faultBackend struct {
	calls   int
	failure error
}

func (f *faultBackend) Verify(context.Context, []byte, []Claim) error { f.calls++; return f.failure }
func (f *faultBackend) VerifyHeader(context.Context, []byte, types.Hash) error {
	f.calls++
	return f.failure
}
func (f *faultBackend) VerifyDirect(context.Context, Claim, []byte) error {
	f.calls++
	return f.failure
}
func (f *faultBackend) Prove(context.Context, []Artifact, []Signature, []Claim) (Artifact, error) {
	return Artifact{}, ErrUnavailable
}

type resolverFunc func(context.Context, types.Hash) ([]byte, error)

func (f resolverFunc) Resolve(c context.Context, h types.Hash) ([]byte, error) { return f(c, h) }

func TestWrapperUnionBeforeCryptoAndOwnedMaterial(t *testing.T) {
	claim := Claim{Key: [32]byte{1}, Message: [32]byte{2}}
	wire, id, deps := transaction(t, claim, 0, 17) // Seventeen declarations, one distinct claim.
	w := Wrapper{Transactions: [][]byte{wire}, Dependencies: deps, DirectProofs: [][]byte{make([]byte, 7740)}}
	raw, err := EncodeWrapper(w)
	if err != nil {
		t.Fatal(err)
	}
	b := new(faultBackend)
	owned, err := VerifyWrapper(context.Background(), raw, extensions(), nil, b)
	if err != nil || b.calls != 1 {
		t.Fatal(err, b.calls)
	}
	clear(raw)
	clear(wire)
	clear(deps[0].DataHash[:])
	w.DirectProofs[0][0] = 1
	txs, err := owned.Transactions()
	if err != nil || len(txs) != 1 || txs[0].Hash() != id || owned.direct[0].Signature[0] != 0 {
		t.Fatal("borrowed caller material", err)
	}
	txs[0].Inner().(*types.FrameTx8141).Frames[0].Data[0] = 0xff
	fresh, _ := owned.Transactions()
	if fresh[0].Hash() != id {
		t.Fatal("returned mutable transaction aliases owned wire")
	}
	wire, _, deps = transaction(t, claim, 0, 1)
	w.Transactions, w.Dependencies = [][]byte{wire}, deps
	w.Dependencies[0].DataHash[0] ^= 1
	raw, _ = EncodeWrapper(w)
	b.calls = 0
	if _, err = VerifyWrapper(context.Background(), raw, extensions(), nil, b); err == nil || b.calls != 0 {
		t.Fatal("untrusted union reached native verifier", err, b.calls)
	}
	if txs, err := new(VerifiedWrapper).Transactions(); err == nil || len(txs) != 0 {
		t.Fatal("zero token authorized material")
	}
}

func TestWrapperReferencesAndGenerationInputs(t *testing.T) {
	wire, id, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	w := Wrapper{Transactions: [][]byte{id[:]}, Dependencies: deps, Mode: 1, Proof: []byte{1}}
	raw, _ := EncodeWrapper(w)
	b := new(faultBackend)
	if _, err := VerifyWrapper(context.Background(), raw, extensions(), nil, b); !errors.Is(err, ErrReferenceUnavailable) {
		t.Fatal(err)
	}
	r := resolverFunc(func(context.Context, types.Hash) ([]byte, error) { return wire, nil })
	owned, err := VerifyWrapper(context.Background(), raw, extensions(), r, b)
	if err != nil || b.calls != 2 || owned.IDs()[0] != id {
		t.Fatal(err, b.calls)
	}
	wrong, _, _ := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 1, 1)
	if _, err = VerifyWrapper(context.Background(), raw, extensions(), resolverFunc(func(context.Context, types.Hash) ([]byte, error) { return wrong, nil }), b); err == nil {
		t.Fatal("reference ID mismatch accepted")
	}
	w.Transactions = [][]byte{wire, id[:]}
	raw, _ = EncodeWrapper(w)
	b.calls = 0
	if _, err = VerifyWrapper(context.Background(), raw, extensions(), r, b); err == nil || b.calls != 0 {
		t.Fatal("duplicate transaction accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = VerifyWrapper(ctx, raw, extensions(), r, b); !errors.Is(err, ErrUnavailable) {
		t.Fatal("cancellation misclassified", err)
	}
}

func TestWrapperStrictShapeAndAllocationBudgets(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	w := Wrapper{Transactions: [][]byte{wire}, Dependencies: deps, DirectProofs: [][]byte{make([]byte, 7740)}}
	raw, _ := EncodeWrapper(w)
	for name, change := range map[string]func(Wrapper) Wrapper{
		"reserved mode": func(w Wrapper) Wrapper { w.Mode = 2; return w },
		"reserved scheme": func(w Wrapper) Wrapper {
			w.Dependencies = append([]types.FrameDependency8288(nil), w.Dependencies...)
			w.Dependencies[0].Scheme = 0x11
			return w
		},
		"duplicate deps": func(w Wrapper) Wrapper { w.Dependencies = append(w.Dependencies, w.Dependencies...); return w },
		"short proof":    func(w Wrapper) Wrapper { w.DirectProofs = [][]byte{{1}}; return w },
		"reference flood": func(w Wrapper) Wrapper {
			w.Transactions = make([][]byte, MaxWrapperReferences+1)
			for i := range w.Transactions {
				w.Transactions[i] = make([]byte, 32)
			}
			return w
		},
		"empty txs": func(w Wrapper) Wrapper { w.Transactions = nil; return w },
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := EncodeWrapper(change(w)); err == nil {
				t.Fatal("invalid wrapper encoded")
			}
		})
	}
	if _, err := DecodeWrapper(append(raw, 0x80)); err == nil {
		t.Fatal("trailing RLP accepted")
	}
	if _, err := DecodeWrapper(bytes.Repeat([]byte{0}, MaxWrapperBytes+1)); err == nil {
		t.Fatal("byte budget ignored")
	}
	// A valid outer shape with many empty transaction strings is refused by
	// preflight before reflection decoding can allocate one object per string.
	content, _ := rlp.EncodeToBytes(directContent{})
	flood, _ := rlp.EncodeToBytes(wrapperWire{Transactions: make([][]byte, 100000), Content: content})
	if _, err := DecodeWrapper(flood); err == nil {
		t.Fatal("collection preflight missing")
	}
	if len(w.Dependencies) != 1 || w.Dependencies[0].Scheme != 0x10 {
		t.Fatal("encoder mutated input")
	}
}

func TestWrapperCryptoErrorsStayDistinct(t *testing.T) {
	wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{2}}, 0, 1)
	raw, _ := EncodeWrapper(Wrapper{Transactions: [][]byte{wire}, Dependencies: deps, DirectProofs: [][]byte{make([]byte, 7740)}})
	for _, failure := range []error{ErrRejected, ErrUnavailable} {
		if _, err := VerifyWrapper(context.Background(), raw, extensions(), nil, &faultBackend{failure: failure}); !errors.Is(err, failure) {
			t.Fatal("crypto failure changed category", err)
		}
	}
}
