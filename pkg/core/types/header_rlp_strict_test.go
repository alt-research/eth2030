package types

import (
	"testing"

	"github.com/eth2030/eth2030/rlp"
)

// encodeHeaderFields RLP-encodes a header list from raw field byte slices.
func encodeHeaderFields(t *testing.T, fields ...[]byte) []byte {
	t.Helper()
	var payload []byte
	for _, f := range fields {
		enc, err := rlp.EncodeToBytes(f)
		if err != nil {
			t.Fatal(err)
		}
		payload = append(payload, enc...)
	}
	return rlp.WrapList(payload)
}

func validHeaderFields() [][]byte {
	return [][]byte{
		make([]byte, HashLength),    // parentHash
		make([]byte, HashLength),    // uncleHash
		make([]byte, AddressLength), // coinbase
		make([]byte, HashLength),    // root
		make([]byte, HashLength),    // txHash
		make([]byte, HashLength),    // receiptHash
		make([]byte, BloomLength),   // bloom
		{},                          // difficulty
		{},                          // number
		{},                          // gasLimit
		{},                          // gasUsed
		{},                          // time
		{},                          // extra
		make([]byte, HashLength),    // mixDigest
		make([]byte, NonceLength),   // nonce
	}
}

// TestDecodeHeaderRLPRejectsOverlongFields reproduces the slice-bounds panic:
// fixed-width header fields longer than their type must error, not panic.
func TestDecodeHeaderRLPRejectsOverlongFields(t *testing.T) {
	cases := []struct {
		name  string
		index int
		size  int
	}{
		{"parentHash 33 bytes", 0, HashLength + 1},
		{"coinbase 21 bytes", 2, AddressLength + 1},
		{"bloom 257 bytes", 6, BloomLength + 1},
		{"nonce 9 bytes", 14, NonceLength + 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Fatalf("DecodeHeaderRLP panicked: %v", p)
				}
			}()
			fields := validHeaderFields()
			fields[tc.index] = make([]byte, tc.size)
			data := encodeHeaderFields(t, fields...)
			if _, err := DecodeHeaderRLP(data); err == nil {
				t.Fatal("accepted overlong fixed-width field")
			}
		})
	}
}

// TestDecodeHeaderRLPRejectsShortFields verifies short fixed-width fields are
// rejected instead of being silently zero-left-padded.
func TestDecodeHeaderRLPRejectsShortFields(t *testing.T) {
	fields := validHeaderFields()
	fields[0] = make([]byte, HashLength-1)
	data := encodeHeaderFields(t, fields...)
	if _, err := DecodeHeaderRLP(data); err == nil {
		t.Fatal("accepted short parentHash")
	}
}

// TestDecodeHeaderRLPRejectsTrailingBytes verifies garbage after the header
// list is rejected.
func TestDecodeHeaderRLPRejectsTrailingBytes(t *testing.T) {
	data := encodeHeaderFields(t, validHeaderFields()...)
	data = append(data, 0x01, 0x02, 0x03)
	if _, err := DecodeHeaderRLP(data); err == nil {
		t.Fatal("accepted trailing bytes after header list")
	}
}

// TestDecodeHeaderRLPValidRoundTrip ensures a well-formed header still decodes.
func TestDecodeHeaderRLPValidRoundTrip(t *testing.T) {
	data := encodeHeaderFields(t, validHeaderFields()...)
	h, err := DecodeHeaderRLP(data)
	if err != nil {
		t.Fatalf("valid header rejected: %v", err)
	}
	if h == nil {
		t.Fatal("nil header")
	}
}
