package public8288

import (
	"errors"
	"testing"
)

func TestColdLeafBounds(t *testing.T) {
	c := &Client{cfg: Config{Backend: "cuda"}}
	claims, raw := make([]byte, 256*claimSize), make([]byte, 256*recordSize)
	for _, tc := range []struct {
		out, raw []byte
		children []Artifact
	}{
		{claims, raw[:len(raw)-1], nil}, {claims[1:], raw, nil}, {claims, raw, []Artifact{{}}}, {claims, append(raw, 0), nil},
	} {
		if _, _, err := c.ProveCold(t.Context(), tc.out, tc.raw, tc.children); !errors.Is(err, ErrBounds) {
			t.Fatal("unexpected leaf", err)
		}
	}
}
