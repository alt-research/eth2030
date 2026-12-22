"""Check fresh work and distinguish full service latency from final selection."""
import argparse
import json
import math
from pathlib import Path
from statistics import median

from gpu_compare import digest
from t4_matrix import STAGED_FLEET, require
import t4_policy


def coverage(row, prefixes):
    """Check the measured boundaries before counting a two-second result."""
    if not prefixes:
        require("final_s" not in row, "unexpected staged timing")
        return row["return_s"]
    require(prefixes == sorted(set(prefixes)) and 1 <= prefixes[0] <= prefixes[-1] <= 16
            and row["prepared"] == prefixes[-1], "invalid prepared coverage")
    stages = row["stages_s"]
    require(len(stages) == len(prefixes) and all(x > 0 for x in stages)
            and sum(stages) <= row["preparation_s"], "invalid preparation time")
    final = row["final_s"]
    require(row["final_leaf_s"] >= 0 and final >= row["root_s"] + row["final_leaf_s"] - 1e-8
            and math.isclose(row["preparation_s"] + final, row["return_s"], abs_tol=1e-6),
            "missing time in final selection")
    return final


def times(values):
    return dict(first=values[0], warm_median=median(values[1:]), maximum=max(values),
                above_two=sum(x > 2 for x in values))


def summarize(path, identity, baseline):
    data = path.read_bytes()
    run = json.loads(data)
    require(all(run[key] == value for key, value in identity.items()), "different hardware or build")
    samples = run["samples"]
    require(len(samples) >= 3 and run["layout"] == "el" and run["profile"] == "6"
            and run["resident"] and run["lanes"] == 2, "unexpected replay")
    prefixes = run.get("prefixes", [])
    if prefixes:
        require(run["registered"] and run["staged_fleet_sha256"] == STAGED_FLEET,
                "wrong staged adapter or route")
    else:
        require("staged_fleet_sha256" not in run, "missing preparation counts")
    t4_policy.check_trial(run, baseline, len(samples), (4096,))
    order = run.get("root_order", [3])
    require(order and all(type(i) is int and 0 <= i < 4 for i in order), "invalid device sequence")
    final, timings = [], []
    for trial, row in enumerate(samples):
        root = order[trial % len(order)]
        require(row.get("root_device", 3) == root, "different root device")
        require(row["leaf_s"] > 0 and row["root_s"] > 0
                and math.isclose(row["leaf_s"] + row["root_s"], row["return_s"], abs_tol=1e-6)
                and {leaf["device"] for leaf in row["leaves"]} == set(range(4)),
                "incomplete GPU timing or device coverage")
        final.append(coverage(row, prefixes))
        timings.append([root, *[round(v, 6) for v in (row["leaf_s"], row["root_s"], row["return_s"],
                                                     final[-1], row["verify_s"])]])
    return dict(sha256=digest(data), count=len(samples), registered=run["registered"],
                columns=["device", "leaf_s", "root_s", "full_s", "final_s", "verify_s"], timings=timings,
                plan=run["host_plan"], packing=run["packing"], prefixes=prefixes,
                full=times([r["return_s"] for r in samples]), final=times(final),
                final_with_cpu=times([t+r["verify_s"] for t, r in zip(final, samples)]),
                leaf_median=median(r["leaf_s"] for r in samples[1:]),
                root_median=median(r["root_s"] for r in samples[1:]),
                maximum_mib=max(g["mib"] for g in run["telemetry"]))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trials", type=Path, nargs="+")
    args = parser.parse_args()
    reference = Path(__file__).resolve().parents[3] / "docs/reviews/t4-matrix/latency.json"
    identity = json.loads(reference.read_bytes())["candidate"]
    baseline = t4_policy.reference()
    require(len({p.stem for p in args.trials}) == len(args.trials), "duplicate trial")
    print(json.dumps({p.stem: summarize(p, identity, baseline) for p in args.trials}, indent=2))
