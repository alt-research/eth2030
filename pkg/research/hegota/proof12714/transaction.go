// Package proof12714 exposes the pinned offline experiment using shared native primitives.
package proof12714

import "github.com/eth2030/eth2030/core/types"

const (
	Profile    = types.FrameProof12714Profile
	Revision   = types.FrameProof12714Revision
	ProofMode  = types.ModeProof12714
	CommitFlag = types.ProofCommitFlag12714
	ReadFlag   = types.ProofReadFlag12714
)

type Transaction = types.FrameProof12714
type Claim = types.ProofClaim12714

func Decode(raw []byte) (*Transaction, error) { return types.DecodeProof12714(raw) }
