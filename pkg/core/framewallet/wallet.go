// Package framewallet supplies an experimental reference wallet for the pinned
// EIP-8141 PROOF/HASCLAIM profile. It does not install a public fork or contract.
package framewallet

import (
	"errors"
	"github.com/eth2030/eth2030/core/types"
)

const Revision = types.ProofClaimsRevision

// Primary and Recovery are leanSPHINCS public-key commitments in slots 0 and 1.
// Either key has full authority. A zero recovery key disables recovery. There
// is no administrator, ECDSA guardian, module, delegatecall or upgrade path.
const PrimarySlot, RecoverySlot = 0, 1

// RotatePrimary and RotateRecovery encode self-call commands. They must be
// included in the signed transaction's SENDER body, never sent as VERIFY data.
func RotatePrimary(key types.Hash) ([]byte, error) {
	if key == (types.Hash{}) {
		return nil, errors.New("primary key cannot be zero")
	}
	return command(1, key), nil
}
func RotateRecovery(key types.Hash) []byte { return command(2, key) }
func command(op byte, key types.Hash) []byte {
	data := make([]byte, 64)
	data[31] = op
	copy(data[32:], key[:])
	return data
}

// Runtime verifies a trusted stored key against the canonical signature hash,
// then approves only the scope allowed by the current frame. The execution
// branch accepts only authenticated self-calls to rotate those two keys.
func Runtime() []byte {
	b := new(assembly)
	b.mode(types.ModeVerify)
	b.jump("verify", true)
	b.self()
	b.emit(0x36, 0x60, 64, 0x14) // CALLDATASIZE == 64
	b.require()
	b.emit(0x5f, 0x35, 0x60, 1, 0x14)
	b.jump("primary", true)
	b.emit(0x5f, 0x35, 0x60, 2, 0x14)
	b.require()
	b.emit(0x60, 32, 0x35, 0x60, 1, 0x55, 0x00)
	b.label("primary")
	b.emit(0x60, 32, 0x35, 0x80, 0x15, 0x15)
	b.require()
	b.emit(0x5f, 0x55, 0x00)
	b.label("verify")
	b.claim(0)
	b.claim(1)
	b.emit(0x17) // primary OR recovery; the protocol rejects zero claim keys
	b.require()
	b.approve()
	return b.bytes()
}

// MigrationRuntime is a one-way bootstrap for an explicitly delegated EOA.
// It accepts its address's secp256k1 claim until it adopts the immutable PQ
// template. The signed self-call sets primary/recovery commitments atomically.
// After adoption, Runtime contains no ECDSA or SETCODEFROM authorization path.
func MigrationRuntime(template types.Address) ([]byte, error) {
	if template == (types.Address{}) {
		return nil, errors.New("migration template cannot be zero")
	}
	b := new(assembly)
	b.mode(types.ModeVerify)
	b.jump("verify", true)
	b.self()
	b.emit(0x36, 0x60, 64, 0x14)
	b.require()
	b.emit(0x5f, 0x35, 0x80, 0x15, 0x15)
	b.require()
	b.emit(0x5f, 0x55, 0x60, 32, 0x35, 0x60, 1, 0x55, 0x73)
	b.emit(template[:]...)
	b.emit(0xa7) // SETCODEFROM must actually record adoption
	b.require()
	b.emit(0x00)
	b.label("verify")
	b.emit(0x60, 8, 0xb0, 0x30, 0x73)
	a := types.ProofClaimsVerifierAddresses()[0]
	b.emit(a[:]...)
	b.emit(0xb4)
	b.require()
	b.approve()
	return b.bytes(), nil
}

// MigrationData binds both new authorities into the canonical signed body.
func MigrationData(primary, recovery types.Hash) ([]byte, error) {
	if primary == (types.Hash{}) {
		return nil, errors.New("primary key cannot be zero")
	}
	return append(append([]byte(nil), primary[:]...), recovery[:]...), nil
}

// SponsorRuntime is a non-canonical PQ paymaster with an immutable signing
// commitment. Generic public validation forbids reading the sponsor's storage,
// so a rotating account wallet cannot itself serve as a public pay frame.
// This fixture can only spend its balance on authorized transaction fees;
// changing its authority requires a new instance. Native pool quotas apply.
func SponsorRuntime(key types.Hash) ([]byte, error) {
	if key == (types.Hash{}) {
		return nil, errors.New("sponsor key cannot be zero")
	}
	b := new(assembly)
	b.mode(types.ModeVerify)
	b.require()
	b.emit(0x60, 8, 0xb0, 0x7f)
	b.emit(key[:]...)
	b.emit(0x73)
	a := types.ProofClaimsVerifierAddresses()[2]
	b.emit(a[:]...)
	b.emit(0xb4)
	b.require()
	b.emit(0x60, 1, 0x5f, 0x5f, 0xaa)
	return b.bytes(), nil
}

type fixup struct {
	offset int
	label  string
}
type assembly struct {
	code   []byte
	labels map[string]int
	fixups []fixup
}

func (b *assembly) emit(code ...byte) { b.code = append(b.code, code...) }
func (b *assembly) label(name string) {
	if b.labels == nil {
		b.labels = make(map[string]int)
	}
	b.labels[name] = len(b.code)
	b.emit(0x5b)
}
func (b *assembly) jump(name string, conditional bool) {
	b.emit(0x61, 0, 0)
	b.fixups = append(b.fixups, fixup{len(b.code) - 2, name})
	if conditional {
		b.emit(0x57)
	} else {
		b.emit(0x56)
	}
}
func (b *assembly) require() {
	// Fixed-size local branch over REVERT, independent of generated labels.
	dest := len(b.code) + 7
	b.emit(0x61, byte(dest>>8), byte(dest), 0x57, 0x5f, 0x5f, 0xfd, 0x5b)
}
func (b *assembly) mode(mode byte) {
	b.emit(0x60, 2, 0x60, 10, 0xb0, 0xb3, 0x60, mode, 0x14)
}
func (b *assembly) self() {
	b.mode(types.ModeSender)
	b.require()
	b.emit(0x33, 0x30, 0x14) // CALLER == ADDRESS
	b.require()
	b.emit(0x60, 2, 0xb0, 0x30, 0x14) // TXPARAM(SENDER) == ADDRESS
	b.require()
}
func (b *assembly) claim(slot byte) {
	b.emit(0x60, 8, 0xb0, 0x60, slot, 0x54, 0x73)
	a := types.ProofClaimsVerifierAddresses()[2]
	b.emit(a[:]...)
	b.emit(0xb4)
}
func (b *assembly) approve() {
	b.emit(0x60, 3, 0x60, 3, 0x60, 10, 0xb0, 0xb3, 0x16, 0x5f, 0x5f, 0xaa)
}
func (b *assembly) bytes() []byte {
	for _, f := range b.fixups {
		d := b.labels[f.label]
		b.code[f.offset], b.code[f.offset+1] = byte(d>>8), byte(d)
	}
	return b.code
}
