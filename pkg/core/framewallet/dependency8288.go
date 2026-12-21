package framewallet

import "github.com/eth2030/eth2030/core/types"

// DependencyRuntime8288 is an immutable reference wallet for the explicit
// EIP8288 mode5 genesis profile. Slots0/1 contain complete PK.seed||PK.root
// authorities. It authenticates the containing transaction by finding a raw
// (0x10, zero-message, stored-key) declaration. The protocol separately requires
// a genuine proof of the resulting canonical transaction signature hash.
//
// This does not call HASCLAIM: mode5 declarations are not mode3 claims. The old
// Runtime and its historical contract bytes remain unchanged. Key rotation uses
// the same authenticated SENDER self-call commands as the original wallet.
func DependencyRuntime8288() []byte {
	b := new(assembly)
	b.mode(types.ModeVerify)
	b.jump("verify", true)
	b.self()
	b.emit(0x36, 0x60, 64, 0x14)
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
	// Scratch memory: index@0, data length@32, triple offset@64,
	// stored authorities@96/128, raw triple@256..352.
	b.emit(0x5f, 0x54, 0x60, 96, 0x52)
	b.emit(0x60, 1, 0x54, 0x60, 128, 0x52)
	b.emit(0x5f, 0x5f, 0x52)
	b.label("next-frame")
	b.emit(0x60, 9, 0xb0, 0x5f, 0x51, 0x10) // index < frame count
	b.jump("frame", true)
	b.emit(0x5f, 0x5f, 0xfd)
	b.label("frame")
	b.emit(0x60, 2, 0x5f, 0x51, 0xb3, 0x60, 5, 0x14)
	b.jump("dependency", true)
	b.jump("advance-frame", false)
	b.label("dependency")
	b.emit(0x60, 4, 0x5f, 0x51, 0xb3, 0x60, 32, 0x52)
	b.emit(0x5f, 0x60, 64, 0x52)
	b.label("next-triple")
	b.emit(0x60, 32, 0x51, 0x60, 64, 0x51, 0x10) // offset < data length
	b.jump("triple", true)
	b.jump("advance-frame", false)
	b.label("triple")
	// FRAMEDATACOPY(memory=256, dataOffset, length=96, frameIndex).
	b.emit(0x5f, 0x51, 0x60, 96, 0x60, 64, 0x51, 0x61, 1, 0, 0xb2)
	b.emit(0x61, 1, 0, 0x51, 0x60, 0x10, 0x14)
	b.emit(0x61, 1, 32, 0x51, 0x15, 0x16) // scheme AND raw message == 0
	b.jump("key", true)
	b.jump("advance-triple", false)
	b.label("key")
	b.emit(0x61, 1, 64, 0x51, 0x80, 0x15, 0x15)
	b.emit(0x81, 0x60, 96, 0x51, 0x14)
	b.emit(0x82, 0x60, 128, 0x51, 0x14, 0x17, 0x16) // nonzero AND (primary OR recovery)
	b.emit(0x90, 0x50)                              // discard raw key, retain condition
	b.jump("authorized", true)
	b.label("advance-triple")
	b.emit(0x60, 64, 0x51, 0x60, 96, 0x01, 0x60, 64, 0x52)
	b.jump("next-triple", false)
	b.label("advance-frame")
	b.emit(0x5f, 0x51, 0x60, 1, 0x01, 0x5f, 0x52)
	b.jump("next-frame", false)
	b.label("authorized")
	b.approve()
	return b.bytes()
}
