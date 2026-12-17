package backend

import (
	"context"
	"errors"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

func (b *RPCBackend) DependencyWrapperLimit8288() int {
	if bc := b.node.Blockchain(); bc != nil && bc.Config().IsPublic8288() {
		return dependency8288.PublicWrapperBytes
	}
	return dependency8288.MaxWrapperBytes
}

func (b *RPCBackend) SendDependencyWrapper8288(ctx context.Context, raw []byte) ([]types.Hash, error) {
	bc, pool := b.node.Blockchain(), b.node.TxPool()
	if bc == nil || pool == nil || !bc.Config().IsDependency8288(bc.CurrentBlock().Time()) || bc.Dependency8288Runner() == nil {
		return nil, errors.New("independent mode5 profile/worker unavailable")
	}
	return pool.AddDependencyWrapper(ctx, raw, bc.Dependency8288Runner())
}
