"""Read closed RC1 captures without invoking or changing the release gate."""

from collections import Counter
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[3] / "pkg/devnet/public8288"))
from finalized_report import check_gas, check_publication, peer_publication, reconcile, records, schedule
from paired_report import delays, micros, plans


def seconds(row):
    return micros(row) / 1e6


def visible(row, block):
    # The sender submits to EL2. EL1 records gossip admission separately.
    return row["seen"] if block["producer"] == 1 else row["admitted"]


def replay(rows, slots, capacity, wait):
    """FIFO sensitivity only. Hold actual plan and import times fixed."""
    first = 0
    latency = []
    sizes = Counter()
    for b in slots:
        n = 0
        for row in rows[first:first+capacity]:
            if visible(row, b) > b["cut"]:
                break
            n += 1
        if n == 0:
            continue
        if wait and n < 3:
            target = max(3, 6 - (b["target"] - b["cut"]))
            if b["cut"] - visible(rows[first], b) < target:
                continue
        latency.extend(b["peer"] - r["sent"] for r in rows[first:first+n])
        sizes[n*16] += 1
        first += n
    return dict(groups=first, pending=len(rows)-first, over_12s=sum(v > 12 for v in latency),
                peak_ms=round(max(latency)*1000, 3) if latency else None, payloads=dict(sorted(sizes.items())))


def diagnose(root, name, *, planner=None):
    """Use the archived RC1 checks without treating diagnostic output as qualification."""
    sources = {}
    def read(path):
        raw = (root / path).read_bytes()
        sources[path] = hashlib.sha256(raw).hexdigest()
        return raw.decode()

    def lines(name):
        return read(name).splitlines()

    def data(name):
        return list(map(json.loads, lines(name)))

    cfg = json.loads(read("setup.json"))
    check_gas(cfg, read("genesis.json").encode())
    pattern = ("irregular" if cfg.get("arrival_seed") == "8288" else
               "staggered" if cfg.get("staggered") else "sparse")
    if name != pattern or cfg["users"] != 32768 or cfg["mode"] != 1:
        raise ValueError("wrong workload or capture order")
    if (cfg["el_commit"] != "6a7a12403e67b84787236f9daabd80002f6cd149" or
            cfg["reduced_tenants"] != [1, 2] or cfg["lookahead_ms"] != 3000):
        raise ValueError("expected the two reduced RC1 builders")
    g = cfg["genesis_time"]
    el = [lines(f"el{i}.log") for i in (1, 2)]
    bn = [lines(f"bn{i}.log") for i in (1, 2)]
    rows, canonical = data("submissions"), data("canonical")
    result = reconcile(cfg, rows, canonical, data("checkpoints"), el)
    slots = schedule(cfg, data("heights"), result["blocks"], el)
    plans(slots, el, g, rows, canonical, cfg["reduced_tenants"])
    check_publication(slots, bn, el)
    peer = peer_publication(slots, bn, g)
    seen = {}
    for line in el[0]:
        if "p0dep wrapper admitted" in line:
            key = tuple(re.search(r'transactions="\[([^]]+)\]"', line)[1].split())
            seen.setdefault(key, seconds({"time": line.split()[0][5:]}))
    owners = {}
    for r in rows:
        r["seen"] = seen[tuple(r["tx"])]
        owners.update(dict.fromkeys(r["tx"], r["batch"]))
    by_slot = {b["slot"]: sorted({owners[t] for t in b["transactions"]}) for b in canonical}
    cuts, built, policies = [], [], []
    for log in el:
        cuts.append({int(x["timestamp"]): seconds(x) - int(x["planning_us"])/1e6
                     for x in records(log, "P2 economic selection")})
        built.append({x["blockHash"]: seconds(x)
                      for x in records(log, "engine_forkchoiceUpdated: built payload")})
        policies.append({int(x["timestamp"]): x for x in records(log, "P3 wait policy")})
    for b in slots:
        k, node = b["slot"], b["producer"]-1
        target = g + 4*k
        b.update(peer[k], ids=by_slot.get(k, []), target=target, cut=cuts[node][target],
                 headroom=target-built[node][b["block"]], policy=policies[node].get(target))
        b["peer"] = target + b["peer_envelope_import_ms"]/1000
        for j in b["ids"]:
            if "inclusion" in rows[j]:
                raise ValueError("split group")
            rows[j]["inclusion"] = k
    actual = delays(g, rows, canonical, slots)
    if planner is not None:
        # Microseconds relative to genesis. Keep the measured ingress and
        # proposal clocks independent of the simulated inclusion decisions.
        def us(seconds):
            return round((seconds - g) * 1e6)
        planner.update(
            arrivals=[dict(sent=us(r["sent"]), visible=[us(r["seen"]), us(r["admitted"])],
                           ids=r["tx"]) for r in rows],
            slots=[dict(cut=us(b["cut"]), target=us(b["target"]), peer=us(b["peer"]),
                        node=b["producer"] - 1,
                        gas=int((b["policy"] or {}).get("gas_limit", cfg["mixed_gas"])),
                        budget=b["plan"]["remaining_us"]) for b in slots])
    sizes = Counter(b.get("signatures", 0) for b in slots)
    by_size = {n: sum(b["saved"] for b in slots if b.get("signatures") == n) for n in sorted(sizes) if n}
    summary = dict(sources=sources, transaction_ms=actual, sizes=dict(sorted(sizes.items())), savings_bytes=by_size,
                   net_bytes=sum(by_size.values()), empty_with_pool=sum(not b["ids"] and b["plan"]["pool"] > 0 for b in slots),
                   min_payload_headroom_ms=round(min(b["headroom"] for b in slots if b["ids"])*1000, 3),
                   max_aggregation_us=max(b.get("aggregate_us", 0) for b in slots),
                   operations=dict(Counter(b["operation"] for b in slots if b["ids"])))
    if pattern != "irregular":
        return summary

    # Check inferred visibility against the logged candidate count at every cut.
    last = []
    late = []
    prior = set()
    for b in slots:
        ready = [r for r in rows if r["inclusion"] >= b["slot"] and visible(r, b) <= b["cut"]]
        if 16*len(ready) != b["plan"]["pool"] or not set(b["ids"]) <= {r["batch"] for r in ready}:
            raise ValueError(f"ambiguous visibility at slot {b['slot']}")
    for r in rows:
        b = slots[r["inclusion"]-1]
        if b["peer"] - r["sent"] <= 12:
            continue
        options = [x for x in slots[:b["slot"]-1] if visible(r, x) <= x["cut"]]
        prior.update(x["slot"] for x in options)
        last.append(next(x for x in reversed(options) if x["peer"] - r["sent"] <= 12))
        late.append((r, b))
    cancellations = []
    timings = []
    for i, log in enumerate(el, 1):
        calls = records(log, "P0 aggregation timing")
        timings.extend(calls)
        failed = [x for x in calls if x["success"] == "false"]
        canceled = records(log, 'P3 subtree failed" lane=0 index=0 error="context canceled"')
        if len(failed) != len(canceled):
            raise ValueError("unpaired failure")
        for call, sub in zip(failed, canceled):
            b = min((x for x in slots if x["producer"] == i), key=lambda x: abs(x["cut"]-seconds(call)))
            if abs(micros(call)-micros(sub)) > 1000 or not 0 <= seconds(call)-b["cut"] < .05:
                raise ValueError("unattributed cancellation")
            cancellations.append(b["slot"])
    last_slots = set(x["slot"] for x in last)
    if len(late)*16 != actual["sent_to_peer"]["over_12s"] or not late:
        raise ValueError("expected complete group attribution for the archived RC1 failure")
    r, b = max(late, key=lambda pair: pair[1]["peer"]-pair[0]["sent"])
    summary.update(
        elapsed_us_max={field: max(int(x[field]) for x in timings)
                        for field in ("total_us", "gate_us", "connect_us", "remote_us", "verify_us")},
        large_payloads_using_two_units=sum(b.get("signatures", 0) >= 48 and b["plan"]["units"] == 2 for b in slots),
        max_peer_envelope_ms=max(b["peer_envelope_import_ms"] for b in slots),
        uploaded_records=sum(int(x["uploaded"]) for x in timings),
        nonempty_pool_deferred_by_size=dict(sorted(Counter(b["plan"]["pool"] for b in slots
                                                           if not b["ids"] and b["plan"]["pool"]).items())),
        effective_sessions=dict(Counter(x["session"].strip('"') or "local" for x in timings)),
        canceled=len(cancellations), canceled_in_prior_slots=len(set(cancellations) & prior),
        canceled_in_late_blocks=len(set(cancellations) & {b["slot"] for _, b in late}),
        late_groups=len(late), late_payloads=len({b["slot"] for _, b in late}),
        over_12s_before_slot=sum(b["target"]-r["sent"] > 12 for r,b in late),
        over_12s_after_admission_to_slot=sum(b["target"]-r["admitted"] > 12 for r,b in late),
        late_with_retry=sum(r["retries"] > 0 for r,b in late),
        last_chance=dict(slots=len(last_slots), group_weighted_pool=dict(sorted(Counter(x["plan"]["pool"] for x in last).items())),
                         both_units_used=sum(x["plan"]["units"] == x["plan"]["unit_limit"] == 2 for x in last),
                         selected_32_due=sum(x["plan"]["due_selected"] == x["signatures"] == 32 for x in last),
                         min_gas=min(int(x["policy"]["gas_limit"]) for x in last),
                         min_remaining_us=min(x["plan"]["remaining_us"] for x in last),
                         min_headroom_ms=round(min(x["headroom"] for x in last)*1000, 3),
                         min_visible_ms=round(min(x["cut"]-visible(row,x) for (row,_),x in zip(late,last))*1000, 3)),
        worst=dict(batch=r["batch"], slot=b["slot"], rpc_ms=round((r["admitted"]-r["sent"])*1000,3),
                   admission_to_slot_ms=round((b["target"]-r["admitted"])*1000,3),
                   peer_ms=b["peer_envelope_import_ms"], aggregate_us=b["aggregate_us"], builder_us=b["builder_us"],
                   timeline=[dict(slot=x["slot"], pool=x["plan"]["pool"], selected=x["ids"])
                             for x in slots if b["slot"]-6 <= x["slot"] <= b["slot"]]),
        sensitivity={name: replay(rows, slots, cap, wait) for name, cap, wait in
                     [("two_immediate",2,False), ("three_with_wait",3,True), ("four_with_wait",4,True)]})
    return summary


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("captures", nargs=3, type=Path, help="sparse, staggered, irregular")
    cli.add_argument("--planner-directory", type=Path, help="new private directory for Go replay inputs")
    args = cli.parse_args()
    if args.planner_directory:
        args.planner_directory.mkdir(mode=0o700)
    reports = {}
    for name, path in zip(("sparse", "staggered", "irregular"), args.captures):
        trace = {} if args.planner_directory else None
        reports[name] = diagnose(path, name, planner=trace)
        if trace is not None:
            (args.planner_directory / (name+".planner")).write_text(json.dumps(trace))
    print(json.dumps(reports, indent=2))
