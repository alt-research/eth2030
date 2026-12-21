"""Isolated public test keys. These are never validator accounts."""
import ctypes as c
import hashlib
import os
import platform
import runpy
import subprocess
import tempfile
import zipfile
from pathlib import Path


def wallet(key):
    # Copy the 38 byte length prefix and public key. Store TXPARAM(8) right
    # after it. Only APPROVE if HASCLAIM(0x81a3, 0, 70) succeeds.
    code = bytearray.fromhex("602660005f396008b060265260465f6181a3b46000575f5ffd")
    code[20] = len(code)
    code.extend(bytes.fromhex("5b60035f5faa"))
    code[3] = len(code)
    return "0x" + (code + bytes([36,32]) + key).hex()


def workload_seeds(fresh):
    # One private salt per isolated workload. Never persist it or pass it
    # to the network. Historical replay uses the original public fixture.
    salt = os.urandom(32) if fresh else b""
    return [hashlib.sha256(b"public8288-test-only" + salt + bytes([i])).digest()
            for i in range(16)]


def native_library(system, machine):
    if system == "Darwin" and machine in ("arm64", "x86_64"):
        return "runtimes/osx/native/liblean_pq_native.dylib"
    if system == "Linux" and machine in ("x86_64", "aarch64"):
        arch = "x64" if machine == "x86_64" else "arm64"
        return f"runtimes/linux-{arch}/native/liblean_pq_native.so"
    raise ValueError("unsupported devnet signer platform")


def signed(base, count, *, fresh=False):
    api = runpy.run_path("research/public8288/qualify.py")
    package = base / "n.nupkg"
    api["checked"](package, api["PIN"]["nuget_sha256"])
    with tempfile.TemporaryDirectory() as work, zipfile.ZipFile(package) as archive:
        lib = c.CDLL(archive.extract(native_library(platform.system(), platform.machine()), work))
        read = api["read"]
        keys = []
        try:
            for seed in workload_seeds(fresh):
                handle = c.c_void_p()
                if lib.lpq_sphincs_secret_key_from_seed(seed, c.c_size_t(32), c.byref(handle)):
                    raise ValueError("devnet key")
                keys.append((read(lib, lib.lpq_sphincs_secret_key_public_key, handle), handle))
            keys.sort(key=lambda item:item[0])
            public = b"".join(k for k, _ in keys)
            yield wallet(keys[0][0]), public
            with subprocess.Popen([base/"workload", "signed", str(count)],
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE) as p:
                try:
                    p.stdin.write(public)
                    for _ in range(count):
                        p.stdin.flush()
                        h = p.stdout.read(32)
                        if len(h) != 32:
                            raise ValueError("short signing hash")
                        for _, key in keys:
                            sig = read(lib, lib.lpq_sphincs_secret_key_sign, key, h+bytes(4), c.c_size_t(36))
                            if len(sig) != 5646:
                                raise ValueError("signature length")
                            p.stdin.write(sig)
                        p.stdin.flush()
                        tx, raw = p.stdout.readline().decode().split()
                        yield tx, raw, h.hex()
                    if p.wait():
                        raise RuntimeError("workload failed")
                finally:
                    if p.poll() is None:
                        p.kill()
        finally:
            for _, key in keys:
                lib.lpq_sphincs_secret_key_destroy(key)
