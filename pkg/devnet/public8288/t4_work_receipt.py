"""Reconcile measured v6 execution work with pins, per-card traces and reference proofs."""
import argparse
import json
from pathlib import Path
from statistics import median

from gpu_compare import GUESTS
import t4_fresh
import t4_overlap
import t4_workload
from t4_fusion_receipt import KEYS, clocks, direct_samples, read, summarize
from t4_matrix import DONOR, fingerprint, require
from t4_stage_profile import requests

CONTROL = "bee563ff4322de3dd64a5d9f785ca00d983e409b173e948134dc88e169729c98"


def qualification(folder, registry):
    path = folder/"lab/worker/target/protocols-v6-policy/cuda-qualified.json"
    build = read(path)["builds"]["6"]
    require(fingerprint(path) == registry and build["profile"]["guest"] == GUESTS["6"]
            and build["gpu_trees"] == {"v6_cuda": DONOR}, "changed v6 worker")
    checks = [folder/f"check{i}.log" for i in range(4)]
    require(all("Profile checks passed" in f.read_text() for f in checks)
            and (folder/"build.log").read_text().count(registry) == 4, "missing qualification")
    return dict(registry=registry, files=build["files"], checks=list(map(fingerprint,checks)),
                worker_source=build["cuda"]["worker_source"], build_log=fingerprint(folder/"build.log"))


def stage(folder, name, mode, registry):
    replay = read(folder/name/"packed.json")
    log = folder/name/"packed.log"
    lines = log.read_text().splitlines()
    samples = replay["samples"]
    _, intervals = requests(lines)
    require(replay["registry"] == registry and replay["log"] == fingerprint(log)
            and replay["work"] == mode and not replay["fusion"] and replay["owner"] == 0
            and len(intervals) == 8 and [(s["stage"],s["trial"]) for s in samples]
            == [(stage,i) for stage in ("single","root") for i in range(4)]
            and all(s["trees"] > 0 for s in samples), "invalid replay")
    result = dict(mode=mode, log=fingerprint(log), source=fingerprint(folder/name/"packed.json"))
    for phase in ("Execute program","Request","Keccak reduction","Commit","PCS open"):
        values = [int(line.split("|")[3])/1000 for line in lines if line.startswith("phase|") and "|"+phase+"|" in line]
        require(len(values) == 8 and min(values) > 0, "wrong phase count")
        result[phase] = dict(leaf_ms=median(values[1:4]), root_ms=median(values[5:8]))
    if name.startswith("ns"):
        trace = read(folder/(name+".kernels"))
        require(trace["log_sha256"] == replay["log"] and trace["registry"] == registry, "trace differs")
        key = "ntt6_sparse" if mode == "sparse" else "ntt6"
        require(key in trace["launch"], "wrong NTT kernel")
        result.update(trace=trace["trace_sha256"], kernel_busy_ms=trace["kernel_busy_ms"],
                      commit={stage:trace["median_kernel_ms"][stage+"/Commit"] for stage in ("single","root")})
    result["segments"] = [line.split("|")[2:] for line in lines if line.startswith("segments|")]
    idx = [line.split("|")[2:] for line in lines if line.startswith("index|")]
    flags = t4_workload.OPTIONS[mode]
    require("CHILD_LOOP" in flags or not result["segments"], "unrequested short loop")
    expected = 8 + sum(t[1] == "0" for t in result["segments"]) if "PLAN" in flags else 0
    require(len(idx) == expected, "wrong number of index uses")
    if idx:
        require(sum(int(t[0]) for t in idx) == 1 and len({tuple(t[1:]) for t in idx}) == 1, "different VM index")
        result["program_slots"], result["hint_lists"] = map(int,idx[0][1:])
    return result


def fleet(folder, name, control):
    stock = name == "stock"
    registry = t4_overlap.REGISTRY if stock else t4_workload.REGISTRY
    run, cards, data = direct_samples(folder, name, control, registry)
    if stock:
        require(run["overlap"] == t4_overlap.events(cards, run["samples"], None, 0, False), "wrong control")
        t4_overlap.validate(run["overlap"],data["batch"])
    else:
        stats = t4_workload.events(name,cards,data["batch"])
        require(stats == run["work"], "bad worker counters")
        data["work"] = stats
    return dict(data,registry=registry)


def service(folder, mode, control):
    path = folder/("svc"+mode+".json")
    run = read(path)
    t4_fresh.compare(control,run)
    require(run["work"]["mode"] == mode, "wrong service mode")
    return dict(summarize(run["samples"]), service=run["service"], work=run["work"],
                active_sm_mhz=clocks(path.with_suffix(".gpu")), clock_log=fingerprint(path.with_suffix(".gpu")),
                inventory=run["inventory"], telemetry=run["telemetry"], source=fingerprint(path))


def collect(root):
    folder = root/"lab1"
    control = read(folder/"old1.json")
    require(fingerprint(folder/"old1.json") == CONTROL, "changed reference")
    registry = t4_workload.REGISTRY
    result = dict(control=CONTROL, devices=control["devices"], corpus=t4_fresh.USERS,
                  batches=[{k:r[k] for k in KEYS} for r in control["samples"]],
                  guest=GUESTS["6"], donor=DONOR, revision=t4_workload.REVISION,
                  qualification=qualification(folder,registry), stock_revision=t4_overlap.REVISION,
                  direct={k:fleet(folder,k,control) for k in ("host","stock","all")},
                  stages={mode:stage(folder,prefix+mode,mode,registry)
                          for prefix, modes in (("ns",("control","sparse")),("stage",("plan","short","bulk")))
                          for mode in modes},
                  service={k:service(folder,k,control) for k in ("control","host")})
    for name, message in (("smoke","Six independently verified leaves, two rejected requests"),
                          ("faults","All 24 invalid batches rejected.")):
        file = folder/(name+".log")
        require(message in file.read_text(), "fault checks missing")
        result[name] = fingerprint(file)
    require("Independent CPU verification passed." in (folder/"faults.log").read_text(),"missing CPU check")
    guard = root/"lab2"
    diag = stage(guard,"stageshort","short",t4_workload.GUARD_REGISTRY)
    diag["revision"] = t4_workload.GUARD_REVISION
    diag["qualification"] = qualification(guard,t4_workload.GUARD_REGISTRY)
    diag["walks"] = t4_workload.fallback_log((guard/"stageshort/packed.log").read_text().splitlines())
    result["guard"] = diag
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    print(json.dumps(collect(parser.parse_args().folder),indent=2))
