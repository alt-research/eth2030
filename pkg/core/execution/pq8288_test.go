package execution

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/config"
	"github.com/eth2030/eth2030/core/pq8288"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
)

func TestPQ8288ProcessorProofGatePrecedesStateMutation(t *testing.T) {
	cfg := *config.TestConfigHogota
	zero := uint64(0)
	cfg.Proof12714Time = &zero
	cfg.Proof12714Revision = types.LatestProofClaimsRevision
	cfg.Proof12714Verifiers = config.ProofClaimsVerifiers()
	cfg.PQ8288 = &config.PQ8288Config{Profile: types.PQ8288GenesisRevision, Time: &zero}
	empty, _ := types.DependenciesHash8288(nil)
	header := &types.Header{Number: big.NewInt(1), Time: 1, GasLimit: 30000000, BaseFee: big.NewInt(1), DependencyProofHash: &empty, BlockDepsHash: &empty}
	db := state.NewMemoryStateDB()
	db.AddBalance(types.Address{19: 1}, big.NewInt(123))
	before := db.GetRoot()
	processor := NewStateProcessor(&cfg).WithContext(context.Background())
	missing := types.NewBlock(header, nil)
	if _, err := processor.ProcessWithBAL(missing, db); !errors.Is(err, pq8288.ErrUnavailable) {
		t.Fatal("missing proof should be fetched, not invalidated", err)
	}
	bad := header.Copy()
	wrong := types.Hash{1}
	bad.BlockDepsHash = &wrong
	block, err := types.NewBlock(bad, nil).WithDependencyProof8288(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := processor.ProcessWithBAL(block, db); !errors.Is(err, pq8288.ErrRejected) {
		t.Fatal("bad commitment reached execution", err)
	}
	if db.GetRoot() != before {
		t.Fatal("proof rejection mutated execution state")
	}
}
