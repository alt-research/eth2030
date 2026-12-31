"""Private single-host T4 calibration. Never changes the production CUDA registry."""
import argparse
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack, closing, contextmanager
from dataclasses import asdict, dataclass
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
from tempfile import TemporaryDirectory, TemporaryFile
from threading import Event
import time

import t4_policy
import t4_batch
import t4_overlap
import t4_workload
from gpu_compare import GUESTS, SIZES, V6_FIXTURE, digest

SERVICE = "020d0412c51e32bd374d0659f29e8b89d0728979"
WORKER = "2554692b7a5804e6b3c32a7a69dcd0b0398972b9"
CANDIDATE = "dc7d0f0c0d5c1984dafefcc6d301f204c855c349"
STAGED_FLEET = "87f76c4264134572bc065774790a1100b4c55a2105769ff91146bfd17fd5c1ef"
DONOR = "2c5a2af0d69f66d025ee824c581af7a2c27485dd"
SILVER = "4dba2746f36bbc3bc5bfd81e6f79e11b187a89ad06a6ccda3a541adda73d9fb6"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def fingerprint(path):
    return digest(path.read_bytes())


def snapshot(path, revision):
    def git(*args):
        return subprocess.check_output(["git", "-C", path, *args], text=True).strip()
    require(git("rev-parse", "HEAD") == revision and not git("status", "--porcelain", "-uno"),
            "use a clean pinned service and worker")


def validate_builds(root, pins):
    registry = root / "cuda-qualified.json"
    builds = json.loads(registry.read_bytes())["builds"]
    require(set(builds) == {"6", "7"} and builds["6"]["fixture"] == V6_FIXTURE
            and builds["6"]["gpu_trees"] == {"v6_cuda": DONOR}, "wrong v6 policy")
    result = {"registry": fingerprint(registry)}
    for name, guest in GUESTS.items():
        b = builds[name]
        require(b["profile"] == pins[name] and pins[name]["guest"] == guest
                and b["worker"] == "LPW1" and b["backend"] == "cuda"
                and (b["claim"], b["record"], b["children"]) == (72, 5718, 16), "wrong worker layout")
        folder = root/name/"cuda"
        require(fingerprint(folder/"fixture.proof") == b["fixture"], "changed fixture")
        for filename in ("profile-prover", "liblean_pq_native.so"):
            value = fingerprint(folder/filename)
            require(value == b["files"][filename], "changed worker")
            result[name+"/"+filename] = value
        reference = root.parent/"protocols"/name/"cpu"
        meta = json.loads((reference/"build.json").read_bytes())
        value = fingerprint(reference/"profile-prover")
        require(meta["profile"] == b["profile"] and meta["backend"] == "cpu"
                and value == meta["files"]["profile-prover"], "wrong independent verifier")
        result[name+"/cpu"] = value
    return result


def topology(cards, cores, affinity):
    require(len(cards) == 4 and len({c[1] for c in cards}) == 4 and
            all(int(i) == n and uid.startswith("GPU-") and model == "Tesla T4" and cc == "7.5"
                and int(mem) >= 15000 for n, (i, uid, model, cc, mem) in enumerate(cards)), "expected four T4s")
    require(set(affinity) == set(range(32)) and len(cores) == 32
            and len(set(cores[:16])) == 16 and cores[16:] == cores[:16], "unexpected SMT placement")
    return [digest(c[1].encode()) for c in cards]


def host():
    args = ["nvidia-smi", "--query-gpu=index,uuid,name,compute_cap,memory.total", "--format=csv,noheader,nounits"]
    cards = [s.split(", ") for s in subprocess.check_output(args, text=True).splitlines()]
    cores = [int((Path(f"/sys/devices/system/cpu/cpu{i}/topology/core_id")).read_text()) for i in range(32)]
    return topology(cards, cores, os.sched_getaffinity(0))


def peaks(lines):
    points = [[] for _ in range(4)]
    for line in lines:
        i, busy, used = map(int, line.split(","))
        require(0 <= i < 4 and 0 <= busy <= 100 and 0 <= used <= 15360, "bad GPU sample")
        points[i].append((busy, used))
    require(all(rows and any(busy and used for busy, used in rows) for rows in points), "missing GPU activity")
    return [dict(samples=len(rows), utilization=max(b for b, _ in rows), mib=max(m for _, m in rows))
            for rows in points]


@dataclass(frozen=True)
class HostPlan:
    checks: int = 1
    threads: int = 0
    affinity: str = "device"

    def apply(self, device, cpus, env):
        require(self.affinity in ("device", "root", "shared"), "wrong affinity")
        if self.affinity == "shared" or (self.affinity == "root" and device == 3):
            cpus = set(range(32))
        limit = min(16, len(cpus))
        require(1 <= self.checks <= limit and 0 <= self.threads <= limit, "invalid host concurrency")
        env["LEANVM_V6_CHILD_CHECKS"] = str(self.checks)
        if self.threads:
            env["LEANVM_V6_PROVER_THREADS"] = str(self.threads)
        return cpus


def placement(device, lanes, packing, silver=False):
    require(device in range(4) and lanes in (1, 2) and packing in ("auto", "0", "1"), "invalid matrix cell")
    require(not silver or (device == 3 and lanes == 1 and packing == "auto"), "Silver requires a dedicated T4")
    cores = range(4*device, 4*device+4)
    cpus = {*cores, *(c+16 for c in cores)}
    env = dict(CUDA_VISIBLE_DEVICES=str(device), RAYON_NUM_THREADS=str(4//lanes),
               LEANVM_GPU_PIN="auto", LEANVM_GPU_POOL_MB="3072")
    if not silver:
        # The two-limb allocator checks total card usage across processes.
        # Only the reusable pools are per worker. Leave 2 GiB for the driver.
        env.update(LEANVM_GPU_PIN_POOL_MB="512", LEANVM_GPU_LIMIT_MB="13312")
        if packing != "auto":
            env["LEANVM_GPU_PACK_WITNESS"] = packing
    return cpus, env


@contextmanager
def bind(device, lanes, packing, silver=False, plan=None):
    cpus, env = placement(device, lanes, packing, silver)
    if plan:
        require(not silver, "host tuning requires an EL-only fleet")
        cpus = plan.apply(device, cpus, env)
    before, affinity = os.environ.copy(), os.sched_getaffinity(0)
    try:
        for k in before:
            if k.startswith("LEANVM_GPU_") or k in ("LEANVM_V6_CHILD_CHECKS", "LEANVM_V6_PROVER_THREADS"):
                del os.environ[k]
        os.environ.update(env)
        os.sched_setaffinity(0, cpus)
        yield
    finally:
        os.sched_setaffinity(0, affinity)
        os.environ.clear()
        os.environ.update(before)


@contextmanager
def resident(cpu, profile):
    """One independent CPU verifier. Never retry or accept a failed exchange."""
    env = dict(os.environ, RAYON_NUM_THREADS="3", CUDA_VISIBLE_DEVICES="")
    with ThreadPoolExecutor(1) as io, subprocess.Popen(
        [cpu, "serve"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, env=env
    ) as proc:
        try:
            hello = f"LPW1 {profile} {GUESTS[profile]} 36 36 5646 16 cpu leanSPHINCS rate=2 CHK3,VFY3,AGG3"
            require(io.submit(proc.stdout.readline, 256).result(30) == (hello+"\n").encode(), "wrong CPU verifier")
            seq = 0

            def exchange(body):
                proc.stdin.write(struct.pack(">4sII", b"VFY3", seq, len(body))+body)
                proc.stdin.flush()
                return proc.stdout.read(16)

            def verify(body):
                nonlocal seq
                reply = io.submit(exchange, body).result(30)
                require(reply == struct.pack(">4sIII", b"OKW1", seq, 0, 0), "CPU verification failed")
                seq += 1

            yield verify
            proc.stdin.close()
            require(proc.wait(timeout=10) == 0 and not proc.stdout.read(1), "invalid verifier shutdown")
        finally:
            if proc.poll() is None:
                proc.kill()


def check_silver(cpu, claims, proof):
    # The reference CLI initializes its verifier on each invocation. Keep
    # those independent audit jobs out of the next two-second offer.
    start = time.monotonic()
    subprocess.run(["taskset", "-c", "12-15,28-31", cpu, "verify"],
                   input=struct.pack("<I", 6)+claims+proof, stdout=subprocess.DEVNULL, check=True, timeout=30)
    return time.monotonic()-start


def drain(pending, *, finish=False):
    while pending and (finish or len(pending) >= 4 or pending[0][0].done()):
        future, row = pending.pop(0)
        if not finish and not future.done():
            raise RuntimeError("Silver audit backlog")
        row["verify_s"] = future.result()


def silver_loop(api, sock, region, cpu, records, stop, ready, rows):
    """Use the pinned Silver test client format with six fresh public duties every two seconds."""
    fmt = bytes.fromhex(digest(b"Silver/leanXMSS/9/XMS3/80/2344/16/1,2"))
    hello = struct.pack(">4sII32s32s32sQI4s", b"OPN3", 3, 9, bytes.fromhex(SILVER), fmt, region, 1, 2, b"XMS3")
    client = api.Session(sock)
    pending = []
    with closing(client.socket), ThreadPoolExecutor(2) as auditors:
        ack = client.exchange(hello)
        require(len(ack) == 156 and ack[:124] == b"ACK3"+hello[4:], "Silver handshake")
        client.token = ack[124:140]
        start = time.monotonic()
        for i in range(len(records)//(6*2344)):
            target = start+2*i
            if stop.wait(max(0, target-time.monotonic())):
                drain(pending, finish=True)
                return
            drain(pending)
            data = records[i*6*2344:(i+1)*6*2344]
            body = b"XMS1"+struct.pack("<I", 9)+SILVER.encode()+struct.pack("<III", 2, 6, 0)+data
            ms = int(1000*(target+1-time.monotonic()))
            require(ms > 0, "missed Silver offer")
            before = client.trees
            ready.set()
            proof = client.call(b"XAG3", struct.pack(">Q", time.time_ns()//1000000+ms)+body, ms)
            elapsed = time.monotonic()-target
            require(0 < elapsed <= 1 and client.trees > before, f"Silver elapsed={elapsed:.3f}s trees={client.trees-before}")
            claims = b"".join(data[j:j+80] for j in range(0, len(data), 2344))
            row = dict(slot=i, seconds=elapsed, trees=client.trees-before, proof=digest(proof))
            pending.append((auditors.submit(check_silver, cpu, claims, proof), row))
            rows.append(row)
        raise RuntimeError("exhausted Silver test data")


def registered(stack, args, lab, tls, device, region, cl):
    """Exercise the operator launcher with a temporary, format-specific mTLS grant."""
    der = subprocess.check_output(["openssl", "x509", "-in", tls/"client/cert.pem", "-outform", "DER"])
    route = dict(name="test", profile="9" if cl else "6", region=region.hex(), generation=1)
    client = dict(certificate=digest(der), routes=["test"])
    path = tls/f"routes-{device}.json"
    path.write_text(json.dumps(dict(routes=[route], tenants=[dict(name="test", clients=[client])])))
    cmd = [sys.executable, "-B", Path(__file__).with_name("t4_launch.py"), args.home, args.tune_from,
           "--layout", args.layout, "--device", str(device), "--port", "0", "--routes", path,
           "--identity", tls/"server", "--sizes", *map(str, args.sizes)]
    if args.calibrated_4096:
        cmd.append("--calibrated-4096")
    proc = subprocess.Popen(cmd, start_new_session=True, stderr=subprocess.PIPE, text=True)
    stack.callback(lab.stop, proc)
    ready = []
    for line in proc.stderr:
        print(line.strip(), flush=True)
        if line.startswith("ready "):
            ready.append(line.split()[1])
        if line.startswith("listening "):
            expected = ["profile=6", "profile=9"] if cl else ["profile=6"]*args.lanes
            require(sorted(ready) == expected, "wrong live worker count")
            return line.split()[1]
    raise RuntimeError("registered coordinator unavailable")


def load_staged(path, expected=STAGED_FLEET):
    # Execute only the reviewed adapter bytes. Keep the original client, pins
    # and service modules in the control checkout.
    from types import ModuleType
    code = path.read_bytes()
    require(digest(code) == expected, "unexpected staged fleet adapter")
    module = ModuleType("staged_fleet")
    exec(compile(code, str(path), "exec"), module.__dict__)
    return module


def staged_round(fleet, clients, records, prefixes, deadline, root_device=3):
    """Start empty every round. Count all leaf work, including work before final selection."""
    start = time.monotonic()
    # The fleet sends the root to its last group. Rotate whole device groups
    # and map telemetry back to physical ordinals before recording the trial.
    order = [i for i in range(4) if i != root_device] + [root_device]
    candidate = fleet.V6Candidate([clients[i] for i in order])
    leaves, stages = [], []
    done = 0
    for count in prefixes:
        stats = candidate.prepare(records[:count*256*5718], deadline)
        require(stats["reused"] == done and stats["computed"] == list(range(done, count)),
                "unexpected preparation coverage")
        leaves.extend(stats["leaves"])
        stages.append(stats["leaf_s"])
        done = count
    selected = time.monotonic()
    proof, final = candidate.finish(records, deadline)
    end = time.monotonic()
    require(final["reused"] == done and final["computed"] == list(range(done, 16)),
            "unexpected final coverage")
    leaves.extend(final["leaves"])
    require(len(leaves) == 16 and all(l["trees"] > 0 for l in leaves) and final["root_trees"] > 0,
            "missing fresh CUDA work")
    physical = [dict(leaf, device=order[leaf["device"]]) for leaf in leaves]
    return proof, dict(leaves=physical, root_device=root_device, root_trees=final["root_trees"], return_s=end-start,
                       leaf_s=end-start-final["root_s"], root_s=final["root_s"],
                       prepared=done, stages_s=stages, preparation_s=selected-start,
                       final_s=end-selected, final_leaf_s=final["leaf_s"])


def exercise(args, api, fleet, lab, root, inputs):
    if args.rc3_corpus:
        import t4_fresh
    mixed = args.layout == "mixed"
    result, silver = [], []
    region = os.urandom(32)
    with ExitStack() as stack:
        tmp = Path(stack.enter_context(TemporaryDirectory()))
        tls = tmp/"tls"
        subprocess.run(["bash", lab.ROOT/"services/test-identity.sh", tls], check=True, stderr=subprocess.DEVNULL)
        sockets = []
        batch = getattr(args, "batch", None)
        if batch:
            # Drain each pipe until its coordinator and workers have exited.
            readers = stack.enter_context(ThreadPoolExecutor(4))
            events = []
        for device in range(4):
            cl = mixed and device == 3
            lanes = 1 if cl else args.lanes
            if args.registered:
                address = registered(stack, args, lab, tls, device, region, cl)
            else:
                route = ["--region", region.hex()]
                if cl:
                    route += ["--silver-worker-sha256", "9="+fingerprint(root/"xmss/9/cuda/xmss-worker")]
                with bind(device, lanes, "auto" if cl else args.pack, cl, args.plan):
                    if batch:
                        t4_batch.configure(batch, tmp, device)
                        for key in ("T4_WAIT_US", "T4_EARLY", "T4_FUSION"):
                            os.environ.pop(key, None)
                        t4_workload.configure(os.environ, args.work)
                        if args.fusion and args.fusion != "stock":
                            os.environ.update(T4_FUSION=args.fusion, T4_WAIT_US=str(args.wait_us))
                    address, _, server = lab.coordinator(stack, tls, root, "cuda", [args.profile], route,
                                                         workers_per_profile=lanes)
                    if batch:
                        events.append(readers.submit(server.stderr.read))
            with bind(device, lanes, "auto" if cl else args.pack, cl):
                sock = lab.relay(stack, tls/"client", tmp/str(device), address)
                sockets.append(sock)
        clients = []
        for sock in sockets[:3 if mixed else 4]:
            group = []
            for _ in range(args.lanes):
                s = api.Session(sock)
                stack.enter_context(closing(s.socket))
                s.open(args.profile, GUESTS[args.profile], region, "cuda", live=True)
                group.append(s)
            clients.append(group)
        verifier = root.parent/"protocols"/args.profile/"cpu/profile-prover"
        verify = stack.enter_context(resident(verifier, args.profile)) if args.resident else None
        if mixed:
            cpu = root/"xmss/9/cpu/xmss-worker"
            cache = args.home/"records"/("silver-"+fingerprint(cpu))
            if not cache.exists():
                public = subprocess.check_output([cpu, "fixture", "384"], timeout=90)
                require(len(public) == 384*2344, "incomplete Silver test fixture")
                with cache.open("xb") as output:
                    output.write(public)
            fixtures = cache.read_bytes()
            require(len(fixtures) == 384*2344, "wrong Silver records")
            stop, ready = Event(), Event()
            pool = stack.enter_context(ThreadPoolExecutor(1))
            stack.callback(stop.set)
            job = pool.submit(silver_loop, api, sockets[3], region, cpu, fixtures, stop, ready, silver)
            if not ready.wait(5):
                job.result(timeout=1)
                raise RuntimeError("Silver start")
        for trial in range(args.rounds):
            for n in args.sizes:
                records = inputs[trial] if args.rc3_corpus else inputs[:n*api.ROW]
                if mixed and job.done():
                    job.result()
                if args.staged_client:
                    device = args.root_order[trial % len(args.root_order)]
                    proof, sample = staged_round(fleet, clients, records, args.prefixes, time.monotonic()+30, device)
                else:
                    aggregate = fleet.aggregate_pipeline if args.pipeline_worker else fleet.aggregate
                    opts = {"offset_ms": 300} if args.offset_client else {}
                    proof, sample = aggregate(clients, records, time.monotonic()+30, **opts)
                start = time.monotonic()
                statement = api.claims(records, args.profile)
                if verify:
                    verify(api.blob(statement)+proof)
                else:
                    a, b = tmp/"claims", tmp/"proof"
                    a.write_bytes(statement)
                    b.write_bytes(proof)
                    subprocess.run([verifier, "verify", a, b], check=True, stdout=subprocess.DEVNULL, timeout=60)
                verified = time.monotonic()
                sample.update(n=n, trial=trial, input_sha256=digest(records), proof_sha256=digest(proof),
                              proof_bytes=len(proof), verify_s=verified-start)
                if args.rc3_corpus:
                    t4_fresh.check_work(sample)
                if (args.tune_from or args.plan) and (not args.rc3_corpus or trial == args.rounds - 1):
                    t4_policy.match(sample, args.profile, args.baseline)
                result.append(sample)
                print(n, trial, round(sample["return_s"], 4), flush=True)
        if mixed:
            stop.set()
            job.result()
            require(silver, "no Silver duty")
    if batch:
        logs = [event.result() for event in events]
        args.batch_cards = t4_batch.report(batch, logs)
        if args.work:
            args.work_stats = t4_workload.events(args.work, logs, args.batch_cards)
        if args.fusion:
            mode = None if args.fusion == "stock" else args.fusion
            args.overlap = t4_overlap.events(logs, result, mode, args.wait_us, False)
            t4_overlap.validate(args.overlap, args.batch_cards, service=True)
    return result, silver


def observed(args, api, fleet, lab, root, inputs):
    with TemporaryFile(mode="w+") as log:
        cmd = ["nvidia-smi", "--query-gpu=index,utilization.gpu,memory.used",
               "--format=csv,noheader,nounits", "-lms", "200"]
        proc = subprocess.Popen(cmd, stdout=log)
        try:
            result, silver = exercise(args, api, fleet, lab, root, inputs)
            require(proc.poll() is None, "GPU sampler stopped")
        finally:
            proc.terminate()
            proc.wait(timeout=10)
        log.seek(0)
        return result, silver, peaks(log)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("home", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--layout", choices=("el", "mixed"), default="mixed")
    group = p.add_mutually_exclusive_group()
    group.add_argument("--lanes", type=int, choices=(1, 2), default=1)
    group.add_argument("--tune-from", type=Path, help="select v6 lanes from both three-round auto trials")
    p.add_argument("--registered", action="store_true", help="smoke-test the calibrated coordinator launcher")
    p.add_argument("--resident", action="store_true", help="reuse the pinned CPU VFY3 worker")
    p.add_argument("--profile", choices=GUESTS, default="6")
    p.add_argument("--pack", choices=("auto", "0", "1"), default="auto")
    p.add_argument("--sizes", nargs="+", type=int, choices=SIZES, default=SIZES)
    p.add_argument("--rounds", type=int, choices=range(1, 11), default=3)
    p.add_argument("--calibrated-4096", action="store_true", help="replay the independent EL-only 4096 grid")
    p.add_argument("--candidate", choices=("device", "root", "shared"),
                   help="opt in to the separate v6 worker and its CPU placement")
    p.add_argument("--checks", type=int, default=1)
    p.add_argument("--threads", type=int, default=0)
    p.add_argument("--staged-client", type=Path, help="explicit experimental cuda_fleet.py for registered EL trials")
    p.add_argument("--prefixes", type=int, nargs="+", help="cumulative whole leaves prepared before final selection")
    p.add_argument("--root-order", type=int, choices=range(4), nargs="+",
                   help="repeat this physical device sequence for staged roots")
    p.add_argument("--rc3-corpus", type=Path, help="eight disjoint RC3 batches then one P1 reference")
    variants = p.add_mutually_exclusive_group()
    variants.add_argument("--pipeline-worker", type=Path, help="isolated v6 CPU prechecks and adaptive root")
    variants.add_argument("--sm75-worker", type=Path, help="separately qualified private kernel checkout")
    p.add_argument("--batch", choices=t4_batch.MODES)
    p.add_argument("--fusion", choices=("stock", "compact", "full"))
    p.add_argument("--wait-us", type=int, default=0)
    p.add_argument("--tiles", action="store_true", help="private 224-thread Keccak and bounded NTT worker")
    p.add_argument("--pack-root", action="store_true", help="pinned recursive worker with packed root upload")
    p.add_argument("--offset-client", type=Path, help="pinned second-lane scheduling experiment")
    p.add_argument("--work", choices=t4_workload.SERVICE_OPTIONS)
    args = p.parse_args()
    require(not args.work or (args.batch == "shared" and not args.fusion and not args.wait_us),
            "isolated work trial requires shared paired lanes")
    require(not args.fusion or args.batch == "shared", "need shared private worker")
    t4_overlap.check(t4_overlap.REGISTRY, args.batch == "shared",
                     None if args.fusion == "stock" else args.fusion, args.wait_us, False)
    require(not args.batch or (args.pack_root and not args.tiles), "batch requires the original packed root")
    require(not args.tiles or args.pack_root, "tile trial requires packed root")
    require(not args.pack_root or args.offset_client, "packed root requires offset client")
    require(not args.offset_client or args.pipeline_worker, "offset requires pipeline worker")
    require(not (args.sm75_worker or args.pipeline_worker) or args.rc3_corpus, "trial requires the signed corpus")
    if args.rc3_corpus:
        import t4_fresh
        t4_fresh.check_config(args)
    if args.staged_client or args.prefixes or args.root_order:
        require(args.staged_client and args.registered and args.calibrated_4096 and args.prefixes
                and sorted(set(args.prefixes)) == args.prefixes and 1 <= min(args.prefixes) <= max(args.prefixes) <= 16,
                "staging requires registered 4096 replay with increasing leaf counts in 1..16")
    args.root_order = args.root_order or [3]
    args.plan = None
    if args.candidate:
        require(args.layout == "el" and args.profile == "6" and args.resident and not args.tune_from,
                "candidate requires EL-only v6, resident CPU and explicit lane count")
        args.plan = HostPlan(args.checks, args.threads, args.candidate)
        args.plan.apply(0, *placement(0, args.lanes, args.pack))
    else:
        require((args.checks, args.threads) == (1, 0), "worker options require --candidate")
    if args.calibrated_4096:
        require(args.tune_from and args.layout == "el" and args.resident and tuple(args.sizes) == (4096,),
                "4096 replay requires EL only, the tuned grid and resident verification")
    require(not args.registered or args.tune_from, "registered smoke requires calibration")
    require(not args.output.exists(), "use a fresh output")
    home = args.home.resolve()
    worker, service = home/"worker", home/"service"
    devices = host()
    snapshot(service, SERVICE)
    revision = CANDIDATE if args.plan or args.calibrated_4096 else WORKER
    snapshot(worker, revision)
    sys.path.insert(0, str(worker/"services/profiles"))
    import client
    import cuda_fleet
    import test as lab
    lab.BIN = service/"services/target/release"
    root = worker/"target/protocols-v6-policy"
    if args.sm75_worker:
        snapshot(args.sm75_worker, t4_fresh.REVISION)
        root = args.sm75_worker.resolve()/"target/protocols-v6-policy"
    if args.pipeline_worker:
        kernel = t4_fresh.RECURSION if args.pack_root else t4_fresh.PIPELINE
        if args.tiles:
            kernel = t4_fresh.TILES
        if args.batch:
            kernel = t4_overlap.REVISION if args.fusion else t4_batch.DUAL
        if args.work:
            kernel = t4_workload.REVISION
        snapshot(args.pipeline_worker, kernel)
        root = args.pipeline_worker.resolve()/"target/protocols-v6-policy"
    inventory = validate_builds(root, client.PINS)
    if args.rc3_corpus:
        registry = t4_fresh.REGISTRY if args.sm75_worker else t4_fresh.CONTROL
        if args.pipeline_worker:
            registry = t4_fresh.RECURSION_REGISTRY if args.pack_root else t4_fresh.PIPELINE_REGISTRY
        if args.tiles:
            registry = t4_fresh.TILES_REGISTRY
        if args.batch:
            registry = t4_overlap.REGISTRY if args.fusion else t4_batch.DUAL_REGISTRY
        if args.work:
            registry = t4_workload.REGISTRY
        require(inventory["registry"] == registry
                and inventory["6/cpu"] == t4_fresh.CPU, "unqualified kernel comparison")
    for exe in ("leanvm-sidecar", "leanvm-profiles"):
        inventory[exe] = fingerprint(lab.BIN/exe)
    if args.layout == "mixed":
        for kind in ("cpu", "cuda"):
            inventory["silver/"+kind] = fingerprint(root/"xmss/9"/kind/"xmss-worker")
    identity = dict(devices=devices, service=SERVICE, worker=revision, inventory=inventory)
    sources = {}
    if args.tune_from or args.plan:
        require(args.profile == "6" and (args.pack == "auto" or (args.candidate and args.sizes == [4096])),
                "only isolated v6 candidate comparisons can override packing")
        args.baseline = t4_policy.reference()
        require(fingerprint(Path(client.__file__)) == args.baseline["client_sha256"]
                and fingerprint(Path(cuda_fleet.__file__)) == args.baseline["fleet_sha256"], "wrong P1 client")
    if args.calibrated_4096:
        from t4_latency import choose
        args.plan, sources, selected = choose(args.tune_from, identity, args.baseline)
        args.lanes = 2
        print("selected", selected, flush=True)
    elif args.tune_from:
        args.lanes, sources = t4_policy.choose(args.tune_from, args.layout, args.sizes, identity, args.baseline)
        print("selected", args.lanes, "workers per EL device", flush=True)
    inputs = (home/"records/5718/batch-4096").read_bytes()
    require(len(inputs) == 4096*5718 and len(set(inputs[i:i+72] for i in range(0,len(inputs),5718))) == 4096,
            "expected 4096 distinct public records")
    if args.rc3_corpus:
        inputs = [*t4_fresh.batches(args.rc3_corpus), inputs]
        identity.update(corpus=t4_fresh.USERS, kernel_worker=t4_fresh.REVISION if args.sm75_worker else revision)
    if args.pipeline_worker:
        adapter = args.offset_client or args.pipeline_worker/"services/profiles/cuda_fleet.py"
        expected = t4_fresh.OFFSET_FLEET if args.offset_client else t4_fresh.PIPELINE_FLEET
        cuda_fleet = load_staged(adapter, expected)
        identity.update(kernel_worker=kernel, fleet_sha256=expected, precheck=2,
                        offset_ms=300 if args.offset_client else 0)
        os.environ["T4_PRECHECK"] = "2"
        if args.pack_root:
            os.environ["T4_PACK_ROOT"] = "1"
            identity.update(pack_root=True)
    if args.staged_client:
        cuda_fleet = load_staged(args.staged_client)
        identity.update(staged_fleet_sha256=STAGED_FLEET, prefixes=args.prefixes, root_order=args.root_order)
    result, silver, telemetry = observed(args, client, cuda_fleet, lab, root, inputs)
    require(devices == host(), "changed GPU mapping")
    require(inventory["registry"] == fingerprint(root/"cuda-qualified.json"), "registry changed")
    if args.batch:
        identity.update(batch=args.batch, batch_cards=args.batch_cards)
        if args.work:
            identity.update(work=args.work_stats)
        if args.fusion:
            identity.update(overlap=args.overlap)
    summary = dict(**identity, telemetry=telemetry, layout=args.layout, profile=args.profile,
                   resident=args.resident, registered=args.registered, calibration=sources,
                   lanes=args.lanes, packing=args.pack, samples=result, silver=silver)
    if args.plan:
        summary["host_plan"] = asdict(args.plan)
    with args.output.open("x") as f:
        json.dump(summary, f, indent=2)


if __name__ == "__main__":
    main()
