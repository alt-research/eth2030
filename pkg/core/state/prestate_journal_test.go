package state

import (
	"github.com/eth2030/eth2030/core/types"
	"testing"
)

func TestPreStateBoundariesRevertWithEnclosingSnapshot(t *testing.T) {
	db := NewMemoryStateDB()
	address := types.HexToAddress("0x123456")
	slot := types.Hash{31: 1}
	db.SetState(address, slot, types.Hash{31: 7})
	if _, err := db.Commit(); err != nil {
		t.Fatal(err)
	}
	before := db.GetRoot()
	snap := db.Snapshot()
	db.SetState(address, slot, types.Hash{31: 8})
	db.SetState(address, types.Hash{31: 2}, types.Hash{})
	db.SetState(address, types.Hash{31: 3}, types.Hash{31: 9})
	db.FinalizePreState()
	if db.GetCommittedState(address, slot) != (types.Hash{31: 8}) {
		t.Fatal("original storage not updated")
	}
	db.SetState(address, slot, types.Hash{})
	db.FinalizePreState()
	db.RevertToSnapshot(snap)
	if db.GetRoot() != before || db.GetState(address, slot) != (types.Hash{31: 7}) || db.GetCommittedState(address, slot) != (types.Hash{31: 7}) {
		t.Fatal("protocol boundary survived enclosing rollback")
	}
}
