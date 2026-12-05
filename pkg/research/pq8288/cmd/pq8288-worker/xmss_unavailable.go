//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

func verifyXMSSNative(key, message [32]byte, signature []byte) string { return "unavailable" }
