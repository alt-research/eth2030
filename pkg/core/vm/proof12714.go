package vm

import (
	"context"
	"errors"
	"math/big"

	proof "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/types"
)

type proofVerifier12714 struct{ scheme proof.Scheme }

func (p proofVerifier12714) RequiredGas([]byte) uint64 { g, _ := proof.Gas(p.scheme); return g }
func (p proofVerifier12714) Run(input []byte) ([]byte, error) {
	out, _, err := proof.VerifyBuiltin(p.scheme, input, p.RequiredGas(input))
	return out, err
}

// ConfigureProof12714 adds explicit private assignments to the active map. It
// never modifies a shared fork map, and the caller must select the profile.
func (evm *EVM) ConfigureProof12714(base map[types.Address]PrecompiledContract, v proof.Verifiers) (map[types.Address]PrecompiledContract, error) {
	if !evm.forkRules.IsProof12714 {
		return nil, errors.New("PROOF verifier activation is not selected")
	}
	if err := v.Validate(); err != nil {
		return nil, err
	}
	if evm.forkRules.IsProofClaims {
		a := types.ProofClaimsVerifierAddresses()
		if v.Secp256k1 != a[0] || v.P256 != a[1] || v.LeanSPHINCS != a[2] {
			return nil, errors.New("latest protocol verifier address assignment differs")
		}
	}
	out := make(map[types.Address]PrecompiledContract, len(base)+3)
	for a, p := range base {
		out[a] = p
	}
	for a, s := range map[types.Address]proof.Scheme{v.Secp256k1: proof.Secp256k1, v.P256: proof.P256, v.LeanSPHINCS: proof.LeanSPHINCS} {
		if _, ok := out[a]; ok {
			return nil, errors.New("PROOF verifier address collision")
		}
		out[a] = proofVerifier12714{s}
	}
	evm.proofSecp12714 = v.Secp256k1
	if evm.forkRules.IsProofClaims {
		evm.proofVerifiers12714 = map[types.Address]proof.Scheme{v.Secp256k1: proof.Secp256k1, v.P256: proof.P256, v.LeanSPHINCS: proof.LeanSPHINCS}
		if evm.forkRules.IsPublic8288 {
			delete(evm.proofVerifiers12714, v.P256)
		}
		delete(out, v.Secp256k1)
		delete(out, v.P256)
		delete(out, v.LeanSPHINCS)
	}
	return out, nil
}

// Positive allowlist: later instructions stay forbidden until explicitly
// permitted by their specification. PUSH payload bytes are never scanned.
func pureOpcode12714(op OpCode) bool {
	if op >= PUSH0 && op <= SWAP16 {
		return true
	}
	switch op {
	case STOP, ADD, MUL, SUB, DIV, SDIV, MOD, SMOD, ADDMOD, MULMOD, EXP, SIGNEXTEND,
		LT, GT, SLT, SGT, EQ, ISZERO, AND, OR, XOR, NOT, BYTE, SHL, SHR, SAR, CLZ, KECCAK256,
		CALLVALUE, CALLDATALOAD, CALLDATASIZE, CALLDATACOPY, CODESIZE, CODECOPY, RETURNDATASIZE, RETURNDATACOPY,
		POP, MLOAD, MSTORE, MSTORE8, JUMP, JUMPI, PC, MSIZE, GAS, JUMPDEST, MCOPY, DUPN, SWAPN, EXCHANGE, RETURN, REVERT, STATICCALL:
		return true
	}
	return false
}

type proofAccess12714 struct {
	StateDB
	warm map[types.Address]bool
}

func (s *proofAccess12714) AddressInAccessList(a types.Address) bool { return s.warm[a] }
func (s *proofAccess12714) AddAddressToAccessList(a types.Address)   { s.warm[a] = true }
func (s *proofAccess12714) SlotInAccessList(a types.Address, _ types.Hash) (bool, bool) {
	return s.warm[a], false
}
func (s *proofAccess12714) AddSlotToAccessList(a types.Address, _ types.Hash) { s.warm[a] = true }

func (evm *EVM) runProof12714(index int) (left uint64, resultErr error) {
	ctx := evm.frame8141
	p := ctx.Tx.ProofProfile12714()
	if !evm.forkRules.IsProof12714 || p == nil {
		return 0, errors.New("PROOF frame before selected profile")
	}
	var claim types.ProofClaim12714
	var input, resolved []byte
	var h types.Hash
	var err error
	if ctx.Tx.IsPublic8288() {
		if ctx.publicClaims == nil {
			return 0, ErrWriteProtection
		}
		long, e := p.SigningHash40()
		if e != nil {
			return 0, e
		}
		claim.Verifier, resolved, claim.Proof, err = p.PublicClaim(index, long)
		input = append(resolved, claim.Proof...)
	} else {
		claim, err = p.Claim(index)
		if err == nil {
			h, err = p.SigningHash()
			input = claim.Input(h)
		}
	}
	if err != nil {
		return 0, err
	}
	previous := evm.StateDB
	snapshot := previous.Snapshot()
	access := &proofAccess12714{StateDB: previous, warm: map[types.Address]bool{}}
	for a := range evm.precompiles {
		access.warm[a] = true
	}
	evm.StateDB = access
	pure, static := evm.pureProof12714, evm.readOnly
	evm.pureProof12714, evm.readOnly = true, true
	defer func() {
		previous.RevertToSnapshot(snapshot)
		evm.StateDB = previous
		evm.pureProof12714, evm.readOnly = pure, static
	}()
	if evm.forkRules.IsProofClaims {
		for a := range evm.proofVerifiers12714 {
			access.warm[a] = true
		}
		defer func() {
			if resultErr == nil {
				if ctx.Tx.IsPublic8288() {
					ctx.publicClaims[publicKey(claim.Verifier, resolved)] = struct{}{}
					return
				}
				evm.frame8141.claims[claimKey8141(claim.Verifier, claim.Key, resolveClaimMessage8141(claim.Message, h))] = struct{}{}
			}
		}()
	}
	gas := p.Frames[index].Limits.Execution
	charge := frameAccountAccess8141(evm, claim.Verifier)
	if gas < charge {
		return 0, ErrOutOfGas
	}
	gas -= charge
	if p.IsStripped8288(index) {
		if !evm.forkRules.IsPQ8288 || !evm.Config.PQ8288Verified.Authorizes(claim.Verifier, claim.Key, resolveClaimMessage8141(claim.Message, h)) {
			return 0, errors.New("stripped proof has no verified protocol claim")
		}
		// Entry/access and full proof-frame gas remain charged. The same defer
		// establishes claim membership; only raw signature verification is elided.
		return 0, nil
	}
	if evm.forkRules.IsProofClaims {
		if scheme, ok := evm.proofVerifiers12714[claim.Verifier]; ok {
			if ctx.Tx.IsPublic8288() {
				callCtx := evm.Config.Context
				if callCtx == nil {
					callCtx = context.Background()
				}
				return 0, evm.Config.Dependency8288Runner.VerifyPublicInline(callCtx, claim.Verifier, resolved, claim.Proof, gas)
			}
			_, _, err := proof.VerifyBuiltin(scheme, input, gas)
			return 0, err
		}
		if _, builtin := evm.precompile(claim.Verifier); builtin {
			return 0, ErrWriteProtection
		}
	}
	if evm.balTracker != nil {
		evm.balTracker.RecordAddressTouch(claim.Verifier)
	}
	if _, builtin := evm.precompile(claim.Verifier); !builtin {
		code := evm.StateDB.GetCode(claim.Verifier)
		if len(code) == 0 || evm.delegationPrefix(code) {
			return 0, ErrExecutionReverted
		}
		if ctx.PublicValidation && evm.forkRules.IsEIP8298 && HasOpcode8298(code, SETCODEFROM) {
			return 0, errors.New("public PROOF verifier has mutable code")
		}
	}
	_, _, err = evm.StaticCall(types.EntryPointAddress, claim.Verifier, input, gas)
	return 0, err // The declared frame limit is charged even on early success.
}

func opProofParam12714(_ *uint64, evm *EVM, _ *Contract, _ *Memory, stack *Stack) ([]byte, error) {
	index, param := stack.Pop(), stack.Pop()
	if !index.IsUint64() || !param.IsUint64() {
		return nil, ErrInvalidTxParamIndex
	}
	c, err := evm.frame8141.Tx.ProofProfile12714().Claim(int(index.Uint64()))
	if err != nil {
		return nil, ErrFrameIndexOutOfBounds
	}
	v := new(big.Int)
	switch param.Uint64() {
	case 0:
		v.SetBytes(c.Key[:])
	case 1:
		v.SetBytes(c.Verifier[:])
	case 2:
		v.SetBytes(c.Message[:])
	default:
		return nil, ErrInvalidTxParamIndex
	}
	stack.Push(v)
	return nil, nil
}

func (evm *EVM) defaultProofAuthorization12714(target types.Address, frame types.Frame8141) error {
	if evm.forkRules.IsProofClaims {
		var key types.Hash
		copy(key[12:], target[:])
		h, err := evm.frame8141.Tx.SigningHash()
		if err != nil {
			return err
		}
		_, valid := evm.frame8141.claims[claimKey8141(evm.proofSecp12714, key, h)]
		if evm.frame8141.Tx.IsPublic8288() {
			valid = evm.publicSecpClaim(target, h)
		}
		if frame.Flags&3 == 0 || len(frame.Data) != 0 || !valid {
			return ErrExecutionReverted
		}
		return evm.approve8141(target, uint64(frame.Flags&3))
	}
	if frame.Flags&3 == 0 || len(frame.Data) != 1 {
		return ErrExecutionReverted
	}
	c, err := evm.frame8141.Tx.ProofProfile12714().Claim(int(frame.Data[0]))
	if err != nil {
		return ErrExecutionReverted
	}
	var key types.Hash
	copy(key[12:], target[:])
	if c.Verifier != evm.proofSecp12714 || c.Key != key || c.Message != (types.Hash{}) {
		return ErrExecutionReverted
	}
	return evm.approve8141(target, uint64(frame.Flags&3))
}
