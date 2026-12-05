//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import "errors"

func generate(options) error { return errors.New("PQ devnet genesis requires real native signatures") }
