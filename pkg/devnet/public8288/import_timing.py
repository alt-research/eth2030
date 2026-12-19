"""Attribute first canonical P0 acceptance gaps across the two EL/Lighthouse pairs."""
import argparse
from collections import Counter, defaultdict
from datetime import datetime
import json
from pathlib import Path
import re

from builder_timing import quantiles
from check_soak import timestamp, accepted_times, cadence, require

HASH = r"0x[0-9a-f]{64}"
RECEIPTS = {
    "engine_newPayload: accepted": ("reconstruct_us", "insert_us", "register_us"),
    "P0 staged block timing": ("parent_us", "execute_us", "checks_us", "persist_us"),
    "P0 dependency verification timing": ("dependency_us",),
}
EVENT = re.compile(r'time=(\S+) level=INFO msg="(' + "|".join(map(re.escape, RECEIPTS)) +
                   r')" blockNumber=(\d+) blockHash=(' + HASH + r')\b(.*)')
CL = re.compile(r'^(\w+ +\d+ \d\d:\d\d:\d\d\.\d+) INFO +(.+)$')


def parse_el(log):
    # The first acceptance owns the timing even if a later retry was faster.
    first = {}
    for stamp, name, height, digest, suffix in EVENT.findall(log):
        key = (int(height), digest, name)
        if key not in first:
            fields = dict(re.findall(r'\b(\w+_us)=(\d+)\b', suffix))
            first[key] = (timestamp(stamp), fields)
    return first


def parse_cl(log):
    arrivals, imports = {}, {}
    for line in log.splitlines():
        match = CL.match(line)
        if not match:
            continue
        stamp, msg = match.groups()
        arrival = re.match(r'(New envelope received|Deferred P0 envelope received|Publishing signed execution payload envelope to network)'
                           r' +slot: (\d+), (?:beacon_block_)?root: (' + HASH + r')\b', msg)
        if arrival:
            kind, slot, root = arrival.groups()
            source = "http_api" if kind.startswith("Publishing") else "gossip"
            arrivals.setdefault((int(slot), root, source), stamp)
        imported = re.match(r'Execution payload envelope imported +block_root: (' + HASH +
                            r'), slot: (\d+), source: (\w+)', msg)
        if imported:
            root, slot, source = imported.groups()
            slot = int(slot)
            require(imports.setdefault(slot, (root, source)) == (root, source), "ambiguous CL import")
    return arrivals, imports


def arrival_delta(accepted, stamp):
    # Lighthouse logs use local dates without the year or UTC offset.
    for year in (accepted.year, accepted.year-1):
        try:
            dt = datetime.strptime(f"{year} {stamp}", "%Y %b %d %H:%M:%S.%f").replace(tzinfo=accepted.tzinfo)
        except ValueError:
            continue
        elapsed = round((accepted-dt).total_seconds()*1000)
        if 0 <= elapsed < 86400000:
            return elapsed
    raise ValueError("invalid CL arrival time")


def summarize(blocks, els, cls, *, legacy=False):
    require(len(els) == len(cls) == 2 and len(blocks) > 1, "incomplete capture")
    result, roots = {}, {}
    for i, (el, cl) in enumerate(zip(els, cls), 1):
        stages = parse_el(el)
        arrivals, imports = parse_cl(cl)
        series = accepted_times(el, blocks)
        limits = cadence(series)
        fields, samples = defaultdict(list), []
        for index, b in enumerate(blocks):
            height, digest, slot = b["number"], b["block"], b["slot"]
            require(slot in imports, "missing CL import")
            root, source = imports[slot]
            require(roots.setdefault(slot, root) == root, "inconsistent CL roots")
            arrival = arrivals.get((slot, root, source))
            require(arrival is not None, "missing matching envelope arrival")
            accepted = stages[height, digest, "engine_newPayload: accepted"][0]
            require(accepted.timestamp() == series[index], "different first acceptance")
            sample = dict(height=height, slot=slot, source=source,
                          arrival_to_accept_ms=arrival_delta(accepted, arrival))
            fields["arrival_to_accept_ms"].append(sample["arrival_to_accept_ms"])
            if not legacy:
                for name, keys in RECEIPTS.items():
                    row = stages.get((height, digest, name))
                    require(row is not None and row[0] <= accepted, "missing or late import stage")
                    for key in keys:
                        require(key in row[1], "incomplete stage receipt")
                        value = int(row[1][key])
                        sample[key] = value
                        fields[key].append(value)
            if index:
                sample["gap_ms"] = round(1000*(series[index]-series[index-1]), 3)
            samples.append(sample)
        result[f"el{i}"] = dict(cadence=limits, sources=dict(Counter(s["source"] for s in samples)),
                                 durations={k: quantiles(v) for k, v in fields.items()},
                                 worst=max(samples[1:], key=lambda s: s["gap_ms"]),
                                 failures=[samples[j] for j in limits["reached_limit_after"]])
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("--legacy", action="store_true", help="explicitly allow captures before stage logging")
    args = parser.parse_args()
    blocks = [json.loads(line) for line in (args.root/"canonical").read_text().splitlines()]
    logs = [[(args.root/f"{role}{i}.log").read_text() for i in (1, 2)] for role in ("el", "bn")]
    report = summarize(blocks, *logs, legacy=args.legacy)
    print(json.dumps(report, indent=2))
    if any(entry["failures"] for entry in report.values()):
        parser.exit(1, "P0 first acceptance reached five seconds\n")
