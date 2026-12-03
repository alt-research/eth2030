package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// object rejects duplicates, case aliases, unknown and missing fields. A nil
// field list permits arbitrary (but unique) timing names. Go's ordinary struct
// decoder alone accepts case aliases and silently overwrites duplicate keys.
func object(data []byte, fields []string) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, errors.New("expected JSON object")
	}
	allowed := make(map[string]bool, len(fields))
	for _, name := range fields {
		allowed[name] = true
	}
	values := make(map[string]json.RawMessage)
	for d.More() {
		if len(values) == 64 {
			return nil, errors.New("JSON object field budget")
		}
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok || (fields != nil && !allowed[key]) || values[key] != nil {
			return nil, fmt.Errorf("unknown or duplicate JSON field: %v", token)
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return nil, err
		}
		values[key] = value
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return nil, errors.New("trailing JSON value")
	}
	if fields != nil && len(values) != len(fields) {
		return nil, errors.New("missing JSON field")
	}
	return values, nil
}

func caseRows(data []byte) ([]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	token, err := d.Token()
	if err != nil || token != json.Delim('[') {
		return nil, errors.New("expected case array")
	}
	rows := make([]json.RawMessage, 0, 256)
	for d.More() {
		if len(rows) == 256 {
			return nil, errors.New("bundle case count")
		}
		var row json.RawMessage
		if err := d.Decode(&row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if err := d.Decode(new(any)); err != io.EOF || len(rows) == 0 {
		return nil, errors.New("empty or trailing case array")
	}
	return rows, nil
}

func decodeBundle(data []byte) (bundle, error) {
	var r bundle
	if !utf8.Valid(data) {
		return r, errors.New("bundle JSON must be UTF-8")
	}
	fields, err := object(data, []string{"Schema", "Scope", "ProofRevision", "AggregationRevision", "BackendRevision", "Bindings", "Protocol", "GOOS", "GOARCH", "ActivationBlocked", "Cases", "ProofSHA256", "PrunedSHA256", "DurationsNS"})
	if err != nil {
		return r, err
	}
	for _, value := range fields {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return r, errors.New("null bundle field")
		}
	}
	rows, err := caseRows(fields["Cases"])
	if err != nil {
		return r, err
	}
	for _, row := range rows {
		if _, err := object(row, []string{"Raw", "Stripped", "Key", "SigningHash", "Complete040ID"}); err != nil {
			return r, err
		}
	}
	timings, err := object(fields["DurationsNS"], nil)
	if err != nil {
		return r, err
	}
	for _, value := range timings {
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return r, errors.New("null timing value")
		}
	}
	err = json.Unmarshal(data, &r)
	return r, err
}
