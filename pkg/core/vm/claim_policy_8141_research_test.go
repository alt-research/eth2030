package vm

import (
	"bytes"
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func TestResearchHasClaim8141GasStackAndSelectors(t *testing.T) {
	var key, msg, verifier [32]byte
	key[31] = 1
	msg[31] = 2
	verifier[31] = 3
	lookup := func(v, k, m [32]byte) bool { return v == verifier && k == key && m == msg }
	// Three PUSH1(9), HASCLAIM(3), STOP(0): exact twelve-gas boundary.
	code := []byte{0x60, 2, 0x60, 1, 0x60, 3, 0xb4, 0}
	if _, left, err := EvaluateClaimPolicy8141(code, nil, 12, types.Hash{}, 0, lookup); err != nil || left != 0 {
		t.Fatal(left, err)
	}
	if _, _, err := EvaluateClaimPolicy8141(code, nil, 11, types.Hash{}, 0, lookup); err == nil {
		t.Fatal("HASCLAIM incorrectly charged two gas")
	}
	for _, code := range [][]byte{{0xb4}, {0x5f, 0xb4}, {0x5f, 0x5f, 0xb4}} {
		if _, _, err := EvaluateClaimPolicy8141(code, nil, 100, types.Hash{}, 0, lookup); err == nil {
			t.Fatal("missing operand accepted")
		}
	}
	for _, sel := range []byte{8, 12, 11} {
		code := []byte{0x60, sel, 0xb0, 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3}
		out, _, err := EvaluateClaimPolicy8141(code, nil, 100, types.Hash(msg), 7, lookup)
		if sel == 11 {
			if err == nil {
				t.Fatal("undefined0x0B accepted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		want := msg[:]
		if sel == 12 {
			want = new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))
		}
		if !bytes.Equal(out, want) {
			t.Fatal("wrong TXPARAM value")
		}
	}
	// The harness has no state/call/proof-byte access and cannot replace execution.
	for _, op := range []byte{0x54, 0x55, 0xb1, 0xb2, 0xf1, 0xfa} {
		if _, _, err := EvaluateClaimPolicy8141([]byte{op}, nil, 100, types.Hash{}, 0, lookup); err == nil {
			t.Fatal("unsupported policy operation")
		}
	}
}
