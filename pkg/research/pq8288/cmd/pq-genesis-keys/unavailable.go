//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

import "errors"

func generate(options) error {
	return errors.New("fresh PQ key generation requires the real native leanVM backend")
}
