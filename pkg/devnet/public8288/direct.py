"""Four or eight live public inventories. Include queueing and proving in first-send latency."""
import base64
import hashlib
import json
from threading import Event
from contextlib import ExitStack
from publication import peer_publication
from finalized_report import records
import socket
import subprocess
import time
from concurrent.futures import Future, ThreadPoolExecutor

from soak import canonical, check_block


def read_keys(path):
    if path.stat().st_size != 4096*(36+5646):
        raise ValueError("expected 4096 signed users")
    with path.open("rb") as f:
        keys = [f.read(36) for _ in range(4096)]
    if keys != sorted(set(keys)) or keys[0] == bytes(36):
        raise ValueError("bad direct keys")
    return keys


def prefix(group):
    if len(group) != 64 or any(not 0 < len(raw) <= 2 << 20 for raw in group):
        raise ValueError("invalid local Mode 1 inventory")
    if sum(map(len, group))+260 >= 16 << 20:
        raise ValueError("local inventory exceeds byte limit")
    return b"PB01"+b"".join(len(raw).to_bytes(4, "big")+raw for raw in group)


def submit(path, data, proof=None):
    with socket.socket(socket.AF_UNIX) as conn:
        conn.settimeout(9)
        conn.connect(str(path))
        conn.sendall(data)
        if proof is not None:
            conn.sendall(proof.result(timeout=8))
        conn.shutdown(socket.SHUT_WR)
        reply = conn.makefile("rb").read(1024)
        if reply != b"ok":
            raise ValueError(("direct admission", path, reply))
        return time.monotonic()


def audit(base, keys, rows, observed, rpc, bodies, get):
    result = []
    with subprocess.Popen([base/"workload", "verify", base/"n.nupkg"],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as verifier:
        for n, (h, ids, elapsed) in sorted(observed.items()):
            blocks = [canonical(i, ids[0], rpc, bodies, get) for i in (1, 2)]
            b = blocks[0]
            if (not b or b != blocks[1] or b["number"] != n or b["block"] != h
                    or ids != b["transactions"]):
                raise ValueError("reorg during observation")
            receipts = {}
            for i in (1, 2):
                items = rpc(i, "eth_getBlockReceipts", hex(n))
                if [x["transactionHash"] for x in items] != ids:
                    raise ValueError("receipt order")
                receipts[i] = dict(zip(ids, items))
            def cached(i, method, tx):
                if method != "eth_getTransactionReceipt":
                    raise ValueError(method)
                return receipts[i][tx]
            if set(ids) != {r["tx"] for r in rows[len(result)*1024:][:1024]}:
                raise ValueError("wrong cohort in finalized payload")
            checked = check_block(b, 0, keys, rows, cached, bodies, get, verifier, multi=True)
            result.append(dict(number=n, hash=h, slot=b["slot"], count=len(ids), wait=elapsed,
                               proof_bytes=checked["size"], digest=checked["proof_sha256"]))
        verifier.stdin.close()
        if verifier.wait(timeout=5):
            raise ValueError("proof audit failed")
    return result


def choose_window(duties, owners, count=4):
    """Prefer alternating producers, then the earliest mixed window."""
    if count not in (4, 8):
        raise ValueError("unsupported inventory count")
    options = []
    for slot in range(4, 17-count):
        nodes = [owners.get(duties.get(k)) for k in range(slot, slot+count)]
        if set(nodes) == {1, 2}:
            changes = sum(a != b for a, b in zip(nodes, nodes[1:]))
            options.append((-changes, slot, nodes))
    if not options:
        raise ValueError("no complete window with both proposers")
    return min(options)[1:]


def reconcile(root, blocks, genesis, observed, sent, schedule):
    logs = [(root/f"el{i}.log").read_text().splitlines() for i in (1, 2)]
    beacons = [(root/f"bn{i}.log").read_text().splitlines() for i in (1, 2)]
    for lines in logs:
        admissions = records(lines, "public bundle admission")
        if len(admissions) != len(blocks) or any(a.get("result") != "ok" for a in admissions):
            raise ValueError("incomplete bundle admission")
        if any("P1 optional proof unavailable" in x or "p0dep admission retry exhausted" in x for x in lines):
            raise ValueError("missed scheduling deadline or exhausted peer retry")
    for b, expected in zip(blocks, schedule, strict=True):
        b["producer"] = expected
        hits = [r for r in records(logs[expected-1], "P0 builder timing")
                if r["proof_sha256"] == b["digest"] and int(r["number"]) == b["number"]]
        if len(hits) != 1 or not 0 <= int(hits[0]["aggregate_us"]) <= 5_000_000:
            raise ValueError("missing, duplicate or late Builder proof")
        b["aggregate_us"] = int(hits[0]["aggregate_us"])
    samples = peer_publication(blocks, beacons, genesis)
    for b in blocks:
        b.update(samples[b["slot"]])
        ids = observed[b["number"]][1]
        arrival = 4*b["slot"] + b["peer_envelope_import_ms"]/1000
        b["peer_wait"] = max(arrival-sent[tx] for tx in ids)
        if not 0 <= b["peer_wait"] <= 12:
            raise ValueError("late peer envelope")
    return [[int(r["elapsed_us"]) for r in records(lines, "public bundle admission")] for lines in logs]


def validate(blocks, epoch, count=4):
    if (count not in (4, 8) or len(blocks) != count or any(b["count"] != 1024 or not 0 <= b["wait"] <= 12
                               or b["slot"] >= epoch*8 for b in blocks)
            or any(b["slot"] != a["slot"]+1 or b["number"] != a["number"]+1
                   for a, b in zip(blocks, blocks[1:]))):
        raise ValueError(("direct run missed target", blocks, epoch))


def exercise(base, root, genesis, keys, rpc, bodies, get, head, evidence, corpus, flags, third, groups=None):
    def flag(s):
        return flags[flags.index("--public8288."+s)+1]
    count = len(keys)//1024
    if len(keys) not in (4096, 8192) or count == 8 and not groups:
        raise ValueError("unsupported direct inventory")
    public = b"".join(keys)
    evidence.update(users=len(keys), public_keys=public.hex())
    (root/"setup.json").write_text(json.dumps(evidence, indent=2))
    headers = [prefix(groups[i:i+64]) for i in range(0, count*64, 64)] if groups else []
    start = time.monotonic() + genesis-time.time()
    rows, observed, received, sent = [], {}, set(), {}
    offer_times, preparation = {}, []
    stopped = Event()

    def monitor():
        n = 1
        while not stopped.is_set() and time.monotonic() < start+(first+count)*4+3:
            a = rpc(1, "eth_getBlockByNumber", hex(n), False)
            b = rpc(2, "eth_getBlockByNumber", hex(n), False) if a else None
            if not b:
                time.sleep(.08)
                continue
            if a["hash"] != b["hash"] or a["transactions"] != b["transactions"]:
                raise ValueError("live divergence")
            ids = a["transactions"]
            if ids:
                now = time.monotonic()
                if len(ids) != len(set(ids)) or received.intersection(ids):
                    raise ValueError("duplicate live inclusion")
                received.update(ids)
                observed[n] = a["hash"], ids, max(now-sent[x] for x in ids)
                print("both ELs", n, len(ids), observed[n][2], flush=True)
                if len(received) == len(keys):
                    return
            n += 1
        raise TimeoutError(("live inclusion", len(received)))

    def pause(target):
        time.sleep(max(0, target-time.monotonic()))

    cmd = [base/"workload", "recursive" if evidence["mode"] else "direct", corpus, base/"n.nupkg", flag("region"),
           flag("socket"), flag("pair-socket"), third]
    with subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE) as proc, \
            ThreadPoolExecutor(6) as pool, ExitStack() as cleanup, (root/"submissions").open("x") as log:
        cleanup.callback(stopped.set)
        warm_us = json.loads(proc.stdout.readline())["ready_us"]
        print("three GPU readiness us", warm_us, flush=True)
        pause(start+.35)
        owners = {p.name.lower(): i for i in (1, 2) for p in (root/f"vc{i}/validators").glob("0x*")}
        duties = {int(row["slot"]): row["pubkey"].lower() for epoch in (0, 1)
                  for row in get(1, "validator/duties/proposer/"+str(epoch))}
        first, schedule = choose_window(duties, owners, count)
        print("target slot", first, "producers", schedule, flush=True)
        # The workload is open-loop. Charge queued jobs from their scheduled
        # offer even when the previous response is still being transmitted.
        offsets = [(first-3+i)*4+2.5 for i in range(count)]
        pending = []
        proofs = [Future() for _ in offsets]
        for proof in proofs:
            cleanup.callback(proof.cancel)
        def offer():
            for i, offset in enumerate(offsets):
                if stopped.wait(max(0, start+offset-time.monotonic())):
                    return
                proc.stdin.write(b"1")
                proc.stdin.flush()
                if headers:
                    pending.extend(pool.submit(submit, root/f"direct-{j}.sock", headers[i], proofs[i])
                                   for j in (1, 2))
        watch = pool.submit(monitor)
        offers = pool.submit(offer)
        for i, offset in enumerate(offsets):
            t = start+offset
            job = json.loads(proc.stdout.readline())
            blob = base64.b64decode(job["Bundle"], validate=True)
            elapsed = time.monotonic()-t
            print("cold service us", i, job["ServiceUS"], flush=True)
            preparation.append(dict(service_us=job["ServiceUS"], leaf_us=job["LeafUS"], root_us=job["RootUS"], offer_to_ready_s=elapsed,
                                    bundle_sha256=hashlib.sha256(blob).hexdigest()))
            print("bundle GPU", i, job["LeafUS"], job["RootUS"], elapsed, flush=True)
            for ids in job["IDs"]:
                for tx in ids:
                    if tx in sent:
                        raise ValueError("duplicate input")
                    sent[tx] = t
                    offer_times[tx] = offset
                    rows.append(dict(tx=tx))
                print(json.dumps(dict(batch=len(rows)//16-1, tx=ids, sent=genesis+t-start)),
                      file=log, flush=True)
            # Avoid racing the preceding proposal. Verification of the next
            # inventory can overlap execution, but installation waits for room.
            pause(t+3.75)
            if headers:
                proofs[i].set_result(blob)
            else:
                pending.extend(pool.submit(submit, root/f"direct-{j}.sock", blob) for j in (1, 2))
            print("bundle", i, hashlib.sha256(blob).hexdigest(), flush=True)
        offers.result()
        for task in pending:
            task.result()
        watch.result()
        if proc.wait(timeout=5) or len(sent) != len(keys) or received != set(sent):
            raise ValueError("incomplete direct run")
    checkpoints = []
    while time.monotonic() < start+178:
        a, b = head(1), head(2)
        if a["epoch"] and (a["epoch"], a["finalized"]) == (b["epoch"], b["finalized"]):
            if not checkpoints or a["epoch"] > checkpoints[-1]["epoch"]:
                checkpoints.append(a)
                print("finality", a, flush=True)
            if len(checkpoints) >= 2 and a["epoch"] >= 2:
                break
        time.sleep(.8)
    else:
        raise TimeoutError("Lighthouse finality")
    blocks = audit(base, public, rows, observed, rpc, bodies, get)
    validate(blocks, checkpoints[-1]["epoch"], count)
    if blocks[0]["slot"] != first:
        raise ValueError("unexpected inclusion slot")
    admissions = reconcile(root, blocks, genesis, observed, offer_times, schedule)
    result = dict(mode=evidence["mode"], source=evidence["el_commit"], warm_us=warm_us,
                  blocks=blocks, checkpoints=checkpoints, preparation=preparation,
                  offsets=offsets, admissions_us=admissions)
    (root/"direct.json").write_text(json.dumps(result, indent=2))
    print("verified direct blocks", blocks, flush=True)
