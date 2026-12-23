"""Private LPW1 timeline. Profile directly spawned children separately from service latency."""
import argparse
from concurrent.futures import ThreadPoolExecutor, as_completed
from contextlib import ExitStack
import json
import os
from pathlib import Path
import struct
import time

import t4_matrix as matrix
import t4_policy
from gpu_compare import GUESTS, digest
from t4_matrix import require


def blob(data):
    return struct.pack(">I", len(data)) + data


def statement(data):
    return b"".join(data[i:i+72] for i in range(0, len(data), 5718))


def counters(pid):
    cpu = wait = threads = 0
    for file in Path(f"/proc/{pid}/task").glob("*/schedstat"):
        try:
            run, queued, _ = map(int, file.read_text().split())
        except ProcessLookupError:
            continue
        except FileNotFoundError:
            continue
        cpu += run
        wait += queued
        threads += 1
    return cpu, wait, threads


def request(worker, batch, children=()):
    body = blob(statement(batch)) + blob(b"" if children else batch) + b"".join(children)
    proc = worker["proc"]
    seq = worker["seq"]
    worker["seq"] += 1
    before = counters(proc.pid)
    start = time.time_ns()
    sent = time.monotonic_ns()
    proc.stdin.write(struct.pack(">4sII", b"AGG3", seq, len(body)) + body)
    proc.stdin.flush()
    header = proc.stdout.read(16)
    tag, number, trees, size = struct.unpack(">4sIII", header)
    require(tag == b"OKW1" and number == seq and trees > 0 and 0 < size <= 2 << 20, "bad LPW1 reply")
    proof = proc.stdout.read(size)
    elapsed = time.monotonic_ns() - sent
    require(len(proof) == size, "short LPW1 proof")
    after = counters(proc.pid)
    return proof, dict(pid=proc.pid, gpu=worker["gpu"], lane=worker["lane"], seq=seq, trees=trees,
                       start_ns=start, elapsed_ns=elapsed, threads=before[2], cpu_ns=after[0]-before[0],
                       wait_ns=after[1]-before[1])


def trial(pool, workers, data, verify, reference, offset_ms=0):
    width = 256*5718
    jobs = [data[i:i+width] for i in range(0, len(data), width)]
    require(len(jobs) == 16 and len(jobs[-1]) == width, "need 4096 records")
    children, leaves = [None]*16, [None]*16
    start = time.monotonic()
    active = {}
    for i, w in enumerate(sorted(workers, key=lambda item: item["lane"])):
        if i == 4 and offset_ms:
            time.sleep(max(0, start + offset_ms/1000 - time.monotonic()))
        active[pool.submit(request, w, jobs[i])] = w, i
    index = len(active)
    while active:
        done = next(as_completed(active))
        w, i = active.pop(done)
        proof, leaves[i] = done.result()
        children[i] = blob(statement(jobs[i])) + blob(proof)
        if index < len(jobs):
            active[pool.submit(request, w, jobs[index])] = w, index
            index += 1
    merged = time.monotonic()
    proof, root = request(workers[-2], data, children)
    end = time.monotonic()
    verify(blob(statement(data)) + proof)
    report = dict(n=4096, leaves=leaves, root=root, leaf_s=merged-start, root_s=end-merged,
                  return_s=end-start, verify_s=time.monotonic()-end, input_sha256=digest(data),
                  proof_sha256=digest(proof), proof_bytes=len(proof))
    t4_policy.match(report, "6", reference)
    return report


def main():
    import subprocess
    import t4_fresh
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("home", type=Path)
    p.add_argument("target", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--registry", required=True)
    p.add_argument("--rounds", type=int, choices=range(2, 10), default=3)
    p.add_argument("--threads", type=int, choices=range(17), default=0)
    p.add_argument("--checks", type=int, choices=range(1, 17), default=8)
    p.add_argument("--offset-ms", type=int, choices=range(501), default=0)
    p.add_argument("--pack", choices=("auto", "0", "1"), default="auto")
    args = p.parse_args()
    devices = matrix.host()
    root = args.target/"protocols-v6-policy"
    cpu = args.target/"protocols/6/cpu/profile-prover"
    registry = (root/"cuda-qualified.json").read_bytes()
    require(digest(registry) == args.registry and matrix.fingerprint(cpu) == t4_fresh.CPU, "unqualified build")
    meta = json.loads(registry)["builds"]["6"]
    worker = root/"6/cuda/profile-prover"
    require(meta["profile"]["guest"] == GUESTS["6"] and meta["gpu_trees"] == {"v6_cuda": matrix.DONOR}
            and matrix.fingerprint(worker) == meta["files"]["profile-prover"], "changed worker")
    data = (args.home/"records/5718/batch-4096").read_bytes()
    reference = t4_policy.reference()
    plan = matrix.HostPlan(args.checks, args.threads, "shared")
    with ExitStack() as stack:
        stage_logs = []
        require(not args.output.exists() and not args.output.with_suffix(".log").exists(), "use fresh output")
        verify = stack.enter_context(matrix.resident(cpu, "6"))
        workers = []
        for d in range(4):
            for lane in range(2):
                with matrix.bind(d, 2, args.pack, False, plan):
                    log = stack.enter_context(args.output.with_suffix(f".gpu{d}.{lane}.log").open("x+"))
                    stage_logs.append(log)
                    env = dict(os.environ, LEANVM_TIER="base", LEANVM_GPU="1", T4_PHASES="1")
                    proc = stack.enter_context(subprocess.Popen([worker, "serve"], env=env, stdin=subprocess.PIPE,
                                                                stdout=subprocess.PIPE, stderr=log))
                    stack.callback(proc.terminate)
                workers.append(dict(proc=proc, seq=0, gpu=d, lane=lane))
        hello = f"LPW1 6 {GUESTS['6']} 36 36 5646 16 cuda leanSPHINCS rate=2 CHK3,VFY3,AGG3\n"
        for w in workers:
            require(w["proc"].stdout.readline(256) == hello.encode(), "wrong worker")
        pool = stack.enter_context(ThreadPoolExecutor(8))
        samples = []
        for _ in range(args.rounds):
            samples.append(trial(pool, workers, data, verify, reference, args.offset_ms))
            print(samples[-1]["return_s"], flush=True)
        for w in workers:
            w["proc"].stdin.close()
        for w in workers:
            require(w["proc"].wait(timeout=10) == 0, "worker exit")
        # A formatted Rust line can span several writes. Never share a log descriptor across workers.
        with args.output.with_suffix(".log").open("x") as combined:
            for log in stage_logs:
                log.seek(0)
                combined.write(log.read())
    with args.output.open("x") as f:
        json.dump(dict(devices=devices, registry=args.registry, samples=samples, pack=args.pack,
                       threads=args.threads, checks=args.checks, offset_ms=args.offset_ms), f)


if __name__ == "__main__":
    main()
