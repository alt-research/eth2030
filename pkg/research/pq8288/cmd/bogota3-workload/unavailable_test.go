//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import "testing"

func TestBogota3WorkloadFailsWithoutNativeSigner(t *testing.T) {
	if err := generate(t.TempDir()+"/bootstrap", 7); err == nil {
		t.Fatal("generated fake PQ signatures")
	}
}
