"""Isolated v6 LPW1 stage replay with a trusted optional helper on another GPU."""
import argparse
import t4_batch
import t4_overlap
import t4_workload
import t4_split
import t4_power
import t4_stream
from contextlib import ExitStack
from hashlib import sha256
import json
import os
from pathlib import Path
import secrets
import struct
import subprocess
import time

from gpu_compare import GUESTS
from t4_matrix import DONOR, require, host, fingerprint, placement, resident
from t4_fresh import CPU, TILES_REGISTRY, RECURSION_REGISTRY
from t4_timeline import peer_counts

PROOFS = {
    "root": "402be9614f3454309ec284dc7c72b6d62da321a8ec02152405fbcdefcc1b1299",
    "single": "0a614f6f423ed9911a9c448c26c5d691fc46575ba05f39953de6ec5ef4d5c2e0",
}


def replay(data, kind):
    require(kind in PROOFS and len(data) >= 24, "missing capture")
    op, _, size = struct.unpack(">4sII", data[:12])
    packet = data[:12+size]
    require(op == b"AGG3" and 0 < size <= 64 << 20 and data == packet*3, "unexpected replay frame")
    claims_size = int.from_bytes(packet[12:16], "big")
    count = 4096 if kind == "root" else 256
    require(claims_size == count*72 and size >= 8+claims_size, "wrong statement")
    offset = 16+claims_size
    require(len(packet) >= offset+4, "missing records")
    n = int.from_bytes(packet[offset:offset+4], "big")
    offset += 4
    require(n == (0 if kind == "root" else count*5718), "wrong records")
    offset += n
    if kind == "root":
        for i in range(16):
            require(int.from_bytes(packet[offset:offset+4], "big") == 256*72, "wrong child count")
            offset += 4
            require(packet[offset:offset+256*72] == packet[16+i*256*72:16+(i+1)*256*72], "child order")
            offset += 256*72
            length = int.from_bytes(packet[offset:offset+4], "big")
            require(0 < length <= 2 << 20, "child length")
            offset += 4+length
    require(offset == len(packet), "incomplete or trailing data")
    return packet[12:16+claims_size], packet[12:]


def spawn(stack, log, binary, device, peer, pack, checks, fusion=None, work=None):
    env = {k: v for k, v in os.environ.items() if not k.startswith(("LEANVM_", "T4_"))}
    t4_workload.configure(env, work)
    if work:
        env["T4_BATCH_STATS"] = "1"
    if fusion:
        env["T4_FUSION"] = fusion
    env.update(placement(device, 2, "auto")[1])
    env.update(LEANVM_GPU="1", LEANVM_TIER="base", LEANVM_GPU_REPORT="1", T4_PHASES="1",
               T4_PRECHECK="2", T4_PACK_ROOT=str(int(pack)), LEANVM_V6_CHILD_CHECKS=str(checks))
    if peer:
        mode, local, other = peer
        if mode == "wide":
            env["T4_WIDE_PCS"] = "1"
            mode = "PCS"
        env["LEANVM_GPU_"+mode+"_PEER"] = local+","+other
    proc = stack.enter_context(subprocess.Popen([binary, "serve"], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                                stderr=stack.enter_context(log.open("xb")), env=env))
    stack.callback(proc.terminate)
    hello = f"LPW1 6 {GUESTS['6']} 36 36 5646 16 cuda leanSPHINCS rate=2 CHK3,VFY3,AGG3\n"
    require(proc.stdout.readline(256) == hello.encode(), "wrong v6 worker")
    if peer:
        require((Path("/tmp/leanvm-"+local)/"socket").is_socket(), "missing peer socket")
    return proc


def run(binary, verify, inputs, folder, mode, owner, helper, rounds, fusion=None, work=None):
    a, b = secrets.token_hex(16), secrets.token_hex(16)
    enabled = mode in ("GKR", "PCS", "lost", "wide")
    protocol = "PCS" if mode == "lost" else mode
    log = folder/(mode+".log")
    samples = []
    with ExitStack() as stack:
        if enabled:
            aux = spawn(stack, folder/(mode+".helper"), binary, helper, (protocol, b, a), False, 16)
        proc = spawn(stack, log, binary, owner, (protocol, a, b) if enabled else None, mode != "local", 16, fusion, work)
        seq = 0
        for kind in ("single", "root"):
            statement, body = inputs[kind]
            for trial in range(rounds):
                if mode == "lost" and kind == "root" and trial == rounds-1:
                    aux.stdin.close()
                    require(aux.wait(timeout=10) == 0, "helper shutdown")
                seq += 1
                start = time.monotonic()
                proc.stdin.write(struct.pack(">4sII", b"AGG3", seq, len(body))+body)
                proc.stdin.flush()
                tag, number, trees, size = struct.unpack(">4sIII", proc.stdout.read(16))
                require(tag == b"OKW1" and number == seq and trees > 0 and 0 < size <= 2 << 20, "failed proof")
                proof = proc.stdout.read(size)
                seconds = time.monotonic()-start
                require(len(proof) == size and sha256(proof).hexdigest() == PROOFS[kind], "changed proof")
                verify(statement+proof)
                samples.append(dict(stage=kind, trial=trial, seconds=seconds, trees=trees))
        proc.stdin.close()
        require(proc.wait(timeout=10) == 0, "prover exit")
        if enabled and aux.poll() is None:
            aux.stdin.close()
            require(aux.wait(timeout=10) == 0, "helper exit")
    reports = [line for line in log.read_text().splitlines() if line.startswith("CUDA peer ")]
    if enabled:
        require(len(reports) == 1 and all(not Path("/tmp/leanvm-"+k).exists() for k in (a,b)), "peer cleanup")
    counters = peer_counts(("PCS" if mode == "wide" else protocol) if enabled else None,
                           reports, 1, mode == "wide")
    return dict(samples=samples, report=reports, log=fingerprint(log), peer_counts=counters)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("target", type=Path)
    p.add_argument("inputs", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--registry", required=True)
    p.add_argument("--owner", type=int, choices=range(4), default=0)
    p.add_argument("--helper", type=int, choices=range(4), default=1)
    p.add_argument("--rounds", type=int, choices=range(2, 11), default=4)
    modes = ("local", "packed", "PCS", "GKR", "lost", "wide")
    p.add_argument("--modes", nargs="+", choices=modes, default=modes[:-1])
    p.add_argument("--fusion", choices=("compact", "full"))
    p.add_argument("--work", choices=t4_workload.OPTIONS)
    args = p.parse_args()
    require((args.work in t4_stream.OPTIONS) == (args.registry == t4_stream.REGISTRY), "need stream worker")
    require((args.work in t4_power.OPTIONS) == (args.registry == t4_power.REGISTRY), "need power worker")
    require(args.work not in t4_split.OPTIONS or args.registry == t4_split.REGISTRY, "need split worker")
    require(bool(args.work) == (args.registry in (t4_workload.REGISTRY, t4_workload.GUARD_REGISTRY, t4_split.REGISTRY, t4_power.REGISTRY, t4_stream.REGISTRY)), "need the exact work trial registry")
    require(args.registry != t4_workload.GUARD_REGISTRY or (args.work == "short" and args.modes == ["packed"]),
            "guard is only qualified for short-loop diagnostics")
    require(not args.fusion or args.registry == t4_overlap.REGISTRY, "need fusion worker")
    devices = host()
    require(args.owner != args.helper and len(set(args.modes)) == len(args.modes), "invalid replay configuration")
    require(args.registry in (TILES_REGISTRY, RECURSION_REGISTRY, t4_batch.WIDE_REGISTRY, t4_overlap.REGISTRY, t4_workload.REGISTRY, t4_workload.GUARD_REGISTRY, t4_split.REGISTRY, t4_power.REGISTRY, t4_stream.REGISTRY), "unqualified recursion trial")
    require("wide" not in args.modes or args.registry in (TILES_REGISTRY, t4_batch.WIDE_REGISTRY, t4_overlap.REGISTRY), "worker lacks wide split")
    root = args.target/"protocols-v6-policy"
    registry = (root/"cuda-qualified.json").read_bytes()
    cpu = args.target/"protocols/6/cpu/profile-prover"
    binary = root/"6/cuda/profile-prover"
    meta = json.loads(registry)["builds"]["6"]
    require(meta["profile"]["guest"] == GUESTS["6"] and meta["gpu_trees"] == {"v6_cuda": DONOR},
            "wrong v6 Guest or donor")
    require(sha256(registry).hexdigest() == args.registry and fingerprint(cpu) == CPU and
            fingerprint(binary) == meta["files"]["profile-prover"], "worker mismatch")
    inputs = {k: replay((args.inputs/(k+".in")).read_bytes(), k) for k in PROOFS}
    args.output.mkdir(mode=0o700)
    with resident(cpu, "6") as verify:
        for mode in args.modes:
            result = run(binary, verify, inputs, args.output, mode, args.owner, args.helper, args.rounds, args.fusion, args.work)
            result.update(work=args.work, fusion=args.fusion, devices=devices, owner=args.owner, helper=args.helper, registry=args.registry)
            (args.output/(mode+".json")).write_text(json.dumps(result))
            print(mode, result["report"], [round(r["seconds"],3) for r in result["samples"]], flush=True)


if __name__ == "__main__":
    main()
