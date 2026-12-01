package backend

import (
	"context"
	"errors"
	"log/slog"
	"math/big"
	"sync"
	"testing"

	"github.com/eth2030/eth2030/core/chain"
	coreconfig "github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

type viewDiagnosticHandler struct {
	mu      sync.Mutex
	changes int
}

func (*viewDiagnosticHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *viewDiagnosticHandler) Handle(_ context.Context, r slog.Record) error {
	if r.Message == "Bogota inclusion-list view changed for a known payload" {
		h.mu.Lock()
		h.changes++
		h.mu.Unlock()
	}
	return nil
}
func (h *viewDiagnosticHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *viewDiagnosticHandler) WithGroup(string) slog.Handler      { return h }

func TestBogotaViewDiagnosticsPreserveRetainedSemantics(t *testing.T) {
	if inclusionViewDigest(nil) != inclusionViewDigest([][]byte{}) || inclusionViewDigest([][]byte{{0xff}, {0, 1}, {0xff}}) != inclusionViewDigest([][]byte{{0, 1}, {0xff}}) {
		t.Fatal("equivalent raw sets have different diagnostic identities")
	}
	if inclusionViewDigest([][]byte{{1, 2}, {3}}) == inclusionViewDigest([][]byte{{1}, {2, 3}}) || inclusionViewDigest(nil) == inclusionViewDigest([][]byte{{}}) {
		t.Fatal("raw-byte framing/empty entries lost from diagnostic identity")
	}
	node := newTestBackendNode(t)
	backend := NewEngineBackend(node)
	t.Cleanup(backend.Close)
	handler := &viewDiagnosticHandler{}
	old := slog.Default()
	slog.SetDefault(slog.New(handler))
	t.Cleanup(func() { slog.SetDefault(old) })
	hash := types.Hash{31: 0x30}
	views := [][][]byte{{{0xff}, {0, 1}}, {{0, 1}, {0xff}, {0xff}}, {}, {{0xff}, {0, 1}}}
	for i, view := range views {
		record := &chain.BogotaPayload{Number: 1, InclusionList: view, Satisfied: i == 2, SatisfactionVersion: chain.BogotaSatisfactionVersion}
		if err := backend.writeBogotaPayloadWithViewDiagnostic(hash, record); err != nil {
			t.Fatal(err)
		}
		retained, err := node.blockchain.ReadBogotaPayload(hash)
		if err != nil || retained.Satisfied != record.Satisfied || inclusionViewDigest(retained.InclusionList) != inclusionViewDigest(view) {
			t.Fatal("diagnostic changed last-view retention", retained, err)
		}
	}
	t.Run("diagnostics do not become a persistence prerequisite", func(t *testing.T) {
		db := &viewDiagnosticDB{Database: rawdb.NewMemoryDB()}
		genesis := types.NewBlock(&types.Header{Number: new(big.Int), GasLimit: 30000000}, &types.Body{})
		bc, err := chain.NewBlockchain(coreconfig.TestConfig, genesis, state.NewMemoryStateDB(), db)
		if err != nil {
			t.Fatal(err)
		}
		backend := NewEngineBackend(&mockNodeDeps{blockchain: bc, config: &Config{}})
		t.Cleanup(backend.Close)
		record := &chain.BogotaPayload{Number: 1, InclusionList: [][]byte{{1}}, Satisfied: true, SatisfactionVersion: chain.BogotaSatisfactionVersion}
		db.readErr = errors.New("diagnostic read failed")
		if err := backend.writeBogotaPayloadWithViewDiagnostic(hash, record); err != nil {
			t.Fatal("diagnostic read error prevented the existing write", err)
		}
		db.readErr = nil
		db.writeErr = errors.New("payload persistence failed")
		changed := &chain.BogotaPayload{Number: 1, InclusionList: [][]byte{{2}}, Satisfied: false}
		if err := backend.writeBogotaPayloadWithViewDiagnostic(hash, changed); !errors.Is(err, db.writeErr) {
			t.Fatal("diagnostics swallowed payload persistence failure", err)
		}
		db.writeErr = nil
		retained, err := bc.ReadBogotaPayload(hash)
		if err != nil || !retained.Satisfied || inclusionViewDigest(retained.InclusionList) != inclusionViewDigest(record.InclusionList) {
			t.Fatal("failed write replaced a retained verdict", retained, err)
		}
	})
	handler.mu.Lock()
	defer handler.mu.Unlock()
	if handler.changes != 2 {
		t.Fatal("reordered/duplicate view warned or real change missed", handler.changes)
	}
}

type viewDiagnosticDB struct {
	rawdb.Database
	readErr, writeErr error
}

func (d *viewDiagnosticDB) Get(key []byte) ([]byte, error) {
	if d.readErr != nil {
		return nil, d.readErr
	}
	return d.Database.Get(key)
}

func (d *viewDiagnosticDB) Put(key, value []byte) error {
	if d.writeErr != nil {
		return d.writeErr
	}
	return d.Database.Put(key, value)
}
