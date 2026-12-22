"""Cross-check and summarize the T4 service replays on the originating host."""
import argparse
import json
from pathlib import Path
from statistics import median

from gpu_compare import SIZES, digest
import t4_matrix as matrix
import t4_policy as policy


def summarize(raw):
    rows = raw["samples"]
    el = {}
    for n in sorted({s["n"] for s in rows}):
        group = [s for s in rows if s["n"] == n]
        el[str(n)] = dict(
            **{k:group[0][k] for k in ("proof_bytes", "proof_sha256", "input_sha256")},
            **{k:[round(s[k], 6) for s in group] for k in ("leaf_s", "root_s", "return_s", "verify_s")},
            over_5s=sum(s["return_s"] > 5 for s in group))
    cl = raw["silver"]
    silver = dict(requests=len(cl))
    if cl:
        silver.update(max_s=round(max(s["seconds"] for s in cl), 6),
                      max_verify_s=round(max(s["verify_s"] for s in cl), 6),
                      min_trees=min(s["trees"] for s in cl))
    return dict(lanes=raw["lanes"], el=el, silver=silver, peak_mib=[t["mib"] for t in raw["telemetry"]])


def report(home, directory):
    baseline = policy.reference()
    devices = matrix.host()
    runs = {}
    inventory = {}
    for layout in ("mixed", "el"):
        for lanes in (1, 2):
            data = json.loads((directory/f"{layout}-{lanes}-auto-6-3.json").read_bytes())
            inventory.update(data["inventory"])
    info = dict(service=matrix.SERVICE, worker=matrix.WORKER, devices=devices, inventory=inventory)
    for layout in ("mixed", "el"):
        identity = dict(info)
        if layout == "el":
            identity["inventory"] = {k:v for k,v in inventory.items() if not k.startswith("silver/")}

        def collect(key, profile, lanes, rounds, sizes, sources=None, registered=False):
            data = (directory/(key+".json")).read_bytes()
            raw = json.loads(data)
            expected = dict(identity, layout=layout, profile=profile, lanes=lanes, packing="auto")
            matrix.require(all(raw[k] == v for k,v in expected.items()), "different trial identity")
            matrix.require(raw.get("resident", False) == bool(sources) and raw.get("registered", False) == registered
                           and raw.get("calibration", {}) == (sources or {}), "wrong tuning source")
            policy.check_trial(raw, baseline, rounds, sizes)
            runs[key] = dict(sha256=digest(data), **summarize(raw))

        for lanes in (1, 2):
            collect(f"{layout}-{lanes}-auto-6-3", "6", lanes, 3, SIZES)
        if layout == "el":
            collect("el-2-auto-7-1", "7", 2, 1, SIZES)
        for size in (1024, 4096):
            lanes, sources = policy.choose(directory, layout, [size], identity, baseline)
            collect(f"{layout}-resident-{size}", "6", lanes, 6 if size==1024 else 3, [size], sources)
            if layout == "mixed" and size == 1024:
                collect("registered", "6", lanes, 3, [1024], sources, True)

    # compare_upload.py has already checked all transfer modes with the
    # CPU worker. Tie those outputs back to this exact leaf and binary pair.
    transfers = []
    for i in range(4):
        data = (home/f"logs/card{i}.json").read_bytes()
        trial = json.loads(data)
        modes = trial["runs"]
        matrix.require(trial["prover"] == inventory["6/profile-prover"] and trial["verifier"] == inventory["6/cpu"]
                       and trial["input_sha256"] == matrix.fingerprint(home/"leaf")
                       and [m["mode"] for m in modes] == ["auto","0","1"]
                       and all("compute_75" in m["device"] and len(m["warm_s"]) == 3 for m in modes)
                       and (not transfers or transfers[0]["proof"] == trial["proof_sha256"]), "wrong upload trial")
        transfers.append(dict(sha256=digest(data), proof=trial["proof_sha256"], auto=modes[0]["device"],
                              warm_median_s=[round(median(m["warm_s"]), 6) for m in modes]))
    return dict(**info, client_sha256=baseline["client_sha256"], fleet_sha256=baseline["fleet_sha256"],
                matrix_sha256=matrix.fingerprint(home/"worker/gpu/OPTIMIZATIONS.md"), transfers=transfers, runs=runs)


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("home", type=Path)
    p.add_argument("results", type=Path)
    args = p.parse_args()
    print(json.dumps(report(args.home, args.results), indent=2))
