package mpt

import "testing"

// TestDecodeLengthOverflow reproduces the signed-length wraparound in the
// trie node decoder: a long-form length prefix with the high bit set must
// return errDecodeInvalid, never panic or loop.
func TestDecodeLengthOverflow(t *testing.T) {
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("decoder panicked on overflowing length: %v", p)
		}
	}()
	// Long list header declaring 0xffffffffffffffff bytes of payload.
	input := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	if _, err := decodeRLPList(input); err == nil {
		t.Fatal("decodeRLPList accepted overflowing list length")
	}
	// Long string element with a wrapping length inside a list payload.
	payload := append([]byte{0xc9}, input...)
	if _, _, err := decodeOneElement(input); err == nil {
		t.Fatal("decodeOneElement accepted overflowing string length")
	}
	if _, err := decodeRLPList(payload); err == nil {
		t.Fatal("decodeRLPList accepted element with overflowing length")
	}
}
