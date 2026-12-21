package rpctypes

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFilterCriteriaStandardAlternativesAndWildcards(t *testing.T) {
	a := "0x" + strings.Repeat("ab", 20)
	h := "0x" + strings.Repeat("cd", 32)
	for _, raw := range []string{`{"address":"` + a + `","topics":["` + h + `",null,["` + h + `",null]]}`, `{"address":["` + a + `"],"topics":[["` + h + `"],[],null]}`} {
		var c FilterCriteria
		if err := json.Unmarshal([]byte(raw), &c); err != nil {
			t.Fatal(err)
		}
		if len(c.Addresses) != 1 || c.Addresses[0] != a || len(c.Topics) != 3 || len(c.Topics[0]) != 1 || c.Topics[0][0] != h || len(c.Topics[1]) != 0 || len(c.Topics[2]) != 0 {
			t.Fatalf("lost topic/address semantics: %+v", c)
		}
	}
	for _, raw := range []string{`null`, `[]`, `{"address":"0x1"}`, `{"topics":["0x1"]}`, `{"topics":[null,null,null,null,null]}`, `{"blockHash":"` + h + `","fromBlock":"latest"}`, `{"blockHash":"` + h + `","toBlock":"0x0"}`, `{"blockHash":"not-hex"}`} {
		var c FilterCriteria
		if err := json.Unmarshal([]byte(raw), &c); err == nil {
			t.Fatalf("accepted invalid filter %s", raw)
		}
	}
}
