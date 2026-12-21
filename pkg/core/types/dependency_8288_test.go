package types

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"strings"
	"testing"
)

func mode5Extensions() FrameExtensions {
	return FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision, Dependency8288: true}
}
func mode5Transaction(t *testing.T, frames []Frame8141) *FrameTx8141 {
	t.Helper()
	p, err := (&FrameProof12714{ChainID: big.NewInt(1337), Sender: Address{19: 1}, Frames: frames, Fees: FrameFeeBudget{MaxFee: big.NewInt(1000000000000), MaxPriorityFeePerGas: big.NewInt(1)}}).WithProofClaimsRevision(LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	return NewFrameTransactionClaims(p).Inner().(*FrameTx8141)
}
func mode5Frame(n int) Frame8141 {
	d := FrameDependency8288{Scheme: LeanSPHINCSScheme8288, VerificationKeyHash: Hash{31: 0x42}}
	return Frame8141{Mode: ModeDependency8288, Data: bytes.Repeat(d.Bytes(), n), Limits: FrameGasLimits{Execution: uint64(n) * 3000}}
}
func TestDependency8288IndependentIdentityAndGas(t *testing.T) {
	// Explicit tags keep source field names independent of Go identifiers.
	var fixture struct {
		Cases []struct {
			Keyed        bool   `json:"keyed"`
			Declarations int    `json:"declarations"`
			Wire         string `json:"wire"`
			Signing      string `json:"signing_hash"`
			ID           string `json:"transaction_hash"`
			Intrinsic    uint64 `json:"intrinsic"`
			Floor        uint64 `json:"floor"`
			Reservation  uint64 `json:"reservation"`
		}
	}
	raw, err := os.ReadFile("testdata/dependency8288-independent.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, v := range fixture.Cases {
		t.Run(big.NewInt(int64(v.Declarations)).String(), func(t *testing.T) {
			wire, err := hex.DecodeString(strings.TrimPrefix(v.Wire, "0x"))
			if err != nil {
				t.Fatal(err)
			}
			tx, err := DecodeTxRLP(wire)
			if err != nil {
				t.Fatal(err)
			}
			if err = tx.BindProofClaimsAtRevision(LatestProofClaimsRevision); err != nil {
				t.Fatal(err)
			}
			f := tx.Inner().(*FrameTx8141)
			ext := mode5Extensions()
			ext.KeyedNonces, ext.Assert7906 = v.Keyed, v.Keyed
			if err = f.ValidateWithExtensions(ext); err != nil {
				t.Fatal(err)
			}
			before, _ := EncodeFrameTx8141(f)
			deps, err := f.DependenciesDraft8288()
			if err != nil || len(deps) != 1 {
				t.Fatal(deps, err)
			}
			sig, err := f.SigningHash()
			if err != nil || sig.Hex() != v.Signing || tx.Hash().Hex() != v.ID {
				t.Fatal("independent signature/ID differs", sig, tx.Hash(), err)
			}
			if deps[0].DataHash != sig {
				t.Fatal("zero message not resolved")
			}
			b, err := f.GasBudget()
			if err != nil || b.Intrinsic != v.Intrinsic || b.CalldataFloor != v.Floor || b.ExecutionReservation != v.Reservation {
				t.Fatal("independent gas differs", b, err)
			}
			after, _ := EncodeFrameTx8141(f)
			if !bytes.Equal(before, after) || !bytes.Equal(wire, after) {
				t.Fatal("dependency resolution changed wire")
			}
			off := ext
			off.Dependency8288 = false
			if f.ValidateWithExtensions(off) == nil {
				t.Fatal("mode5 activated implicitly")
			}
		})
	}
}
func TestDependency8288StrictFieldsAndAtomicTerminator(t *testing.T) {
	base := mode5Frame(1)
	cases := map[string]func(*Frame8141){
		"zero declarations":          func(f *Frame8141) { f.Data = nil },
		"partial triple":             func(f *Frame8141) { f.Data = f.Data[:95] },
		"257 declarations":           func(f *Frame8141) { *f = mode5Frame(257) },
		"padding":                    func(f *Frame8141) { f.Data[0] = 1 },
		"reserved leanSTARK":         func(f *Frame8141) { f.Data[31] = 0x11 },
		"unknown scheme":             func(f *Frame8141) { f.Data[31] = 0xff },
		"zero address is not absent": func(f *Frame8141) { f.Target = new(Address) },
		"value":                      func(f *Frame8141) { f.Value = big.NewInt(1) },
		"flags":                      func(f *Frame8141) { f.Flags = 1 },
		"state limit":                func(f *Frame8141) { f.Limits.State = 1 },
		"execution limit":            func(f *Frame8141) { f.Limits.Execution-- },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := base
			f.Data = bytes.Clone(base.Data)
			change(&f)
			if mode5Transaction(t, []Frame8141{f}).ValidateWithExtensions(mode5Extensions()) == nil {
				t.Fatal("invalid dependency accepted")
			}
		})
	}
	f := base
	f.Data = bytes.Clone(base.Data)
	clear(f.Data[64:])
	if err := mode5Transaction(t, []Frame8141{f}).ValidateWithExtensions(mode5Extensions()); err != nil {
		t.Fatal("draft has no static nonzero public-key restriction", err)
	}
	previous := Frame8141{Mode: ModeDefault, Flags: FrameAtomicBatch}
	if mode5Transaction(t, []Frame8141{previous, base}).ValidateWithExtensions(mode5Extensions()) == nil {
		t.Fatal("dependency accepted as atomic batch terminator")
	}
}
func TestDependency8288PrefixPreservesIndicesAndWork(t *testing.T) {
	verify := Frame8141{Mode: ModeVerify, Flags: 3, Limits: FrameGasLimits{Execution: 10000}}
	f := mode5Transaction(t, []Frame8141{mode5Frame(2), verify})
	if end, err := f.ValidationPrefix8141WithExtensions(0, mode5Extensions()); err != nil || end != 1 {
		t.Fatal("wrong prefix index", end, err)
	}
	// All declarations charge gas, but only distinct dependencies count toward
	// public dependency policy. Prefix work cannot be erased by logical filtering.
	f = mode5Transaction(t, []Frame8141{mode5Frame(32), verify})
	if _, err := f.ValidationPrefix8141WithExtensions(0, mode5Extensions()); err == nil {
		t.Fatal("dependency work disappeared from prefix")
	}
	after := mode5Transaction(t, []Frame8141{verify, {Mode: ModeSender}, mode5Frame(1)})
	if end, err := after.ValidationPrefix8141WithExtensions(0, mode5Extensions()); err != nil || end != 0 {
		t.Fatal("body dependency changed prefix", end, err)
	}
}

func TestDependency8288RequiresLatestAndIndependentSelection(t *testing.T) {
	f := mode5Transaction(t, []Frame8141{mode5Frame(1)})
	for _, ext := range []FrameExtensions{
		{Dependency8288: true},
		{Proof12714: true, ProofClaims: true, ProofClaimsRevision: ProofClaimsRevision, Dependency8288: true},
		{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision, PQ8288: true, Dependency8288: true},
		{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision, Proof8504: true, Dependency8288: true},
	} {
		if f.ValidateWithExtensions(ext) == nil {
			t.Fatal("unspecified profile composition accepted")
		}
	}
	// A declaration-only transaction is structurally valid but has no public
	// payment prefix. Return an error, not a panic or an implicit authorization.
	if _, err := f.ValidationPrefix8141WithExtensions(0, mode5Extensions()); err == nil {
		t.Fatal("declaration-only transaction acquired a payer")
	}
}

func TestDependency8288ComposedPrefixAndAssertion(t *testing.T) {
	root := Frame8141{Mode: ModeVerify, Target: &RecentRootAddress, Data: (RecentRootReference{Slot: 1}).AppendTo(nil), Limits: FrameGasLimits{Execution: 10000}}
	verify := Frame8141{Mode: ModeVerify, Flags: 3, Limits: FrameGasLimits{Execution: 10000}}
	assertion := Frame8141{Mode: ModeAssertClaims7906, Data: make([]byte, 80), Limits: FrameGasLimits{Execution: 1000}}
	frames := []Frame8141{mode5Frame(1), root, mode5Frame(1), verify, {Mode: ModeSender}, assertion}
	tx := NewFrameTransactionProof8250(&FrameTx8250Delta{ChainID: big.NewInt(1337), NonceKeys: []*big.Int{big.NewInt(1)}, Frames: frames})
	if err := tx.BindProofClaimsAtRevision(LatestProofClaimsRevision); err != nil {
		t.Fatal(err)
	}
	f := tx.Inner().(*FrameTx8141)
	ext := mode5Extensions()
	ext.KeyedNonces, ext.Assert7906 = true, true
	if end, err := f.ValidationPrefix8141WithExtensions(2, ext); err != nil || end != 3 || f.ProofCount12714() != 0 || !f.IsAssertionFrame7906(5) {
		t.Fatal("composed original-index grammar differs", end, err)
	}
	frames = append(frames, mode5Frame(1))
	f = NewFrameTransactionProof8250(&FrameTx8250Delta{ChainID: big.NewInt(1337), Frames: frames}).Inner().(*FrameTx8141)
	if err := f.ValidateWithExtensions(ext); err == nil {
		t.Fatal("dependency interrupted trailing ASSERT suffix")
	}
}
