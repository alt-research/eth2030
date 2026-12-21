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
	if evm.forkRules.IsProofClaims && p.Frames[index].Mode == p.ProofMode() {
		return nil, ErrWriteProtection
	}
	return p.FrameData(evm.frame8141.Index, index)
}

func publicClaimSize(n *big.Int) bool { return n.IsUint64() && n.Uint64() >= 66 && n.Uint64() <= 130 }
func memoryPublicClaim(stack *Stack) (uint64, bool) {
	if !publicClaimSize(stack.Back(2)) {
		return 0, false
	}
	return checkedMemoryRange(stack.Back(1), stack.Back(2))
}
func gasPublicClaim(evm *EVM, c *Contract, stack *Stack, mem *Memory, size uint64) (uint64, error) {
	if !publicClaimSize(stack.Back(2)) {
		return 0, nil
	}
	cost, e := gasMemExpansion(evm, c, stack, mem, size)
	return safeAdd(cost, 3*toWordSize(stack.Back(2).Uint64())), e
}
func publicKey(a types.Address, c []byte) string { return string(a[:]) + string(c) }
func opPublicClaim(_ *uint64, evm *EVM, _ *Contract, mem *Memory, stack *Stack) ([]byte, error) {
	a, off, n := stack.Pop(), stack.Pop(), stack.Pop()
	result := new(big.Int)
	if publicClaimSize(n) && a.BitLen() <= 160 {
		var addr types.Address
		a.FillBytes(addr[:])
		if _, ok := evm.frame8141.publicClaims[publicKey(addr, mem.GetPtr(off.Int64(), n.Int64()))]; ok {
			result.SetUint64(1)
		}
	}
	return nil, stack.Push(result)
}
