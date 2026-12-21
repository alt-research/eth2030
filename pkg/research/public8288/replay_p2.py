"""Replay P2 against the pinned P1 Metal service with public fixture material."""
import json
import os
import runpy
import subprocess
import sys
import tempfile
from contextlib import ExitStack
from pathlib import Path

root = Path(__file__).resolve().parent
package, service = (Path(arg).resolve() for arg in sys.argv[1:])
pin = json.loads((root / "profile.json").read_text())
if subprocess.check_output(["git", "-C", service, "rev-parse", "HEAD"], text=True).strip() != pin["service"]:
    raise ValueError("wrong service checkout")
subprocess.run(["git", "-C", service, "diff", "--quiet", "HEAD", "--", "services", "gpu/protocols"], check=True)
sys.path.insert(0, str(service / "services/profiles"))
start = runpy.run_path(str(service / "services/profiles/test.py"))["start"]
with ExitStack() as stack:
    work = Path(stack.enter_context(tempfile.TemporaryDirectory(dir="/tmp")))
    sock, _, _ = start(stack, work, "metal")
    env = dict(os.environ, P1_PACKAGE=str(package), P1_SOCKET=str(sock))
    subprocess.run(["go", "test", "-race", "-tags", "public8288_native", "-count=1", "-v", "-run", "TestP2Native", ".", "../../node"],
                   env=env, cwd=root, check=True)
