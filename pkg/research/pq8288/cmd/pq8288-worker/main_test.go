package main

import (
	"errors"
	"testing"
)

func TestLocalNativeFailuresNeverBecomeProofRejection(t *testing.T) {
	for _, message := range []string{"native lean-pq operation panicked: failure", "leanpq: native operation failed with status 2", "guest build failed", "unknown SDK failure"} {
		if verificationRejected(errors.New(message)) {
			t.Fatal("local failure became INVALID", message)
		}
	}
	for _, message := range []string{"leanVM exact-claim verification: leanpq: malformed aggregate: the bytes are not a leanVM aggregate proof", "leanVM exact-claim verification: leanpq: the aggregate does not prove the given claims"} {
		if !verificationRejected(errors.New(message)) {
			t.Fatal("completed crypto rejection lost", message)
		}
	}
}

func TestXMSSNativeStatusRetainsCompletedRejectionAndLocalFailure(t *testing.T) {
	for status, want := range map[int32]string{0: "valid", 1: "invalid", 2: "unavailable", -1: "unavailable", 3: "unavailable"} {
		if got := xmssNativeStatus(status); got != want {
			t.Fatalf("native status %d: %s, want %s", status, got, want)
		}
	}
}
