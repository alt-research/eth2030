"""Start one calibrated loopback Revision 3 coordinator on the four-T4 lab host."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import sys

from gpu_compare import SIZES
import t4_matrix as matrix
import t4_policy as policy


def launch_args(service, root, inventory, device, mixed, workers, routes, identity, port):
    cl = mixed and device == 3
    profile = "9" if cl else "6"
    if {r["profile"] for r in json.loads(routes.read_bytes())["routes"]} != {profile}:
        raise ValueError(f"expected only profile {profile} routes on device {device}")
    count = 1 if cl else workers
    if count not in (1, 2) or device not in range(4) or not 0 <= port <= 65535:
        raise ValueError("invalid coordinator placement")
    # The pinned coordinator requires a base LPW1 profile even on the Silver
    # host. Only protocol 9 is routable there, exactly one XPW3 worker.
    cmd = [service, "--root", root, "--identity", identity, "--routes", routes,
           "--listen", f"127.0.0.1:{port}", "--backend", "cuda", "--profiles", "6",
           "--workers-per-profile", str(count), "--gpu-slots", str(count),
           "--max-sessions", "8", "--peer-jobs", "8", "--peer-rate", "4096",
           "--peer-burst", "16384", "--upload-credits", "16"]
    if cl:
        cmd.extend(["--silver-worker-sha256", "9="+inventory["silver/cuda"]])
    return cmd, count, cl


def lock(path, mode):
    fd = os.open(path, os.O_CREAT | os.O_RDWR, 0o600)
    fcntl.flock(fd, mode | fcntl.LOCK_NB)
    os.set_inheritable(fd, True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("home", type=Path)
    p.add_argument("results", type=Path)
    p.add_argument("--device", required=True, type=int, choices=range(4))
    p.add_argument("--layout", required=True, choices=("mixed", "el"))
    p.add_argument("--sizes", type=int, nargs="+", choices=SIZES, default=SIZES)
    p.add_argument("--identity", type=Path, required=True)
    p.add_argument("--routes", type=Path, required=True)
    p.add_argument("--port", type=int, required=True)
    a = p.parse_args()
    home = a.home.resolve()
    lock(home/".t4-matrix.lock", fcntl.LOCK_SH)
    lock(home/f".t4-{a.device}.lock", fcntl.LOCK_EX)
    service, worker = home/"service", home/"worker"
    matrix.snapshot(service, matrix.SERVICE)
    matrix.snapshot(worker, matrix.WORKER)
    sys.path.insert(0, str(worker/"services/profiles"))
    import client
    root = worker/"target/protocols-v6-policy"
    binary = service/"services/target/release"
    inventory = matrix.validate_builds(root, client.PINS)
    for name in ("leanvm-sidecar", "leanvm-profiles"):
        inventory[name] = matrix.fingerprint(binary/name)
    mixed = a.layout == "mixed"
    if mixed:
        for backend in ("cpu", "cuda"):
            inventory["silver/"+backend] = matrix.fingerprint(root/"xmss/9"/backend/"xmss-worker")
    identity = dict(service=matrix.SERVICE, worker=matrix.WORKER, devices=matrix.host(), inventory=inventory)
    lanes, _ = policy.choose(a.results, a.layout, a.sizes, identity, policy.reference())
    cmd, count, cl = launch_args(binary/"leanvm-profiles", root, inventory, a.device, mixed, lanes,
                                 a.routes.resolve(), a.identity.resolve(), a.port)
    with matrix.bind(a.device, count, "auto", cl):
        print(f"device={a.device} role={'silver' if cl else 'el'} workers={count}", flush=True)
        os.execv(cmd[0], cmd)


if __name__ == "__main__":
    main()
