// hegota-lab evaluates pinned offline experiments, never node fork activation.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/research/hegota/proof12714"
)

const maxInputBytes = 2 * 1024 * 1024 // Offline harness limit, not consensus.

type request struct {
	SchemaVersion  int    `json:"schema_version"`
	CaseID         string `json:"case_id"`
	Profile        string `json:"profile"`
	Transaction    string `json:"transaction"`
	VerifyBuiltins bool   `json:"verify_builtins"`
	Verifiers      struct {
		Secp256k1   string `json:"secp256k1"`
		P256        string `json:"p256"`
		LeanSPHINCS string `json:"leansphincs"`
	} `json:"verifiers"`
}

type result struct {
	SchemaVersion        int                      `json:"schema_version"`
	CaseID               string                   `json:"case_id"`
	Profile              string                   `json:"profile"`
	SourceRevision       string                   `json:"source_revision"`
	Scope                string                   `json:"scope"`
	RequestSHA256        string                   `json:"request_sha256"`
	TransactionHash      string                   `json:"transaction_hash"`
	SigningHash          string                   `json:"signing_hash"`
	Budget               types.FrameGasBudget     `json:"budget"`
	BuiltinVerification  string                   `json:"builtin_verification"`
	Proofs               []proof12714.ProofResult `json:"proofs"`
	TransactionValidity  string                   `json:"transaction_validity"`
	AccountAuthorization string                   `json:"account_authorization"`
	PublicActivation     bool                     `json:"public_activation"`
	Outcome              string                   `json:"outcome"`
	Error                string                   `json:"error,omitempty"`
}

var caseID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,95}$`)

func evaluate(raw []byte) (result, error) {
	out := result{SchemaVersion: 1, SourceRevision: proof12714.Revision, Scope: "offline-proof-primitives", TransactionValidity: "not_evaluated", AccountAuthorization: "not_evaluated", BuiltinVerification: "not_requested", Outcome: "rejected", Proofs: []proof12714.ProofResult{}}
	digest := sha256.Sum256(raw)
	out.RequestSHA256 = hex.EncodeToString(digest[:])
	if err := uniqueJSON(raw); err != nil {
		return out, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return out, err
	}
	if len(fields) != 6 {
		return out, errors.New("request requires exactly six named fields")
	}
	for _, key := range []string{"schema_version", "case_id", "profile", "transaction", "verify_builtins", "verifiers"} {
		value, ok := fields[key]
		if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return out, errors.New("missing or null request field: " + key)
		}
	}
	var addresses map[string]json.RawMessage
	if err := json.Unmarshal(fields["verifiers"], &addresses); err != nil {
		return out, err
	}
	if len(addresses) != 3 {
		return out, errors.New("verifiers requires three named addresses")
	}
	for _, key := range []string{"secp256k1", "p256", "leansphincs"} {
		if _, ok := addresses[key]; !ok {
			return out, errors.New("missing verifier address: " + key)
		}
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	var in request
	if err := decoder.Decode(&in); err != nil {
		return out, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return out, errors.New("request has trailing JSON")
	}
	out.CaseID, out.Profile = in.CaseID, in.Profile
	if in.SchemaVersion != 1 || !caseID.MatchString(in.CaseID) || in.Profile != proof12714.Profile {
		return out, errors.New("explicit supported profile, schema 1 and case ID required")
	}
	if !strings.HasPrefix(in.Transaction, "0x") {
		return out, errors.New("transaction requires 0x hex prefix")
	}
	wire, err := hex.DecodeString(in.Transaction[2:])
	if err != nil {
		return out, err
	}
	tx, err := proof12714.Decode(wire)
	if err != nil {
		return out, err
	}
	if err = tx.Validate(); err != nil {
		return out, err
	}
	h, _ := tx.Hash()
	out.TransactionHash = "0x" + hex.EncodeToString(h[:])
	h, _ = tx.SigningHash()
	out.SigningHash = "0x" + hex.EncodeToString(h[:])
	out.Budget, _ = tx.GasBudget()
	if in.VerifyBuiltins {
		out.BuiltinVerification = "failed"
	}
	parse := func(value string) (types.Address, error) {
		if len(value) != 42 || !strings.HasPrefix(value, "0x") {
			return types.Address{}, errors.New("all three verifier addresses must be explicit 20-byte hex")
		}
		b, e := hex.DecodeString(value[2:])
		return types.BytesToAddress(b), e
	}
	var v proof12714.Verifiers
	if v.Secp256k1, err = parse(in.Verifiers.Secp256k1); err != nil {
		return out, err
	}
	if v.P256, err = parse(in.Verifiers.P256); err != nil {
		return out, err
	}
	if v.LeanSPHINCS, err = parse(in.Verifiers.LeanSPHINCS); err != nil {
		return out, err
	}
	if in.VerifyBuiltins {
		proofs, e := proof12714.VerifyBuiltins(tx, v)
		if e != nil {
			return out, e
		}
		out.Proofs = proofs
		if len(out.Proofs) == 0 {
			return out, errors.New("builtin verification requires at least one proof")
		}
		out.BuiltinVerification = "passed"
	}
	out.Outcome = "completed"
	return out, nil
}

// Reject duplicate object keys and excessive nesting before typed decoding.
// A portable request has one interpretation for the runner and evidence reader.
func uniqueJSON(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 32 {
			return errors.New("JSON nesting exceeds local harness limit")
		}
		token, e := d.Token()
		if e != nil {
			return e
		}
		switch token {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				k, e := d.Token()
				if e != nil {
					return e
				}
				key, ok := k.(string)
				if !ok || seen[key] {
					return errors.New("duplicate or invalid JSON key")
				}
				seen[key] = true
				if e = walk(depth + 1); e != nil {
					return e
				}
			}
			_, e = d.Token()
			return e
		case json.Delim('['):
			for d.More() {
				if e = walk(depth + 1); e != nil {
					return e
				}
			}
			_, e = d.Token()
			return e
		case json.Delim('}'), json.Delim(']'):
			return errors.New("unmatched JSON delimiter")
		}
		return nil
	}
	return walk(0)
}

func run(in io.Reader, out io.Writer) error {
	raw, err := io.ReadAll(io.LimitReader(in, maxInputBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxInputBytes {
		return errors.New("offline request exceeds 2 MiB local limit")
	}
	record, err := evaluate(raw)
	if err != nil {
		record.Error = err.Error()
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if e := encoder.Encode(record); e != nil {
		return e
	}
	return err
}

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: hegota-lab < case.json > result.json\nOffline pinned PROOF primitives only; no transaction execution or node activation.")
	}
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
