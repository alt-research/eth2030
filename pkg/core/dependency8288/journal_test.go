package dependency8288

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func journalFixture(t *testing.T) (*VerifiedWrapper, []StoredWrapper) {
	t.Helper()
	w := Wrapper{}
	for i := byte(1); i <= 2; i++ {
		wire, _, deps := transaction(t, Claim{Key: [32]byte{1}, Message: [32]byte{i}}, uint64(i), 1)
		w.Transactions = append(w.Transactions, wire)
		w.Dependencies = append(w.Dependencies, deps...)
		w.DirectProofs = append(w.DirectProofs, make([]byte, 7740))
	}
	raw, err := EncodeWrapper(w)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := VerifyWrapper(t.Context(), raw, extensions(), nil, new(faultBackend))
	if err != nil {
		t.Fatal(err)
	}
	complete, err := verified.CompleteWire()
	if err != nil {
		t.Fatal(err)
	}
	return verified, []StoredWrapper{{Wrapper: complete, ActiveIDs: verified.IDs()}}
}
func TestJournalGenesisBindingTamperAndIndependentOwnership(t *testing.T) {
	_, records := journalFixture(t)
	path := filepath.Join(t.TempDir(), "mode5.json")
	genesis := types.Hash{31: 1}
	journal, err := NewJournal(path, genesis)
	if err != nil {
		t.Fatal(err)
	}
	if err = journal.Commit(records); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := journal.Load()
	if err != nil || len(loaded) != 1 {
		t.Fatal(err)
	}
	loaded[0].Wrapper[0] ^= 1
	fresh, err := journal.Load()
	if err != nil || !bytes.Equal(fresh[0].Wrapper, records[0].Wrapper) {
		t.Fatal("loaded bytes alias file state", err)
	}
	wrong, _ := NewJournal(path, types.Hash{31: 2})
	if _, err = wrong.Load(); err == nil {
		t.Fatal("journal reinterpreted under another genesis")
	}
	var envelope journalEnvelope
	if err = json.Unmarshal(original, &envelope); err != nil {
		t.Fatal(err)
	}
	envelope.Payload.Records[0].Wrapper[1] ^= 1
	raw, _ := json.Marshal(envelope)
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = journal.Load(); err == nil {
		t.Fatal("tampered public material passed checksum")
	}
	if err = os.WriteFile(path, append(original, []byte("{}")...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = journal.Load(); err == nil {
		t.Fatal("trailing journal JSON accepted")
	}
}
func TestJournalRetainsOriginalProofScopeForSurvivingSubset(t *testing.T) {
	verified, _ := journalFixture(t)
	ids := verified.IDs()
	subset, err := verified.Select(ids[1:])
	if err != nil {
		t.Fatal(err)
	}
	if len(subset.IDs()) != 1 || len(subset.Dependencies()) != 1 || subset.Origin() != verified {
		t.Fatal("subset ownership differs")
	}
	raw, err := subset.CompleteWire()
	if err != nil {
		t.Fatal(err)
	}
	wire, err := DecodeWrapper(raw)
	if err != nil || len(wire.Transactions) != 2 || len(wire.Dependencies) != 2 {
		t.Fatal("superset proof relabelled as exact subset", err)
	}
	txs, _ := verified.Transactions()
	if subset.Coverage().AuthorizesFrame(txs[0].Inner().(*types.FrameTx8141)) || !subset.Coverage().AuthorizesFrame(txs[1].Inner().(*types.FrameTx8141)) {
		t.Fatal("subset execution token authorizes discarded transaction")
	}
	if _, err = verified.Select([]types.Hash{{31: 0xff}}); err == nil {
		t.Fatal("selected unverified transaction")
	}
	if _, err = new(VerifiedWrapper).CompleteWire(); err == nil {
		t.Fatal("zero token exported trusted material")
	}
}
func TestJournalFailurePreservesPriorDurableSnapshot(t *testing.T) {
	_, records := journalFixture(t)
	journal, _ := NewJournal(filepath.Join(t.TempDir(), "mode5.json"), types.Hash{31: 1})
	if err := journal.Commit(records); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(journal.path)
	bad := append(records, records...)
	if err := journal.Commit(bad); err == nil {
		t.Fatal("duplicate active IDs accepted")
	}
	after, _ := os.ReadFile(journal.path)
	if !bytes.Equal(before, after) {
		t.Fatal("failed snapshot replaced durable original")
	}
	link := filepath.Join(t.TempDir(), "link.json")
	if err := os.Symlink(journal.path, link); err != nil {
		t.Fatal(err)
	}
	aliased, _ := NewJournal(link, types.Hash{31: 1})
	if err := aliased.Commit(records); err == nil {
		t.Fatal("journal followed an alias")
	}
	if _, err := aliased.Load(); err == nil {
		t.Fatal("journal recovery followed an alias")
	}
}
