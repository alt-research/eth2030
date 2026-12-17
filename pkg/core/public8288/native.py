"""Private framed worker for the v6 native ABI. No network or signing operations."""

import ctypes as c
import struct
import sys

lib = c.CDLL(sys.argv[1])
size = c.c_size_t
ptr = c.c_void_p


class Buffer(c.Structure):
    _fields_ = [("data", ptr), ("length", size)]


class Invalid(Exception):
    pass


def check(status):
    if status == 0:
        return
    if status == 1:
        error = Buffer()
        if lib.lpq_last_error(c.byref(error)) == 0:
            try:
                message = c.string_at(error.data, error.length)
            finally:
                lib.lpq_buffer_free(ptr(error.data), size(error.length))
            if message in (
                b"the aggregate does not prove the given claims",
                b"malformed aggregate: the bytes are not a leanVM aggregate proof",
                b"leanSPHINCS signature does not verify",
            ):
                raise Invalid
    raise RuntimeError("native verifier unavailable")


def run(op, claims, data):
    if op == b"C":
        for i in range(0, len(data), 5718):
            row = data[i : i + 5718]
            check(lib.lpq_sphincs_verify(row[:36], size(36), row[36:72], size(36), row[72:], size(5646)))
        return b""
    handle = ptr()
    statement = (None, size(0), claims, size(len(claims) // 72), c.byref(handle))
    try:
        if op == b"V":
            check(lib.lpq_aggregate_from_bytes(data, size(len(data)), *statement))
        elif op == b"P":
            check(
                lib.lpq_aggregate_create_only(
                    None, size(0), None, size(0), data, size(len(data) // 5718), *statement
                )
            )
        else:
            raise ValueError("unknown local operation")
        if not handle:
            raise RuntimeError("null aggregate")
        if op == b"V":
            return b""
        proof = Buffer()
        check(lib.lpq_aggregate_to_bytes(handle, c.byref(proof)))
        try:
            if not 0 < proof.length <= 1 << 20:
                raise ValueError("unexpected proof length")
            return c.string_at(proof.data, proof.length)
        finally:
            lib.lpq_buffer_free(ptr(proof.data), size(proof.length))
    finally:
        if handle:
            lib.lpq_aggregate_destroy(handle)


source, sink = sys.stdin.buffer, sys.stdout.buffer
while header := source.read(9):
    op, first, second = struct.unpack(">cII", header)
    claims, data = source.read(first), source.read(second)
    if len(claims) != first or len(data) != second:
        break
    try:
        reply = b"\x00" + run(op, claims, data)
    except Invalid:
        reply = b"\x01"
    sink.write(struct.pack(">I", len(reply)) + reply)
    sink.flush()
