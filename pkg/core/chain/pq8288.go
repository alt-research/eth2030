package chain

import (
	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/rawdb"
	"github.com/eth2030/eth2030/core/types"
)

func (bc *Blockchain) PQ8288Runner() *pq8288.Runner { return bc.opts.PQ8288Runner }
func (bc *Blockchain) Dependency8288Runner() *dependency8288.Runner {
	return bc.opts.Dependency8288Runner
}

// DependencyProof8288 is the strict historical retrieval path. The separate
// record is retained even when other chain data moves to AncientStore. No new
// pruning is installed: full nodes retain proofs for at least weak subjectivity.
func (bc *Blockchain) DependencyProof8288(hash types.Hash) ([]byte, bool, error) {
	header := bc.GetHeaderByHash(hash)
	if header == nil || header.DependencyProofHash == nil {
		return nil, false, nil
	}
	proof, available, err := rawdb.ReadDependencyProof8288(bc.db, hash, *header.DependencyProofHash)
	if err != nil {
		return nil, false, storageFailure(err)
	}
	return proof, available, nil
}
func (bc *Blockchain) attachRetainedProof8288(block *types.Block) *types.Block {
	block = bc.config.BindProofBlock(block)
	// Keep a body readable when proof data is unavailable. The strict retrieval
	// method reports storage corruption; execution refuses missing proof evidence.
	attached, _ := rawdb.AttachBlockDependencyProof8288(bc.db, block)
	return attached
}
