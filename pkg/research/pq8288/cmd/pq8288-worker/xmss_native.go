//go:build leanvm && cgo && ((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package main

/*
#include <stdint.h>
#include <stddef.h>
// Public bindings/native/include/lean_pq_native.h at 17cb5cc6. The pinned
// leanvm.org/go dependency links this implementation. Keep its typed status;
// its convenience Go XmssVerify API erases the panic/invalid distinction.
extern int32_t lpq_xmss_verify(const uint8_t *, size_t, const uint8_t *, size_t, const uint8_t *, size_t);
*/
import "C"
import "unsafe"

func verifyXMSSNative(key, message [32]byte, signature []byte) string {
	if len(signature) != 2404 {
		return "invalid"
	}
	status := C.lpq_xmss_verify((*C.uint8_t)(unsafe.Pointer(&key[0])), 32, (*C.uint8_t)(unsafe.Pointer(&message[0])), 32, (*C.uint8_t)(unsafe.Pointer(&signature[0])), C.size_t(len(signature)))
	return xmssNativeStatus(int32(status))
}
