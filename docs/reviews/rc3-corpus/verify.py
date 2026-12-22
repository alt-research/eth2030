"""Recheck the private corpus from the RC3 pkg directory without a GPU or signing keys."""

import argparse
import base64
import ctypes
import hashlib
import json
import os
import platform
import runpy
import subprocess
import sys
import tempfile
import zipfile
from collections import Counter, deque
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

GROUPS = 2048
WIDTH = 16
PACKAGE = "6d209d304bdfab95077ae9b1c426df9b25fea86bb1f37159f6491e391b8cd943"


def sha(path):
    digest = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def claims(keys, hashes, index):
    start = index * WIDTH
    return b"".join(keys[i*36:(i+1)*36] + hashes[i*32:(i+1)*32] + bytes(4)
                    for i in range(start, start + WIDTH))


def check(build, source, expected, count, iter_groups, verdict):
    if sha(source) != expected:
        raise ValueError("wrong corpus SHA-256")
    workload = build / "workload"
    keys = bytearray()
    lanes = Counter()
    # Let the tagged Go reader reconstruct every sender, transaction ID and RLP
    # wrapper from the complete sorted key list. The index is global across groups.
    with tempfile.TemporaryFile() as manifest:
        manifest.write(b'{"groups":[')
        for i, (public, ids, raw, _) in enumerate(
            iter_groups(source, count, extended=True, with_leaf=True, exact=True)
        ):
            keys.extend(public)
            if i:
                manifest.write(b",")
            manifest.write(json.dumps(dict(ids=ids, wrapper=base64.b64encode(raw).decode())).encode())
        if len(keys) != count * WIDTH * 36:
            raise ValueError("wrong public key count")
        manifest.write(b'],"keys":"' + base64.b64encode(keys) + b'"}')
        manifest.seek(0)
        subprocess.run([workload, "check-groups"], stdin=manifest, check=True)
    hashes = subprocess.check_output([workload, "users"], input=keys)
    if len(hashes) != count * WIDTH * 32:
        raise ValueError("wrong signing hash count")

    # Independently verify the proof at the end of each Mode 1 wrapper against
    # the workload's signing hashes. Bound the number of in-flight proofs.
    def verify(index, proof):
        if not verdict(proof, claims(keys, hashes, index)):
            raise ValueError(f"group {index} failed native verification")

    pending = deque()
    with source.open("rb") as f, ThreadPoolExecutor(max_workers=4) as pool:
        for i in range(count):
            line = f.readline(3 << 20)
            if not line.endswith(b"\n"):
                raise ValueError("expected newline-terminated JSONL")
            row = json.loads(line)
            if type(row["lane"]) is not int or row["lane"] not in (0, 1):
                raise ValueError("unknown preparation lane")
            lanes[row["lane"]] += 1
            proof = base64.b64decode(row["wrapper"], validate=True)[-row["bytes"]:]
            pending.append(pool.submit(verify, i, proof))
            if len(pending) >= 8:
                pending.popleft().result()
        for result in pending:
            result.result()
        if f.read(1) or len(lanes) != 2 or sha(source) != expected:
            raise ValueError("unexpected corpus content or lane coverage")
    return dict(groups=count, users=count * WIDTH, proofs=count, lanes=dict(lanes),
                bytes=source.stat().st_size, sha256=expected)


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("build", type=Path)
    cli.add_argument("corpus", type=Path)
    cli.add_argument("sha256")
    args = cli.parse_args()
    sys.path.insert(0, str(Path("devnet/public8288").resolve()))
    from batches import iter_groups
    from signed import native_library

    api = runpy.run_path("research/public8288/qualify.py")
    package = args.build / "n.nupkg"
    if api["PIN"]["nuget_sha256"] != PACKAGE or sha(package) != PACKAGE:
        raise ValueError("unexpected verifier package")
    os.environ.setdefault("RAYON_NUM_THREADS", "2")
    with tempfile.TemporaryDirectory() as tmp, zipfile.ZipFile(package) as archive:
        lib = ctypes.CDLL(archive.extract(native_library(platform.system(), platform.machine()), tmp))
        result = check(args.build.resolve(), args.corpus, args.sha256, GROUPS, iter_groups,
                       lambda proof, rows: api["verdict"](lib, proof, rows))
        print(json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
