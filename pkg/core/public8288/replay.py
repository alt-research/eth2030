"""Launch clean P0 Metal coordinators and a real Unix/mTLS relay for the Go adapter."""

import argparse
import ctypes as c
import hashlib
import json
import os
import runpy
import subprocess
import sys
import tempfile
import time
import zipfile
from contextlib import ExitStack
from pathlib import Path


def supplemental(package, directory):
    """Extend the two public P0 keys with a third public fixture key."""
    harness = runpy.run_path(str(root / "../../research/public8288/qualify.py"))
    harness["checked"](package, pin["nuget_sha256"])
    read = harness["read"]
    with zipfile.ZipFile(package) as archive:
        lib = c.CDLL(archive.extract("runtimes/osx/native/liblean_pq_native.dylib", directory))
    key = c.c_void_p()
    if lib.lpq_sphincs_secret_key_from_seed(bytes(range(2, 34)), c.c_size_t(32), c.byref(key)):
        raise ValueError("test key")
    try:
        pk = read(lib, lib.lpq_sphincs_secret_key_public_key, key)
        with (directory / "extra").open("wb") as f:
            for i in range(257):
                msg = hashlib.sha256(b"public8288-P1" + i.to_bytes(4, "big")).digest() + bytes(4)
                f.write(pk + msg + read(lib, lib.lpq_sphincs_secret_key_sign, key, msg, c.c_size_t(36)))
    finally:
        lib.lpq_sphincs_secret_key_destroy(key)


root = Path(__file__).resolve().parent
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("package", type=Path)
parser.add_argument("service", type=Path)
parser.add_argument("--s3", action="store_true")
args = parser.parse_args()
pin = json.loads((root / "../../research/public8288/profile.json").read_text())
service = args.service.resolve()
head = subprocess.check_output(["git", "-C", service, "rev-parse", "HEAD"], text=True).strip()
revision = (root / "s3-service.txt").read_text().strip() if args.s3 else pin["service"]
if head != revision:
    raise ValueError("wrong service checkout")
subprocess.run(
    ["git", "-C", service, "diff", "--quiet", "HEAD", "--", "services", "gpu/protocols"], check=True
)
sys.path.insert(0, str(service / "services/profiles"))
start = runpy.run_path(str(service / "services/profiles/test.py"))["start"]
with tempfile.TemporaryDirectory(dir="/tmp") as temp:
    exe = Path(temp) / "adapter.test"
    subprocess.run(
        ["go", "test", "-mod=readonly", "-race", "-c", "-o", exe, "-tags", "public8288_native", "."],
        cwd=root,
        check=True,
    )

    def launch(stack):
        work = Path(stack.enter_context(tempfile.TemporaryDirectory(dir="/tmp")))
        sock, _, _ = start(stack, work, "metal")
        return sock

    cases = ("PipelineMetal", "LiveMetal", "Restart") if args.s3 else ("MultiLeaf", "Metal", "Recovery", "NativeFaults", "Restart")
    for case in cases:
        if case in ("MultiLeaf", "PipelineMetal"):
            supplemental(args.package, Path(temp))
        with ExitStack() as stack:
            initial = stack.enter_context(ExitStack())
            link = Path(temp) / case
            link.symlink_to(launch(initial))
            env = dict(os.environ, P1_PACKAGE=str(args.package.resolve()), P1_SOCKET=str(link),
                       P1_RESTART_SESSION="pip3" if args.s3 else "")
            cmd = [exe, "-test.v", "-test.timeout=150s", "-test.run", f"^Test{case}$"]
            with subprocess.Popen(cmd, env=env, cwd=root) as test:
                try:
                    if case == "Restart":
                        while not link.with_suffix(".restart").exists():
                            if test.poll() is not None:
                                raise RuntimeError("client exited before PRE3")
                            time.sleep(0.02)
                        initial.close()
                        link.unlink()
                        link.symlink_to(launch(stack))
                        link.with_suffix(".ready").touch()
                    if test.wait(timeout=160) != 0:
                        raise RuntimeError(f"{case} failed")
                finally:
                    if test.poll() is None:
                        test.kill()
