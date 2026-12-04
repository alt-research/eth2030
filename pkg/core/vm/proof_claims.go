package vm

import (
	"github.com/eth2030/eth2030/core/types"
	"math/big"
)

func claimKey8141(verifier types.Address, key, message types.Hash) (out [96]byte) {
	copy(out[12:32], verifier[:])
	copy(out[32:64], key[:])
	copy(out[64:], message[:])
	return
}
func resolveClaimMessage8141(message, signing types.Hash) types.Hash {
	if message == (types.Hash{}) {
		return signing
	}
	return message
}
func (evm *EVM) isClaimOnly12714(a types.Address) bool {
	_, ok := evm.proofVerifiers12714[a]
	return evm.forkRules.IsProofClaims && ok
}

// IsProtocolVerifier reports native claim-only dispatch under the selected fork.
// Transaction pre-execution must not resolve stored code at these addresses.
func (evm *EVM) IsProtocolVerifier(a types.Address) bool { return evm.isClaimOnly12714(a) }
func opHasClaim8141(_ *uint64, evm *EVM, _ *Contract, _ *Memory, stack *Stack) ([]byte, error) {
	var k [96]byte
	stack.Pop().FillBytes(k[:32])
	stack.Pop().FillBytes(k[32:64])
	stack.Pop().FillBytes(k[64:])
	n := new(big.Int)
	if _, ok := evm.frame8141.claims[k]; ok {
		n.SetUint64(1)
	}
	return nil, stack.Push(n)
}
func (evm *EVM) proofFrameData8141(p *types.FrameProof12714, index int) ([]byte, error) {
	if evm.forkRules.IsProofClaims && p.Frames[index].Mode == types.ModeProof12714 {
		return nil, ErrWriteProtection
	}
	return p.FrameData(evm.frame8141.Index, index)
}
