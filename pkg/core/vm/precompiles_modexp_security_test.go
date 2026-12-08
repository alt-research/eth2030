package vm

import (
	"math"
	"math/big"
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func modexpInput(baseLen, expLen, modLen []byte) []byte {
	input := make([]byte, 96)
	copy(input[0:32], baseLen)
	copy(input[32:64], expLen)
	copy(input[64:96], modLen)
	return input
}

func u64Bytes(v uint64) []byte {
	b := make([]byte, 32)
	for i := 0; i < 8; i++ {
		b[31-i] = byte(v >> (8 * i))
	}
	return b
}

// TestBigModExpGasNoWraparound reproduces the 200-gas multi-GiB vector:
// baseLen=0, expLen=64, modLen=2GiB made words^2 * adjExpLen wrap mod 2^64
// to zero, clamping gas to 200 while Run allocated gigabytes.
func TestBigModExpGasNoWraparound(t *testing.T) {
	c := &bigModExp{}
	input := modexpInput(u64Bytes(0), u64Bytes(64), u64Bytes(0x80000000))
	gas := c.RequiredGas(input)
	if gas < 1_000_000_000 {
		t.Fatalf("gas = %d, expected enormous cost for 2GiB modulus", gas)
	}

	// A 256-bit length header must saturate, not truncate to zero.
	huge := make([]byte, 32)
	huge[0] = 0x01 // 2^248
	input = modexpInput(huge, u64Bytes(1), u64Bytes(32))
	if gas := c.RequiredGas(input); gas != math.MaxUint64 {
		t.Fatalf("gas = %d, want MaxUint64 saturation", gas)
	}

	// Ordinary inputs keep exact EIP-2565 pricing: base=mod=32 bytes, exp=1.
	input = modexpInput(u64Bytes(32), u64Bytes(32), u64Bytes(32))
	body := make([]byte, 96)
	body[32+31] = 0x02 // exponent value 2 -> adjusted exponent length 1
	input = append(input, body...)
	// words = ceil(32/8) = 4, complexity = 16, gas = max(200, 16*1/3) = 200.
	if gas := c.RequiredGas(input); gas != 200 {
		t.Fatalf("small input gas = %d, want 200", gas)
	}
}

// TestBigModExpRunRejectsOversizedLengths verifies Run refuses to allocate
// for operand lengths no realistic gas budget could pay for.
func TestBigModExpRunRejectsOversizedLengths(t *testing.T) {
	c := &bigModExp{}
	input := modexpInput(u64Bytes(0), u64Bytes(64), u64Bytes(0x80000000))
	if _, err := c.Run(input); err == nil {
		t.Fatal("Run accepted 2GiB modulus length")
	}
}

// TestMemoryExpansionHugeGasNoOOM reproduces the eth_call vector: uncapped
// gas plus an unchecked quadratic memory cost let a single call demand a
// ~1 TiB allocation. The expansion must now fail before any allocation.
func TestMemoryExpansionHugeGasNoOOM(t *testing.T) {
	evm := newTestEVM()
	// Effectively unlimited gas, as an uncapped eth_call would supply.
	contract := NewContract(types.Address{}, types.Address{}, big.NewInt(0), math.MaxUint64)
	code := []byte{byte(PUSH1), 0x00} // value
	// Offset 2^40: memory expansion cost words^2 wraps uint64 in the old code.
	code = append(code, byte(PUSH32))
	offset := make([]byte, 32)
	offset[26] = 0x01 // 2^48... use 2^40: byte 27
	offset[26] = 0x00
	offset[27] = 0x01 // 1 << 40
	code = append(code, offset...)
	code = append(code, byte(MSTORE), byte(STOP))
	contract.Code = code

	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("huge memory expansion panicked: %v", p)
		}
	}()
	if _, err := evm.Run(contract, nil); err == nil {
		t.Fatal("huge memory expansion succeeded with uncapped gas")
	}
}

// EIP198 defines the long exponent's iteration count as its extra bytes
// times8 plus the first word's highest-bit index. EIP2565 retains this count.
func TestAdjustedExpLenLongExponentBoundaries(t *testing.T) {
	head := make([]byte, 32)
	head[0] = 0x80
	for _, tc := range []struct {
		name   string
		length uint64
		head   []byte
		want   uint64
	}{
		{"short_word", 32, head, 255},
		{"one_extra_byte", 33, head, 263},
		{"zero_head_one_extra_byte", 33, nil, 8},
		{"zero_head_full_extra_word", 64, nil, 256},
		{"length_overflow", math.MaxUint64, nil, math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := adjustedExpLen(tc.length, 0, tc.head); got != tc.want {
				t.Fatalf("adjusted exponent = %d, want %d", got, tc.want)
			}
		})
	}
}
