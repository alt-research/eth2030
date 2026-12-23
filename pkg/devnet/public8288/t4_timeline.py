"""Private LPW1 timeline. Profile directly spawned children separately from service latency."""
import argparse
import t4_batch
import t4_overlap
import t4_workload
import t4_split
import t4_power
import t4_stream
from concurrent.futures import ThreadPoolExecutor, as_completed
from contextlib import ExitStack
import json
import os
from pathlib import Path
import re
import secrets
import struct
import time
from tempfile import TemporaryDirectory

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


def trial(pool, workers, data, verify, reference, offset_ms=0, early=None, generation=0, monitor=None, offsets=None, ahead=16):
    checks = []
    width = 256*5718
    jobs = [data[i:i+width] for i in range(0, len(data), width)]
    require(len(jobs) == 16 and len(jobs[-1]) == width, "need 4096 records")
    children, leaves = [None]*16, [None]*16
    wall = time.time_ns()//1000
    start = time.monotonic()
    active = {}
    order = sorted(workers, key=lambda item: item["lane"])
    if offsets:
        order[4:] = sorted(order[4:],key=lambda w: offsets[w["gpu"]])
    for i, w in enumerate(order):
        if offsets and i >= 4:
            time.sleep(max(0,start+offsets[w["gpu"]]/1000-time.monotonic()))
        elif i == 4 and offset_ms:
            time.sleep(max(0, start + offset_ms/1000 - time.monotonic()))
        active[pool.submit(request, w, jobs[i])] = w, i
    index = len(active)
    while active:
        done = next(as_completed(active))
        w, i = active.pop(done)
        proof, leaves[i] = done.result()
        children[i] = blob(statement(jobs[i])) + blob(proof)
        if early and len(checks)<ahead:
            executor, path = early
            checks.append(executor.submit(t4_overlap.submit, path, generation, i, children[i]))
        if index < len(jobs):
            active[pool.submit(request, w, jobs[index])] = w, index
            index += 1
    merged = time.monotonic()
    middle = time.time_ns()//1000
    proof, root = request(workers[-2], data, children)
    end = time.monotonic()
    stop = time.time_ns()//1000
    verify(blob(statement(data)) + proof)
    report = dict(n=4096, leaves=leaves, root=root, leaf_s=merged-start, root_s=end-merged,
                  return_s=end-start, verify_s=time.monotonic()-end, input_sha256=digest(data),
                  proof_sha256=digest(proof), proof_bytes=len(proof))
    if monitor:
        report.update(window_us=[wall,middle,stop],cards=monitor.read(wall,stop),offsets_ms=offsets)
        t4_power.profile(report)
    t4_policy.match(report, "6", reference)
    if early:
        times = [f.result() for f in checks]
        report.update(accepted=sum(t is not None for t in times),
                      before_barrier=sum(t is not None and t <= merged for t in times))
    return report


def peer_links(paired=False):
    # Match one lane with the opposite lane of the neighbouring T4.
    # All sockets belong to this one local trial.
    names = [secrets.token_hex(16) for _ in range(4 if paired else 8)]
    return [(name, names[index ^ (1 if paired else 3)]) for index, name in enumerate(names)]


def peer_counts(mode, reports, workers, wide=False):
    if not mode:
        require(not reports and not wide, "unexpected peer activity")
        return {}
    require(len(reports) == workers, "incomplete peer counters")
    if mode == "PCS":
        pattern = r"CUDA peer PCS opened=(\d+) recovered=(\d+) input_bytes=(\d+)"
        fields = ("opened", "recovered", "input_bytes")
    else:
        require(mode == "GKR" and not wide, "unexpected peer mode")
        pattern = r"CUDA peer GKR sums consumed=(\d+) dual=(\d+) waited=(\d+) recovered=(\d+) blocks=(\d+)"
        fields = ("consumed", "dual", "waited", "recovered", "blocks")
    total = dict.fromkeys(fields, 0)
    for line in reports:
        match = re.fullmatch(pattern, line)
        require(match, "wrong helper counters")
        for field, value in zip(fields, match.groups()):
            total[field] += int(value)
    require(total[fields[0]] > 0, "helper never used")
    if wide:
        require(total["input_bytes"] >= 32 << 20, "missing large transfer")
    return total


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
    p.add_argument("--fresh-pairs", nargs=2, type=Path, metavar=("CORPUS","CONTROL"),
                   help="eight disjoint full batches with shared contexts, then the P1 reference")
    p.add_argument("--peer", choices=("PCS", "GKR"))
    p.add_argument("--wide-pcs", action="store_true")
    p.add_argument("--pack-root", action="store_true")
    p.add_argument("--early", action="store_true")
    p.add_argument("--fusion", choices=("full", "compact"))
    p.add_argument("--wait-us", type=int, default=0)
    p.add_argument("--work", choices=t4_workload.OPTIONS)
    p.add_argument("--duplex", choices=("duplex","missing"))
    p.add_argument("--placement", choices=("fixed","balance","cap"))
    p.add_argument("--ahead",type=int,choices=range(1,16))
    args = p.parse_args()
    streaming = args.registry == t4_stream.REGISTRY
    require(not args.ahead or (streaming and args.early), "need stream preparation")
    require(not streaming or (args.early==bool(args.ahead) and args.duplex=="duplex"
            and args.placement=="fixed" and args.offset_ms==300), "wrong stream setup")
    require(bool(args.placement) == (streaming or args.registry == t4_power.REGISTRY), "power placement needs telemetry")
    require(not args.duplex or (args.registry in (t4_split.REGISTRY,t4_power.REGISTRY,t4_stream.REGISTRY) and args.wide_pcs), "need split PCS worker")
    require((args.work in t4_stream.OPTIONS) == (args.registry == t4_stream.REGISTRY), "need stream worker")
    require((args.work in t4_power.OPTIONS) == (args.registry == t4_power.REGISTRY), "need power worker")
    require(args.work not in t4_split.OPTIONS or args.registry == t4_split.REGISTRY, "need split worker")
    require(bool(args.work) == (args.registry in (t4_workload.REGISTRY, t4_split.REGISTRY, t4_power.REGISTRY, t4_stream.REGISTRY)), "need the exact work trial registry")
    require(not args.pack_root or args.pack == "auto", "root-only packing requires automatic leaves")
    require(not args.wide_pcs or args.peer == "PCS", "wide split requires a PCS helper")
    paired = bool(args.fresh_pairs)
    t4_overlap.check(args.registry, paired, args.fusion, args.wait_us, args.early and not streaming)
    require(not args.work or paired, "work trial needs nine paired requests")
    if paired:
        require(args.registry in (t4_batch.DUAL_REGISTRY, t4_overlap.REGISTRY, t4_workload.REGISTRY, t4_split.REGISTRY, t4_power.REGISTRY, t4_stream.REGISTRY) and args.pack_root and args.rounds == 9
                and args.checks == 16 and args.threads == 0 and args.peer in (None, "PCS"),
                "expected the paired worker and nine trials")
    elif args.pack_root or args.peer:
        require(args.registry in (t4_fresh.RECURSION_REGISTRY, t4_fresh.TILES_REGISTRY, t4_batch.WIDE_REGISTRY),
                "worker lacks peer or packing support")
    require(paired or not args.wide_pcs or args.registry in (t4_fresh.TILES_REGISTRY, t4_batch.WIDE_REGISTRY), "worker lacks wide split")
    links = peer_links(paired) if args.peer else []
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
    inputs = [data]*args.rounds
    if paired:
        corpus, control = args.fresh_pairs
        inputs = [*t4_fresh.batches(corpus), data]
        expected = t4_batch.reference(control, inputs, devices)
    plan = matrix.HostPlan(args.checks, args.threads, "shared")
    with ExitStack() as stack:
        stage_logs = []
        if paired:
            tmp = stack.enter_context(TemporaryDirectory())
        require(not args.output.exists() and not args.output.with_suffix(".log").exists(), "use fresh output")
        verify = stack.enter_context(matrix.resident(cpu, "6"))
        hello = f"LPW1 6 {GUESTS['6']} 36 36 5646 16 cuda leanSPHINCS rate=2 CHK3,VFY3,AGG3\n"
        workers = []
        for d in range(4):
            for lane in range(2):
                with matrix.bind(d, 2, args.pack, False, plan):
                    log = stack.enter_context(args.output.with_suffix(f".gpu{d}.{lane}.log").open("x+"))
                    stage_logs.append(log)
                    if paired:
                        t4_batch.configure("shared", tmp, d)
                    env = dict(os.environ, LEANVM_TIER="base", LEANVM_GPU="1", T4_PHASES="1")
                    for flag in ("T4_EARLY", "T4_FUSION", "T4_WAIT_US"):
                        env.pop(flag, None)
                    t4_workload.configure(env, args.work)
                    if args.early and d == 3 and lane == 0:
                        env["T4_EARLY"] = "1"
                    if args.fusion:
                        env.update(T4_FUSION=args.fusion, T4_WAIT_US=str(args.wait_us))
                    if paired:
                        if not streaming or d != 3:
                            env.pop("T4_PHASES")
                        env["T4_PRECHECK"] = "2"
                    env["T4_PACK_ROOT"] = str(int(args.pack_root))
                    env["T4_WIDE_PCS"] = str(int(args.wide_pcs))
                    if args.peer:
                        env["LEANVM_GPU_REPORT"] = "1"
                        env[f"LEANVM_GPU_{args.peer}_PEER"] = ",".join(links[d if paired else 2*d + lane])
                    if args.duplex:
                        t4_split.configure(env, d, links, args.duplex)
                    proc = stack.enter_context(subprocess.Popen([worker, "serve"], env=env, stdin=subprocess.PIPE,
                                                                stdout=subprocess.PIPE, stderr=log))
                    stack.callback(proc.terminate)
                workers.append(dict(proc=proc, seq=0, gpu=d, lane=lane))
                if paired:
                    # Finish binding the owner before starting the proxy.
                    require(proc.stdout.readline(256) == hello.encode(), "wrong worker")
        if not paired:
            for w in workers:
                require(w["proc"].stdout.readline(256) == hello.encode(), "wrong worker")
        sockets = [Path("/tmp/leanvm-"+name)/"socket" for name, _ in links]
        require(all(s.is_socket() for s in sockets), "peer listener missing")
        pool = stack.enter_context(ThreadPoolExecutor(8))
        early = (stack.enter_context(ThreadPoolExecutor(4)), Path(tmp)/"card3.early") if args.early else None
        samples = []
        monitor = None
        if args.placement:
            monitor = t4_power.Samples()
            stack.callback(monitor.close)
        for idx, batch in enumerate(inputs):
            baseline = expected if paired and idx < 8 else reference
            offsets = t4_power.delays(args.placement,args.offset_ms,samples[-1] if samples else None) if monitor else None
            samples.append(trial(pool, workers, batch, verify, baseline, args.offset_ms, early, idx, monitor, offsets, args.ahead or 16))
            print(samples[-1]["return_s"], flush=True)
        # Drain the proxies before closing their context owners.
        for group in ([workers[1::2], workers[0::2]] if paired else [workers]):
            for w in group:
                w["proc"].stdin.close()
            for w in group:
                require(w["proc"].wait(timeout=10) == 0, "worker exit")
        # A formatted Rust line can span several writes. Never share a log descriptor across workers.
        with args.output.with_suffix(".log").open("x") as combined:
            for log in stage_logs:
                log.seek(0)
                combined.write(log.read())
    require(not any(s.parent.exists() for s in sockets), "peer listener left behind")
    reports = [line for line in args.output.with_suffix(".log").read_text().splitlines()
               if line.startswith("CUDA peer ")]
    extra = {"placement":args.placement} if args.placement else {}
    if args.duplex:
        counts, sums = t4_split.counters(args.duplex, reports, peer_counts)
        extra.update(duplex=args.duplex, sums=sums)
    else:
        counts = peer_counts(args.peer, reports, len(links), args.wide_pcs)
    if paired:
        logs = [args.output.with_suffix(f".gpu{d}.{i}.log").read_text() for d in range(4) for i in range(2)]
        cards = [a+b for a,b in zip(logs[::2],logs[1::2])]
        extra["batch_cards"] = t4_batch.report("shared", cards, openings=counts.get("opened", 0))
        for d, card in enumerate(extra["batch_cards"]):
            leaves = sum(l["gpu"] == d for sample in samples for l in sample["leaves"])
            require(card["leaf"] == leaves and card["root"] == (9 if d == 3 else 0),
                    "worker counters disagree with direct dispatch")
        if args.registry == t4_overlap.REGISTRY:
            extra["overlap"] = t4_overlap.events(cards, samples, args.fusion, args.wait_us, args.early and not streaming)
            t4_overlap.validate(extra["overlap"], extra["batch_cards"])
        if streaming:
            extra["ahead"] = args.ahead or 0
            extra["stream"] = t4_stream.trace(cards[3],samples,args.work,extra["ahead"])
        if args.work:
            extra["work"] = t4_workload.events(args.work, cards, extra["batch_cards"])
        extra["corpus"] = t4_fresh.USERS
    with args.output.open("x") as f:
        json.dump(dict(**extra, devices=devices, registry=args.registry, samples=samples, pack=args.pack,
                       peer=args.peer, peer_stats=reports, peer_counts=counts, pack_root=args.pack_root, wide_pcs=args.wide_pcs,
                       threads=args.threads, checks=args.checks, offset_ms=args.offset_ms), f)


if __name__ == "__main__":
    main()
