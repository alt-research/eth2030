"""Produce a shareable Markdown table from the three locally qualified private reports."""

import argparse
from pathlib import Path

from joint_report import compare
from tenant_ops import load


def publish(reports):
    result = compare(reports)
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
    if result.get("gpu_layout") == "gcp-t4-single":
        lines[2:2] = ["One host ran EL on NVIDIA T4 GPUs 0 and 1 and Silver on GPU 3.", ""]
    elif result.get("gpu_layout") == "gcp-t4":
        lines[2:2] = ["The run used two NVIDIA T4 GPUs for EL and a third T4 for Silver.", ""]
    silver = []
    tenants = []
    for row in sorted(result["trials"], key=lambda x: x["pattern"]):
        name = row["pattern"]
        n = row["proof_blocks"]
        bad = row["nonpositive_blocks"]
        saved = row["signature_bytes"] - row["proof_bytes"]
        wait = row["sent_to_peer_ms"]["max"]
        epoch = row["epochs"][1]
        gas = row["gas"]
        lines.append(
            f"| {name} | {gas:,} | {n:,} | {bad:,} | {saved:,} ({100 * saved / 185008128:.2f}%) | {wait:.3f} ms | {epoch} |"
        )
        for item in sorted(row["tenants"].values(), key=lambda t: t["configured"]):
            calls = item["aggregates"]
            users = item["users"]
            latency = item["aggregate_us"]["p95"]
            peak = item["aggregate_us"]["maximum"]
            modes = item["effective_sessions"]
            tenants.append(
                f"| {name} | {item['configured']} | {users:,} | {calls:,} | {modes['LIV3']:,} | {modes['PIP3']:,} | {latency / 1000:.3f} ms | {peak / 1000:.3f} ms |"
            )
        s = row["silver"]
        slots, positions, duties, final = (
            s[k] for k in ("slots", "positions", "ptc_expected", "final_epoch")
        )
        silver.append(f"| {name} | {slots:,} | {positions:,} | {duties:,} | {final} |")
    lines += [
        "",
        "## Builder timing",
        "",
        (
            "Foreground aggregation calls on proof blocks, grouped by configured session. "
            "LIV3 and PIP3 counts show the actual final-call sessions. This timing excludes gaps between batches."
        ),
        "",
        "| Arrival | Configured | Users | Calls | LIV3 calls | PIP3 calls | P95 | Maximum |",
        "|---|---|---:|---:|---:|---:|---:|---:|",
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
