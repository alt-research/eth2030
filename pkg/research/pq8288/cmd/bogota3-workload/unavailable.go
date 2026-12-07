//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import "errors"

func generate(string, uint64) error {
	return errors.New("Bogota PQ workload requires real native signatures; build with -tags leanvm and cgo")
}
