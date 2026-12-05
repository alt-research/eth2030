package chain

import (
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/types"
)

func TestPQ8288ValidatedPublicationIncludesProofAtomically(t *testing.T) {
	db := rawdb.NewMemoryDB()
	empty, _ := types.DependenciesHash8288(nil)
	base := types.NewBlock(&types.Header{Number: big.NewInt(1), Difficulty: new(big.Int), DependencyProofHash: &empty, BlockDepsHash: &empty}, nil)
	batch := db.NewBatch()
	if err := writeValidatedBlock(batch, base, nil); err == nil {
		t.Fatal("published validation without proof availability")
	}
	if db.Len() != 0 {
		t.Fatal("failed preparation leaked partial publication")
	}
	block, err := pq8288.AttachPayloadProof(base, []byte{}, true)
	if err != nil {
		t.Fatal(err)
	}
	batch = db.NewBatch()
	if err := writeValidatedBlock(batch, block, nil); err != nil {
		t.Fatal(err)
	}
	if db.Len() != 0 {
		t.Fatal("uncommitted validation leaked")
	}
	if err := batch.Write(); err != nil {
		t.Fatal(err)
	}
	if marker, err := db.Get(validatedKey(block.Hash())); err != nil || len(marker) != 1 || marker[0] != 1 {
		t.Fatal("validation marker missing", err)
	}
	proof, ok, err := rawdb.ReadDependencyProof8288(db, block.Hash(), empty)
	if err != nil || !ok || proof == nil {
		t.Fatal("validated body published without empty proof", err)
	}
	if _, err := rawdb.ReadBody(db, 1, block.Hash()); err != nil {
		t.Fatal("body missing", err)
	}
	failure := errors.New("injected proof publication failure")
	writer := &pq8288FailWriter{KeyValueWriter: db.NewBatch(), err: failure}
	if err := writeValidatedBlock(writer, block, nil); !errors.Is(err, failure) || writer.marked {
		t.Fatal("validation survived proof write failure", err)
	}
}

type pq8288FailWriter struct {
	rawdb.KeyValueWriter
	err    error
	marked bool
}

func (w *pq8288FailWriter) Put(key, value []byte) error {
	if len(key) >= len("pq8288-proof/") && string(key[:len("pq8288-proof/")]) == "pq8288-proof/" {
		return w.err
	}
	if len(key) >= len("validated-block/") && string(key[:len("validated-block/")]) == "validated-block/" {
		w.marked = true
	}
	return w.KeyValueWriter.Put(key, value)
}
