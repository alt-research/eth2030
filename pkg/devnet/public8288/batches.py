"""Replay proof-only user groups on an isolated, gas-constrained P0 chain."""
import base64
import hashlib
import json
import socket
import subprocess
import time
from concurrent.futures import ThreadPoolExecutor
from threading import Event
from urllib.error import HTTPError

from signed import wallet
from soak import observe, submit


def check_ports(offset):
    # A prior run can still be closing its checkpoint interval. Never use
    # its HTTP responses as readiness signals for the new processes.
    for i in (1, 2):
        for port in (28540+i, 28550+i, 30340+i, 25050+i, 29100+10*i):
            with socket.socket() as probe:
                probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
                probe.bind(("127.0.0.1", offset+port))


def require_running(*processes):
    for proc in processes:
        if proc.poll() is not None:
            raise RuntimeError(f"devnet child exited during startup: pid={proc.pid}")


def check_identity(genesis_file, genesis_time, beacons):
    # The first two BeaconState fields are fixed-width in the pinned
    # Gloas SSZ container. Anchor both beacon APIs to our local genesis.
    with genesis_file.open("rb") as f:
        prefix = f.read(40)
    if len(prefix) != 40 or int.from_bytes(prefix[:8], "little") != genesis_time:
        raise ValueError("invalid local beacon genesis")
    root = "0x"+prefix[8:].hex()
    if len(beacons) != 2 or any(int(b["genesis_time"]) != genesis_time or
                                b["genesis_validators_root"] != root for b in beacons):
        raise ValueError("wrong beacon genesis")


def wait_peer(wait, peers, connect):
    # An accepted add_peer only queues the dial. Discovery is disabled, so
    # reissue it on the same two nodes if the first dial never connects.
    for attempt in range(3):
        try:
            return wait(peers, seconds=10)
        except TimeoutError as exc:
            if attempt == 2:
                raise TimeoutError("no connected Mode 1 beacon peer") from exc
            connect()


def iter_groups(path, count, *, extended=False, with_leaf=False, exact=False):
    """Validate the signed corpus incrementally, in original order."""
    if count < 2 or count > (2048 if extended else 64) or count & (count - 1):
        raise ValueError("invalid group count or non-power of two")
    previous, seen = bytes(36), set()
    with path.open("rb") as f:
        for i in range(count):
            row = json.loads(f.readline(3 << 20))
            raw = base64.b64decode(row["wrapper"], validate=True)
            leaf = None
            if with_leaf:
                size = row["bytes"]
                if type(size) is not int or not 0 < size < len(raw):
                    raise ValueError("invalid proof length")
                leaf = hashlib.sha256(raw[-size:]).hexdigest()
            public = base64.b64decode(row["keys"], validate=True)
            ids = row["tx"]
            if (row["kind"] != "leaf" or row["first"] != 16*i or len(public) != 576
                    or len(ids) != 16 or ids != sorted(set(ids)) or seen.intersection(ids)
                    or any(len(x) != 66 or not x.startswith("0x") or len(bytes.fromhex(x[2:])) != 32 for x in ids)
                    or not 0 < len(raw) <= 2 << 20):
                raise ValueError("invalid leaf")
            for j in range(0, 576, 36):
                key = public[j:j+36]
                if key <= previous:
                    raise ValueError("duplicate, unordered or zero user")
                previous = key
            seen.update(ids)
            yield public, ids, raw, leaf
        if exact and f.read(1):
            raise ValueError("trailing corpus data")


def load_groups(path, count, *, extended=False, leaves=None):
    keys, groups = [], []
    for public, ids, raw, leaf in iter_groups(path, count, extended=extended, with_leaf=leaves is not None):
        keys.extend(public[j:j+36] for j in range(0, 576, 36))
        groups.append((ids, "0x"+raw.hex()))
        if leaves is not None:
            leaves.append(leaf)
    return keys, groups


def check_groups(base, keys, groups):
    manifest = dict(keys=base64.b64encode(b"".join(keys)).decode(), groups=[
        dict(ids=ids, wrapper=base64.b64encode(bytes.fromhex(raw[2:])).decode())
        for ids, raw in groups])
    subprocess.run([base/"workload", "check-groups"], input=json.dumps(manifest).encode(), check=True)


def scheduled_lookahead_ms(preload, *, paired_stream=False):
    # Leave one second for ingress, then reserve staging time after a
    # four-child merge. Keep single-route and preloaded controls unchanged.
    if paired_stream and not preload:
        return 3000
    # With a full tree the final request is a single prune. Leave 1.8 s
    # for the previous gossip envelope, cold persistence and head update.
    # Waves still need room for five unprepared origins.
    return 2200 if preload else 2650


def wave_size(value, count):
    if value == "mixed" and count >= 16:
        return 0
    if value not in ("2", "5") or int(value) > count:
        raise ValueError("expected two or five available Mode 1 groups per wave")
    return int(value)


def release_offset(batch, wave):
    if wave:
        return 8*(batch//wave)+.65
    # Every cycle includes a thin wave, a burst and two intermediate loads.
    # Leave sufficient time for all four wrappers to reach the other peer.
    cycle, pos = divmod(batch, 10)
    return 8*(4*cycle+sum(pos >= end for end in (1, 5, 7)))+.25


def staggered_offset(batch, count):
    """One narrow pair followed by a single, then the two wider waves.

    Keep all ten real leaves and the 32 s cycle. An eight-leaf tail is
    two full waves. Never silently drop or pad a short terminal wave.
    """
    if count < 10 or count % 10 not in (0, 8) or not 0 <= batch < count:
        raise ValueError("expected complete mixed cycles with an optional eight-leaf tail")
    cycle, pos = divmod(batch, 10)
    if cycle == count // 10:
        delta = 0 if pos < 4 else 12
    else:
        delta = (0, 4, 12, 20)[sum(pos >= end for end in (2, 3, 7))]
    return 32*cycle+delta+.25


def staggered_stream(value, paired, wave, count):
    if value is None:
        return False
    if value != "1" or not paired or wave != "mixed":
        raise ValueError("staggered arrivals require an explicit paired mixed replay")
    staggered_offset(0, count)
    return True


def irregular_offsets(seed, count):
    """Independent millisecond arrivals within the original mean load window."""
    if (not isinstance(seed, str) or not seed.isascii() or not seed.isdecimal()
            or len(seed) > 10 or not 0 < int(seed) < 2**32 or str(int(seed)) != seed
            or type(count) != int or not 16 <= count <= 2048 or count & (count-1)):
        raise ValueError("invalid irregular arrival seed or group count")
    # Fix all release times before the first submission. Slot phase, Builder
    # backlog and GPU speed cannot influence the next arrival.
    def offset(i):
        digest = hashlib.sha256(f"public8288/arrival/v1/{seed}/{i}".encode()).digest()
        return .25+(int.from_bytes(digest[:8], "big") % (3200*count))/1000
    return sorted(offset(i) for i in range(count))


# A separate laboratory workload. One full scheduled inventory can be
# prepared before genesis. A second, disjoint inventory arrives on a live head.
STRESS_GAS = 60_000_000


def stream_offsets(setup, count, wave):
    if "block_stress" in setup:
        if (setup["block_stress"] is not True or wave or count not in (64, 128)
                or not setup.get("paired") or not setup.get("mixed")
                or setup.get("preload") or any(k in setup for k in ("arrival_seed", "staggered", "mixed_gas"))):
            raise ValueError("block stress requires isolated paired inventories")
        if setup.get("stream"):
            # Both inventories hit a moving head, with no genesis preload.
            return [8.25]*64 + [24.25]*(count-64)
        return [-52.0]*64 + [8.25]*(count-64)
    if "arrival_seed" in setup:
        if (wave or not setup.get("paired") or not setup.get("mixed")
                or setup.get("preload") or "staggered" in setup):
            raise ValueError("irregular arrivals require a separate paired mixed run")
        return irregular_offsets(setup["arrival_seed"], count)
    if setup.get("staggered"):
        return [staggered_offset(i, count) for i in range(count)]
    if setup.get("preload"):
        return [-110]*count
    return [release_offset(i, wave) for i in range(count)]


def mixed_gas(value, *, paired, mixed):
    if value is None:
        return None
    if not paired or not mixed or value not in ("3000000", "3300000"):
        raise ValueError("gas control requires a paired mixed stream and a known gas limit")
    return int(value)


def allocate(genesis, keys, wave=2, *, gas=None):
    # At 30k proof gas plus the frame floor per user this forces a split
    # across slots even when all groups arrive together.
    if gas is not None and (wave != 0 or gas not in (3_000_000, 3_300_000)):
        raise ValueError("unexpected gas control")
    genesis["gasLimit"] = hex({0: gas or 3_000_000, 2: 1_400_000, 5: 2_060_000}[wave])
    for i, key in enumerate(keys):
        address = f"0x{0xa0000000+i:040x}"
        if address in genesis["alloc"]:
            raise ValueError("user conflicts with genesis")
        genesis["alloc"][address] = dict(balance="10000000000000000000", code=wallet(key))


def paced_reader(rpc, clock=time.monotonic, sleep=time.sleep):
    # Finality releases many receipts at once. Keep each observer below
    # the node's 100 RPC/s budget, with room for gossip and live submissions.
    next_read = {}

    def read(node, method, *args):
        if method not in ("eth_getTransactionReceipt", "eth_getBlockByNumber"):
            raise ValueError("observer only permits canonical reads")
        for attempt in range(5):
            delay = next_read.get(node, 0) - clock()
            if delay > 0:
                sleep(delay)
            next_read[node] = clock()+.015
            try:
                return rpc(node, method, *args)
            except HTTPError as exc:
                if exc.code != 429 or attempt == 4:
                    raise
                exc.close()
                sleep(.125*2**attempt)
    return read


def exercise(base, root, genesis, groups, keys, rpc, bodies, get, head, evidence, wave=2):
    offsets = stream_offsets(evidence, len(groups), wave)
    public = b"".join(keys)
    evidence.update(users=len(keys), public_keys=public.hex(), mode=1, wave=wave)
    (root/"setup.json").write_text(json.dumps(evidence, indent=2))
    done, abort = Event(), Event()
    rows = []
    with subprocess.Popen([base/"workload", "verify", base/"n.nupkg"],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as verifier:
        with ThreadPoolExecutor(1) as pool, (root/"submissions").open("x") as log:
            def audit_chain():
                if abort.wait(max(0, genesis-time.time())):
                    return
                observe(root, public, rows, paced_reader(rpc), bodies, get, head, done, abort,
                        verifier, multi=True, sample=root/"sample.json" if evidence.get("paired") and evidence.get("mixed") else None)
            audit = pool.submit(audit_chain)
            try:
                for batch, (ids, raw) in enumerate(groups):
                    target = genesis + offsets[batch]
                    while (remaining := target-time.time()) > 0:
                        time.sleep(min(.05, remaining))
                    if audit.done():
                        audit.result()
                        raise ValueError("observer stopped before producer")
                    sent = time.time()
                    retries = submit(rpc, raw, ids, time.monotonic()+.8)
                    admitted = time.time()
                    # Mode 1 carries its verified proof as the last RLP string.
                    # Bind it to the exact submitted bytes for zero-work reuse.
                    leaf = evidence.get("leaves", [None]*len(groups))[batch]
                    print(json.dumps(dict(batch=batch, tx=ids, sent=sent, admitted=admitted, leaf=leaf,
                                          retries=retries, sha256=hashlib.sha256(bytes.fromhex(raw[2:])).hexdigest())),
                          file=log, flush=True)
                    rows.extend(dict(tx=tx, batch=batch) for tx in ids)
                    print("admitted group", batch, admitted-genesis, flush=True)
                done.set()
                audit.result()
            finally:
                abort.set()
        verifier.stdin.close()
        if verifier.wait(timeout=10):
            raise ValueError("independent verifier exited")
    blocks = [json.loads(x) for x in (root/"canonical").read_text().splitlines()]
    owners = {row["tx"]: row["batch"] for row in rows}
    combined = sum(len({owners[tx] for tx in b["transactions"]}) > 1 for b in blocks)
    split = sum(len({b["block"] for b in blocks if set(ids).intersection(b["transactions"])}) > 1
                for ids, _ in groups)
    if not combined or (not split and wave):
        raise ValueError(("missing cross-group recursion or pruning", combined, split))
    print("finalized users", len(rows), "combined blocks", combined, "split groups", split, flush=True)
