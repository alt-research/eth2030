"""Reconcile the private P0 log directory against its exact Silver voting window."""
import argparse
from datetime import datetime
import hashlib
import json
import math
from pathlib import Path
import re

from cuda_service import validate_capture


def require(valid, message):
    if not valid:
        raise ValueError(message)


def timestamp(stamp):
    # Go emits Z on UTC Linux hosts. Older Python versions require an offset.
    return datetime.fromisoformat(stamp.removesuffix("Z")+"+00:00" if stamp.endswith("Z") else stamp)


def cadence(values):
    require(len(values) >= 2 and all(math.isfinite(v) for v in values), "missing timestamps")
    gaps = [y-x for x,y in zip(values, values[1:])]
    require(min(gaps) > 0, "reversed or duplicate timestamp")
    return dict(max_ms=round(max(gaps)*1000, 3), reached_limit_after=[i+1 for i,g in enumerate(gaps) if g >= 5])


def checkpoint_gaps(checkpoints):
    epochs = [r["epoch"] for r in checkpoints]
    require(epochs and epochs[0] >= 2 and epochs == sorted(set(epochs))
            and len(set(r["finalized"] for r in checkpoints)) == len(epochs),
            "finality regression or repeated checkpoint")
    return sorted(set(range(2, epochs[-1]+1)).difference(epochs))


def window_cadence(series, start, stop):
    # Include both intervals that straddle a window edge.
    lo = max(i for i, t in enumerate(series) if t <= start)
    hi = next(i for i, t in enumerate(series) if t >= stop)
    result = cadence(series[lo:hi+1])
    result["reached_limit_after"] = [lo+i for i in result["reached_limit_after"]]
    return result


def accepted_times(log, blocks):
    # A duplicate newPayload after a retry cannot cover a slow import.
    observed = {}
    for stamp, number, digest in re.findall(
            r'time=(\S+) level=INFO msg="engine_newPayload: accepted" blockNumber=(\d+) blockHash=(0x[0-9a-f]{64})\b', log):
        key = (int(number), digest)
        observed.setdefault(key, timestamp(stamp).timestamp())
    keys = [(b["number"], b["block"]) for b in blocks]
    require(all(key in observed for key in keys), "missing canonical newPayload acceptance")
    return [observed[key] for key in keys]


def recursive_selection(block, logs, coordinator):
    # AGG3 replies have no LIV3 selection event. Require both the caller's
    # authenticated GPU digest and the exact built payload on that same EL.
    require(coordinator is not None, "missing coordinator evidence")
    tags = [(coordinator/f"client{i}.tag").read_text().strip() for i in (3, 4)]
    require(len(set(tags)) == 2 and all(re.fullmatch("[0-9a-f]{64}", t) for t in tags),
            "invalid builder tags")
    server = (coordinator/"server").read_text()
    digest = block["proof_sha256"]
    require(re.fullmatch("[0-9a-f]{64}", digest), "bad proof digest")
    for node, (log, tag) in enumerate(zip(logs, tags), 1):
        if not re.search(rf"^final seq=\d+ proof_sha256={digest} peer={tag}$", server, re.M):
            continue
        restored = [(timestamp(t).timestamp(), tx, old) for t, tx, old in re.findall(
            r'time=(\S+) level=INFO msg="restored public P0 transaction" hash=(0x[0-9a-f]{64}) origin=(0x[0-9a-f]{64})', log)
            if tx in block["transactions"] and old != block["block"]]
        for stamp, number, h, count in re.findall(
                r'time=(\S+) level=INFO msg="engine_forkchoiceUpdated: built payload" payloadID=\S+ blockNumber=(\d+) blockHash=(0x[0-9a-f]{64}) txCount=(\d+)\b', log):
            t = timestamp(stamp).timestamp()
            if (h == block["block"] and int(number) == block["number"]
                    and int(count) == len(block["transactions"]) and any(r[0] <= t for r in restored)):
                return t, node, 16 * len(block["transactions"])
    raise ValueError("unbound recursive builder proof")


def reconcile(root, expected, start, stop, coordinator=None):
    def rows(name):
        return [json.loads(line) for line in (root/name).read_text().splitlines()]
    meta = json.loads((root/"setup.json").read_text())
    pin = Path(__file__).resolve().parents[2]/"research/public8288/profile.json"
    validate_capture(meta)
    require(meta["sha256"]["profile.json"] == hashlib.sha256(pin.read_bytes()).hexdigest(),
            "profile mismatch")
    sends, blocks, checkpoints = map(rows, ("submissions", "canonical", "checkpoints"))
    require(0 < start < stop and len(sends) == expected and blocks and checkpoints, "incomplete capture")
    ids = [r["tx"] for r in sends]
    require(len(set(ids)) == len(set(r["signing"] for r in sends)) == expected, "repeated claim")
    positions = {tx:i for i,tx in enumerate(ids)}
    included = [x for b in blocks for x in b["transactions"]]
    require(len(included) == expected and set(included) == set(ids), "canonical transaction mismatch")
    for b in blocks:
        require(b["batches"] == [positions[x] for x in b["transactions"]], "wrong signing batch")
    epochs = [r["epoch"] for r in checkpoints]
    missing = checkpoint_gaps(checkpoints)
    require(blocks[-1]["slot"] < epochs[-1]*8, "last transaction not finalized")
    logs = [(root/f"el{i}.log").read_text() for i in (1,2)]
    admitted = set(re.findall(r'p0dep wrapper admitted" transactions=\[(0x[0-9a-f]{64})\]', logs[0]))
    require(admitted == set(ids), "missing or foreign P2P transaction")
    selected = {}
    for node, log in enumerate(logs, 1):
        for stamp, claims, digest in re.findall(
                r'time=(\S+) level=INFO msg="verified P0 sidecar selection" session=\w+ trees=\d+ claims=(\d+) proof_sha256=([0-9a-f]{64})', log):
            selected.setdefault(digest, []).append((timestamp(stamp).timestamp(), node, int(claims)))
    imports = {f"el{i}_accept": accepted_times(log, blocks) for i, log in enumerate(logs, 1)}
    for i,s in enumerate(sends):
        require(s.get("redelivered") is None or i >= 8 and s["redelivered"] == ids[i-8],
                "unexpected redelivery")
        require(i == s["batch"] and i//16 == s["nonce"] and s["sender"] == 2+i%16
                and 0 <= s["retries"] <= 15 and s["sent"] <= s["admitted"] < s["sent"]+5, f"bad admission {i}")
    times = []
    first = 0
    recursive = []
    builders = [0,0]
    for index, b in enumerate(blocks):
        require(b["first"] == first and b["transactions"] and 0 < b["size"] <= 1048576
                and b["number"] > 0, f"invalid block {first}")
        candidates = selected.get(b["proof_sha256"], [])
        if not candidates:
            candidates = [recursive_selection(b, logs, coordinator)]
            recursive.append(dict(slot=b["slot"], block=b["block"], proof_sha256=b["proof_sha256"],
                                  builder=candidates[0][1], transactions=b["transactions"]))
        require(candidates and all(n == len(b["transactions"])*16 for _,_,n in candidates), f"missing selection {first}")
        t, builder, _ = min(candidates)
        builders[builder-1] += 1
        first += len(b["transactions"])
        require(t >= max(sends[i]["sent"] for i in b["batches"]), "proof predates submission")
        require(all(t <= series[index] for series in imports.values()), "import predates selection")
        times.append(t)
    for field in ("block", "proof_sha256", "commitment", "deps"):
        require(len({b[field] for b in blocks}) == len(blocks), f"repeated {field}")
    sent = [r["sent"] for r in sends]
    slots = [meta["genesis_time"]+4*b["slot"] for b in blocks]
    traces = dict(submission=sent, admission=[r["admitted"] for r in sends],
                  selection=times, inclusion=slots, **imports)
    for name, series in traces.items():
        require(series[0] <= start and series[-1] >= stop, f"missing overlap {name}")
    return dict(network=meta, transactions=len(ids), signatures=16*len(ids), peer_admissions=len(admitted),
                nonce_retries=sum(r["retries"] for r in sends),
                redeliveries=[r["redelivered"] for r in sends if r.get("redelivered")],
                blocks=len(blocks), builders=builders, recursive=recursive, first_epoch=epochs[0], last_epoch=epochs[-1],
                missing_finalized_epochs=missing,
                last_finalized=checkpoints[-1]["finalized"], last_block=blocks[-1]["block"],
                inside_silver=dict(cadence={name: window_cadence(series, start, stop) for name, series in traces.items()},
                                   submissions=sum(start<=t<stop for t in sent),
                                   selections=sum(start<=t<stop for t in times),
                                   canonical_slots=sum(start<=t<stop for t in slots)),
                cadence={name: cadence(series) for name, series in traces.items()})


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("batches", type=int)
    parser.add_argument("start", type=int)
    parser.add_argument("stop", type=int)
    parser.add_argument("--coordinator", type=Path)
    args = parser.parse_args()
    summary = reconcile(args.root, args.batches, args.start, args.stop, args.coordinator)
    print(json.dumps(summary, indent=2))
    failed = [name for name, stat in summary["cadence"].items() if stat["reached_limit_after"]]
    if summary["missing_finalized_epochs"] or failed:
        parser.exit(1, f"P0 missing finalized epochs {summary['missing_finalized_epochs']}, "
                       f"cadence reached five seconds on {failed}\n")
