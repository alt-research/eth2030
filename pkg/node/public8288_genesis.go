package node

import (
	"errors"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

// Public8288GenesisBlock derives block zero with the same loader and state
// initialization as a new EL. It opens no database, signer or worker connection.
// The operator tool checks the allocation and pinned template before calling it.
func Public8288GenesisBlock(path string) (*types.Block, error) {
	cfg := DefaultConfig()
	cfg.GenesisPath = path
	spec, err := loadGenesisFile(&cfg)
	if err != nil {
		return nil, err
	}
	if !spec.Config.IsPublic8288() || string(spec.ExtraData) != dependency8288.PublicProfile ||
		spec.Config.ChainID == nil || spec.Config.ChainID.String() != "8288002" {
		return nil, errors.New("expected the isolated Public8288 profile on network 8288002")
	}
	return spec.SetupGenesisBlock(state.NewMemoryStateDB()), nil
}
