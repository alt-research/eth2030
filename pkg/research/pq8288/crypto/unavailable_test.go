//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package leanvm

import (
	"errors"
	"testing"
)

func TestUnavailableIsNeverValidity(t *testing.T) {
	if _, err := New(2); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	var b *Backend
	if err := b.Verify([]byte{1}, []Claim{{Key: [32]byte{1}}}); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := b.SignFixture([32]byte{}, [32]byte{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := b.Prove(nil, nil, nil); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := b.Merge(nil); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}
