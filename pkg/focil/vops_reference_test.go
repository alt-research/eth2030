package focil

import (
	"encoding/binary"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func referenceFrame() *types.FrameTx8141 {
	return &types.FrameTx8141{ChainID: big.NewInt(1337), Sender: types.Address{19: 1}, Fees: types.FrameFeeBudget{MaxFee: big.NewInt(100)}, Frames: []types.Frame8141{{Mode: types.ModeVerify, Flags: 3, Limits: types.FrameGasLimits{Execution: 200000}}}, Signatures: []types.FrameSignature{{Scheme: types.FrameSignatureArbitrary}}}
}
func TestGroupEVOPSFourShapesExpiryAndNoMempoolBudgetCoupling(t *testing.T) {
	for base := 0; base < 4; base++ {
		for expiry := 0; expiry < 2; expiry++ {
			tx := referenceFrame()
			f := tx.Frames[0]
			tx.Frames = nil
			if expiry != 0 {
				data := make([]byte, 8)
				binary.BigEndian.PutUint64(data, 100)
				tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeVerify, Target: &types.FrameExpiryVerifier, Data: data, Limits: types.FrameGasLimits{Execution: 1000}})
			}
			if base&1 != 0 {
				tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeDefault, Limits: types.FrameGasLimits{Execution: 100, State: 100}})
			}
			if base&2 != 0 {
				f.Flags = 2
			}
			tx.Frames = append(tx.Frames, f)
			if base&2 != 0 {
				tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeVerify, Flags: 1, Target: &types.Address{19: 2}, Limits: types.FrameGasLimits{Execution: 500}})
			}
			r, _, err := FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{1000000, 1000000}, types.FrameExtensions{})
			if err != nil || !r[0].Admitted {
				t.Fatal(base, expiry, r, err)
			}
			if _, err := tx.ValidationPrefix8141(0); err == nil {
				t.Fatal("research work incorrectly tied to 100000 public admission cap")
			}
			tx.Frames = append(tx.Frames, types.Frame8141{Mode: types.ModeVerify, Flags: 3})
			r, _, err = FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{1000000, 1000000}, types.FrameExtensions{})
			if err != nil || r[0].Admitted {
				t.Fatal("trailing VERIFY admitted", r, err)
			}
		}
	}
}
func TestGroupEVOPSOccurrenceBudgetSignatureDebitAndShapeFailure(t *testing.T) {
	tx := referenceFrame()
	tx.Frames[0].Limits.Execution = 1000
	r, left, err := FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx, tx, tx}, ReferenceBudget{2200, 1100}, types.FrameExtensions{})
	if err != nil || !r[0].Admitted || !r[1].Admitted || r[2].Admitted || left != 0 {
		t.Fatal("dedup before occurrence debit", r, left, err)
	}
	tx.Signatures = []types.FrameSignature{{Scheme: types.FrameSignatureSecp256k1, Signature: make([]byte, 65)}}
	r, left, err = FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{4000, 4000}, types.FrameExtensions{})
	if err != nil || r[0].Admitted || left != 1200 {
		t.Fatal("bad signature must keep only signature debit", r, left, err)
	}
	tx.Signatures = []types.FrameSignature{{Scheme: types.FrameSignatureArbitrary}}
	tx.Frames[0].Flags = 2
	r, left, err = FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{4000, 4000}, types.FrameExtensions{})
	if err != nil || r[0].Admitted || left != 2900 {
		t.Fatal("failed candidate refunded declared work", r, left, err)
	}
	tx.Frames[0].Flags = 3
	r, left, err = FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{1099, 1099}, types.FrameExtensions{})
	if err != nil || r[0].Admitted || left != 1099 {
		t.Fatal("does-not-fit charged budget", r, left, err)
	}
}

func TestProfile2ResearchRequiresVersionAndPreservesIsolation(t *testing.T) {
	tx := referenceFrame()
	for _, model := range []Profile2ReferenceModel{0, 2, 255} {
		if _, _, err := FillProfile2Reference(model, []*types.FrameTx8141{tx}, ReferenceBudget{1000000, 1000000}, types.FrameExtensions{}); err == nil {
			t.Fatal("implicit or unknown research model admitted", model)
		}
	}
	info, err := LegacyProfile2Reference20261127.Info()
	if err != nil || info.ID != "legacy-profile2-research-20261127" || len(info.SourceRevision) != 40 || len(info.Limitations) != 4 {
		t.Fatal("model identity/scope unavailable", info, err)
	}
	info.Limitations[0] = "modified"
	fresh, _ := LegacyProfile2Reference20261127.Info()
	if fresh.Limitations[0] == "modified" || !errors.Is(RequireProfile2Enforcement(), ErrProfile2NotSpecified) {
		t.Fatal("research metadata changed activation")
	}
	tx.Frames[0].Limits = types.FrameGasLimits{Execution: 1000, State: 100}
	r, left, err := FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{1200, 1200}, types.FrameExtensions{})
	if err != nil || !r[0].Admitted || left != 0 || r[0].Model != fresh.ID {
		t.Fatal("frozen experiment silently became a newer work model", r, left, err)
	}
	root := types.Frame8141{Mode: types.ModeVerify, Target: &types.RecentRootAddress, Data: (types.RecentRootReference{Slot: 1}).AppendTo(nil)}
	tx.Frames = append([]types.Frame8141{root}, tx.Frames...)
	r, _, err = FillProfile2Reference(LegacyProfile2Reference20261127, []*types.FrameTx8141{tx}, ReferenceBudget{1000000, 1000000}, types.FrameExtensions{})
	if err != nil || r[0].Admitted {
		t.Fatal("legacy model silently adopted unselected prefix rules", r, err)
	}
}

// Reject references as well as direct calls, so aliasing the helper cannot
// bypass the source-level boundary between experiments and native execution.
func profile2ProductionUses(filename string, raw []byte) (int, error) {
	f, err := parser.ParseFile(token.NewFileSet(), filename, raw, 0)
	if err != nil {
		return 0, err
	}
	allowed := token.NoPos
	if filepath.Base(filename) == "vops_reference.go" {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "FillProfile2Reference" {
				allowed = fn.Name.Pos()
			}
		}
	}
	uses := 0
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "FillProfile2Reference" && id.Pos() != allowed {
			uses++
		}
		return true
	})
	return uses, nil
}

func TestProfile2ResearchHasNoProductionCallers(t *testing.T) {
	for _, source := range []string{
		"package example; func f() { focil.FillProfile2Reference() }",
		"package example; var escaped = focil.FillProfile2Reference",
	} {
		if n, err := profile2ProductionUses("example.go", []byte(source)); err != nil || n != 1 {
			t.Fatal("runtime-use control not detected", n, err)
		}
	}
	_, file, _, _ := runtime.Caller(0)
	module := filepath.Dir(filepath.Dir(file))
	if err := filepath.WalkDir(module, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(raw), "FillProfile2Reference") {
			return err
		}
		uses, err := profile2ProductionUses(path, raw)
		if uses != 0 {
			t.Errorf("research model is referenced by production code: %s", path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
func TestGroupEVOPSAccessCodeAndClaimedIndexActivationGate(t *testing.T) {
	s := ReferenceSurface{Sender: types.Address{19: 1}, Payer: types.Address{19: 2}, SlotCount: 4}
	for _, a := range []types.Address{s.Sender, s.Payer} {
		for i := byte(0); i < 4; i++ {
			if !s.AllowsStorage(a, types.Hash{31: i}) {
				t.Fatal("low slot rejected")
			}
		}
	}
	for _, slot := range []types.Hash{{31: 4}, types.Hash(gethcrypto.Keccak256Hash([]byte("erc7201"))), types.HexToHash("0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc")} {
		if s.AllowsStorage(s.Sender, slot) {
			t.Fatal("external/proxy slot allowed")
		}
	}
	if s.AllowsStorage(types.Address{19: 3}, types.Hash{}) {
		t.Fatal("third-party storage allowed")
	}
	code := []byte{0}
	hash := types.Hash(gethcrypto.Keccak256Hash(code))
	if AuthenticateReferenceCode(code, hash) != nil || AuthenticateReferenceCode(nil, hash) == nil {
		t.Fatal("missing authenticated code excused")
	}
	zero, out := uint64(0), uint64(11)
	if ClaimedIndex(&zero, false, 10) != 0 || ClaimedIndex(nil, false, 10) != 10 || ClaimedIndex(&out, false, 10) != 10 || ClaimedIndex(&zero, true, 10) != 10 {
		t.Fatal("index default changed")
	}
	if !errors.Is(RequireProfile2Enforcement(), ErrProfile2NotSpecified) || len(Profile2Prerequisites()) != 13 {
		t.Fatal("incomplete informational profile activated")
	}
	prereqs := Profile2Prerequisites()
	prereqs[0] = ""
	if Profile2Prerequisites()[0] == "" {
		t.Fatal("caller can erase activation gate")
	}
}
