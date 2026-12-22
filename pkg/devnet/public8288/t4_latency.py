"""Compare four-card 4096-signature replays and select an EL-only v6 host plan."""
import argparse
from dataclasses import asdict
import json
from pathlib import Path
from statistics import median

import t4_matrix as matrix
import t4_policy
from gpu_compare import digest

# Keep the serial control in every comparison. Each run starts new workers.
TRIALS = ("shared-1-0-2-4", "shared-8-0-2-4", "shared-8-2-2-4", "shared-8-4-2-4", "device-4-2-2-4")


def check(data, identity, baseline, key):
    run = json.loads(data)
    affinity, checks, threads, lanes, rounds = key.split("-")
    plan = matrix.HostPlan(int(checks), int(threads), affinity)
    expected = dict(identity, layout="el", profile="6", packing="auto", resident=True,
                    lanes=int(lanes), host_plan=asdict(plan), registered=False, calibration={})
    if any(run[k] != value for k, value in expected.items()):
        raise ValueError(f"incompatible trial {key}")
    t4_policy.check_trial(run, baseline, int(rounds), (4096,))
    for row in run["samples"]:
        if not (row["leaf_s"] > 0 and row["root_s"] > 0
                and abs(row["leaf_s"] + row["root_s"] - row["return_s"]) < 1e-6
                and {l["device"] for l in row["leaves"]} == set(range(4))):
            raise ValueError("incomplete leaf or root timing")
    return run, plan


def score(samples):
    # First-use initialization is reported separately. Break ties on the
    # slowest hot reply, then the first reply.
    hot = [s["return_s"] for s in samples[1:]]
    return sum(t > 4 for t in hot), median(hot), max(hot), samples[0]["return_s"]


def choose(directory, identity, baseline):
    trials, sources, plans = {}, {}, {}
    for key in TRIALS:
        data = (directory/(key+".json")).read_bytes()
        run, plans[key] = check(data, identity, baseline, key)
        sources[key] = digest(data)
        trials[key] = run["samples"]
    selected = min(TRIALS, key=lambda key: score(trials[key]))
    return plans[selected], sources, selected


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("directory", type=Path)
    args = p.parse_args()
    first = json.loads((args.directory/(TRIALS[0]+".json")).read_bytes())
    identity = dict(service=matrix.SERVICE, worker=matrix.CANDIDATE, devices=matrix.host(),
                    inventory=first["inventory"])
    plan, sources, selected = choose(args.directory, identity, t4_policy.reference())
    print(json.dumps(dict(host_plan=asdict(plan), sources=sources, selected=selected), indent=2))
