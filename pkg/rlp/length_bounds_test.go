package rlp

import "testing"

func TestStreamLengthAdditionCannotOverflow(t *testing.T) {
	for _, prefix := range []byte{0xbf, 0xff} {
		t.Run(string([]byte{prefix}), func(t *testing.T) {
			input := []byte{prefix, 0x7f, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
			defer func() {
				if p := recover(); p != nil {
					t.Fatalf("declared length overflow panicked: %v", p)
				}
			}()
			s := NewStreamFromBytes(input)
			if prefix == 0xff {
				if _, err := s.List(); err == nil {
					t.Fatal("accepted overflowing list length")
				}
			} else {
				if _, err := s.Bytes(); err == nil {
					t.Fatal("accepted overflowing string length")
				}
			}
		})
	}
}

// TestRawItemLengthOverflow reproduces the signed-length wraparound: an
// 8-byte length prefix with the high bit set must error, never panic, loop,
// or slice out of bounds.
func TestRawItemLengthOverflow(t *testing.T) {
	for _, prefix := range []byte{0xbf, 0xff} {
		t.Run(string([]byte{prefix}), func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Fatalf("RawItem panicked on overflowing length: %v", p)
				}
			}()
			// Declared length 0xffffffffffffffff: int conversion wraps negative.
			input := []byte{prefix, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
			s := NewStreamFromBytes(input)
			if _, err := s.RawItem(); err == nil {
				t.Fatal("accepted overflowing length prefix")
			}
			// Declared length exactly -(1+lenOfLen) after wrap: the old code
			// made no forward progress and looped forever.
			input = []byte{prefix, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf8}
			s = NewStreamFromBytes(input)
			if _, err := s.RawItem(); err == nil {
				t.Fatal("accepted wrapping length prefix")
			}
		})
	}
}

// TestRawItemNonCanonical verifies RawItem enforces the same canonical length
// rules as the typed decoders.
func TestRawItemNonCanonical(t *testing.T) {
	// Long-form string header for a 1-byte payload.
	s := NewStreamFromBytes([]byte{0xb8, 0x01, 0x41})
	if _, err := s.RawItem(); err == nil {
		t.Fatal("accepted non-canonical long string header")
	}
	// Long-form list header for a 1-byte payload.
	s = NewStreamFromBytes([]byte{0xf8, 0x01, 0x41})
	if _, err := s.RawItem(); err == nil {
		t.Fatal("accepted non-canonical long list header")
	}
	// Length-of-length with a leading zero byte.
	s = NewStreamFromBytes([]byte{0xb9, 0x00, 0x40})
	if _, err := s.RawItem(); err == nil {
		t.Fatal("accepted leading-zero length-of-length")
	}
}
