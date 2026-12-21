package vm

import (
	"github.com/eth2030/eth2030/core/types"
	"math/big"
)

// callGasForWord clamps the original 256-bit request before narrowing. Taking
// Uint64 first can turn a valid large request into a tiny or zero budget.
func callGasForWord(available, base uint64, requested *big.Int) uint64 {
	limit := ^uint64(0)
	if requested.IsUint64() {
		limit = requested.Uint64()
	}
	return callGasEIP150(available, base, limit)
}

// Delegation is resolved after the recipient's known pre-state costs pass,
// before balance/depth checks. The extra target has its own access gas check.
func gasDelegationResolution(evm *EVM, c *Contract, address types.Address, cost uint64) (uint64, error) {
	// A pure STATICCALL has already required an active precompile. Deployed
	// bytes at that address cannot affect its behavior or forwarding charge.
	if evm.pureProof12714 {
		return cost, nil
	}
	if evm.StateDB == nil || !(evm.frame8141 != nil || evm.forkRules.IsPrague || evm.forkRules.IsAmsterdam || evm.forkRules.IsGlamsterdan) {
		return cost, nil
	}
	if c.Gas < cost {
		return 0, ErrOutOfGas
	}
	if evm.balTracker != nil {
		evm.balTracker.RecordAddressTouch(address)
	}
	if evm.isClaimOnly12714(address) {
		return cost, nil // Direct protocol dispatch is independent of stored code.
	}
	target, delegated := evm.ExecutionDelegate(evm.StateDB.GetCode(address))
	if !delegated {
		return cost, nil
	}
	cold, warm := uint64(2600), uint64(100)
	if evm.frame8141 != nil || evm.forkRules.IsAmsterdam {
		cold = AmsterdamColdAccount
	} else if evm.forkRules.IsGlamsterdan {
		cold, warm = ColdAccountAccessGlamst, WarmStorageReadGlamst
	}
	extra := warm
	if !evm.StateDB.AddressInAccessList(target) {
		extra = cold
	}
	cost = safeAdd(cost, extra)
	if c.Gas < cost {
		return 0, ErrOutOfGas
	}
	evm.StateDB.AddAddressToAccessList(target)
	_ = evm.StateDB.GetCode(target)
	if evm.balTracker != nil {
		evm.balTracker.RecordAddressTouch(target)
	}
	return cost, nil
}

// ExecutionDelegate also resolves the ECDSA-disabled indicator on the P0
// genesis. Authorization and transaction origination still use ParseDelegation.
func (evm *EVM) ExecutionDelegate(code []byte) (types.Address, bool) {
	if evm.forkRules.IsPublic8288 && len(code) == 23 && [3]byte(code) == [3]byte{0xef, 1, 1} {
		return types.Address(code[3:]), true
	}
	return types.ParseDelegation(code)
}
func (evm *EVM) delegationPrefix(code []byte) bool {
	return types.HasDelegationPrefix(code) || evm.forkRules.IsPublic8288 && len(code) == 23 && [3]byte(code) == [3]byte{0xef, 1, 1}
}

// EIP-8141 default SENDER operation. No delegate code is accessed on write.
// The surrounding frame snapshot and BAL journal own rollback and net changes.
func (evm *EVM) publicSetDelegate(data []byte, gas uint64) (uint64, error) {
	f := evm.frame8141
	if len(data) != 24 || types.Address(data[4:]) == (types.Address{}) {
		return gas, ErrExecutionReverted
	}
	h, e := f.Tx.SigningHash()
	if e != nil {
		return gas, e
	}
	sender := f.Tx.Sender
	if !evm.publicSecpClaim(sender, h) {
		return gas, ErrExecutionReverted
	}
	if evm.StateDB.Empty(sender) {
		if err := f.Charge(frameNewAccountGas); err != nil {
			return 0, err
		}
	}
	if gas < 9000 || f.Charge(23*1530) != nil {
		return 0, ErrOutOfGas
	}
	evm.StateDB.SetCode(sender, append([]byte{0xef, 1, 1}, data[4:]...))
	return gas - 9000, nil
}
func (evm *EVM) publicSecpClaim(target types.Address, h types.Hash) bool {
	var claim [66]byte
	claim[0], claim[1] = 32, 32
	copy(claim[14:34], target[:])
	copy(claim[34:], h[:])
	_, ok := evm.frame8141.publicClaims[publicKey(evm.proofSecp12714, claim[:])]
	return ok
}
