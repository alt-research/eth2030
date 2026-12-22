"""Cross-check P3 background work, foreground plans and transaction latency."""
import math
import re
from datetime import datetime

from economic_report import rows


def micros(row):
    stamp = datetime.fromisoformat(row["time"].replace("Z", "+00:00"))
    if stamp.tzinfo is None:
        raise ValueError("missing time zone")
    return round(stamp.timestamp()*1e6)


def paired_trace(calls, subtrees, timing, count):
    """Bind one prepared pair and one foreground call to a single proof."""
    if len(calls) != 2:
        raise ValueError("ambiguous paired trace")
    key = timing["proof_sha256"]
    nodes = [n for n in subtrees if n["proof_sha256"] == key]
    if (len(nodes) != 1 or int(nodes[0]["inputs"]) != 2 or int(nodes[0]["claims"]) != count
            or count != 32 or any(x["proof_sha256"] != key or x["small_cpu"] != "false"
                                  or x["uploaded"] != "0" for x in calls)):
        raise ValueError("unbound prepared pair")
    node = nodes[0]
    first, last = calls
    if any("job" in event for event in (first, last, node)):
        # A later background cache hit reverses the usual prepare/final order.
        prep, final = (last, first) if node["cached"] == "true" else (first, last)
        if (not re.fullmatch(r"[1-9][0-9]*", node.get("job", ""))
                or prep.get("stage") != "prepare" or prep.get("job") != node["job"]
                or final.get("stage") != "final" or final.get("job") != "0"
                or any(x.get("preempted") != "false" for x in calls)):
            raise ValueError("prepared pair job mismatch")
    if (first["ops"] != "AGG3" or int(first["trees"]) <= 0
            or last["ops"] != '""' or int(last["trees"]) != 0
            or micros(first) >= micros(last)):
        raise ValueError("expected one CUDA aggregation and one reuse")
    # The tree may consume a result already produced in the foreground.
    # Never attribute such a later cache hit to the earlier build.
    if node["cached"] == "true":
        if (last.get("local_hit") != "true" or node["trees"] != "0"
                or not micros(first) <= micros(timing) < micros(last) <= micros(node)):
            raise ValueError("invalid post-build cache hit")
        return first, "aggregate"
    if (node["cached"] != "false" or node["trees"] != first["trees"]
            or not micros(first) <= micros(node) < micros(last) <= micros(timing)):
        raise ValueError("invalid verified subtree reuse")
    return last, "verified_subtree"


def cold_pair(engines, roots):
    """Strict 64-leaf cold trial. Degraded repairs are a separate outcome."""
    if len(engines) != 2 or len(roots) != 2:
        raise ValueError("need both cold preparations")
    bounds, lanes = [], []
    for lines, root in zip(engines, roots):
        prep = rows(lines, "P3 preparation")
        nodes = rows(lines, "P3 verified subtree")
        failures = rows(lines, "P3 subtree failed")
        recovery = None
        if len(prep) == 2:
            # Deliberate two-route outage. Both lanes must fail without
            # producing any work, then one fresh snapshot may be retried.
            failed, prep = prep[0], prep[1:]
            lost, failures = failures[:2], failures[2:]
            recovery = (micros(prep[0])-int(prep[0]["elapsed_us"])
                        -int(prep[0]["wait_us"])-micros(failed))
            if (failed["success"] != "false" or failed["children"] != "64"
                    or failed["compacted"] != "64" or failed["trees"] != "0"
                    or failed["calls"] != "2" or recovery < 29999000
                    or {(x["lane"], x["index"]) for x in lost} != {("0", "0"), ("1", "1")}
                    or any(micros(x) > micros(failed) for x in lost)):
                raise ValueError("invalid two-route outage recovery")
            bounds.append((micros(failed)-int(failed["elapsed_us"]), micros(failed)))
        if len(prep) != 1 or len(nodes) != 5:
            raise ValueError("incomplete cold trial")
        p = prep[0]
        elapsed, wait = int(p["elapsed_us"]), int(p["wait_us"])
        start, end = micros(p)-elapsed, micros(p)
        bounds.append((start, end))
        if (p["success"] != "true" or p["children"] != "64" or p["compacted"] != "64"
                or int(p["calls"]) != root["calls"] or root["calls"] != 5+len(failures)
                or not 0 < root["elapsed_us"] <= elapsed or wait < 0
                or root["trees"] != int(p["trees"]) or int(p["trees"]) != sum(int(n["trees"]) for n in nodes)):
            raise ValueError("inconsistent cold counters")
        by_index = {int(n["index"]): n for n in nodes}
        if set(by_index) != set(range(-1, 4)) or by_index[-1]["proof_sha256"] != root["sha256"]:
            raise ValueError("missing subtree or wrong join")
        traces = rows(lines, "P0 aggregation timing")
        spans = []
        if len({n["proof_sha256"] for n in nodes}) != 5:
            raise ValueError("duplicate cold proof")
        for i in range(-1, 4):
            node = by_index[i]
            lane, digest = int(node["lane"]), node["proof_sha256"]
            finish = micros(node)
            begin = finish-int(node["elapsed_us"])
            calls = [c for c in traces if c["proof_sha256"] == digest and c["success"] == "true"
                     and c["ops"] == "AGG3" and c["uploaded"] == "0" and c["small_cpu"] == "false"
                     and c["trees"] == node["trees"] and begin-1000 <= micros(c) <= finish+1000]
            if (lane not in (0, 1) or len(calls) != 1 or node["cached"] != "false"
                    or not re.fullmatch("[0-9a-f]{64}", digest) or int(node["trees"]) <= 0
                    or (int(node["inputs"]), int(node["claims"])) != ((16, 256) if i >= 0 else (4, 1024))
                    or not start-1000 <= begin < finish <= end):
                raise ValueError("unbound CUDA result")
            if i == -1:
                join, collector = begin, lane
            else:
                spans.append((lane, begin, finish))
        # Millisecond log timestamps have +/- 1 ms quantization.
        if max(b for _, _, b in spans) > join+1000:
            raise ValueError("early join")
        overlap = sum(max(0, min(b, d)-max(a, c)) for l, a, b in spans if l == 0
                      for m, c, d in spans if m == 1)
        if failures:
            if (len(failures) != 1 or failures[0]["lane"] != "1" or failures[0]["index"] != "1"
                    or any(l for l, _, _ in spans) or lane):
                raise ValueError("unexpected degraded route")
        elif not overlap or any(int(by_index[j]["lane"]) != j % 2 for j in range(4)) or collector:
            raise ValueError("missing two-lane execution")
        lanes.append(dict(wait_us=wait, elapsed_us=elapsed, overlap_us=overlap,
                          repairs=len(failures), root_lane=collector))
        if recovery is not None:
            lanes[-1]["retry_delay_us"] = recovery
    ordered = sorted(bounds)
    if any(a[1] > b[0]+1000 for a, b in zip(ordered, ordered[1:])):
        raise ValueError("overlapping host leases")
    return lanes


def plans(interval, engines, genesis, submissions=(), canonical=(), reduced=()):
    arrivals = {tx: (r["batch"], r["sent"]) for r in submissions for tx in r["tx"]}
    payloads = {b["block"]: b["transactions"] for b in canonical}
    logs = [rows(lines, "P3 wait policy") for lines in engines]
    for b in interval:
        plan = b["plan"]
        if not plan["pool"]:
            continue
        opts = [x for x in logs[b["producer"]-1] if int(x["timestamp"]) == genesis+4*b["slot"]]
        if len(opts) != 1:
            raise ValueError("missing or duplicate wait policy")
        kept, due, oldest = (int(opts[0][k]) for k in ("kept", "due_selected", "oldest_due_ms"))
        limit = int(opts[0].get("unit_limit", "5"))
        target = int(opts[0].get("wait_target_ms", "8000"))
        if "wait_target_ms" in opts[0]:
            # The Go timer starts before scanning the pool. Bound its start
            # by the observed selection duration and log quantization.
            lead = int(opts[0]["timestamp"])*1000 - micros(opts[0])/1000
            delay = plan["planning_us"]/1000
            reserve = int(opts[0].get("reserve_ms", "750"))
            if reserve not in (750, 1250, 2000):
                raise ValueError("unrecognized wait reserve")
            floor = 3000 if reserve == 2000 else 4000
            if not floor <= target <= 8000 or not 0 < lead <= 4000 or not (
                    max(floor, 8000-reserve-lead-delay)-3 <= target <= max(floor, 8000-reserve-lead)+3):
                raise ValueError("inconsistent projected wait")
            if due:
                included = payloads[b["block"]]
                eligible = sum(arrivals[tx][1] <= micros(opts[0])/1e6-target/1000+.001 for tx in included)
                if due > eligible:
                    raise ValueError("too few due transactions in payload")
            plan.update(wait_target_ms=target)
        early = int(opts[0].get("early_origins", "0"))
        youngest = int(opts[0].get("youngest_early_ms", "0"))
        if (early != plan.get("early_origins", 0) or not early and youngest
                or b["producer"] in reduced and limit > 2):
            raise ValueError("inconsistent tenant policy")
        split = opts[0].get("gas_split") == "true"
        if split != plan.get("gas_split", False):
            raise ValueError("split policy mismatch")
        if split:
            required = int(opts[0]["gas_required"])
            gas = int(opts[0]["gas_limit"])
            included = payloads[b["block"]]
            groups = {arrivals[tx][0] for tx in included}
            if (limit != 2 or due or early or target >= 8000 or not 0 < gas < required
                    or plan["units"] != 2 or plan["pool"] < 48 or plan["pool"] > 64
                    or len(groups) != 2 or len(included) != kept or kept != 32):
                raise ValueError("unjustified gas split")
            plan.update(gas_limit=gas, gas_required=required)
        if early:
            if (early < 2 or due or early > kept or limit != 2 or plan.get("units") != 2
                    or not 4000 <= youngest < target + int("wait_target_ms" in opts[0])):
                raise ValueError("invalid early promotion")
            # No local admission can precede its submitted RPC. Use actual
            # included origins and allow for millisecond log quantization.
            when = micros(opts[0])/1e6
            groups = {arrivals[tx][0] for tx in payloads[b["block"]]
                      if arrivals[tx][1] <= when - youngest/1000 + .001}
            if len(groups) < early:
                raise ValueError("early selection lacks independent origins")
            plan.update(youngest_early_ms=youngest)
        exact = (opts[0].get("exact") == "true" and b.get("operation") in ("verified_leaf", "verified_subtree")
                 and plan.get("units") == 1 and kept == b.get("signatures"))
        if limit not in (0, 2, 5) or not 0 <= plan.get("units", 0) <= limit and not exact:
            raise ValueError("unbounded recovery selection")
        if "unit_limit" in opts[0]:
            plan.update(unit_limit=limit)
        if (not 0 <= due <= kept <= plan["pool"] or kept < b.get("signatures", 0)
                or (oldest != 0 and oldest < target) or plan["aged"] != (oldest >= target)
                or due and not plan["aged"] or kept and not due and not early and not split and plan["estimated_saved"] <= 0):
            raise ValueError("invalid age exception")
        plan.update(kept=kept, due_selected=due, oldest_due_ms=oldest)


def delays(genesis, submitted, canonical, interval):
    """Measure individual transactions through actual peer envelope import."""
    stamps = {}
    for row in submitted:
        sent, admitted = row["sent"], row["admitted"]
        if not (math.isfinite(sent) and math.isfinite(admitted) and 0 < sent <= admitted):
            raise ValueError("invalid submission timestamps")
        for tx in row["tx"]:
            stamps[tx] = sent, admitted
    blocks = {b["block"]: b for b in interval}
    samples = []
    for entry in canonical:
        b = blocks[entry["block"]]
        slot = genesis+4*b["slot"]
        for tx in entry["transactions"]:
            sent, admitted = stamps.pop(tx)
            if admitted > slot:
                raise ValueError("admission after target slot")
            samples.append([(admitted-sent)*1000, (slot-admitted)*1000,
                            (slot-sent)*1000+b["peer_envelope_import_ms"],
                            (slot-max(admitted, genesis))*1000+b["peer_envelope_import_ms"]])
    if stamps or not samples:
        raise ValueError("missing transaction latency")
    result = {}
    for key, values in zip(("rpc", "admission_to_slot", "sent_to_peer", "active_to_peer"), zip(*samples)):
        data = sorted(values)
        result[key] = dict(count=len(data), p50=round(data[(len(data)-1)//2], 3),
                           p95=round(data[math.ceil(len(data)*.95)-1], 3), max=round(data[-1], 3),
                           over_8s=sum(v > 8000 for v in data), over_12s=sum(v > 12000 for v in data))
    return result
