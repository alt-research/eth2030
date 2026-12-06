// pq8288-worker serves one bounded public-input job, then releases the native
// allocator by exiting. Parent cancellation kills the process and waits for it.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	worker "github.com/eth2030/eth2030/core/pq8288"
	leanvm "github.com/eth2030/eth2030/pqlab/crypto"
	"io"
	"os"
)

// The pinned Rust SDK distinguishes MalformedAggregate/AggregateRejected from
// build_guest, panic and local backend failures. Its Go errors preserve only
// text; whitelist those exact pinned rejection messages, and fail unavailable
// for every other error. Unknown future SDK failures never become INVALID.
func verificationRejected(err error) bool {
	if errors.Is(err, leanvm.ErrProofSize) || errors.Is(err, leanvm.ErrStatement) {
		return true
	}
	switch err.Error() {
	case "leanVM exact-claim verification: leanpq: malformed aggregate: the bytes are not a leanVM aggregate proof",
		"leanVM exact-claim verification: leanpq: the aggregate does not prove the given claims":
		return true
	default:
		return false
	}
}

func execute(request worker.Request) worker.Response {
	response := worker.Response{Version: worker.ProtocolVersion, LeanVMRevision: worker.LeanVMRevision, Status: "unavailable"}
	backend, err := leanvm.New(2)
	if err != nil {
		return response
	}
	claims := func(input []worker.Claim) []leanvm.Claim {
		out := make([]leanvm.Claim, len(input))
		for i, c := range input {
			out[i] = leanvm.Claim{Key: c.Key, Message: c.Message}
		}
		return out
	}
	switch request.Action {
	case "ready":
		response.Status = "ready"
	case "verify_xmss":
		if len(request.Signatures) != 1 {
			return response
		}
		signature := request.Signatures[0]
		response.Status = verifyXMSSNative(signature.Claim.Key, signature.Claim.Message, signature.Signature)
	case "verify":
		if err := backend.Verify(request.Proof, claims(request.Claims)); err != nil {
			if !verificationRejected(err) {
				return response
			}
			response.Status = "invalid"
			return response
		}
		response.Status = "valid"
	case "prove":
		children := make([]leanvm.Artifact, len(request.Children))
		for i, c := range request.Children {
			children[i] = leanvm.Artifact{Proof: c.Proof, Claims: claims(c.Claims)}
		}
		signatures := make([]leanvm.SignedMessage, len(request.Signatures))
		for i, s := range request.Signatures {
			signatures[i] = leanvm.SignedMessage{Claim: leanvm.Claim{Key: s.Claim.Key, Message: s.Claim.Message}, Signature: s.Signature}
		}
		var keep []leanvm.Claim
		if request.Keep != nil {
			keep = claims(request.Keep)
		}
		artifact, err := backend.Prove(children, signatures, keep)
		if err != nil {
			return response
		}
		response.Status = "proved"
		response.Proof = artifact.Proof
		for _, c := range artifact.Claims {
			response.Claims = append(response.Claims, worker.Claim{Key: c.Key, Message: c.Message})
		}
	}
	return response
}
func run(input io.Reader, output io.Writer) error {
	request, err := worker.ReadRequest(input)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(execute(request))
}
func main() {
	if len(os.Args) != 2 || os.Args[1] != "--serve-one" {
		fmt.Fprintln(os.Stderr, "usage: pq8288-worker --serve-one")
		os.Exit(2)
	}
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "worker request rejected:", err)
		os.Exit(1)
	}
}

// The pinned C ABI returns 1 for public-input parse/verification failure and 2
// for a caught local panic. Preserve that status rather than erasing it to text.
func xmssNativeStatus(status int32) string {
	switch status {
	case 0:
		return "valid"
	case 1:
		return "invalid"
	default:
		return "unavailable"
	}
}
