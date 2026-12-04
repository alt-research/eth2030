package vm

import (
	"bytes"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestLatestAdoptionBALUsesLastActualWrite(t *testing.T) {
	for _, name := range []string{"equal", "cancel", "prior-written", "reverted-child", "historical-control"} {
		t.Run(name, func(t *testing.T) {
			evm, db, tracker := adoptionEVM8298()
			rules := evm.GetForkRules()
			rules.IsEIP8298Deferred, rules.IsEIP8298Latest = true, name != "historical-control"
			evm.SetForkRules(rules)
			target, source := types.Address{19: 0x91}, types.Address{19: 0x92}
			original, other := []byte{0}, []byte{0x60, 1, 0x50, 0}
			// A creation wrote C earlier in this access index. Merely recording
			// C later is not a write and cannot turn that creation into adoption.
			evm.StateDB.SetCode(target, original)
			tracker.RecordCodeChange(target, nil, original)
			db.SetCode(source, other)
			snapshot := evm.StateDB.Snapshot()
			if name == "cancel" || name == "prior-written" || name == "reverted-child" {
				evm.codeAdoptions.pending[target] = pendingCode8298{hash: db.GetCodeHash(source), code: other}
				if name != "cancel" {
					evm.flushPending8298()
				}
				if name == "reverted-child" {
					evm.StateDB.RevertToSnapshot(snapshot)
				}
			}
			db.SetCode(source, original)
			evm.codeAdoptions.pending[target] = pendingCode8298{hash: db.GetCodeHash(source), code: original}
			evm.flushPending8298()
			evm.FinalizeSelfDestructs()
			tracker.Reconcile(db)
			found := false
			for _, entry := range tracker.Build(1).Entries {
				if entry.Address != target || entry.CodeChange == nil {
					continue
				}
				found = true
				adopted := name == "prior-written" || name == "historical-control"
				if (entry.CodeChange.NewCodeHash != nil) != adopted || !bytes.Equal(entry.CodeChange.NewCode, original) {
					t.Fatal("no-op recording changed last actual BAL write", entry.CodeChange)
				}
			}
			if !found {
				t.Fatal("creation code change disappeared")
			}
		})
	}
}
