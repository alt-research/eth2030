"""Join canonical P0 proofs to their actual producer and local verification trace."""
import argparse
from collections import Counter, defaultdict
from datetime import datetime
import json
import math
from pathlib import Path
import re
import shlex

from check_soak import require


def quantiles(samples):
    values = sorted(samples)
    require(values and values[0] >= 0, "negative or missing duration")
    return {label: values[math.ceil(len(values)*q)-1] for label, q in
            (("p50", .5), ("p95", .95), ("max", 1))}


def events(log):
    for line in log.splitlines():
        m = re.search(r'msg="P0 (aggregation|builder) timing" (.+)', line)
        if m:
            fields = dict(item.split("=", 1) for item in shlex.split(m[2]))
            yield fields if m[1] == "aggregation" else dict(fields, stage="builder")


def transitions(logs, canonical):
    """Compare adjacent verified selections, keeping same-node changes distinct."""
    observed = defaultdict(list)
    for node, log in enumerate(logs):
        for stamp, mode, digest in re.findall(
                r'time=(\S+) level=INFO msg="verified P0 sidecar selection" session=(\w+) '
                r'trees=\d+ claims=\d+ proof_sha256=([0-9a-f]{64})', log):
            observed[node, digest].append((datetime.fromisoformat(stamp), mode))
    counts = defaultdict(list)
    prev = None
    for node, digest, session in canonical:
        matches = observed[node, digest]
        require(len(matches) == 1 and matches[0][1] == session, "missing or ambiguous session receipt")
        stamp, mode = matches[0]
        if prev:
            t, prior, producer = prev
            gap = round((stamp-t).total_seconds()*1e6)
            require(gap > 0, "reversed selection order")
            counts[prior+"-"+mode].append((gap, producer == node))
        prev = stamp, mode, node
    return {k: dict(count=len(rows), same_node=sum(same for _, same in rows),
                    gap_us=quantiles(gap for gap, _ in rows),
                    reached_limit=sum(gap >= 5_000_000 for gap, _ in rows))
            for k, rows in counts.items()}


def summarize(meta, blocks, logs):
    prepared, finals, builders = set(), {}, {}
    preparations = []
    failed = Counter()
    for node, log in enumerate(logs):
        for row in events(log):
            stage = row["stage"]
            if stage == "builder":
                key = int(row["number"]), row["proof_sha256"], node
                builders.setdefault(key, row)
                continue
            require(stage in ("prepare", "final") and row["configured"] == meta["sessions"][node],
                    "unexpected timing source")
            if row["success"] == "false":
                failed[stage] += 1
                continue
            require(row["success"] == "true", "ambiguous completion")
            if stage == "prepare":
                preparations.append(row)
                prepared.add((node, row["snapshot"]))
            else:
                finals.setdefault((node, row["proof_sha256"]), row)
    samples, recoveries = [], []
    for b in blocks:
        digest = b["proof_sha256"]
        nodes = [i for i in (0, 1) if (b["number"], digest, i) in builders]
        require(len(nodes) == 1, "ambiguous or missing builder")
        node = nodes[0]
        build = builders[b["number"], digest, node]
        require((node, digest) in finals, "missing final proof timing")
        final = finals[node, digest]
        if final["prepared"] == "exact":
            require((node, final["snapshot"]) in prepared, "missing local preparation")
        if meta.get("session_control"):
            require(final["session"] == meta["sessions"][node].upper(), "control changed mode")
        if final["decision"] == "timeout":
            # remote_hit refers to the final proof. SEL3 can hit a ticket
            # created by an expensive re-upload in the very same selection.
            counters = {key: int(final[key]) for key in
                        ("uploaded", "restored", "wait_us", "remote_us", "upload_us", "total_us")}
            require(min(counters.values()) >= 0, "invalid recovery counters")
            recoveries.append(dict(number=b["number"], producer=node+1, configured=final["configured"],
                                   session=final["session"], ops=final["ops"], **counters))
        samples.append((node, final, build))
    require(len(samples) > 0, "empty capture")
    timings = {}
    for index, keys in [(1, "wait gate validate cache remote connect inventory upload select verify total"),
                        (2, "inputs aggregate attach block_verify total")]:
        for key in keys.split():
            timings[("final_" if index == 1 else "builder_")+key] = quantiles(
                int(row[index][key+"_us"]) for row in samples)
    if preparations:
        for key in "gate validate remote connect inventory upload total".split():
            timings["prepare_"+key] = quantiles(int(row[key+"_us"]) for row in preparations)
    routes = [(node, row["proof_sha256"], row["session"]) for node, row, _ in samples]
    return dict(blocks=len(samples), timeout_recoveries=recoveries, failures=dict(failed), duration_us=timings,
                transitions=transitions(logs, routes) if len(routes) > 1 else {},
                preparations=len(preparations),
                actual_sessions=dict(Counter(f"el{node+1}/{row['session']}" for node, row, _ in samples)),
                **{key: dict(Counter(row[key] for _, row, _ in samples))
                   for key in ("decision", "prepared", "remote_hit", "local_hit", "ops", "trees")})


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    path = parser.parse_args().root
    print(json.dumps(summarize(json.loads((path/"setup.json").read_text()),
                               list(map(json.loads, (path/"canonical").read_text().splitlines())),
                               [(path/f"el{i}.log").read_text() for i in (1, 2)]), indent=2))
