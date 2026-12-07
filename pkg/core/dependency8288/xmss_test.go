package dependency8288

import (
	"errors"
	"testing"
)

func TestXMSS22ShapeAndLeafRangeBeforeNativeDispatch(t *testing.T) {
	// Nil receiver is intentional: malformed input must fail before any job,
	// including cases whose older SDK shape would otherwise look plausible.
	var runner *Runner
	for _, width := range []int{0, 1555, 1557, 2404} {
		if err := runner.VerifyXMSS(t.Context(), [32]byte{}, [32]byte{}, make([]byte, width)); !errors.Is(err, ErrRejected) {
			t.Fatal(width, err)
		}
	}
	if err := runner.VerifyXMSSAt(t.Context(), [32]byte{}, [32]byte{}, make([]byte, XMSSSignatureBytes), 1<<32); !errors.Is(err, ErrRejected) {
		t.Fatal("out-of-range leaf reached SDK", err)
	}
}
