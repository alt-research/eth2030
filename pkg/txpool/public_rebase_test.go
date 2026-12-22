package txpool

import (
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	dep "github.com/eth2030/eth2030/core/dependency8288"
	v6 "github.com/eth2030/eth2030/core/public8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

// Exercise a real recursive proof across two competing heads. No service
// socket is opened: native verification uses the pinned local package.
func TestPublicRebaseLive(t *testing.T) {
	path := os.Getenv("P0_REBASE_GROUPS")
	if path == "" {
		t.Skip("set P0_REBASE_GROUPS and P0_REBASE_PACKAGE for v6 integration")
	}
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	var leaf struct {
		Kind    string
		Wrapper []byte
	}
	if err = json.NewDecoder(input).Decode(&leaf); err != nil || leaf.Kind != "leaf" {
		t.Fatal("invalid Mode 1 group", err)
	}
	r, err := dep.NewPublicRunner(v6.Config{Package: os.Getenv("P0_REBASE_PACKAGE"), Backend: "cuda", Generation: 1, Scope: [32]byte{1}, Socket: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	cfg := *config.TestConfigHogota
	z := uint64(0)
	cfg.ChainID = big.NewInt(8288002)
	cfg.Proof12714Time, cfg.EIP8141ReservedNonceKeysTime = &z, &z
	cfg.Proof12714Revision = types.Public8288Revision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.Dependency8288 = &config.Dependency8288Config{Time: &z, Profile: dep.PublicProfile, SDKRevision: dep.PublicSDK, ProofProtocol: 6, VerifyingKey: types.HexToHash(dep.PublicVK)}
	if err = cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	ext := cfg.FrameExtensions(100)
	w, err := dep.VerifyWrapper(t.Context(), leaf.Wrapper, ext, nil, r)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := prepareGroup([]*dep.VerifiedWrapper{w})
	if err != nil || len(batch.ids) != 16 {
		t.Fatal("invalid group", err)
	}
	batch.rules, batch.ext = &cfg, ext
	db := state.NewMemoryStateDB()
	for _, tx := range batch.transactions {
		sender := tx.FrameSender()
		db.AddBalance(sender, big.NewInt(2000000000))
		db.SetCode(sender, []byte{0x60, 3, 0x5f, 0x5f, 0xaa})
	}
	pool := New(DefaultConfig(), db)
	pool.publicRunner = r
	head := &types.Header{Time: 100, Number: big.NewInt(12), GasLimit: 60000000, BaseFee: big.NewInt(1)}
	pool.RefreshForkchoice(&cfg, db, head)
	gen := pool.headGeneration
	bad := db.Copy()
	bad.SetNonce(batch.transactions[15].FrameSender(), 1)
	fork := head.Copy()
	fork.Root[0] = 1
	pool.RefreshForkchoice(&cfg, bad, fork)
	if _, err = pool.installPrepared(t.Context(), batch, gen, true); err == nil || err == ErrDependencyHeadChanged || pool.Count() != 0 {
		t.Fatal("late conflict not rechecked", err)
	}
	pool.RefreshForkchoice(&cfg, db, head)
	batch.ext.Dependency8288 = false
	if _, err = pool.installPrepared(t.Context(), batch, gen, true); err != ErrDependencyHeadChanged || pool.Count() != 0 {
		t.Fatal("rule change", err)
	}
	batch.ext = ext
	if _, err = pool.installPrepared(t.Context(), batch, gen, true); err != nil || pool.Count() != 16 {
		t.Fatal("restore failed", err)
	}
}
