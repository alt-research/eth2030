package backend

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/eips"
	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/engine"
)

func (b *EngineBackend) nativeILRequestContext(caller context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(caller)
	stop := func() bool { return false }
	if b.buildContext != nil {
		stop = context.AfterFunc(b.buildContext, cancel)
		if b.buildContext.Err() != nil {
			cancel()
		}
	}
	timeout := b.buildTimeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	bounded, deadlineCancel := context.WithTimeout(ctx, timeout)
	return bounded, func() { deadlineCancel(); stop(); cancel() }
}

// GetInclusionListPq produces the entire original statement, not a set of bare
// claims or a wrapper with IL scope truncated to its16-dependency relay policy.
func (b *EngineBackend) GetInclusionListPq(caller context.Context, parentHash types.Hash, timestamp uint64) ([]byte, error) {
	if err := b.beginWork(); err != nil {
		return nil, err
	}
	defer b.workers.Done()
	ctx, cancel := b.nativeILRequestContext(caller)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", dependency8288.ErrUnavailable, err)
	}
	bc := b.node.Blockchain()
	if !bc.Config().IsNativePQInclusionLists(timestamp) {
		return nil, engine.ErrUnsupportedFork
	}
	parent := bc.GetBlock(parentHash)
	if parent == nil || !bc.HasValidatedBlock(parentHash) || bc.CurrentBlock().Hash() != parentHash {
		return nil, fmt.Errorf("%w: native IL producer head mismatch", dependency8288.ErrUnavailable)
	}
	if timestamp <= parent.Time() {
		return nil, engine.ErrInvalidParams
	}
	pool := b.node.TxPool()
	if pool == nil {
		return nil, dependency8288.ErrUnavailable
	}
	var seed [32]byte
	b.ilEntropyMu.Lock()
	entropy := b.ilEntropy
	if entropy == nil {
		entropy = rand.Reader
	}
	_, err := io.ReadFull(entropy, seed[:])
	b.ilEntropyMu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("%w: native IL selection entropy", dependency8288.ErrUnavailable)
	}
	selected, _ := eips.SelectDiverseTransactionsForInclusionListPolicy(pool.PendingFlat(), eips.MaxBytesPerInclusionList, seed, func(tx *types.Transaction) bool {
		if !types.IsFOCILExcluded(tx) {
			return true
		}
		frame, ok := tx.Inner().(*types.FrameTx8141)
		return ok && frame.HasDependencyFrames8288() && len(tx.BlobHashes()) == 0 && pool.Dependency8288Coverage(tx.Hash()).AuthorizesFrame(frame)
	})
	if selected == nil {
		selected = [][]byte{}
	}
	var ids []types.Hash
	for _, wire := range selected {
		tx, err := types.DecodeBlockTransaction(wire)
		if err != nil {
			return nil, err
		}
		bc.Config().BindProofTransaction(tx, timestamp)
		if frame, ok := tx.Inner().(*types.FrameTx8141); ok && frame.HasDependencyFrames8288() {
			ids = append(ids, tx.Hash())
		}
	}
	children, direct, err := pool.Dependency8288Inputs(ids)
	if err != nil {
		return nil, err
	}
	verified, err := dependency8288.BuildInclusionProof(ctx, bc.Dependency8288Runner(), selected, bc.Config().FrameExtensions(timestamp), children, direct)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", dependency8288.ErrUnavailable, err)
	}
	if bc.CurrentBlock().Hash() != parentHash {
		return nil, fmt.Errorf("%w: native IL head changed", dependency8288.ErrUnavailable)
	}
	material, err := verified.Material()
	if err != nil {
		return nil, err
	}
	return dependency8288.EncodeInclusionMaterial(material)
}

// VerifyInclusionListPq is stateless crypto verification only. Invalid completed
// statements return false; native verifier or request availability stays error.
func (b *EngineBackend) VerifyInclusionListPq(caller context.Context, raw []byte, timestamp uint64) (bool, error) {
	if err := b.beginWork(); err != nil {
		return false, err
	}
	defer b.workers.Done()
	ctx, cancel := b.nativeILRequestContext(caller)
	defer cancel()
	bc := b.node.Blockchain()
	if !bc.Config().IsNativePQInclusionLists(timestamp) {
		return false, engine.ErrUnsupportedFork
	}
	_, err := dependency8288.VerifyInclusionMaterials(ctx, bc.Dependency8288Runner(), [][]byte{raw}, bc.Config().FrameExtensions(timestamp))
	if errors.Is(err, dependency8288.ErrRejected) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
