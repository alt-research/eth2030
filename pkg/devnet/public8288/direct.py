"""Four live public inventories. Include queueing and proving in first-send latency."""
import base64
import hashlib
import json
import socket
import subprocess
import time
from concurrent.futures import ThreadPoolExecutor

from soak import canonical, check_block


def read_keys(path):
    if path.stat().st_size != 4096*(36+5646):
        raise ValueError("expected 4096 signed users")
    with path.open("rb") as f:
        keys = [f.read(36) for _ in range(4096)]
    if keys != sorted(set(keys)) or keys[0] == bytes(36):
        raise ValueError("bad direct keys")
    return keys


def submit(path, data):
    with socket.socket(socket.AF_UNIX) as conn:
        conn.settimeout(6)
        conn.connect(str(path))
        conn.sendall(data)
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
            checked = check_block(b, 0, keys, rows, cached, bodies, get, verifier, multi=True)
            result.append(dict(number=n, hash=h, slot=b["slot"], count=len(ids), wait=elapsed,
                               proof_bytes=checked["size"], digest=checked["proof_sha256"]))
        verifier.stdin.close()
        if verifier.wait(timeout=5):
            raise ValueError("proof audit failed")
    return result


def validate(blocks, epoch):
    if (len(blocks) != 4 or any(b["count"] != 1024 or b["wait"] > 12 or b["wait"] < 0
                               or b["slot"] >= epoch*8 for b in blocks)
            or any(b["slot"] != a["slot"]+1 or b["number"] != a["number"]+1
                   for a, b in zip(blocks, blocks[1:]))):
        raise ValueError(("direct run missed target", blocks, epoch))


def exercise(base, root, genesis, keys, rpc, bodies, get, head, evidence, corpus, flags, third):
    def flag(s):
        return flags[flags.index("--public8288."+s)+1]
    public = b"".join(keys)
    evidence.update(users=len(keys), public_keys=public.hex(), mode=0)
    (root/"setup.json").write_text(json.dumps(evidence, indent=2))
    start = time.monotonic() + genesis-time.time()
    rows, observed, received, sent = [], {}, set(), {}

    def monitor():
        n = 1
        while time.monotonic() < start+36:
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
                if len(received) == 4096:
                    return
            n += 1
        raise TimeoutError(("live inclusion", len(received)))

    def pause(target):
        time.sleep(max(0, target-time.monotonic()))

    cmd = [base/"workload", "direct", corpus, base/"n.nupkg", flag("region"),
           flag("socket"), flag("pair-socket"), third]
    with subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE) as proc, \
            ThreadPoolExecutor(3) as pool, (root/"submissions").open("x") as log:
        if json.loads(proc.stdout.readline()) != "ready":
            raise RuntimeError("prover not ready")
        pause(start+2)
        watch = pool.submit(monitor)
        pending = []
        for i in range(4):
            pause(start+2.75+4*i)
            # Count from the scheduled offer even if the preceding GPU job overran.
            t = start+2.75+4*i
            if i == 0 and time.monotonic()-t > .5:
                raise TimeoutError("late start")
            proc.stdin.write(b"1")
            proc.stdin.flush()
            job = json.loads(proc.stdout.readline())
            blob = base64.b64decode(job["Bundle"], validate=True)
            print("direct GPU", i, job["LeafUS"], job["RootUS"], time.monotonic()-t, flush=True)
            for ids in job["IDs"]:
                for tx in ids:
                    if tx in sent:
                        raise ValueError("duplicate input")
                    sent[tx] = t
                    rows.append(dict(tx=tx))
                print(json.dumps(dict(batch=len(rows)//16-1, tx=ids, sent=genesis+t-start)),
                      file=log, flush=True)
            # Avoid racing the preceding proposal. Verification of the next
            # inventory can overlap execution, but installation waits for room.
            pause(start+6.5+4*i)
            pending.extend(pool.submit(submit, root/f"direct-{j}.sock", blob) for j in (1, 2))
            print("bundle", i, hashlib.sha256(blob).hexdigest(), flush=True)
        for task in pending:
            task.result()
        watch.result()
        if proc.wait(timeout=5) or len(sent) != 4096 or received != set(sent):
            raise ValueError("incomplete direct run")
    checkpoints = []
    while time.monotonic() < start+165:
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
    (root/"direct.json").write_text(json.dumps(dict(blocks=blocks, checkpoints=checkpoints), indent=2))
    validate(blocks, checkpoints[-1]["epoch"])
    print("verified direct blocks", blocks, flush=True)
