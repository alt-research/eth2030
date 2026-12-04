package vm

import (
	"github.com/eth2030/eth2030/core/types"
	"math/big"
)

// EvaluateClaimPolicy8141 is an isolated policy-component harness for candidate
// 040e94a4. It does not install a node jump table or implement transaction/frame
// execution. The caller must verify ALL claims first. Only arithmetic, memory,
// control flow, CALLDATA, HASCLAIM and the selected TXPARAM fields are available;
// there are no account/state/call effects or protocol-verifier addresses here.
// This deliberately cannot decide unresolved native-address call semantics.
func EvaluateClaimPolicy8141(code, input []byte, gas uint64, signingHash types.Hash, stateGas uint64, hasClaim func([32]byte, [32]byte, [32]byte) bool) ([]byte, uint64, error) {
	jt := NewCancunJumpTable()
	for op := 0; op < 256; op++ {
		if !pureOpcode12714(OpCode(op)) || OpCode(op) == STATICCALL {
			jt[op] = nil
		}
	}
	jt[0xb4] = &operation{constantGas: 3, minStack: 3, maxStack: 1024, execute: func(_ *uint64, _ *EVM, _ *Contract, _ *Memory, s *Stack) ([]byte, error) {
		var v, k, m [32]byte
		s.Pop().FillBytes(v[:])
		s.Pop().FillBytes(k[:])
		s.Pop().FillBytes(m[:])
		n := new(big.Int)
		if hasClaim != nil && hasClaim(v, k, m) {
			n.SetUint64(1)
		}
		return nil, s.Push(n)
	}}
	jt[0xb0] = &operation{constantGas: 2, minStack: 1, maxStack: 1024, execute: func(_ *uint64, _ *EVM, _ *Contract, _ *Memory, s *Stack) ([]byte, error) {
		p := s.Pop()
		if !p.IsUint64() {
			return nil, ErrInvalidTxParamIndex
		}
		n := new(big.Int)
		switch p.Uint64() {
		case 8:
			n.SetBytes(signingHash[:])
		case 12:
			n.SetUint64(stateGas)
		default:
			return nil, ErrInvalidTxParamIndex
		}
		return nil, s.Push(n)
	}}
	evm := NewEVM(BlockContext{}, TxContext{}, Config{})
	evm.SetJumpTable(jt)
	c := NewContract(types.Address{}, types.Address{}, new(big.Int), gas)
	c.SetCallCode(nil, types.Hash{}, code)
	out, err := evm.Run(c, input)
	return out, c.Gas, err
}
