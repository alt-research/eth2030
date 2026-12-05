package rawdb

import (
	"bytes"
	"errors"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestPQ8288ProofAvailabilitySurvivesDiskRestartAndRejectsCorruption(t *testing.T) {
	directory := t.TempDir()
	db, err := NewFileDB(directory)
	if err != nil {
		t.Fatal(err)
	}
	hash := types.Hash{31: 1}
	empty := types.Hash(gethcrypto.Keccak256Hash(nil))
	if _, ok, err := ReadDependencyProof8288(db, hash, empty); err != nil || ok {
		t.Fatal("missing key is not missing proof", err)
	}
	batch := db.NewBatch()
	if err := WriteDependencyProof8288(batch, hash, nil); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := ReadDependencyProof8288(db, hash, empty); ok {
		t.Fatal("unpublished batch became available")
	}
	if err := batch.Write(); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = NewFileDB(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	proof, ok, err := ReadDependencyProof8288(db, hash, empty)
	if err != nil || !ok || proof == nil || len(proof) != 0 {
		t.Fatal("explicit empty proof lost at restart", err)
	}
	input := []byte("public-proof-storage-fixture")
	expected := types.Hash(gethcrypto.Keccak256Hash(input))
	if err := WriteDependencyProof8288(db, hash, input); err != nil {
		t.Fatal(err)
	}
	input[0] ^= 1
	got, ok, err := ReadDependencyProof8288(db, hash, expected)
	if err != nil || !ok || bytes.Equal(got, input) {
		t.Fatal("proof storage aliased input", err)
	}
	got[0] ^= 1
	again, _, err := ReadDependencyProof8288(db, hash, expected)
	if err != nil || bytes.Equal(got, again) {
		t.Fatal("proof read aliased retained data", err)
	}
	for _, bad := range [][]byte{nil, {2}, {1, 0x42}} {
		if err := db.Put(dependencyProofKey8288(hash), bad); err != nil {
			t.Fatal(err)
		}
		if _, ok, err := ReadDependencyProof8288(db, hash, expected); ok || !errors.Is(err, ErrDependencyProofCorrupt) {
			t.Fatal("local corruption became usable proof data", err)
		}
	}
	if err := WriteDependencyProof8288(db, hash, make([]byte, types.PQ8288MaxProofBytes+1)); err == nil {
		t.Fatal("unbounded proof persisted")
	}
}

type proofWriteFailure8288 struct{ err error }

func (w proofWriteFailure8288) Put([]byte, []byte) error { return w.err }
func (w proofWriteFailure8288) Delete([]byte) error      { return w.err }
func TestPQ8288ProofWriteFailureIsPropagated(t *testing.T) {
	failure := errors.New("injected proof disk failure")
	if err := WriteDependencyProof8288(proofWriteFailure8288{failure}, types.Hash{}, nil); !errors.Is(err, failure) {
		t.Fatal("false durable availability", err)
	}
}
