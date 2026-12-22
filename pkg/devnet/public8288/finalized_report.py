"""Match a closed Mode 1 replay to actual CUDA work on both ELs."""
import json
import hashlib
import re
import sys
from collections import Counter
from datetime import datetime
from pathlib import Path

import paired_report
from economic_report import operation, schedule
from publication import check_publication, peer_publication


def records(lines, tag):
    return [dict(item.split("=", 1) for item in line.split() if "=" in item)
            for line in lines if tag in line]


def reconcile(setup, rows, blocks, checkpoints, logs):
    if setup["mode"] != 1 or len(logs) != 2 or not blocks or not rows:
        raise ValueError("missing Mode 1 replay")
    epochs = [c["epoch"] for c in checkpoints]
    if (not epochs or epochs != list(range(2, epochs[-1]+1))
            or len({c["finalized"] for c in checkpoints}) != len(epochs)
            or epochs[-1]*8 <= blocks[-1]["slot"]):
        raise ValueError("incomplete finality")
    owners = {tx: r["batch"] for r in rows for tx in r["tx"]}
    if (any(r["batch"] != i or len(r["tx"]) != 16 for i, r in enumerate(rows))
            or len(owners) != len(rows)*16 or len(owners) != setup["users"]
            or Counter(t for b in blocks for t in b["transactions"]) != Counter(owners.keys())):
        raise ValueError("wrong finalized user set")
    peer = {tuple(m[1].split()) for line in logs[0] if "p0dep wrapper admitted" in line
            if (m := re.search(r'transactions="\[([^]]+)\]"', line))}
    if not all(tuple(r["tx"]) in peer for r in rows):
        raise ValueError("missing peer admission")
    builders = [records(log, "P0 builder timing") for log in logs]
    traces = [records(log, "P0 aggregation timing") for log in logs]
    subtrees = [records(log, "P3 verified subtree") for log in logs]
    accepted = [{r["blockHash"] for r in records(log, "engine_newPayload: accepted")} for log in logs]
    samples = []
    locations = [set() for _ in rows]
    for b in blocks:
        if (not all(b["block"] in seen for seen in accepted)
                or samples and b["slot"] <= samples[-1]["slot"]):
            raise ValueError("inconsistent block import")
        k = b["proof_sha256"]
        match = [(i, r) for i, items in enumerate(builders) for r in items
                 if r["proof_sha256"] == k and int(r["number"]) == b["number"]]
        if len(match) != 1:
            raise ValueError("ambiguous builder")
        i, timing = match[0]
        calls = [a for a in traces[i] if a["proof_sha256"] == k and a["success"] == "true"
                 and a.get("stage") != "recovery"]
        kind = "aggregate"
        if setup.get("paired") and setup.get("mixed") and len(calls) == 2:
            call, kind = paired_report.paired_trace(calls, subtrees[i], timing, len(b["transactions"]))
            calls = [call]
        elif setup.get("mixed") or setup.get("economic"):
            kind = operation(calls, b, rows)
        elif (len(calls) != 1 or calls[0]["ops"] != "AGG3" or int(calls[0]["trees"]) <= 0
                or calls[0]["small_cpu"] != "false" or int(calls[0]["uploaded"]) != 0):
            raise ValueError("expected proof-only CUDA recursion")
        origins = {owners[t] for t in b["transactions"]}
        for j in origins:
            locations[j].add(b["block"])
        n = len(b["transactions"])
        samples.append(dict(height=b["number"], slot=b["slot"], block=b["block"], producer=i+1,
                            sha256=k, signatures=n, groups=len(origins), size=b["size"],
                            saved=n*5646-b["size"], trees=int(calls[0]["trees"]),
                            builder_us=int(timing["total_us"]), aggregate_us=int(timing["aggregate_us"])))
        if setup.get("mixed") or setup.get("economic"):
            samples[-1]["operation"] = kind
    split = sum(len(group) > 1 for group in locations)
    combined = sum(x["groups"] > 1 for x in samples)
    if (not split and not setup.get("mixed")) or not combined:
        raise ValueError("expected cross-group selection and pruning")
    # Do not hide individual losses behind a positive aggregate byte count.
    by_size = {}
    for b in samples:
        row = by_size.setdefault(str(b["signatures"]), dict(blocks=0, nonpositive=0, saved_bytes=0))
        row["blocks"] += 1
        row["nonpositive"] += int(b["saved"] <= 0)
        row["saved_bytes"] += b["saved"]
    return dict(genesis=setup["genesis"], genesis_time=setup["genesis_time"], wave=setup["wave"],
                proof_economics=by_size,
                users=len(owners), epochs=epochs, finalized=checkpoints[-1]["finalized"],
                split_groups=split, combined_blocks=combined, raw_bytes=len(owners)*5646,
                proof_bytes=sum(b["size"] for b in blocks), blocks=samples)


def preload_roots(engines, genesis):
    """Require a locally checked 64-group root per EL before slot zero."""
    roots = []
    if len(engines) != 2:
        raise ValueError("missing preload peer")
    for logs in engines:
        ready = []
        for row in records(logs, "P1 prepared recursive selection"):
            if row["children"] != "64":
                continue
            stamp = datetime.fromisoformat(row["time"].replace("Z", "+00:00"))
            if stamp.tzinfo is None or stamp.timestamp() >= genesis:
                continue
            proof = row["proof_sha256"]
            calls = [x for x in records(logs, "P0 aggregation timing")
                     if x["proof_sha256"] == proof and x["success"] == "true"
                     and x["ops"] == "AGG3" and x["uploaded"] == "0"
                     and x["small_cpu"] == "false" and int(x["trees"]) > 0]
            if len(calls) == 1 and re.fullmatch("[0-9a-f]{64}", proof):
                ready.append(dict(sha256=proof, ready_ms=round((genesis-stamp.timestamp())*1000),
                                  calls=int(row["calls"]), trees=int(row["trees"]),
                                  elapsed_us=int(row["elapsed_us"])))
        if not ready:
            raise ValueError("unverified or late preload root")
        roots.append(ready[0])
    return roots


def check_gas(setup, raw):
    gas = setup["mixed_gas"]
    if (not setup.get("paired") or not setup.get("mixed") or gas not in (3000000, 3300000)
            or hashlib.sha256(raw).hexdigest() != setup["sha256"]["genesis.json"]
            or int(json.loads(raw)["gasLimit"], 16) != gas):
        raise ValueError("unbound gas control")


def check_staggered(setup, submissions, blocks):
    from batches import staggered_offset
    count = len(submissions)
    if (not setup.get("paired") or not setup.get("mixed") or setup.get("preload")
            or setup.get("staggered") is not True or not blocks or not count):
        raise ValueError("invalid staggered replay")
    for i, row in enumerate(submissions):
        offset = row["sent"]-setup["genesis_time"]-staggered_offset(i, count)
        if row["batch"] != i or len(row["tx"]) != 16 or not 0 <= offset < .75:
            raise ValueError("wrong staggered arrival")
    if any(b["saved"] <= 0 for b in blocks):
        raise ValueError("non-positive staggered proof savings")


def check_stream(setup, submissions, result):
    from batches import stream_offsets
    if not setup.get("paired") or not setup.get("mixed") or setup.get("preload") or setup["wave"] != 0:
        raise ValueError("invalid paired stream")
    if "staggered" in setup:
        check_staggered(setup, submissions, result["blocks"])
    offsets = stream_offsets(setup, len(submissions), 0)
    for i, (row, offset) in enumerate(zip(submissions, offsets)):
        # Check the original send, including RPC retries and admission stalls.
        lag = row["sent"]-(setup["genesis_time"]+offset)
        if row["batch"] != i or not 0 <= lag < .75:
            raise ValueError(f"wrong arrival at group {i}")
    latency = result["transaction_ms"]["sent_to_peer"]
    if latency["count"] != setup["users"] or latency["over_12s"] or latency["max"] > 12000:
        raise ValueError(f"peer wait limit exceeded or incomplete sample: {latency}")


def report(root):
    def data(name):
        return [json.loads(x) for x in (root/name).read_text().splitlines()]
    setup = json.loads((root/"setup.json").read_text())
    if "mixed_gas" in setup:
        check_gas(setup, (root/"genesis.json").read_bytes())
    engines = [(root/f"el{i}.log").read_text().splitlines() for i in (1, 2)]
    if setup.get("paired") and not (setup.get("scheduled") and setup.get("economic")):
        raise ValueError("missing paired prerequisites")
    submissions, canonical = data("submissions"), data("canonical")
    result = reconcile(setup, submissions, canonical, data("checkpoints"), engines)
    if ("staggered" in setup or "arrival_seed" in setup) and not (setup.get("mixed") and setup.get("paired")):
        raise ValueError("missing paired stream prerequisites")
    if setup.get("preload"):
        if not setup.get("scheduled") or result["users"] != 1024:
            raise ValueError("invalid preload setup")
        result["preload_roots"] = preload_roots(engines, setup["genesis_time"])
    if setup.get("scheduled"):
        beacons = [(root/f"bn{i}.log").read_text().splitlines() for i in (1, 2)]
        interval = result["blocks"]
        if setup.get("mixed") or setup.get("economic"):
            interval = schedule(setup, data("heights"), result["blocks"], engines)
            result["empty"] = [b for b in interval if "signatures" not in b]
        delays = check_publication(interval, beacons, engines)
        peer = peer_publication(interval, beacons, setup["genesis_time"])
        for block in interval:
            block["proposal_delay_ms"] = delays[block["slot"]]
            block.update(peer[block["slot"]])
        if setup.get("economic"):
            result["transaction_ms"] = paired_report.delays(setup["genesis_time"], submissions, canonical, interval)
        if setup.get("paired"):
            if setup.get("mixed"):
                check_stream(setup, submissions, result)
            paired_report.plans(interval, engines, setup["genesis_time"], submissions, canonical,
                                setup.get("reduced_tenants", ()))
            if setup.get("preload"):
                result["pair"] = paired_report.cold_pair(engines, result["preload_roots"])
    return result


if __name__ == "__main__":
    print(json.dumps(report(Path(sys.argv[1])), indent=2))
