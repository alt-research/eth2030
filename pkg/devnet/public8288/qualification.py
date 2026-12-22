"""Recompute a public Mode 1 summary from closed paired and Silver captures."""
import argparse
import base64
import hashlib
import json
import math
import re
import subprocess
import sqlite3
from datetime import datetime, timezone, timedelta
from pathlib import Path

import cuda_service
from tenant_binding import check_archive
from tenant_ops import load
from tenant_recovery import check_receipt
from finalized_report import report, records

CORPUS = Path(__file__).resolve().parents[2]/"research/public8288"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def sha(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def read(path):
    return load(path)


def silver_watch(lines, epoch, root):
    # The watcher can poll a closed forwarded port after the final snapshot.
    # Preserve every in-window line, including any malformed JSON or reset.
    resets = {"[Errno 54] Connection reset by peer", "[Errno 104] Connection reset by peer"}
    end = len(lines)
    while end and lines[end-1] in resets:
        end -= 1
    if end != len(lines):
        require(end, "no finality sample before shutdown")
        _, nodes = json.loads(lines[end-1])
        require(len(nodes) == 3 and all(
            len(n) == 7 and n[0] >= epoch*32 and n[2:5] == [epoch, root, "0"]
            and n[5] is False and n[6] is False for n in nodes
        ), "reset before healthy finality")
    require(not any(line in resets for line in lines[:end]), "in-window watcher reset")
    return lines[:end]


def silver(run, lab, evidence, slots):
    # Use the service's raw receipt, committee, VC and PTC reconciler.
    from cuda_audit import reconcile, check_finality, signing
    require(0 < slots <= 8128 and slots % 32 == 0, "invalid Silver range")
    result = reconcile(run, lab, evidence, slots, partial=True)
    end = slots//32+1
    lines = (run/"final-ledger").read_text().splitlines()
    require(len(lines) == end*32+1, "missing finalized Silver tail")
    roots = {}
    for i, line in enumerate(lines):
        n, root, _, _ = json.loads(line)
        require(n == i, "nonconsecutive Silver ledger")
        roots[n] = root
    watch = (run/"watch").read_text().splitlines()
    samples = silver_watch(watch, end, roots[end*32])
    epochs = check_finality(samples, roots, end-1)
    require(list(epochs) == list(range(2, end+1)), "incomplete Silver finality")
    checkpoints = sorted(int(p.name[6:]) for p in evidence.glob("guards*") if p.name[6:].isdigit())
    require(checkpoints and checkpoints[-1] == slots-1, "missing final signing snapshot")
    before = read(evidence/"guards")
    for n in checkpoints:
        require((run/f"ledger{n}").read_text().splitlines() == lines[:n+3], "changed inclusion prefix")
        current = read(evidence/f"guards{n}")
        signing(before, current, capacity=8192)
        before = current
    final = read(evidence/"final-guards")
    require(final["slot"] >= end*32 and before["slot"] >= slots-1, "signing snapshots predate finality")
    signing(before, final, capacity=8192)
    checks = signing(final, read(evidence/"stopped-guards"), capacity=8192)
    prior = (evidence/"prior-before").read_bytes()
    require(prior == (evidence/"prior-after").read_bytes() and int(prior.split()[0]) > 0,
            "changed prior signing history")
    duties = {(s, v) for s, v in read(run/"ptc.json") if 0 <= s < slots}
    require(len(duties) == result["duties"]["payload_publications"], "PTC publication mismatch")
    result.update(final_epoch=end, finalized=epochs[end], signing_records=checks["records"],
                  ptc_expected=len(duties), ledger_sha256=sha(run/"final-ledger"))
    return result


def genesis_validators(state):
    """Read only the minimal Gloas BLS registry in the pinned Public8288 SSZ shape."""
    # Version fields, Fulu/Gloas block header, two 64-entry root vectors,
    # historical-roots offset, Eth1Data, vote offset and deposit index.
    pos = (8+32+8+16) + 112 + 2*64*32 + 4+72+4+8
    # validators and balances are consecutive variable fields.
    start = int.from_bytes(state[pos:pos+4], "little")
    end = int.from_bytes(state[pos+4:pos+8], "little")
    # Lighthouse LegacyValidator::Wire, not the post-Orbit registry.
    width = 48+32+8+1+4*8
    require(pos+8 <= start < end <= len(state) and end-start == 32*width,
            "unexpected Public8288 genesis registry")
    keys = sorted(state[n:n+48] for n in range(start, end, width))
    require(len(set(keys)) == 32 and bytes(48) not in keys, "invalid genesis validator set")
    return keys


def validator_history(root, *, full_blocks=False):
    # Only consume stopped, checkpointed archives. An immutable SQLite URI
    # must never be used to inspect live WAL-backed data.
    identities, archives = set(), []
    validators = genesis_validators((root/"network/genesis.ssz").read_bytes())
    # run.py partitions the sorted keystore directory names exactly once.
    split = 16 if full_blocks else 23
    for index, expected in ((1, validators[:split]), (2, validators[split:])):
        path = root/f"vc{index}/validators/slashing_protection.sqlite"
        require(path.is_file() and not any(Path(str(path)+s).exists() for s in ("-wal", "-journal")),
                "need stopped checkpointed validator archive")
        db = sqlite3.connect(path.resolve().as_uri()+"?mode=ro&immutable=1", uri=True)
        try:
            require(db.execute("PRAGMA quick_check").fetchall() == [("ok",)], "invalid signing database")
            keys = set()
            for key, in db.execute("SELECT public_key FROM validators"):
                require(re.fullmatch("0x[0-9a-fA-F]{96}", key), "invalid validator key")
                keys.add(hashlib.sha256(bytes.fromhex(key[2:])).hexdigest())
            require(keys == {hashlib.sha256(v).hexdigest() for v in expected}
                    and not keys.intersection(identities), "signing database does not match genesis partition")
            require(not db.execute("SELECT 1 FROM validators v WHERE NOT EXISTS "
                                   "(SELECT 1 FROM signed_attestations a WHERE a.validator_id = v.id) LIMIT 1").fetchone(),
                    "validator without signing history")
            require(all(db.execute(f"SELECT 1 FROM {table} LIMIT 1").fetchone()
                        for table in ("signed_blocks", "signed_attestations")), "empty signing history")
            identities.update(keys)
        finally:
            db.close()
        archives.append(sha(path))
    return dict(validator_fingerprints=sorted(identities), database_sha256=archives)


def gpu_samples(evidence, start, end, layout="lab", *, direct=False):
    require(layout in ("lab", "gcp-t4", "gcp-t4-single"), "unknown GPU layout")
    cloud = layout != "lab"
    single = layout == "gcp-t4-single"
    zone = timezone.utc if cloud else timezone(timedelta(hours=8))
    hosts = (("el", ["Tesla T4"]*2), ("silver", ["Tesla T4"])) if cloud else (
        ("10.1.1.16", ["Tesla P40"]*2), ("10.1.1.80", ["NVIDIA GeForce RTX 2080 Ti"]))
    if single:
        hosts = (("t4", ["Tesla T4"]*3),)
    devices, identities = {}, {}
    for host, expected in hosts:
        path = evidence/("gpu-"+host)
        indices = [0, 1, 2 if direct else 3] if single else list(range(len(expected)))
        names = dict(zip(indices, expected))
        samples = {i: [] for i in indices}
        for line in path.read_text().splitlines():
            fields = line.split(", ")
            if cloud:
                stamp, index, name, busy, memory, uuid = fields
                require(re.fullmatch(r"GPU-[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}", uuid),
                        "missing GPU UUID")
                lane_id = (host, int(index))
                require(identities.setdefault(lane_id, uuid) == uuid, "GPU changed during capture")
            else:
                stamp, index, name, busy, memory = fields
            i = int(index)
            require(i in samples and name == names[i] and 0 <= int(busy) <= 100 and int(memory) >= 0,
                    "unexpected GPU telemetry")
            ts = datetime.strptime(stamp, "%Y/%m/%d %H:%M:%S.%f").replace(tzinfo=zone).timestamp()
            if start <= ts <= end:
                samples[i].append((ts, int(busy), int(memory)))
        for i, lane in samples.items():
            require(lane and lane[0][0]-start < 10 and end-lane[-1][0] < 10
                    and all(0 < b[0]-a[0] < 10 for a, b in zip(lane, lane[1:]))
                    and any(busy > 0 and memory > 0 for _, busy, memory in lane), "missing GPU activity or gap")
            label = f"{host} " if cloud else ""
            device = dict(samples=len(lane), peak_utilization=max(v[1] for v in lane),
                          peak_memory_mib=max(v[2] for v in lane), sha256=sha(path))
            if cloud:
                device["uuid_sha256"] = hashlib.sha256(identities[host, i].encode()).hexdigest()
            devices[f"{label}{names[i]} #{i}"] = device
    if cloud:
        require(len(set(identities.values())) == 3, "duplicate GPU")
    return devices


def validate_setup(setup):
    cuda_service.validate_capture(setup)
    require(setup.get("backend") == "cuda" and setup.get("session_control") is None
            and sorted(setup["sessions"]) == ["liv3", "pip3"], "expected the paired CUDA sessions")
    hashes = setup["sha256"]
    require(setup["profile"] == read(CORPUS/"profile.json")["profile"]
            and setup["service"] == cuda_service.AGGREGATE_SPEED
            and hashes["profile.json"] == sha(CORPUS/"profile.json")
            and hashes["v6.proof"] == sha(CORPUS/"fixtures/v6.proof"), "unexpected P0 profile or GPU bundle")
    if "cuda_worker" in setup:
        require(setup.get("capacity_policy") == "adaptive", "worker requires adaptive plan")
    reduced = setup.get("reduced_tenants")
    require((setup.get("capacity_policy") == "adaptive" and reduced == [])
            or ("capacity_policy" not in setup and reduced == [1, 2]
                and all(type(i) is int for i in reduced)), "unexpected paired capacity policy")
    require(all(setup.get(k) is True for k in ("paired", "scheduled", "economic", "mixed", "fresh_test_keys"))
            and setup["users"] == 32768 and setup["preload"] is False
            and setup["lookahead_ms"] == 3000
            and setup["wave"] == 0 and setup["mode"] == 1, "incomplete paired trial")
    require(re.fullmatch("[a-f0-9]{40}", setup["el_commit"]) and
            all(re.fullmatch("[a-f0-9]{64}", s) for s in [setup["groups_sha256"], *hashes.values()]),
            "missing binary identity")
    split = setup["cpu_split"]
    require(split["execution"] and split["consensus"] and not set(split["execution"]) & set(split["consensus"]),
            "overlapping CPU assignments")
    pattern = "irregular" if "arrival_seed" in setup else "staggered" if setup.get("staggered") else "sparse"
    if pattern == "irregular":
        require(setup["arrival_seed"] == "8288" and "staggered" not in setup, "wrong irregular control")
    require(re.fullmatch("0x[0-9a-f]{64}", setup["genesis_validators_root"]), "missing beacon genesis")
    require(setup["mixed_gas"] == (3000000 if pattern == "sparse" else 3300000), "unexpected gas control")
    return pattern


def check_corpus(path, root, setup):
    from batches import iter_groups
    require(sha(path) == setup["groups_sha256"], "changed input corpus")
    keys = bytes.fromhex(setup["public_keys"])
    submissions = (root/"submissions").read_text().splitlines()
    require(len(submissions) == len(setup["leaves"]) == 2048 and len(keys) == 2048*576,
            "missing corpus group")
    groups = iter_groups(path, 2048, extended=True, with_leaf=True, exact=True)
    for i, (public, ids, raw, leaf) in enumerate(groups):
        row = json.loads(submissions[i])
        require(row["batch"] == i and row["tx"] == ids and row["leaf"] == leaf == setup["leaves"][i]
                and public == keys[576*i:576*(i+1)] and hashlib.sha256(raw).hexdigest() == row["sha256"],
                f"different wrapper at group {i}")


def host_clock(path, start, end):
    from clock_trace import step_bounds
    rows = list(map(json.loads, path.read_text().splitlines()))
    require(rows and rows[0]["current"][1] <= start*10**9 and rows[-1]["current"][1] >= end*10**9,
            "clock trace outside trial")
    changes = []
    for last, row in zip(rows, rows[1:]):
        previous, current = row["previous"], row["current"]
        require(last["current"][0] <= previous[0] and 0 < current[0]-last["current"][0] < 12*10**9,
                "host clock coverage gap")
        lower, upper = step_bounds(previous, current)
        require(row["step_ns"] == [lower, upper], "wrong host clock step")
        if start*10**9 <= current[1] <= end*10**9 and (lower >= 5000000 or upper <= -5000000):
            changes.append(dict(time_ns=current[1], step_ns=[lower, upper]))
    return dict(changes=changes, sha256=sha(path))


def verify_sample(root, setup, result, workload, package):
    require(sha(workload) == setup["sha256"]["workload"] and
            sha(package) == read(CORPUS/"profile.json")["nuget_sha256"], "wrong verifier input")
    path = root/"sample.json"
    sample = read(path)
    require(set(sample) == {"multi", "first", "batches", "keys", "transactions", "proof", "deps", "commitment"}
            and sample["multi"] is True and base64.b64decode(sample["keys"], validate=True).hex() == setup["public_keys"],
            "unexpected replay input")
    digest = hashlib.sha256(base64.b64decode(sample["proof"], validate=True)).hexdigest()
    blocks = [b for b in result["blocks"] if b["sha256"] == digest and b["signatures"] >= 48
              and b["saved"] > 0 and b["operation"] == "aggregate"]
    require(len(blocks) == 1, "sample has no unique profitable aggregation")
    block = blocks[0]
    rows = [r for r in map(json.loads, (root/"canonical").read_text().splitlines()) if r["block"] == block["block"]]
    require(len(rows) == 1 and all(sample[k] == rows[0][k] for k in ("transactions", "first", "batches", "deps", "commitment")),
            "sample is not the finalized statement")
    # Only execute the explicitly supplied trusted local binary, never a
    # command or a filesystem path loaded from capture metadata.
    output = subprocess.run([workload.resolve(), "verify", package.resolve()], input=json.dumps(sample),
                            text=True, capture_output=True, timeout=60, check=True)
    require(output.stdout.splitlines() == [sample["commitment"]], "replay commitment mismatch")
    return dict(slot=block["slot"], block=block["block"], beacon_root=block["beacon_root"],
                proof_sha256=digest, commitment=sample["commitment"], sample_sha256=sha(path))


def timing(blocks, key):
    values = sorted(b[key] for b in blocks)
    require(values and all(math.isfinite(v) and v >= 0 for v in values), "bad timing")
    return dict(p95=values[math.ceil(len(values)*.95)-1], maximum=values[-1])


def adaptive_limits(group):
    limits = [b["plan"].get("unit_limit") for b in group]
    require(all(type(n) is int and n in (0, 2, 5) for n in limits)
            and 5 in limits, "missing adaptive full-capacity window")
    return dict(normal=limits.count(5), reduced=limits.count(2), probing=limits.count(0))


def summarize(result, setup, concurrent):
    pattern = validate_setup(setup)
    blocks = result["blocks"]
    require(concurrent["genesis"] <= result["genesis_time"] and
            result["genesis_time"]+4*result["epochs"][-1]*8 <= concurrent["genesis"]+2*concurrent["slots"],
            "Silver does not cover the EL trial")
    require(result["raw_bytes"] > result["proof_bytes"] > 0, "nonpositive net savings")
    tenants = {}
    for i in (1, 2):
        group = [b for b in blocks if b["producer"] == i]
        calls = [b for b in group if b["operation"] == "aggregate"]
        tenants[i] = dict(configured=setup["sessions"][i-1], blocks=len(group),
                          users=sum(b["signatures"] for b in group), aggregates=len(calls),
                          aggregate_us=timing(calls, "aggregate_us"), builder_us=timing(group, "builder_us"))
        if setup.get("capacity_policy") == "adaptive":
            tenants[i]["capacity_blocks"] = adaptive_limits(group)
    artifacts = ("el", "lighthouse", "workload", "profile.json")
    if "cuda_worker" in setup:
        artifacts += tuple(cuda_service.POLICY_HASHES)
    return dict(pattern=pattern, seed=setup.get("arrival_seed"), gas=setup["mixed_gas"],
                profile=setup["profile"], service=setup["service"], source=setup["el_commit"],
                binaries={k: setup["sha256"][k] for k in artifacts},
                corpus=setup["groups_sha256"], genesis=result["genesis"], genesis_time=result["genesis_time"],
                beacon_genesis=setup["genesis_validators_root"], users=result["users"],
                epochs=[2, result["epochs"][-1]], finalized=result["finalized"],
                tenants=tenants, proof_blocks=len(blocks), nonpositive_blocks=sum(b["saved"] <= 0 for b in blocks),
                signature_bytes=result["raw_bytes"], proof_bytes=result["proof_bytes"],
                savings_pct=round(100*(1-result["proof_bytes"]/result["raw_bytes"]), 3),
                sent_to_peer_ms=result["transaction_ms"]["sent_to_peer"],
                publication_ms=timing(blocks+result["empty"], "proposal_delay_ms"))


def check_handoffs(lines, producer, blocks, configured, tenant=None):
    """Match each partner handoff to one completed call and one payload, in log order."""
    published = {b["sha256"]: b for b in blocks if b["producer"] == producer and b["operation"] == "aggregate"}
    require(len(published) == sum(b["producer"] == producer and b["operation"] == "aggregate" for b in blocks),
            "duplicate published proof")
    completed, pending, seen, built = {}, set(), set(), set()
    for line in lines:
        if "P0 aggregation timing" in line:
            row = records([line], "P0 aggregation timing")[0]
            if row["stage"] == "final" and row["success"] == "true" and row["ops"] == "AGG3":
                digest = row["proof_sha256"]
                if digest in published:
                    require(digest not in completed and row["configured"] == configured
                            and row["session"] in ("LIV3", "PIP3") and row["small_cpu"] == "false"
                            and row["uploaded"] == row["restored"] == "0"
                            and row["local_hit"] == row["remote_hit"] == "false"
                            and int(row["trees"]) == published[digest]["trees"] > 0
                            and 0 < int(row["total_us"]) <= published[digest]["aggregate_us"] <= 5000000,
                            "ambiguous or mismatched CUDA aggregation")
                    completed[digest] = row
        elif "P8 paired handoff" in line:
            event = records([line], "P8 paired handoff")[0]
            digest = event["proof_sha256"]
            require(digest in completed and digest not in seen and event["success"] == "true"
                    and event["reason"] in ("dial", "unavailable")
                    and event["trees"] == completed[digest]["trees"]
                    and int(event["remaining_us"]) >= 1950000
                    and 0 < int(completed[digest]["total_us"]) <= int(event["elapsed_us"])
                    <= published[digest]["aggregate_us"]
                    and int(event["elapsed_us"]) < int(event["remaining_us"]), "unverified GPU handoff")
            pending.add(digest)
            seen.add(digest)
        elif "P0 builder timing" in line:
            build = records([line], "P0 builder timing")[0]
            digest = build["proof_sha256"]
            if digest in published:
                require(digest in completed and digest not in built
                        and int(build["number"]) == published[digest]["height"],
                        "unmatched or reordered builder payload")
                built.add(digest)
                pending.discard(digest)
    require(not pending and built == completed.keys() == published.keys(), "incomplete CUDA trace")
    if tenant is not None:
        tenant["effective_sessions"] = {mode: sum(c["session"] == mode for c in completed.values())
                                         for mode in ("PIP3","LIV3")}
    return len(seen)


def qualify(root, concurrent, workload, package, groups, clock, source, tenant_plan):
    setup = read(root/"setup.json")
    validate_setup(setup)
    check_archive(tenant_plan, setup["sessions"], setup.get("tenant_binding"),
                  legacy_cap=bool(setup["reduced_tenants"]), worker=setup.get("cuda_worker"))
    check_receipt(read(tenant_plan/"recovery.json"), setup["tenant_binding"], source)
    require(setup["el_commit"] == source, "different EL revision")
    require(sha(root/"network/config.yaml") == setup["sha256"]["config.yaml"] == sha(Path(__file__).with_name("config.yaml")),
            "different minimal network configuration")
    genesis = root/"network/genesis.ssz"
    with genesis.open("rb") as f:
        prefix = f.read(40)
    require(sha(genesis) == setup["sha256"]["genesis.ssz"]
            and int.from_bytes(prefix[:8], "little") == setup["genesis_time"]
            and "0x"+prefix[8:].hex() == setup["genesis_validators_root"], "unbound beacon genesis")
    check_corpus(groups, root, setup)
    result = report(root)
    summary = summarize(result, setup, concurrent)
    summary["tenant_binding"] = setup["tenant_binding"]
    summary["history"] = validator_history(root)
    summary["clock"] = host_clock(clock, result["genesis_time"], result["genesis_time"]+32*result["epochs"][-1])
    summary["sample"] = verify_sample(root, setup, result, workload, package)
    summary["handoffs"] = [check_handoffs((root/f"el{i}.log").read_text().splitlines(), i,
                                           result["blocks"], setup["sessions"][i-1], summary["tenants"][i]) for i in (1, 2)]
    summary["evidence"] = {k: sha(root/k) for k in ("setup.json", "genesis.json", "submissions", "canonical",
                            "heights", "checkpoints", "el1.log", "el2.log", "bn1.log", "bn2.log")}
    return summary


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for arg in ("run", "lab", "evidence", "workload", "package", "groups", "clock", "chain"):
        parser.add_argument(arg, type=Path)
    parser.add_argument("--slots", type=int, required=True)
    parser.add_argument("--source", required=True)
    parser.add_argument("--tenant-plan", type=Path, required=True)
    parser.add_argument("--gpu-layout", choices=("lab", "gcp-t4", "gcp-t4-single"), default="lab")
    args = parser.parse_args()
    concurrent = silver(args.run, args.lab, args.evidence, args.slots)
    summary = qualify(args.chain, concurrent, args.workload, args.package, args.groups, args.clock, args.source, args.tenant_plan)
    require((args.gpu_layout == "gcp-t4-single") ==
            (read(args.chain/"setup.json").get("cuda_worker") == cuda_service.T4_WORKER),
            "wrong layout for CUDA worker")
    summary["devices"] = gpu_samples(args.evidence, summary["genesis_time"],
                                     summary["genesis_time"]+32*summary["epochs"][-1], args.gpu_layout)
    if args.gpu_layout != "lab":
        summary["gpu_layout"] = args.gpu_layout
    print(json.dumps(dict(silver=concurrent, public8288=summary), indent=2, allow_nan=False))
