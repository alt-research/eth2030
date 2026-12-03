package block

import (
	"testing"

	"github.com/eth2030/eth2030/core/types"
)

func TestMerged7805BuilderFiltersObligationsNotPool(t *testing.T) {
	frame := types.NewTransaction(&types.FrameTx8141{})
	raw, err := frame.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	if decoded, err := types.DecodeBlockTransaction(raw); err != nil || decoded.Type() != types.FrameTxType {
		t.Fatal("fixture is not a decoded Frame", err)
	}
	q := newInclusionQueue([][]byte{raw}, nil, nil)
	if _, ok := q.next(); ok {
		t.Fatal("Frame from IL became a build obligation")
	}
	q = newInclusionQueue([][]byte{raw}, []*types.Transaction{frame}, nil)
	c, ok := q.next()
	if !ok || c.inclusion || c.tx != frame {
		t.Fatal("base FOCIL exclusion disabled normal pool execution")
	}
}
