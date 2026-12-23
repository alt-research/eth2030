"""Reconcile four-card root work, child carry and cold proof identity."""
import argparse
from collections import Counter
import json
from pathlib import Path
from statistics import median

from gpu_compare import GUESTS
import t4_fresh
import t4_split
import t4_workload
from t4_matrix import DONOR, fingerprint, require
from t4_fusion_receipt import KEYS, direct_samples, read
from t4_work_receipt import CONTROL, qualification, stage


def carries(log, expected):
    """Qualify only this measured 16-child shape, independent of thread finish order."""
    counts = (2, 2, 2, 2, 2, 3)
    expected_walks = Counter([f"carry_walk|{i}|{n}|0|1|0" for i,n in enumerate(counts)]
                             + [f"child_walk|{i}|complete" for i in range(6)])
    pending, merged, committed = Counter(), 0, False
    owner = None
    for line in log.splitlines():
        if line.startswith("lane|") and line.endswith("|other"):
            require(owner is None, "unfinished root")
            owner = line.split("|")[1]
        elif line.startswith(("carry_walk|", "child_walk|")):
            require(owner is not None and not committed, "unexpected worker walk")
            pending[line] += 1
        elif line.startswith("carry_commit|"):
            require(not committed and pending == expected_walks and line == "carry_commit|13",
                    "missing, conflicting or late output")
            committed = True
        elif line.startswith("segments|"):
            require(committed and line == f"segments|{owner}|6|1", "wrong root owner or serial replay")
            merged += 1
            pending, committed, owner = Counter(), False, None
    require(not pending and not committed and owner is None and merged == expected, "incomplete carry")
    return dict(merged=merged, pending_per_segment=counts, forwarded=sum(counts)*merged)


def replay(folder, mode):
    name = ("ns" if mode in ("control", "five") else "stage")+mode
    data = stage(folder, name, mode, t4_split.REGISTRY)
    log = (folder/name/"packed.log").read_text()
    if mode == "short":
        data["reasons"] = t4_workload.fallback_log(log.splitlines())
    if mode == "carry":
        data["carry"] = carries(log, 4)
    if name.startswith("ns"):
        kernels = read(folder/(name+".kernels"))
        key = "skip_sums" if mode == "control" else "skip_five"
        data.update(launch=kernels["launch"][key], kernel=key)
        for item in ("single", "root"):
            phase = kernels["median_kernel_ms"][item+"/Keccak reduction"]
            require(phase[key] > 0 and not (set(phase)-{key}) & {"skip_sums","skip_five"}, "mixed skips")
            data[item+"_skip_ms"] = phase[key]
    return data


def fleet(folder, name, control):
    run, logs, data = direct_samples(folder, name, control, t4_split.REGISTRY)
    helper = "duplex" if name.startswith("duplex") else "missing" if name == "missing" else None
    mode = "carry" if helper else name
    require(run.get("duplex") == helper, "changed peer configuration")
    data["work"] = t4_workload.events(mode, logs, data["batch"])
    require(data["work"] == run["work"], "unexpected worker configuration")
    if mode != "host":
        data["carry"] = carries(logs[3], 9)
    if helper == "duplex":
        sums = run["sums"]
        require(sums["blocks"] == 174*sums["consumed"] > 0 and sums["recovered"] == 0, "incomplete GKR")
    for kind in ("root","leaf"):
        samples = [[r["root"]] if kind == "root" else r["leaves"] for r in run["samples"][1:8]]
        data[kind+"_cpu_ms"] = median(sum(x["cpu_ns"] for x in group)/1e6 for group in samples)
    return data


def collect(folder):
    control = read(folder/"old1.json")
    require(fingerprint(folder/"old1.json") == CONTROL, "changed reference")
    rows = control["samples"]
    require(len(rows) == 9 and len({r["input_sha256"] for r in rows}) == 9, "wrong cohort")
    result = dict(guest=GUESTS["6"], donor=DONOR, revision=t4_split.REVISION, control=CONTROL,
                  devices=control["devices"], corpus=t4_fresh.USERS,
                  batches=[{k:r[k] for k in KEYS} for r in rows],
                  qualification=qualification(folder,t4_split.REGISTRY),
                  stages={k:replay(folder,k) for k in ("control","five","short","host","carry")},
                  direct={k:fleet(folder,k,control) for k in ("host","carry","duplex","duplex2","missing","combo")})
    for name, messages in (("smoke", ("Six independently verified leaves, two rejected requests",)),
                           ("faults", ("Independent CPU verification passed.", "All 24 invalid batches rejected."))):
        path = folder/(name+".log")
        require(all(s in path.read_text() for s in messages), "missing fault tests")
        result[name] = fingerprint(path)
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    print(json.dumps(collect(parser.parse_args().folder),indent=2))
