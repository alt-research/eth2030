package vm

import (
	"bytes"
	"errors"
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func TestDeferred8298VisibilityOwnCodeAndRollback(t *testing.T) {
	for _, deferred := range []bool{false, true} {
		for _, revert := range []bool{false, true} {
			evm, db, _ := adoptionEVM8298()
			rules := evm.forkRules
			rules.IsEIP8298Deferred = deferred
			evm.SetForkRules(rules)
			target, source := types.Address{19: 0x41}, types.Address{19: 0x42}
			runtime := []byte{0x60, 42, 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3}
			db.SetCode(source, runtime)
			code := append([]byte{byte(PUSH20)}, source[:]...)
			code = append(code, byte(SETCODEFROM), byte(POP), byte(ADDRESS), byte(EXTCODESIZE), byte(PUSH0), byte(MSTORE), byte(PUSH1), 32, byte(PUSH0))
			if revert {
				code = append(code, byte(REVERT))
			} else {
				code = append(code, byte(RETURN))
			}
			db.SetCode(target, code)
			out, _, err := evm.Call(types.Address{}, target, nil, 100000, new(big.Int))
			if revert {
				if !errors.Is(err, ErrExecutionReverted) || !bytes.Equal(db.GetCode(target), code) {
					t.Fatal("adoption escaped revert", err)
				}
				continue
			}
			expected := len(runtime)
			if deferred {
				expected = len(code)
			}
			if err != nil || new(big.Int).SetBytes(out).Uint64() != uint64(expected) || !bytes.Equal(db.GetCode(target), runtime) {
				t.Fatalf("deferred=%v out=%x err=%v", deferred, out, err)
			}
		}
	}
	evm, db, _ := adoptionEVM8298()
	rules := evm.forkRules
	rules.IsEIP8298Deferred = true
	evm.SetForkRules(rules)
	target, source, library := types.Address{19: 0x41}, types.Address{19: 0x42}, types.Address{19: 0x43}
	db.SetCode(target, []byte{0})
	db.SetCode(source, []byte{0})
	c := NewContract(target, target, nil, 100000)
	c.Code = append([]byte{byte(PUSH20)}, source[:]...)
	c.Code = append(c.Code, byte(SETCODEFROM))
	c.CodeHash = types.Hash{31: 1}
	if _, err := evm.Run(c, nil); !errors.Is(err, ErrWriteProtection) || db.AddressInAccessList(source) {
		t.Fatal("foreign module accessed adoption source", err)
	}
	// A delegated account may adopt only through the delegate's own code.
	adopt := append([]byte{byte(PUSH20)}, source[:]...)
	adopt = append(adopt, byte(SETCODEFROM), byte(STOP))
	db.SetCode(library, adopt)
	db.SetCode(target, types.AddressToDelegation(library))
	if _, _, err := evm.Call(types.Address{}, target, nil, 100000, new(big.Int)); err != nil || !bytes.Equal(db.GetCode(target), []byte{0}) {
		t.Fatal("delegated own-code adoption failed", err)
	}
}
func TestDeferred8298CreationReturnAndPendingJournal(t *testing.T) {
	for _, nonempty := range []bool{false, true} {
		evm, db, _ := adoptionEVM8298()
		rules := evm.forkRules
		rules.IsEIP8298Deferred = true
		evm.SetForkRules(rules)
		source, creator := types.Address{19: 0x42}, types.Address{19: 0x43}
		runtime := []byte{0}
		db.SetCode(source, runtime)
		init := append([]byte{byte(PUSH20)}, source[:]...)
		init = append(init, byte(SETCODEFROM), byte(POP))
		if nonempty {
			init = append(init, byte(PUSH1), 1, byte(PUSH0), byte(RETURN))
		} else {
			init = append(init, byte(STOP))
		}
		ret, a, _, err := evm.Create(creator, init, 1000000, new(big.Int))
		if nonempty {
			if err == nil {
				t.Fatal("pending adoption plus returned code accepted")
			}
		} else if err != nil || !bytes.Equal(ret, runtime) || !bytes.Equal(db.GetCode(a), runtime) {
			t.Fatal("adopted creation failed", err)
		}
	}
	evm, db, _ := adoptionEVM8298()
	rules := evm.forkRules
	rules.IsEIP8298Deferred = true
	evm.SetForkRules(rules)
	a := types.Address{19: 0x43}
	s := evm.StateDB.Snapshot()
	evm.codeAdoptions.pending[a] = pendingCode8298{hash: types.Hash{31: 1}, code: []byte{0}}
	evm.StateDB.RevertToSnapshot(s)
	if evm.hasPending8298(a) || len(db.GetCode(a)) != 0 {
		t.Fatal("pending journal failed")
	}
}

func TestDeferred8298PendingGasCaptureAndCancellation(t *testing.T) {
	evm, db, _ := adoptionEVM8298()
	rules := evm.forkRules
	rules.IsEIP8298Deferred = true
	evm.SetForkRules(rules)
	target, source := types.Address{19: 0x41}, types.Address{19: 0x42}
	original, adopted := []byte{0}, []byte{0x60, 1, 0x50, 0}
	db.SetCode(target, original)
	db.SetCode(source, adopted)
	record := func(a types.Address, want uint64) {
		t.Helper()
		stack := NewStack()
		stack.Push(new(big.Int).SetBytes(a[:]))
		c := NewContract(target, target, nil, 100000)
		cost, err := gasSetCodeFrom8298(evm, c, stack, nil, 0)
		if err != nil || cost != want {
			t.Fatalf("pending gas %d want %d err %v", cost, want, err)
		}
		if _, err := opSetCodeFrom8298(nil, evm, c, nil, stack); err != nil || stack.Peek().Uint64() != 1 {
			t.Fatal("valid recording failed", err)
		}
	}
	record(source, 12200)
	record(source, 300)
	if !bytes.Equal(db.GetCode(target), original) {
		t.Fatal("pending hash became visible early")
	}
	db.SetCode(source, []byte{0xfe})
	evm.flushPending8298()
	if !bytes.Equal(db.GetCode(target), adopted) {
		t.Fatal("source mutation changed captured code")
	}
	db.SetCode(source, original)
	record(source, 9300)
	db.AddAddressToAccessList(target)
	record(target, 9300)
	evm.flushPending8298()
	if !bytes.Equal(db.GetCode(target), adopted) {
		t.Fatal("self-source did not cancel pending replacement")
	}
	// Old delegates without an own-code adoption path remain blocked after loss
	// of the ECDSA key. A module cannot become a protocol migration bypass.
	delegate := types.Address{19: 0x43}
	db.SetCode(delegate, []byte{0})
	db.SetCode(target, types.AddressToDelegation(delegate))
	c := NewContract(target, target, nil, 100000)
	c.CodeHash = types.Hash{31: 7}
	c.Code = append([]byte{0x73}, source[:]...)
	c.Code = append(c.Code, byte(SETCODEFROM))
	if _, err := evm.Run(c, nil); !errors.Is(err, ErrWriteProtection) || !types.HasDelegationPrefix(db.GetCode(target)) {
		t.Fatal("lost-key module bypass allowed", err)
	}
}
