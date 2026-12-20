"""Fresh independent P0 users. Persist only the public signed corpus."""
import ctypes as c
import os
import platform
import runpy
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

from signed import native_library


def generate(base, count, target):
    if not 16 <= count <= 16384 or count & (count-1):
        raise ValueError("expected 16..16384 users, power of two")
    api = runpy.run_path("research/public8288/qualify.py")
    package = base / "n.nupkg"
    api["checked"](package, api["PIN"]["nuget_sha256"])
    with tempfile.TemporaryDirectory() as work, zipfile.ZipFile(package) as archive:
        lib = c.CDLL(archive.extract(native_library(platform.system(), platform.machine()), work))
        read = api["read"]
        handles = []
        try:
            for _ in range(count):
                handle = c.c_void_p()
                if lib.lpq_sphincs_secret_key_from_seed(os.urandom(32), c.c_size_t(32), c.byref(handle)):
                    raise ValueError("user key")
                handles.append(handle)
            users = sorted(((read(lib, lib.lpq_sphincs_secret_key_public_key, k), k)
                            for k in handles), key=lambda x: x[0])
            keys = b"".join(k for k, _ in users)
            hashes = subprocess.check_output([base/"workload", "users"], input=keys)
            if len(hashes) != count*32:
                raise ValueError("short signing hashes")
            signatures = bytearray()
            for i, (_, handle) in enumerate(users):
                message = hashes[i*32:i*32+32]+bytes(4)
                sig = read(lib, lib.lpq_sphincs_secret_key_sign, handle, message, c.c_size_t(36))
                if len(sig) != 5646:
                    raise ValueError("signature length")
                signatures.extend(sig)
            with target.open("xb") as f:
                f.write(keys)
                f.write(signatures)
        finally:
            for k in handles:
                lib.lpq_sphincs_secret_key_destroy(k)


if __name__ == "__main__":
    generate(Path(sys.argv[1]).resolve(), int(sys.argv[2]), Path(sys.argv[3]))
