"""Produce a shareable Markdown table from the three locally qualified private reports."""

import argparse
import hashlib
import json
import math
import re
from pathlib import Path

from cuda_service import AGGREGATE_SPEED
from joint_report import compare
from tenant_ops import load, require

PROFILE = Path(__file__).resolve().parents[2] / "research/public8288/profile.json"


def metric(n, integer=False):
    require(
        type(n) in ((int,) if integer else (int, float)) and math.isfinite(n) and n >= 0,
        "invalid measurement",
    )
    return n


def publish(reports):
    result = compare(reports)
    pin = PROFILE.read_bytes()
    require(
        result["service"] == AGGREGATE_SPEED
        and result["profile"] == json.loads(pin)["profile"]
        and result["binaries"]["profile.json"] == hashlib.sha256(pin).hexdigest(),
        "profile or service mismatch",
    )
    require(
        re.fullmatch("[0-9a-f]{40}", result["source"])
        and all(re.fullmatch("[0-9a-f]{64}", s) for s in [result["corpus"], *result["binaries"].values()]),
        "unbound source or corpus",
    )
    lines = [
        "# ETH2030 experimental Mode 1 trials",
        "",
        (
            "Each trial replayed the same 32,768-user workload. Savings compare proof bytes with "
            "5,646 signature bytes per user. They exclude other block and transport costs."
        ),
        "",
        "| Arrival | Initial gas | Proof blocks | No savings | Bytes saved | Max peer wait | Last finalized epoch |",
        "|---|---:|---:|---:|---:|---:|---:|",
    ]
    silver = []
    tenants = []
    for row in sorted(result["trials"], key=lambda x: x["pattern"]):
        name = row["pattern"]
        n = metric(row["proof_blocks"], True)
        bad = metric(row["nonpositive_blocks"], True)
        saved = metric(row["signature_bytes"], True) - metric(row["proof_bytes"], True)
        wait = metric(row["sent_to_peer_ms"]["max"])
        epoch = metric(row["epochs"][1], True)
        gas = metric(row["gas"], True)
        lines.append(
            f"| {name} | {gas:,} | {n:,} | {bad:,} | {saved:,} ({100 * saved / 185008128:.2f}%) | {wait:.3f} ms | {epoch} |"
        )
        for item in sorted(row["tenants"].values(), key=lambda t: t["configured"]):
            calls = metric(item["aggregates"], True)
            blocks = metric(item["blocks"], True)
            users = metric(item["users"], True)
            latency = metric(item["aggregate_us"]["p95"])
            peak = metric(item["aggregate_us"]["maximum"])
            require(
                0 < calls <= blocks <= users and 0 < latency <= peak <= 5000000,
                "tenant aggregate timing or coverage",
            )
            tenants.append(
                f"| {name} | {item['configured']} | {users:,} | {calls:,} | {latency / 1000:.3f} ms | {peak / 1000:.3f} ms |"
            )
        s = row["silver"]
        slots, positions, duties, final = (
            metric(s[k], True) for k in ("slots", "positions", "ptc_expected", "final_epoch")
        )
        silver.append(f"| {name} | {slots:,} | {positions:,} | {duties:,} | {final} |")
    lines += [
        "",
        "## Builder timing",
        "",
        (
            "Foreground aggregation calls on proof blocks, grouped by configured session. "
            "This timing excludes gaps between batches."
        ),
        "",
        "| Arrival | Session | Users | Calls | P95 | Maximum |",
        "|---|---|---:|---:|---:|---:|",
        *tenants,
        "",
        "## Concurrent Silver chain",
        "",
        "| Arrival | Slots | Timely positions | Distinct PTC publications | Last finalized epoch |",
        "|---|---:|---:|---:|---:|",
        *silver,
        "",
        "## Reproduction",
        "",
        "Generated from local qualification reports. Independent client validation and public network readiness require separate evidence.",
        "",
    ]
    for key in ("source", "service", "corpus"):
        lines.append(f"- {key} {result[key]}")
    for key in ("el", "lighthouse", "workload", "profile.json"):
        lines.append(f"- {key} SHA-256 {result['binaries'][key]}")
    return "\n".join(lines) + "\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trials", type=Path, nargs=3)
    args = parser.parse_args()
    print(publish([load(p) for p in args.trials]), end="")
