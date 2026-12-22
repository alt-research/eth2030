"""Choose a T4 worker count from completed, comparable Revision 3 trials."""
import json
from pathlib import Path
from statistics import median

from gpu_compare import GUESTS, SIZES, digest


def reference():
    data = (Path(__file__).resolve().parents[3]/"docs/reviews/pr-209/p1-gpu-compare.json").read_bytes()
    if digest(data) != "70b891e500eeb01602697a1a59bbc07a9ad99f844cbd1561fe9869c1a3265126":
        raise ValueError("unexpected P1 inputs")
    return json.loads(data)


def match(row, profile, baseline):
    keys = ("input_sha256", "proof_sha256", "proof_bytes")
    if not any(ref["profile"] == profile and ref["guest"] == GUESTS[profile] and ref["verified"]
               and ref["n"] == row["n"] and all(ref[k] == row[k] for k in keys)
               for ref in baseline["matrix"]):
        raise ValueError("proof or input differs from P1")


def check_trial(run, baseline, rounds, sizes=SIZES):
    rows = run["samples"]
    if [(r["trial"], r["n"]) for r in rows] != [(t, n) for t in range(rounds) for n in sizes]:
        raise ValueError("incomplete calibration")
    mixed = run["layout"] == "mixed"
    duties = run["silver"]
    if bool(duties) != mixed or any(r["slot"] != i or not 0 < r["seconds"] <= 1
                                   or r["trees"] <= 0 or not 0 < r["verify_s"] <= 31
                                   for i, r in enumerate(duties)):
        raise ValueError("missing or late Silver work")
    if len(run["telemetry"]) != 4 or any(not (0 < g["mib"] <= 13312 and 0 < g["utilization"] <= 100)
                                         for g in run["telemetry"]):
        raise ValueError("missing or over-budget GPU")
    for row in rows:
        match(row, run["profile"], baseline)
        if not (0 < row["return_s"] <= 30 and 0 < row["verify_s"] <= 61 and row["root_trees"] > 0
                and len(row["leaves"]) == row["n"]//256
                and all(l["trees"] > 0 and l["device"] in range(3 if mixed else 4)
                        and l["lane"] in range(run["lanes"]) for l in row["leaves"])):
            raise ValueError("missing or misrouted EL work")


def rank(rows, sizes):
    # Minimize observed five-second misses, then typical time. Use the
    # worst returned batch and finally the smaller pool to break ties.
    times = [[r["return_s"] for r in rows if r["n"] == n] for n in sizes]
    return (sum(t > 5 for group in times for t in group),
            sum(map(median, times)), max(map(max, times)))


def choose(directory, layout, sizes, identity, baseline):
    scores, sources = {}, {}
    for lanes in (1, 2):
        data = (directory/f"{layout}-{lanes}-auto-6-3.json").read_bytes()
        run = json.loads(data)
        expected = dict(identity, layout=layout, lanes=lanes, profile="6", packing="auto")
        if any(run[k] != v for k, v in expected.items()):
            raise ValueError("incompatible host or calibration")
        check_trial(run, baseline, 3)
        scores[lanes] = rank(run["samples"], sizes)
        sources[str(lanes)] = digest(data)
    return min(scores, key=lambda lanes: (scores[lanes], lanes)), sources
