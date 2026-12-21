package state

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestFramePrefixCopyIsolation(t *testing.T) {
	s := &SnapStateDB{memory: NewMemoryStateDB(), base: NewStateSnapshot()}
	a, b := types.Address{1}, types.Address{2}
	k, v := types.Hash{3}, types.Hash{4}
	s.AddBalance(a, big.NewInt(77))
	s.SetNonce(a, 5)
	s.SetCode(a, []byte{1, 2})
	s.SetState(a, k, v)
	s.SetTransientState(a, k, v)
	s.AddRefund(37)
	s.AddAddressToAccessList(a)
	s.SetNonce(b, 42)
	c := s.FramePrefixCopy().(*SnapStateDB)
	if len(c.memory.stateObjects) != 0 {
		t.Fatal("eager account copy")
	}
	if c.GetBalance(a).Int64() != 77 || c.GetNonce(a) != 5 || c.GetState(a, k) != v || !bytes.Equal(c.GetCode(a), []byte{1, 2}) || c.GetTransientState(a, k) != v || !c.AddressInAccessList(a) || c.GetRefund() != 37 {
		t.Fatal("wrong candidate prefix")
	}
	if len(c.memory.stateObjects) != 1 {
		t.Fatal("copied unrelated account")
	}
	c.SetNonce(a, 8)
	c.SetCode(a, []byte{9})
	c.SetState(a, k, types.Hash{})
	c.SubBalance(a, big.NewInt(10))
	c.ClearTransientStorage()
	c.ClearAccessList()
	child := c.Dup()
	if child.GetNonce(a) != 8 || child.GetNonce(b) != 42 {
		t.Fatal("nested prefix missed candidate state")
	}
	child.SetNonce(b, 10)
	if s.GetBalance(a).Int64() != 77 || s.GetNonce(a) != 5 || s.GetNonce(b) != 42 || s.GetState(a, k) != v || !bytes.Equal(s.GetCode(a), []byte{1, 2}) || s.GetTransientState(a, k) != v || !s.AddressInAccessList(a) {
		t.Fatal("simulation leaked into parent")
	}
}

func BenchmarkFramePrefixState(b *testing.B) {
	s := &SnapStateDB{memory: NewMemoryStateDB(), base: NewStateSnapshot()}
	for i := range 1024 {
		a := types.Address{18: byte(i >> 8), 19: byte(i)}
		s.SetNonce(a, 1)
		s.SetCode(a, []byte{1, 2, 3})
		s.AddBalance(a, big.NewInt(100))
	}
	for _, tc := range []struct {
		name string
		copy func() StateDB
	}{{"eager", s.Dup}, {"prefix", s.FramePrefixCopy}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				copy := tc.copy()
				copy.SetNonce(types.Address{}, 2)
				if copy.GetNonce(types.Address{19: 1}) != 1 {
					b.Fatal("missing neighbor")
				}
			}
		})
	}
}
