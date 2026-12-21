package dependency8288

import "testing"

func TestRoundRejectsLostAuthorityDuplicateAndPartialActiveViews(t *testing.T) {
	v, _ := journalFixture(t)
	a, err := v.Select(v.IDs()[:1])
	if err != nil {
		t.Fatal(err)
	}
	b, err := v.Select(v.IDs()[1:])
	if err != nil {
		t.Fatal(err)
	}
	if !SameActive(v, []*VerifiedWrapper{b, a}) || SameActive(v, []*VerifiedWrapper{a}) || SameActive(v, []*VerifiedWrapper{a, a}) {
		t.Fatal("active-set comparison accepted missing or duplicate transaction")
	}
	if empty, err := BuildRound(t.Context(), nil, nil, extensions(), v); err != nil || empty != nil {
		t.Fatal("empty pool fabricated a recursive statement", err)
	}
	for _, invalid := range [][]*VerifiedWrapper{{a, a}, {a, new(VerifiedWrapper)}, {nil}} {
		if _, err := BuildRound(t.Context(), new(faultBackend), invalid, extensions(), v); err == nil {
			t.Fatal("invalid active views reached a published round")
		}
	}
}
