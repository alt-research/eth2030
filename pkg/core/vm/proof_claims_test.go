package vm

import (
	"github.com/eth2030/eth2030/bal"
	proof "github.com/eth2030/eth2030/core/proof12714"
	"github.com/eth2030/eth2030/core/state"
	"github.com/eth2030/eth2030/core/types"
	"math/big"
	"testing"
)

func TestProofClaimsMembershipFullWordsStackGasAndVisibility(t *testing.T) {
	verifier := types.ProofClaimsVerifierAddresses()[2]
	key, msg := types.Hash{0: 0x99}, types.Hash{31: 7}
	for _, name := range []string{"match", "zero-message", "upper-verifier", "wrong-key", "wrong-verifier"} {
		t.Run(name, func(t *testing.T) {
			evm := NewEVMWithState(BlockContext{}, TxContext{}, Config{}, state.NewMemoryStateDB())
			evm.SetForkRules(ForkRules{IsProof12714: true, IsProofClaims: true, IsAmsterdam: true})
			p := &types.FrameProof12714{Frames: []types.Frame8141{{Mode: 4, Data: append(key[:], msg[:]...)}, {Mode: 1, Flags: 3}}}
			evm.SetFrameTransaction(types.NewFrameTransactionClaims(p).Inner().(*types.FrameTx8141), nil)
			evm.frame8141.Index = 1
			evm.frame8141.claims[claimKey8141(verifier, key, msg)] = struct{}{}
			var vword [32]byte
			copy(vword[12:], verifier[:])
			k, m := key, msg
			switch name {
			case "zero-message":
				m = types.Hash{}
			case "upper-verifier":
				vword[0] = 1
			case "wrong-key":
				k[31] ^= 1
			case "wrong-verifier":
				vword[31] ^= 1
			}
			code := append([]byte{0x7f}, m[:]...)
			code = append(code, 0x7f)
			code = append(code, k[:]...)
			code = append(code, 0x7f)
			code = append(code, vword[:]...)
			code = append(code, 0xb4, 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3)
			c := NewContract(types.Address{}, types.Address{}, new(big.Int), 1000)
			c.SetCallCode(nil, types.Hash{}, code)
			out, err := evm.Run(c, nil)
			if err != nil || len(out) != 32 || (out[31] == 1) != (name == "match") {
				t.Fatal("membership/stack/full-word mismatch", out, err)
			}
			if evm.jumpTable[0xb4].constantGas != 3 {
				t.Fatal("HASCLAIM gas")
			}
			if _, err := evm.proofFrameData8141(p, 0); err == nil {
				t.Fatal("proof bytes visible")
			}
			evm.frame8141.Left = 12345
			gasStack := NewStack()
			gasStack.Push(big.NewInt(11))
			if _, err := opTxParam8141(nil, evm, c, nil, gasStack); err != nil || gasStack.Pop().Uint64() != 12345 {
				t.Fatal("latest state gas selector 0x0b", err)
			}
			stack := NewStack()
			stack.Push(big.NewInt(12))
			if _, err := opTxParam8141(nil, evm, c, nil, stack); err == nil {
				t.Fatal("removed TXPARAM selector 0x0c accepted")
			}
		})
	}
}

func TestProofClaimsCallsContinueAndDelegationResolvesEmpty(t *testing.T) {
	for _, op := range []OpCode{CALL, CALLCODE, DELEGATECALL, STATICCALL} {
		for _, delegated := range []bool{false, true} {
			t.Run(op.String()+map[bool]string{false: "/direct", true: "/delegated"}[delegated], func(t *testing.T) {
				run := func(protocol bool) (uint64, byte) {
					t.Helper()
					db := state.NewMemoryStateDB()
					rules := ForkRules{IsProof12714: true, IsProofClaims: true, IsPrague: true, IsAmsterdam: true, IsCancun: true, IsShanghai: true}
					evm := NewEVMWithState(BlockContext{}, TxContext{}, Config{}, db)
					evm.SetForkRules(rules)
					evm.SetJumpTable(SelectJumpTable(rules))
					a := types.ProofClaimsVerifierAddresses()
					pre, err := evm.ConfigureProof12714(SelectPrecompiles(rules), proof.Verifiers{Secp256k1: a[0], P256: a[1], LeanSPHINCS: a[2]})
					if err != nil {
						t.Fatal(err)
					}
					evm.SetPrecompiles(pre)
					parent, target := types.HexToAddress("0x9444"), types.HexToAddress("0x9445")
					db.AddBalance(parent, big.NewInt(1000))
					if protocol && !delegated {
						target = a[0]
					}
					db.AddBalance(target, big.NewInt(7))
					db.SetCode(target, []byte{0})
					if protocol {
						if delegated {
							db.SetCode(target, types.AddressToDelegation(a[0]))
							db.SetCode(a[0], []byte{0xfe})
						} else {
							db.SetCode(target, types.AddressToDelegation(types.HexToAddress("0xdead")))
						}
					}
					code := []byte{0x5f, 0x5f, 0x5f, 0x5f}
					value := op == CALL || op == CALLCODE
					if value {
						code = append(code, 0x60, 3)
					}
					code = append(code, 0x73)
					code = append(code, target[:]...)
					code = append(code, 0x61, 0x13, 0x88, byte(op), 0x5f, 0x52, 0x60, 32, 0x5f, 0xf3)
					c := NewContract(parent, parent, new(big.Int), 100000)
					c.Code = code
					tracker := bal.NewTracker()
					evm.SetBALTracker(tracker, 0)
					out, err := evm.Run(c, nil)
					if err != nil || len(out) != 32 {
						t.Fatal("caller did not continue", err, out)
					}
					if protocol {
						found := false
						for _, entry := range tracker.Build(1).Entries {
							if entry.Address == a[0] {
								found = true
							}
						}
						if !found {
							t.Fatal("paid protocol access missing from BAL")
						}
						if !delegated && (db.GetBalance(parent).Cmp(big.NewInt(1000)) != 0 || db.GetBalance(target).Cmp(big.NewInt(7)) != 0) {
							t.Fatal("failed child transferred value")
						}
					}
					return c.Gas, out[31]
				}
				controlGas, controlResult := run(false)
				left, result := run(true)
				if controlResult != 1 {
					t.Fatal("empty-code control failed")
				}
				if delegated {
					if result != 1 || controlGas-left != AmsterdamColdAccount {
						t.Fatal("delegation did not resolve empty with cold access charge", result, controlGas, left)
					}
				} else {
					forwarded := uint64(5000)
					if op == CALL || op == CALLCODE {
						forwarded += CallStipend
					}
					if result != 0 || controlGas-left != forwarded {
						t.Fatal("direct child did not consume exactly forwarded gas and return zero", result, controlGas, left, forwarded)
					}
				}
			})
		}
	}
}

func TestProofClaimsClaimOnlyCallsAndStatefulPurePrecompile(t *testing.T) {
	db := state.NewMemoryStateDB()
	evm := NewEVMWithState(BlockContext{}, TxContext{}, Config{}, db)
	rules := ForkRules{IsProof12714: true, IsProofClaims: true, IsEIP8151: true, IsPrague: true, IsAmsterdam: true, IsCancun: true, IsShanghai: true}
	evm.SetForkRules(rules)
	evm.SetJumpTable(SelectJumpTable(rules))
	a := types.ProofClaimsVerifierAddresses()
	v := proof.Verifiers{Secp256k1: a[0], P256: a[1], LeanSPHINCS: a[2]}
	pre, err := evm.ConfigureProof12714(SelectPrecompiles(rules), v)
	if err != nil {
		t.Fatal(err)
	}
	evm.SetPrecompiles(pre)
	evm.depth = evm.Config.MaxCallDepth + 1
	if _, left, err := evm.StaticCall(types.Address{}, v.Secp256k1, nil, 10000); err == nil || left != 10000 {
		t.Fatal("reserved target bypassed depth precondition", left, err)
	}
	evm.depth = 0
	for _, call := range []func() ([]byte, uint64, error){func() ([]byte, uint64, error) {
		return evm.Call(types.Address{}, v.Secp256k1, nil, 10000, big.NewInt(1))
	}, func() ([]byte, uint64, error) {
		return evm.CallCode(types.Address{}, v.Secp256k1, nil, 10000, big.NewInt(1))
	}} {
		if _, left, err := call(); err == nil || left != 10000 {
			t.Fatal("reserved target bypassed insufficient-balance precondition", left, err)
		}
	}
	for _, addr := range []types.Address{v.Secp256k1, v.P256, v.LeanSPHINCS} {
		if _, ok := evm.precompile(addr); ok {
			t.Fatal("claim-only address leaked into precompile map")
		}
		for _, call := range []func() ([]byte, uint64, error){func() ([]byte, uint64, error) { return evm.Call(types.Address{}, addr, nil, 10000, new(big.Int)) }, func() ([]byte, uint64, error) { return evm.CallCode(types.Address{}, addr, nil, 10000, new(big.Int)) }, func() ([]byte, uint64, error) { return evm.DelegateCall(types.Address{}, addr, nil, 10000) }, func() ([]byte, uint64, error) { return evm.StaticCall(types.Address{}, addr, nil, 10000) }} {
			if _, left, err := call(); err == nil || left != 0 {
				t.Fatal("ordinary call to protocol verifier succeeded/refunded", left, err)
			}
		}
	}
	for _, target := range []byte{1, 4} {
		a := types.HexToAddress("0x9999")
		// A discarded STATICCALL result still must exceptionally halt if target reads state.
		db.SetCode(a, []byte{0x5f, 0x5f, 0x5f, 0x5f, 0x60, target, 0x61, 0x20, 0x00, 0xfa, 0x50, 0})
		p := &types.FrameProof12714{Frames: []types.Frame8141{{Mode: 4, Target: &a, Data: append([]byte{1}, make([]byte, 63)...), Limits: types.FrameGasLimits{Execution: 20000}}}}
		evm.SetFrameTransaction(types.NewFrameTransactionClaims(p).Inner().(*types.FrameTx8141), nil)
		if _, err := evm.RunFrame8141(0); (err == nil) != (target == 4) {
			t.Fatalf("pure precompile %x: %v", target, err)
		}
	}
}
