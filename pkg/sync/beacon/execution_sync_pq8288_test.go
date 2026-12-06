package beacon

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/ethereum/go-ethereum/common/lru"
)

type proofCheckingExecutionChain struct {
	executionTestChain
	proof []byte
}

func (c *proofCheckingExecutionChain) InsertBlock(b *types.Block) error {
	p, ok := b.DependencyProof8288()
	if !ok || !bytes.Equal(p, c.proof) {
		return fmt.Errorf("separate dependency proof lost before execution")
	}
	return c.executionTestChain.InsertBlock(b)
}
func TestExecutionDownloadCachePreservesPQProofForForwardReplay(t *testing.T) {
	for _, proof := range [][]byte{{}, []byte("synthetic-committed-separate-proof")} {
		t.Run(fmt.Sprint(len(proof)), func(t *testing.T) {
			genesis := types.NewBlock(&types.Header{Number: new(big.Int)}, nil)
			hash := crypto.Keccak256Hash(proof)
			block, e := types.NewBlock(&types.Header{ParentHash: genesis.Hash(), Number: big.NewInt(1), DependencyProofHash: &hash, BlockDepsHash: &hash}, nil).WithDependencyProof8288(proof)
			if e != nil {
				t.Fatal(e)
			}
			chain := &proofCheckingExecutionChain{executionTestChain: executionTestChain{blocks: map[types.Hash]*types.Block{genesis.Hash(): genesis}}, proof: proof}
			calls := 0
			s := NewExecutionSyncer(chain, executionTestFetcher(func(_ context.Context, _ types.Hash) (*types.Block, error) {
				calls++
				if calls > 1 {
					return nil, fmt.Errorf("source no longer available")
				}
				return block, nil
			}), nil)
			if _, e = s.downloadedHeader(context.Background(), block.Hash()); e != nil {
				t.Fatal(e)
			}
			if e = s.synchronize(context.Background(), ExecutionTarget{Head: block.Hash()}); e != nil {
				t.Fatal(e)
			}
			got := chain.GetBlock(block.Hash())
			if got == nil || calls != 1 {
				t.Fatal("staged block did not execute without another transfer")
			}
			raw, _ := block.EncodeRLP()
			replayed, _ := got.EncodeRLP()
			if !bytes.Equal(raw, replayed) {
				t.Fatal("block wire bytes changed")
			}
		})
	}
}
func TestExecutionDownloadCacheCountsSeparateProofBytes(t *testing.T) {
	proof := make([]byte, 4096)
	hash := crypto.Keccak256Hash(proof)
	block, _ := types.NewBlock(&types.Header{Number: big.NewInt(1), DependencyProofHash: &hash, BlockDepsHash: &hash}, nil).WithDependencyProof8288(proof)
	calls := 0
	s := NewExecutionSyncer(&executionTestChain{blocks: map[types.Hash]*types.Block{}}, executionTestFetcher(func(_ context.Context, _ types.Hash) (*types.Block, error) { calls++; return block, nil }), nil)
	s.downloadBodyLimit = 1024
	s.downloadBodies = lru.NewSizeConstrainedCacheWithKeySize[types.Hash, []byte](1024, func(types.Hash) uint64 { return 32 })
	for i := 0; i < 2; i++ {
		if _, e := s.downloadedBlock(context.Background(), block.Hash()); e != nil {
			t.Fatal(e)
		}
	}
	if calls != 2 || s.downloadBodies.Size() != 0 {
		t.Fatal("oversized proof escaped the body-cache byte budget")
	}
}

func TestExecutionDownloadRecordRetainsUnavailableProof(t *testing.T) {
	hash := crypto.Keccak256Hash(nil)
	block := types.NewBlock(&types.Header{Number: big.NewInt(1), DependencyProofHash: &hash, BlockDepsHash: &hash}, nil)
	encoded, e := encodeDownloadedBlock(block)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := decodeDownloadedBlock(encoded)
	if e != nil {
		t.Fatal(e)
	}
	if _, available := restored.DependencyProof8288(); available {
		t.Fatal("missing proof became available empty proof")
	}
	if restored.Hash() != block.Hash() {
		t.Fatal("header commitment changed")
	}
}
