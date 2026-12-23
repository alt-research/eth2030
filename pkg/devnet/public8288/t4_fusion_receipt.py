"""Reconcile offline four-T4 trial reports. No credentials, proof bodies or signed records."""
import argparse
import csv
import json
from pathlib import Path
from statistics import median

from gpu_compare import GUESTS
import t4_batch
import t4_fresh
import t4_overlap
import t4_timeline
from t4_matrix import DONOR, fingerprint, require
from t4_stage_profile import requests

VARIANTS = {
    "base": (None, 0, False),
    "compact": ("compact", 0, False),
    "full": ("full", 0, False),
    "pair": ("compact", 3500, False),
    "combo": ("compact", 3500, True),
    "early": (None, 0, True),
}
KEYS = ("input_sha256", "proof_sha256", "proof_bytes")
TIMES = ("leaf_s", "root_s", "return_s", "verify_s")


def read(path):
    return json.loads(path.read_bytes())


def summarize(rows):
    require(len(rows) == 9, "expected eight independent batches and one control")
    warm = rows[1:8]
    for row in rows:
        require(all(0 < row[key] < 150 for key in TIMES)
                and abs(row["return_s"]-row["leaf_s"]-row["root_s"]) < 1e-6,
                "invalid wall clock decomposition")
    return dict(cold_s=rows[0]["return_s"], warm={k: median(r[k] for r in warm) for k in TIMES},
                warm_range_s=[f(r["return_s"] for r in warm) for f in (min, max)],
                over_two=sum(r["return_s"] > 2 for r in rows[:8]),
                samples=[{k: row[k] for k in (*TIMES, "before_barrier", "accepted") if k in row}
                         for row in rows])


def direct_samples(folder, name, control, registry):
    path = folder/(name+".json")
    run = read(path)
    import t4_power
    require(run["devices"] == control["devices"] and run["registry"] == registry
            and run["corpus"] == t4_fresh.USERS and run["checks"] == 16 and run["threads"] == 0
            and run["pack_root"] and run["pack"] == "auto" and run["wide_pcs"] and run["peer"] == "PCS"
            and (run["offset_ms"] == 300 or (registry == t4_power.REGISTRY and run["offset_ms"] == 180)), "different worker or dispatch")
    rows = run["samples"]
    result = summarize(rows)
    for r, ref in zip(rows, control["samples"]):
        require(all(r[k] == ref[k] for k in KEYS) and r["n"] == 4096 and len(r["leaves"]) == 16
                and r["root"]["gpu"] == 3 and r["root"]["lane"] == 0 and r["root"]["trees"] > 0
                and all(l["trees"] > 0 for l in r["leaves"])
                and {(l["gpu"],l["lane"]) for l in r["leaves"]} == {(i,j) for i in range(4) for j in range(2)},
                "changed proof, statement or GPU work")
    logs = [(folder/f"{name}.gpu{d}.{lane}.log").read_text() for d in range(4) for lane in range(2)]
    require("".join(logs) == path.with_suffix(".log").read_text(), "wrong worker logs")
    cards = [a+b for a,b in zip(logs[::2], logs[1::2])]
    reports = [s for s in "".join(logs).splitlines() if s.startswith("CUDA peer ")]
    if "duplex" in run:
        import t4_split, t4_stream
        require(registry in (t4_split.REGISTRY, t4_power.REGISTRY, t4_stream.REGISTRY), "wrong root split build")
        peer, sums = t4_split.counters(run["duplex"], reports, t4_timeline.peer_counts)
        require(sums == run["sums"], "wrong Keccak telemetry")
        result.update(duplex=run["duplex"], sums=sums)
    else:
        peer = t4_timeline.peer_counts("PCS", reports, 4, True)
    require(peer == run["peer_counts"] and peer["opened"] == 18 and peer["recovered"] == 0, "PCS changed")
    batch = t4_batch.report("shared", cards, openings=peer["opened"])
    for device, card in enumerate(batch):
        require(card["leaf"] == sum(l["gpu"] == device for r in rows for l in r["leaves"])
                and card["root"] == (9 if device == 3 else 0), "dispatch differs")
    require(batch == run["batch_cards"], "inconsistent worker telemetry")
    result["warm_mean_lane_seconds_median"] = median(
        sum(leaf["elapsed_ns"] for leaf in r["leaves"])/8e9 for r in rows[1:8])
    return run, cards, dict(result, batch=batch, peer=peer, log=fingerprint(path.with_suffix(".log")),
                source=fingerprint(path))


def direct(folder, name, control):
    mode, wait, early = VARIANTS[name]
    run, cards, result = direct_samples(folder, name, control, t4_overlap.REGISTRY)
    rows, batch = run["samples"], result["batch"]
    overlap = t4_overlap.events(cards, rows, mode, wait, early)
    t4_overlap.validate(overlap, batch)
    if wait:
        require(all(card["pair"] for card in overlap["launches"]), "missing two-leaf launch")
    if early:
        require(all(row["before_barrier"] for row in rows), "lookahead never overlapped")
    require(overlap == run["overlap"], "inconsistent worker telemetry")
    return dict(result, overlap=overlap)


def kernels(folder, name):
    path = folder/("ns"+name)
    trace = read(path.with_suffix(".recheck"))
    replay = read(path/"packed.json")
    log = path/"packed.log"
    kernel = "skip_sums" if name == "base" else "skip_"+name
    require(trace["log_sha256"] == replay["log"] == fingerprint(log)
            and trace["registry"] == replay["registry"] == t4_overlap.REGISTRY
            and replay["fusion"] == VARIANTS[name][0] and kernel in trace["launch"], "profile mismatch")
    _, intervals = requests(log.read_text().splitlines())
    require(len(intervals) == 8 and [(s["stage"],s["trial"]) for s in replay["samples"]]
            == [(stage,i) for stage in ("single","root") for i in range(4)], "unexpected samples")
    require(set(trace["kernel_busy_ms"]) == {"single", "root"} and
            all(len(values) == 3 and min(values) > 0 for values in trace["kernel_busy_ms"].values()),
            "missing device times")
    leaf = trace["median_kernel_ms"]["single/Keccak reduction"]
    reduction = median((r["Keccak reduction"][1]-r["Keccak reduction"][0])/1e6 for r in intervals[1:4])
    return dict(kernel_busy_ms=trace["kernel_busy_ms"], launch=trace["launch"], leaf_kernel_ms=leaf, reduction_ms=reduction,
                reduction_us_per_signature=reduction*1000/256, skip_us_per_signature=leaf[kernel]*1000/256,
                log=fingerprint(log), trace=trace["trace_sha256"], summary=fingerprint(path.with_suffix(".recheck")))


def clocks(path):
    readings = [[] for _ in range(4)]
    with path.open() as f:
        for row in csv.reader(f):
            if len(row) == 8 and int(row[2]) >= 50:
                readings[int(row[1])].append(int(row[6]))
    require(all(readings), "missing active clock samples")
    return [median(card) for card in readings]


def collect(folder):
    control = read(folder/"old1.json")
    sha = fingerprint(folder/"old1.json")
    require(sha == "bee563ff4322de3dd64a5d9f785ca00d983e409b173e948134dc88e169729c98", "wrong control")
    registry = folder/"lab/worker/target/protocols-v6-policy/cuda-qualified.json"
    build = read(registry)["builds"]["6"]
    require(fingerprint(registry) == t4_overlap.REGISTRY and build["profile"]["guest"] == GUESTS["6"]
            and build["gpu_trees"] == {"v6_cuda": DONOR}, "changed v6 worker")
    checks = [folder/f"check{i}.log" for i in range(4)]
    require(all("Profile checks passed" in f.read_text() for f in checks)
            and (folder/"build.log").read_text().count(t4_overlap.REGISTRY) == 4, "qualification missing")
    require("Six independently verified leaves, two rejected requests" in (folder/"smoke.log").read_text(),
            "missing paired recovery")
    result = dict(devices=control["devices"], control=sha, corpus=t4_fresh.USERS, guest=GUESTS["6"],
                  registry=t4_overlap.REGISTRY, revision=t4_overlap.REVISION, donor=DONOR, worker=build["files"],
                  worker_source=build["cuda"]["worker_source"], checks=list(map(fingerprint,checks)),
                  recovery=fingerprint(folder/"smoke.log"),
                  batches=[{key:r[key] for key in KEYS} for r in control["samples"]],
                  traces={k:kernels(folder,k) for k in ("base","compact","full")},
                  direct={k:direct(folder,k,control) for k in VARIANTS}, service={})
    for name in ("stock","compact"):
        path = folder/("svc"+name+".json")
        run = read(path)
        t4_fresh.compare(control,run)
        require(run["overlap"]["fusion"] == (None if name == "stock" else name)
                and not run["overlap"]["wait_us"], "wrong service configuration")
        result["service"][name] = dict(summarize(run["samples"]), service=run["service"],
            active_sm_mhz=clocks(path.with_suffix(".gpu")), clock_log=fingerprint(path.with_suffix(".gpu")),
            inventory=run["inventory"], telemetry=run["telemetry"], launches=run["overlap"]["launches"],
            source=fingerprint(path))
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    print(json.dumps(collect(parser.parse_args().folder), indent=2))
