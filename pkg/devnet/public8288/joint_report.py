"""Validate three locally recomputed trials and project only public measurements."""

import hashlib
import json
import math
import re
import sys
from pathlib import Path

from cuda_service import AGGREGATE_SPEED, POLICY_HASHES, SPEED_HASHES, T4_HASHES
from tenant_binding import check_binding
from tenant_ops import load, require

PROFILE = Path(__file__).resolve().parents[2] / "research/public8288/profile.json"


def metric(n, integer=False):
    require(
        type(n) in ((int,) if integer else (float, int)) and math.isfinite(n) and n >= 0,
        "invalid measurement",
    )
    return n


def pick(row, names):
    return {key: row[key] for key in names.split()}


def checked_hash(value, prefix=False, length=64):
    require(
        type(value) is str
        and re.fullmatch(("0x" if prefix else "") + "[0-9a-f]{" + str(length) + "}", value),
        "invalid evidence digest",
    )
    return value


def timing(row, maximum=None):
    p95, peak = metric(row["p95"]), metric(row["maximum"])
    require(0 <= p95 <= peak and (maximum is None or 0 < p95 and peak <= maximum), "invalid timing range")
    return {"p95": p95, "maximum": peak}


def tenant_data(items):
    require(len(items) == 2, "missing tenant")
    result = {}
    for key, t in items.items():
        name = str(key)
        require(name in ("1", "2") and name not in result, "unknown builder index")
        counts = {k: metric(t[k], True) for k in ("aggregates", "blocks", "users")}
        modes = {k: metric(t["effective_sessions"][k], True) for k in ("LIV3", "PIP3")}
        require(
            set(t["effective_sessions"]) == set(modes)
            and 0 < sum(modes.values()) == counts["aggregates"] <= counts["blocks"] <= counts["users"],
            "inconsistent session counts",
        )
        result[name] = dict(
            **counts,
            configured=t["configured"],
            effective_sessions=modes,
            aggregate_us=timing(t["aggregate_us"], 5000000),
            builder_us=timing(t["builder_us"]),
        )
    require({t["configured"] for t in result.values()} == {"pip3", "liv3"}, "missing configured session")
    return result


def public_trial(r, silver):
    check_binding(r.get("tenant_binding"))
    first, last = r["epochs"]
    start = metric(r["genesis_time"], True)
    end = start + metric(last, True) * 32
    pattern = r["pattern"]
    slots = metric(silver["slots"], True)
    require(
        first == 2
        and last >= 2
        and 0 < slots <= 8128
        and slots % 32 == 0
        and metric(silver["genesis"], True) <= start < end <= silver["genesis"] + 2 * slots
        and metric(r["gas"], True) == (3000000 if pattern == "sparse" else 3300000)
        and r["seed"] == ("8288" if pattern == "irregular" else None),
        "inconsistent trial controls",
    )
    devices = r["devices"]
    single = r.get("gpu_layout") == "gcp-t4-single"
    if single or r.get("gpu_layout") == "gcp-t4":
        expected = ({"t4 Tesla T4 #0", "t4 Tesla T4 #1", "t4 Tesla T4 #3"} if single else
                    {"el Tesla T4 #0", "el Tesla T4 #1", "silver Tesla T4 #0"})
        require(set(devices) == expected, "missing T4")
        if single:
            require(len({v["sha256"] for v in devices.values()}) == 1, "expected one GPU trace")
        require(len({checked_hash(v.get("uuid_sha256")) for v in devices.values()}) == 3,
                "expected three distinct T4 devices")
    else:
        require(r.get("gpu_layout", "lab") == "lab" and
                set(devices) == {"Tesla P40 #0", "Tesla P40 #1", "NVIDIA GeForce RTX 2080 Ti #0"}, "missing GPU")
    for device in devices.values():
        checked_hash(device["sha256"])
        require(
            metric(device["samples"], True) > 0
            and 0 < metric(device["peak_utilization"], True) <= 100
            and metric(device["peak_memory_mib"], True) > 0,
            "missing device activity",
        )
    wait = pick(r["sent_to_peer_ms"], "count p50 p95 max over_8s over_12s")
    publication = timing(r["publication_ms"])
    require(
        metric(r["users"], True) == metric(wait["count"], True) == 32768
        and 0 <= metric(wait["over_8s"], True) <= 32768
        and metric(wait["over_12s"], True) == 0
        and 0 < metric(wait["p50"]) <= metric(wait["p95"]) <= metric(wait["max"]) <= 12000
        and publication["maximum"] < 500,
        "latency or publication gate",
    )
    raw = metric(r["signature_bytes"], True)
    size = metric(r["proof_bytes"], True)
    blocks = metric(r["proof_blocks"], True)
    bad = metric(r["nonpositive_blocks"], True)
    require(
        raw == 5646 * 32768
        and 0 < size < raw
        and 0 < metric(r["savings_pct"]) < 100
        and math.isclose(r["savings_pct"], 100 * (1 - size / raw), abs_tol=0.000501)
        and 0 <= bad < blocks < last * 8
        and (pattern != "staggered" or bad == 0),
        "inconsistent proof measurements",
    )
    tenants = tenant_data(r["tenants"])
    require(
        sum(t["users"] for t in tenants.values()) == 32768
        and sum(t["blocks"] for t in tenants.values()) == blocks
        and type(r["handoffs"]) is list
        and len(r["handoffs"]) == 2
        and all(metric(n, True) <= tenants[str(i)]["aggregates"] for i, n in enumerate(r["handoffs"], 1)),
        "inconsistent tenant measurements",
    )
    sample = pick(r["sample"], "slot block beacon_root proof_sha256 commitment sample_sha256")
    require(0 < metric(sample["slot"], True) < last * 8, "unfinalized sample")
    for key in ("block", "beacon_root", "commitment", "proof_sha256", "sample_sha256"):
        checked_hash(sample[key], not key.endswith("sha256"))
    for key in ("genesis", "beacon_genesis", "finalized"):
        checked_hash(r[key], True)
    checked_hash(silver["finalized"], True)
    duties = pick(silver["duties"], "aggregate_headers payload_publications")
    require(
        0 < metric(silver["ptc_expected"], True) == metric(duties["payload_publications"], True)
        and metric(duties["aggregate_headers"], True) == 4 * slots
        and metric(silver["positions"], True) == 6 * slots
        and metric(silver["final_epoch"], True) * 32 == slots + 32
        and silver["signing_records"] == 1344,
        "incomplete Silver duties or finality",
    )
    checked_hash(silver["ledger_sha256"])
    steps = []
    for change in r["clock"]["changes"]:
        stamp = metric(change["time_ns"], True)
        lo, hi = change["step_ns"]
        require(
            start * 10**9 <= stamp <= end * 10**9
            and type(lo) is type(hi) is int
            and lo <= hi
            and (lo >= 5000000 or hi <= -5000000),
            "invalid clock event",
        )
        steps.append({"time_ns": stamp, "step_ns": [lo, hi]})
    return dict(
        **pick(
            r,
            "pattern seed gas genesis genesis_time beacon_genesis users epochs finalized proof_blocks "
            "nonpositive_blocks signature_bytes proof_bytes savings_pct handoffs",
        ),
        tenants=tenants,
        sample=sample,
        sent_to_peer_ms=wait,
        publication_ms=publication,
        clock={"sha256": checked_hash(r["clock"]["sha256"]), "changes": steps},
        silver=dict(
            **pick(silver, "genesis slots positions finalized ptc_expected final_epoch ledger_sha256"),
            duties=duties,
        ),
    )


def compare(reports):
    rows = [report["public8288"] for report in reports]
    require(
        len(rows) == 3 and {r["pattern"] for r in rows} == {"sparse", "staggered", "irregular"},
        "need the three separate arrival patterns",
    )
    trials = [public_trial(r, report["silver"]) for r, report in zip(rows, reports)]
    layout = rows[0].get("gpu_layout", "lab")
    require(all(r.get("gpu_layout", "lab") == layout for r in rows), "mixed GPU layouts")
    if layout != "lab":
        fleet = [{k: v["uuid_sha256"] for k, v in r["devices"].items()} for r in rows]
        require(all(f == fleet[0] for f in fleet), "changed GPU assignment")
    for key in ("source", "binaries", "service", "corpus", "profile"):
        require(all(r[key] == rows[0][key] for r in rows), "mixed build or corpus")
    row = rows[0]
    pin = PROFILE.read_bytes()
    require(
        row["service"] == AGGREGATE_SPEED
        and row["profile"] == json.loads(pin)["profile"]
        and row["binaries"]["profile.json"] == hashlib.sha256(pin).hexdigest(),
        "wrong profile or service",
    )
    binaries = pick(row["binaries"], "el lighthouse workload profile.json")
    if layout == "gcp-t4-single" or any(key in row["binaries"] for key in POLICY_HASHES):
        bundle = {k: row["binaries"].get(k) for k in POLICY_HASHES}
        allowed = (T4_HASHES,) if layout == "gcp-t4-single" else (SPEED_HASHES, POLICY_HASHES)
        require(bundle in allowed, "wrong CUDA bundle")
        binaries.update(bundle)
    for value in binaries.values():
        checked_hash(value)
    require(
        len({r["tenant_binding"]["plan_sha256"] for r in rows}) == 1
        and len({r["tenant_binding"]["revision"] for r in rows}) == 1,
        "mixed tenant deployments",
    )
    identities = set()
    for r in rows:
        ids = r["history"]["validator_fingerprints"]
        require(len(ids) == 32, "missing validators")
        identities.update(checked_hash(v) for v in ids)
    require(
        len(identities) == 96 and len({r["beacon_genesis"] for r in rows}) == 3,
        "reused chain or signing identities",
    )
    return {
        "source": checked_hash(row["source"], length=40),
        "service": row["service"],
        "binaries": binaries,
        "corpus": checked_hash(row["corpus"]),
        "profile": row["profile"],
        "trials": trials,
        **({"gpu_layout": layout} if layout != "lab" else {}),
    }


if __name__ == "__main__":
    print(json.dumps(compare([load(Path(p)) for p in sys.argv[1:]]), indent=2, allow_nan=False))
