package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestPQBundleJSONStrict(t *testing.T) {
	r := bundle{Cases: []observation{{Raw: "0x"}}, DurationsNS: map[string]int64{"work": 1}}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeBundle(data); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string][]byte{
		"duplicate-root":   append([]byte(`{"Scope":"ignored",`), data[1:]...),
		"case-alias":       bytes.Replace(data, []byte(`"Scope"`), []byte(`"scope"`), 1),
		"unknown":          append([]byte(`{"Extra":1,`), data[1:]...),
		"missing":          bytes.Replace(data, []byte(`"Schema":0,`), nil, 1),
		"duplicate-row":    bytes.Replace(data, []byte(`"Raw":"0x"`), []byte(`"Raw":"first","Raw":"0x"`), 1),
		"duplicate-timing": bytes.Replace(data, []byte(`"work":1`), []byte(`"work":0,"work":1`), 1),
		"surrogate-key":    bytes.Replace(data, []byte(`"work":1`), []byte(`"\ud800":1,"\udc00":2`), 1),
		"surrogate-value":  bytes.Replace(data, []byte(`"GOOS":""`), []byte(`"GOOS":"\ud800"`), 1),
		"null-timing":      bytes.Replace(data, []byte(`"work":1`), []byte(`"work":null`), 1),
		"trailing":         append(bytes.Clone(data), []byte(` {}`)...),
		"utf8":             bytes.Replace(data, []byte(`"Scope":""`), []byte{'"', 'S', 'c', 'o', 'p', 'e', '"', ':', '"', 0xff, '"'}, 1),
		"empty-cases":      bytes.Replace(data, []byte(`"Cases":[`), []byte(`"Cases":null,"Ignored":[`), 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeBundle(raw); err == nil {
				t.Fatal("ambiguous or incomplete evidence admitted")
			}
		})
	}
}

func TestPQBundleJSONUnicodeScalars(t *testing.T) {
	r := bundle{Cases: []observation{{Raw: "0x"}}, DurationsNS: map[string]int64{"work": 1}}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{`"\ud834\udd1e"`, `"𝄞"`, `"\ufffd"`, `"\\ud800"`, `"quoted\"\\ud800"`} {
		raw := bytes.Replace(data, []byte(`"work"`), []byte(value), 1)
		if _, err := decodeBundle(raw); err != nil {
			t.Errorf("valid scalar name %s rejected: %v", value, err)
		}
	}
	for _, value := range []string{`"\ud800"`, `"\udc00"`, `"\ud800\u0041"`, `"\ud800\\udc00"`, `"\ud800\ud800"`, `"\udc00\ud800"`, `"\ud800\u"`} {
		raw := bytes.Replace(data, []byte(`"work"`), []byte(value), 1)
		if _, err := decodeBundle(raw); err == nil {
			t.Errorf("unpaired surrogate name %s admitted", value)
		}
	}
}

func TestBundleCaseArrayAllocationBound(t *testing.T) {
	raw := append([]byte{'['}, bytes.Repeat([]byte("{},"), 10000)...)
	raw[len(raw)-1] = ']'
	var err error
	allocs := testing.AllocsPerRun(3, func() { _, err = caseRows(raw) })
	if err == nil || allocs > 1024 {
		t.Fatalf("unbounded JSON case array: allocations=%v err=%v", allocs, err)
	}
}
