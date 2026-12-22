"""One-shot RC3 leanSPHINCS helper. Read only a private pipe, never argv seeds."""
import ctypes as c
import hashlib
import io
import os
import platform
import sys
import tempfile
import zipfile
from pathlib import Path

SIZE = c.c_size_t
PTR = c.c_void_p


class Buffer(c.Structure):
    _fields_ = [("data", PTR), ("length", SIZE)]


def read(fn, width, *args):
    out = Buffer()
    if fn(*args, c.byref(out)):
        raise RuntimeError("native signer rejected request")
    try:
        if not out.data or out.length != width:
            raise RuntimeError("native output width")
        return c.string_at(out.data, out.length)
    finally:
        lib.lpq_buffer_free(PTR(out.data), SIZE(out.length))


def run():
    data = sys.stdin.buffer.read()
    signing = sys.argv[2] == "sign"
    width = 64 if signing else 32
    if not data or len(data) % width or len(data) > width * 16:
        raise ValueError("invalid signer input")
    result = bytearray()
    for i in range(0, len(data), width):
        key = PTR()
        if lib.lpq_sphincs_secret_key_from_seed(data[i:i+32], SIZE(32), c.byref(key)):
            raise RuntimeError("native key derivation failed")
        try:
            result.extend(read(lib.lpq_sphincs_secret_key_public_key, 36, key))
            if signing:
                message = data[i+32:i+64] + bytes(4)
                result.extend(read(lib.lpq_sphincs_secret_key_sign, 5646, key, message, SIZE(36)))
        finally:
            lib.lpq_sphincs_secret_key_destroy(key)
    sys.stdout.buffer.write(result)


package = Path(sys.argv[1]).read_bytes()
if hashlib.sha256(package).hexdigest() != "6d209d304bdfab95077ae9b1c426df9b25fea86bb1f37159f6491e391b8cd943":
    raise ValueError("unexpected Ethereum.LeanPq package")
target = {
    ("Linux", "x86_64"): "linux-x64/native/liblean_pq_native.so",
    ("Linux", "aarch64"): "linux-arm64/native/liblean_pq_native.so",
    ("Darwin", "arm64"): "osx/native/liblean_pq_native.dylib",
    ("Darwin", "x86_64"): "osx/native/liblean_pq_native.dylib",
}[platform.system(), platform.machine()]
os.umask(0o077)
with tempfile.TemporaryDirectory() as tmp, zipfile.ZipFile(io.BytesIO(package)) as z:
    lib = c.CDLL(z.extract("runtimes/" + target, tmp))
    run()
