package block

import (
	"fmt"

	"github.com/eth2030/eth2030/core/dependency8288"
	"github.com/eth2030/eth2030/core/types"
)

// Per-build immutable native material, never a shared mutable builder field.
// This is crypto authority only; CL authentication and mandatory-set selection
// must precede construction of the corresponding payload attributes.
type dependencyInclusionBuild struct {
	coverage []*dependency8288.Verified
	children []dependency8288.Artifact
}

func (p *dependencyInclusionBuild) forFrame(frame *types.FrameTx8141) *dependency8288.Verified {
	if p == nil {
		return nil
	}
	for _, coverage := range p.coverage {
		if coverage.AuthorizesFrame(frame) {
			return coverage
		}
	}
	return nil
}
func (b *BlockBuilder) prepareDependencyInclusions(attrs *BuildBlockAttributes) (*dependencyInclusionBuild, error) {
	p := &dependencyInclusionBuild{}
	active := b.config.IsDependency8288(attrs.Timestamp)
	if len(attrs.DependencyInclusions) > 0 && !active {
		return nil, fmt.Errorf("mode5 IL source outside independent profile")
	}
	if len(attrs.DependencyInclusions) > 16 {
		return nil, fmt.Errorf("mode5 IL source budget")
	}
	for _, source := range attrs.DependencyInclusions {
		children, err := source.ProvingInputs()
		if err != nil {
			return nil, err
		}
		coverage := source.Coverage()
		if coverage == nil {
			return nil, dependency8288.ErrUnavailable
		}
		p.coverage = append(p.coverage, coverage)
		p.children = append(p.children, children...)
	}
	if active {
		for _, wire := range attrs.InclusionListTxs {
			tx, err := types.DecodeBlockTransaction(wire)
			if err != nil {
				continue
			} // original7805 eligibility rules still apply
			b.config.BindProofTransaction(tx, attrs.Timestamp)
			if frame, ok := tx.Inner().(*types.FrameTx8141); ok && frame.HasDependencyFrames8288() && len(tx.BlobHashes()) == 0 && p.forFrame(frame) == nil {
				return nil, fmt.Errorf("%w: IL mode5 dependency material absent", dependency8288.ErrUnavailable)
			}
		}
	}
	return p, nil
}
func (b *BlockBuilder) dependencyInclusionPolicy(timestamp uint64, sources *dependencyInclusionBuild) func(*types.Transaction) bool {
	return func(tx *types.Transaction) bool {
		b.config.BindProofTransaction(tx, timestamp)
		if !types.IsFOCILExcluded(tx) {
			return true
		}
		frame, ok := tx.Inner().(*types.FrameTx8141)
		return b.config.IsDependency8288(timestamp) && ok && frame.HasDependencyFrames8288() && len(tx.BlobHashes()) == 0 && sources.forFrame(frame) != nil
	}
}
