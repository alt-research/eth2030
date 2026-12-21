// Package fixtures provides the pinned public v6 known-answer pair for
// the experimental verifier startup check. No witnesses are embedded.
package fixtures

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
)

//go:embed v6.proof
var proof string

//go:embed vectors.json
var vectors string

func V6() (claims, aggregate []byte, err error) {
	var v struct{ Claims string }
	if err = json.Unmarshal([]byte(vectors), &v); err != nil {
		return nil, nil, err
	}
	claims, err = hex.DecodeString(v.Claims)
	aggregate = []byte(proof)
	digest := sha256.Sum256(aggregate)
	if err != nil || len(claims) != 16*72 || hex.EncodeToString(digest[:]) != "464a3442876c062cc38c704772969d11bebaea56b49199ed5e8d12f9da32133a" {
		return nil, nil, errors.New("invalid v6 readiness vector")
	}
	return claims, aggregate, nil
}
