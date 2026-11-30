package backend

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/eth2030/eth2030/core/chain"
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
	handler.mu.Lock()
	defer handler.mu.Unlock()
	if handler.changes != 2 {
		t.Fatal("reordered/duplicate view warned or real change missed", handler.changes)
	}
}
