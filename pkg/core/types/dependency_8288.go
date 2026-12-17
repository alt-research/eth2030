package types

import (
	"bytes"
	"errors"
	"fmt"
)

// These are the mode and constants in EIP-8288 at7188434f. They do not
// activate a fork or change the historical mode4/8504 and private PROOF paths.
const (
	ModeDependency8288                uint8  = 5
	LeanSPHINCSScheme8288             uint8  = 0x10
	LeanSTARKScheme8288               uint8  = 0x11 // Reserved and invalid in this draft.
	MaxDependenciesPerFrame8288              = 256
	MaxDependenciesPerTransaction8288        = 16 // Public mempool policy, not consensus.
	DependencyExecutionGas8288        uint64 = 3000
	DependencyProofGas8288            uint64 = 30000
)

// FrameDependency8288 is a scheme/message/public-key triple. The complete
// public key is PK.seed||PK.root, not a truncated address or another key hash.
type FrameDependency8288 = Dependency8504

func (tx *FrameTx8141) HasDependencyFrames8288() bool {
	if tx == nil || !tx.proof12714 {
		return false
	}
	for _, f := range tx.Frames {
		if f.Mode == ModeDependency8288 {
			return true
		}
	}
	return false
}

// HasDependencyFrames8288 identifies wrapper-only transport without requiring
// fork configuration. Raw propagation must not detach the retained proof.
func (tx *Transaction) HasDependencyFrames8288() bool {
	if tx == nil {
		return false
	}
	frame, ok := tx.Inner().(*FrameTx8141)
	return ok && frame.HasDependencyFrames8288()
}

// WithoutDependencyFrames8288 retains the original index mapping for prefix,
// deployment and expiry rules; no transaction bytes or results are mutated.
func (tx *FrameTx8141) WithoutDependencyFrames8288() (*FrameTx8141, []int) {
	logical := *tx
	logical.Frames = nil
	var indices []int
	for i, f := range tx.Frames {
		if f.Mode != ModeDependency8288 {
			logical.Frames = append(logical.Frames, f)
			indices = append(indices, i)
		}
	}
	return &logical, indices
}

func ParseFrameDependencies8288(data []byte) ([]FrameDependency8288, error) {
	if len(data) == 0 || len(data)%96 != 0 || len(data)/96 > MaxDependenciesPerFrame8288 {
		return nil, errors.New("EIP-8288 dependency data must contain1..256 complete96-byte triples")
	}
	deps := make([]FrameDependency8288, len(data)/96)
	for i := range deps {
		raw := data[i*96 : (i+1)*96]
		if !bytes.Equal(raw[:31], make([]byte, 31)) || raw[31] != LeanSPHINCSScheme8288 {
			return nil, errors.New("EIP-8288 unknown/reserved scheme or nonzero scheme padding")
		}
		deps[i].Scheme = raw[31]
		copy(deps[i].DataHash[:], raw[32:64])
		copy(deps[i].VerificationKeyHash[:], raw[64:96])
	}
	return deps, nil
}

func validateDependencyFrame8288(frames []Frame8141, index int) error {
	f := frames[index]
	deps, err := ParseFrameDependencies8288(f.Data)
	if err != nil {
		return err
	}
	if f.Target != nil || proof12714Zero(f.Value).Sign() != 0 || f.Flags != 0 ||
		f.Limits.State != 0 || f.Limits.Execution != uint64(len(deps))*DependencyExecutionGas8288 ||
		(index > 0 && frames[index-1].Flags&FrameAtomicBatch != 0) {
		return errors.New("EIP-8288 invalid dependency-frame fields or atomic membership")
	}
	return nil
}

// DependencyDeclarations8288 counts raw declarations for gas. Deduplicating
// here would let repeated declarations avoid the draft's intrinsic/floor fee.
func DependencyDeclarations8288(frames []Frame8141) (uint64, error) {
	var count uint64
	for i, f := range frames {
		if f.Mode != ModeDependency8288 {
			continue
		}
		if err := validateDependencyFrame8288(frames, i); err != nil {
			return 0, err
		}
		count += uint64(len(f.Data) / 96)
	}
	return count, nil
}

// DependenciesDraft8288 resolves zero messages only in an owned result. The
// original bytes, signing hash, frame introspection and typed trie wire stay
// unchanged. Callers validate the selected chain's complete transaction first.
func (tx *FrameTx8141) DependenciesDraft8288() ([]FrameDependency8288, error) {
	if tx == nil || tx.IsPublic8288() || !tx.proof12714 || tx.ProofMode12714() != ModeProofClaims75fa {
		return nil, errors.New("EIP-8288 requires the latest six-field PROOF envelope")
	}
	if _, err := DependencyDeclarations8288(tx.Frames); err != nil {
		return nil, err
	}
	hash, err := tx.SigningHash()
	if err != nil {
		return nil, err
	}
	var all []FrameDependency8288
	for _, f := range tx.Frames {
		if f.Mode != ModeDependency8288 {
			continue
		}
		deps, err := ParseFrameDependencies8288(f.Data)
		if err != nil {
			return nil, err
		}
		for _, d := range deps {
			if d.DataHash == (Hash{}) {
				d.DataHash = hash
			}
			all = append(all, d)
		}
	}
	return SortDependencies8504(all), nil
}

func BlockDependenciesDraft8288(txs []*Transaction, extensions FrameExtensions) ([]FrameDependency8288, error) {
	if !extensions.Dependency8288 {
		return nil, errors.New("EIP-8288 dependency profile inactive")
	}
	var deps []FrameDependency8288
	for i, transaction := range txs {
		if transaction == nil {
			return nil, fmt.Errorf("transaction%d is nil", i)
		}
		f, ok := transaction.Inner().(*FrameTx8141)
		if !ok {
			continue
		}
		if err := f.ValidateWithExtensions(extensions); err != nil {
			return nil, fmt.Errorf("transaction%d: %w", i, err)
		}
		d, err := f.DependenciesDraft8288()
		if err != nil {
			return nil, err
		}
		deps = append(deps, d...)
	}
	return SortDependencies8504(deps), nil
}
