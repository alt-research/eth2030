"""Compare installed Revision 3 v6/v7 services on identical public records, outside the chain."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack, closing
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from time import monotonic

V6_FIXTURE = "36f88dbd94283618bad3c31aa6a561e54c31798ba9b3d1beb953c5d3b99ced5e"
SIZES = (512, 1024, 2048, 4096)
GUESTS = {
    "6": "8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d",
    "7": "1d8646addbf2baab0d24fb9d57c00f3fa6b7637038b5e52c5902873b6a6cbc9a",
}
PROVERS = {
    "6": "5a90e13a5c3e5d7a83f76698595d64510dff0c3be995ef06bf7f3839a350d0eb",
    "7": "d9497707e8a52b4c52cbed3fb2dbfab6f28aab96824b5453d341d194a43b20ef",
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def layout(count):
    # Two P40s, one 2080 Ti. Keep the root local on the third device.
    if count not in SIZES:
        raise ValueError("unexpected comparison size")
    return (0, 1, 2, 2) * (count // 1024) if count > 512 else (0, 1)


def measure(api, bundle, sockets, region, name, rows, lanes, *, fleet=None):
    n = len(rows) // api.ROW
    devices = layout(n)
    statement = api.claims(rows, name)
    worker = bundle / "target/protocols" / name / "cuda/profile-prover"
    if digest(worker.read_bytes()) != PROVERS[name] or api.PINS[name]["guest"] != GUESTS[name]:
        raise ValueError("unexpected verifier or guest")
    with ExitStack() as stack:
        def connect(device):
            s = api.Session(sockets[device])
            stack.enter_context(closing(s.socket))
            s.open(name, GUESTS[name], region, "cuda", live=True)
            return s

        clients = [[connect(device) for _ in range(lanes)] for device in range(3)]
        if (len({group[0].instance for group in clients}) != 3 or
                any(len({s.instance for s in group}) != 1 for group in clients)):
            raise ValueError("expected three distinct coordinators")
        if fleet:
            proof, timings = fleet(clients, rows, monotonic()+120)
        else:
            proof, timings = static(api, clients, devices, statement, name, rows, lanes)
        with tempfile.TemporaryDirectory() as tmp:
            a, b = Path(tmp)/"claims", Path(tmp)/"proof"
            a.write_bytes(statement)
            b.write_bytes(proof)
            verify = monotonic()
            subprocess.run([worker, "verify", a, b], check=True, timeout=90, stdout=subprocess.DEVNULL)
            verified = monotonic()
        return dict(profile=name, guest=GUESTS[name], prover=PROVERS[name], n=n, lanes=lanes,
                    input_sha256=digest(rows), claims_sha256=digest(statement), proof_sha256=digest(proof),
                    proof_bytes=len(proof), verify_s=verified-verify, verified=True, **timings)


def static(api, clients, devices, statement, name, rows, lanes):
    jobs = [[] for _ in range(3 * lanes)]
    used = [0, 0, 0]
    for i, device in enumerate(devices):
        jobs[device * lanes + used[device] % lanes].append(i)
        used[device] += 1
    children = [None] * len(devices)
    telemetry = [None] * len(devices)
    def execute(lane):
        device, index = divmod(lane, lanes)
        s = clients[device][index]
        for i in jobs[lane]:
            width = api.LEAF * api.ROW
            batch = rows[i*width:(i+1)*width]
            claims = api.claims(batch, name)
            start, before = monotonic(), s.trees
            proof = s.call(b"AGG3", api.blob(claims) + api.blob(batch))
            telemetry[i] = dict(device=device, lane=index, trees=s.trees-before,
                                seconds=monotonic()-start)
            children[i] = api.blob(claims) + api.blob(proof)
    with ThreadPoolExecutor(3 * lanes) as pool:
        start = monotonic()
        list(pool.map(execute, range(len(jobs))))
        merged = monotonic()
        root = clients[2][0]
        before = root.trees
        proof = root.call(b"AGG3", api.blob(statement) + api.blob(b"") + b"".join(children))
        returned = monotonic()
    if root.trees <= before or any(r["trees"] <= 0 for r in telemetry):
        raise ValueError("missing device work")
    return proof, dict(leaves=telemetry, root_trees=root.trees-before,
                       leaf_s=merged-start, root_s=returned-merged, return_s=returned-start)


def candidate(path, pins):
    raw = path.read_bytes()
    meta = json.loads(raw)["builds"]
    if (set(meta) != {"6", "7"} or meta["6"]["gpu_trees"] != {
            "v6_cuda": "2c5a2af0d69f66d025ee824c581af7a2c27485dd"}
            or meta["6"]["fixture"] != V6_FIXTURE
            or meta["6"]["files"]["profile-prover"] == PROVERS["6"]
            or meta["7"]["files"]["profile-prover"] != PROVERS["7"]):
        raise ValueError("unexpected P1 registry")
    for n, build in meta.items():
        folder = path.parent / n / "cuda"
        if (build["profile"] != pins[n] or build["profile"]["guest"] != GUESTS[n]
                or build["backend"] != "cuda" or build["worker"] != "LPW1"
                or (build["claim"], build["record"], build["children"]) != (72, 5718, 16)
                or digest((folder / "fixture.proof").read_bytes()) != build["fixture"]
                or digest((folder / "profile-prover").read_bytes()) != build["files"]["profile-prover"]):
            raise ValueError("unexpected P1 build")
    return meta, digest(raw)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("bundle", type=Path)
    p.add_argument("batch", type=Path)
    p.add_argument("region")
    p.add_argument("sockets", type=Path, nargs=3)
    p.add_argument("--rounds", type=int, choices=range(1, 11), default=3)
    p.add_argument("--lanes", type=int, choices=(1, 2), default=2)
    p.add_argument("--p1", type=Path, help="experimental registry, still use the original bundle verifier")
    args = p.parse_args()
    sys.path.insert(0, str(args.bundle.resolve()/"services/profiles"))
    import client as api

    fleet = None
    if args.p1:
        from cuda_fleet import aggregate as fleet
        meta, registry = candidate(args.p1, api.PINS)

    rows = args.batch.read_bytes()
    region = bytes.fromhex(args.region)
    if (len(region) != 32 or api.ROW != 5718 or api.LEAF != 256 or
            len(rows) != 4096 * api.ROW or len({rows[i:i+72] for i in range(0, len(rows), api.ROW)}) != 4096):
        raise ValueError("expected exactly 4096 distinct public records")
    for trial in range(args.rounds):
        for n in SIZES:
            for name in ("67" if trial % 2 == 0 else "76"):
                result = measure(api, args.bundle.resolve(), args.sockets, region, name,
                                 rows[:n*api.ROW], args.lanes, fleet=fleet)
                if fleet:
                    result["verifier"] = result["prover"]
                    result["prover"] = meta[name]["files"]["profile-prover"]
                    if registry != digest(args.p1.read_bytes()):
                        raise RuntimeError("registry changed during comparison")
                    result["registry"] = registry
                print(json.dumps(dict(result, trial=trial)), flush=True)


if __name__ == "__main__":
    main()
