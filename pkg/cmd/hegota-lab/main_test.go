package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/eth2030/eth2030/research/hegota/proof12714"
)

func TestMalformedRequestsCannotClaimCompletion(t *testing.T) {
	inputs := []string{`{}`, `null`, `{"schema_version":1,"case_id":"case","profile":"legacy","transaction":"0x06c0"}`, `{"unknown":true}`, `{} {}`, `{"schema_version":1,"case_id":"../case","profile":"` + proof12714.Profile + `"}`, `{"schema_version":1,"case_id":"case","profile":"` + proof12714.Profile + `","transaction":"0x06c0"}`}
	for _, input := range inputs {
		var out bytes.Buffer
		if e := run(strings.NewReader(input), &out); e == nil {
			t.Fatal("invalid request accepted")
		}
		var r result
		if e := json.Unmarshal(out.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		if r.Outcome != "rejected" || r.Error == "" || r.TransactionValidity != "not_evaluated" || r.PublicActivation {
			t.Fatal("false qualification")
		}
	}
	if e := run(strings.NewReader(strings.Repeat(" ", maxInputBytes+1)), new(bytes.Buffer)); e == nil {
		t.Fatal("oversized request accepted")
	}
}

func TestOutputFailureIsAnError(t *testing.T) {
	if e := run(strings.NewReader(`{}`), failingWriter{}); e == nil {
		t.Fatal("output error lost")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, bytes.ErrTooLarge }

func TestPortableCasesAndScope(t *testing.T) {
	for _, name := range []string{"lean-kat", "lean-invalid", "unknown-verifier", "inspection-only"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile("../../../specs/hegota/experiments/m0-m1/cases/" + name + ".json")
			if e != nil {
				t.Fatal(e)
			}
			var out bytes.Buffer
			e = run(bytes.NewReader(raw), &out)
			want := name == "lean-kat" || name == "inspection-only"
			if (e == nil) != want {
				t.Fatal("wrong case outcome", e)
			}
			var r result
			if e = json.Unmarshal(out.Bytes(), &r); e != nil {
				t.Fatal(e)
			}
			if r.TransactionValidity != "not_evaluated" || r.AccountAuthorization != "not_evaluated" || r.PublicActivation || r.Scope != "offline-proof-primitives" {
				t.Fatal("overclaim")
			}
			if name == "lean-kat" && (r.BuiltinVerification != "passed" || len(r.Proofs) != 1) {
				t.Fatal("missing actual KAT verification")
			}
		})
	}
}

func TestAmbiguousJSONRejected(t *testing.T) {
	for _, s := range []string{`{"profile":"x","profile":"y"}`, `{"verifiers":{"p256":"x","p256":"y"}}`, strings.Repeat("[", 34) + "0" + strings.Repeat("]", 34)} {
		if uniqueJSON([]byte(s)) == nil {
			t.Fatal("ambiguous or excessively nested JSON accepted")
		}
	}
}

func TestRequestSchemaRequiredFields(t *testing.T) {
	raw, e := os.ReadFile("../../../specs/hegota/experiments/m0-m1/cases/inspection-only.json")
	if e != nil {
		t.Fatal(e)
	}
	for _, field := range []string{"schema_version", "case_id", "profile", "transaction", "verify_builtins", "verifiers"} {
		for _, null := range []bool{false, true} {
			var m map[string]any
			_ = json.Unmarshal(raw, &m)
			if null {
				m[field] = nil
			} else {
				delete(m, field)
			}
			input, _ := json.Marshal(m)
			if _, e := evaluate(input); e == nil {
				t.Fatalf("missing/null %s accepted", field)
			}
		}
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	m["verify_builtins"] = nil
	input, _ := json.Marshal(m)
	if _, e := evaluate(input); e == nil {
		t.Fatal("null verification choice became inspection")
	}
	m["verify_builtins"] = false
	m["verifiers"].(map[string]any)["p256"] = "malformed"
	input, _ = json.Marshal(m)
	if _, e := evaluate(input); e == nil {
		t.Fatal("malformed address violates portable schema")
	}
}
