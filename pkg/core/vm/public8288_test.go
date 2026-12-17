package vm

import (
	"bytes"
	"math/big"
	"testing"

	proof "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func publicVM(t *testing.T) *EVM {
	t.Helper()
	evm := NewEVMWithState(BlockContext{}, TxContext{}, Config{}, state.NewMemoryStateDB())
	evm.SetForkRules(ForkRules{IsProof12714: true, IsProofClaims: true, IsPublic8288: true, IsDependency8288: true, IsAmsterdam: true})
	a := types.ProofClaimsVerifierAddresses()
	_, e := evm.ConfigureProof12714(nil, proof.Verifiers{Secp256k1: a[0], P256: a[1], LeanSPHINCS: a[2]})
	if e != nil || evm.IsProtocolVerifier(a[1]) || !evm.IsProtocolVerifier(a[2]) {
		t.Fatal("P0 verifier assignments", e)
	}
	return evm
}

func TestPublicClaimMemoryAndScope(t *testing.T) {
	evm := publicVM(t)
	a := types.ProofClaimsVerifierAddresses()[1]
	data := make([]byte, 74)
	data[0], data[1], data[2] = 32, 40, 1
	tx, e := types.NewPublic8288Transaction(&types.FrameProof12714{Frames: []types.Frame8141{
		{Mode: 3, Target: &a, Data: data, Limits: types.FrameGasLimits{Execution: 5000}}, {Mode: 1, Flags: 3}}})
	if e != nil {
		t.Fatal(e)
	}
	f := tx.Inner().(*types.FrameTx8141)
	p := f.ProofProfile12714()
	h, e := p.SigningHash40()
	if e != nil {
		t.Fatal(e)
	}
	claim := bytes.Clone(data)
	copy(claim[34:], h[:])
	evm.StateDB.SetCode(a, []byte{0})
	evm.SetFrameTransaction(f, nil)
	if left, e := evm.RunFrame8141(0); e != nil || left != 0 {
		t.Fatal("contract proof", e)
	}
	if _, e = evm.proofFrameData8141(p, 0); e == nil {
		t.Fatal("exposed proof")
	}
	evm.frame8141.Index = 1
	stack := NewStack()
	stack.Push(big.NewInt(16))
	if _, e = opTxParam8141(nil, evm, nil, nil, stack); e != nil || stack.Pop().Cmp(new(big.Int).SetBytes(h[8:])) != 0 {
		t.Fatal("H40 tail", e)
	}
	for _, test := range []string{"hit", "zero", "length", "high", "short", "long", "scope"} {
		mem := NewMemory()
		word := new(big.Int).SetBytes(a[:])
		length, off := big.NewInt(74), big.NewInt(0)
		raw := bytes.Clone(claim)
		switch test {
		case "zero":
			raw = data
		case "length":
			raw[0]++
		case "high":
			word.SetBit(word, 160, 1)
		case "short", "long":
			length.SetUint64(65)
			if test == "long" {
				length.SetUint64(131)
			}
			off.SetBit(off, 240, 1)
		case "scope":
			evm.SetFrameTransaction(f, nil)
		}
		stack.Push(length)
		stack.Push(off)
		stack.Push(word)
		end, overflow := memoryPublicClaim(stack)
		gas, e := gasPublicClaim(evm, nil, stack, mem, end)
		if overflow || e != nil {
			t.Fatal(test, e)
		}
		if test == "short" || test == "long" {
			if end != 0 || gas != 0 {
				t.Fatal(test, "invalid length accessed memory")
			}
		} else {
			if end != 74 || gas != 18 {
				t.Fatal(test, "expansion + word cost", end, gas)
			}
			mem.Resize(96)
			mem.Set(0, 74, raw)
		}
		if _, e := opPublicClaim(nil, evm, nil, mem, stack); e != nil || (stack.Pop().Sign() == 1) != (test == "hit") {
			t.Fatal(test, e)
		}
	}
}

func TestPublicSecpDefaultCodeAndDelegate(t *testing.T) {
	evm := publicVM(t)
	key, e := crypto.GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	sender := types.Address(crypto.PubkeyToAddress(key.PublicKey))
	delegate := types.Address{18: 2, 19: 9}
	a := types.ProofClaimsVerifierAddresses()[0]
	claim := make([]byte, 131)
	claim[0], claim[1] = 32, 32
	copy(claim[14:], sender[:])
	frames := []types.Frame8141{
		{Mode: 3, Target: &a, Data: claim, Limits: types.FrameGasLimits{Execution: 3100}},
		{Mode: 1, Flags: types.FrameApproveExecution, Limits: types.FrameGasLimits{Execution: 100}},
		{Mode: types.ModeSender, Data: append([]byte{0xca, 0x5e, 0xb5, 0xe1}, delegate[:]...), Limits: types.FrameGasLimits{Execution: 9100, State: 23 * 1530}},
		{Mode: types.ModeSender, Limits: types.FrameGasLimits{Execution: 5000}},
	}
	fields := &types.FrameProof12714{Sender: sender, Frames: frames}
	unsigned, e := types.NewPublic8288Transaction(fields)
	if e != nil {
		t.Fatal(e)
	}
	hash := unsigned.SigningHash()
	sig, e := crypto.Sign(hash[:], key)
	if e != nil {
		t.Fatal(e)
	}
	claim[66] = sig[64]
	copy(claim[67:], sig[:64])
	tx, e := types.NewPublic8288Transaction(fields)
	if e != nil {
		t.Fatal(e)
	}
	evm.StateDB.SetNonce(sender, 1)
	evm.StateDB.AddAddressToAccessList(sender)
	evm.StateDB.SetCode(delegate, []byte{0x5f, 0x5f, 0xfd})
	f := tx.Inner().(*types.FrameTx8141)
	ctx := evm.SetFrameTransaction(f, nil)
	for i := 0; i < 3; i++ {
		if left, e := evm.RunFrame8141(i); e != nil || left != 0 {
			t.Fatal(i, left, e)
		}
	}
	code := evm.StateDB.GetCode(sender)
	if !ctx.Approved || ctx.Results[2].GasUsed.State != 23*1530 || evm.StateDB.AddressInAccessList(delegate) {
		t.Fatal("delegation charge or warming")
	}
	if _, ok := types.ParseDelegation(code); ok {
		t.Fatal("disabled delegation became ECDSA-enabled")
	}
	if d, ok := evm.ExecutionDelegate(code); !ok || d != delegate {
		t.Fatal("execution delegation")
	}
	if _, e := evm.RunFrame8141(3); e != ErrExecutionReverted {
		t.Fatal("next frame did not run delegate", e)
	}
	evm.SetFrameTransaction(f, nil)
	if _, e := evm.publicSetDelegate(frames[2].Data, 9000); e != ErrExecutionReverted {
		t.Fatal("cross-transaction authorization", e)
	}
}
