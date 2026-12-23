"""Check cold LPW1 dispatch and summarize device measurements by proof phase."""
import argparse
import json
from pathlib import Path
from statistics import median

from gpu_compare import GUESTS
import t4_fresh
import t4_power as power
import t4_workload
from t4_matrix import DONOR, fingerprint, require
from t4_fusion_receipt import KEYS, direct_samples, read
from t4_split_receipt import carries
from t4_work_receipt import CONTROL, qualification, stage

CASES = {
    "reference": ("reference","fixed",300),
    "balancereference": ("reference","balance",300),
    "tuned": ("tuned","fixed",300),
    "fastreference": ("reference","fixed",180),
    "reference2": ("reference","fixed",300),
    "capreference": ("reference","cap",300),
}


def trace(folder, mode):
    name = "ns"+mode
    info = stage(folder,name,mode,power.REGISTRY)
    info["carry"] = carries((folder/name/"packed.log").read_text(),4)
    kernels = read(folder/(name+".kernels"))
    skip = "skip_sums" if mode=="reference" else "skip_groups"
    suffix = "" if mode=="reference" else "_trim"
    info["skip_launch"] = kernels["launch"][skip]
    for size in ("single","root"):
        reduction = kernels["median_kernel_ms"][size+"/Keccak reduction"]
        opening = kernels["median_kernel_ms"][size+"/PCS open"]
        require(set(reduction) & {"skip_sums","skip_groups","skip_five"} == {skip}
                and set(opening) & {"lane_dots","lane_dots_trim"} == {"lane_dots"+suffix},
                "different kernels executed")
        info[size] = dict(skip_ms=reduction[skip], dots_ms=opening["lane_dots"+suffix],
                          bitfold_ms=opening["lane_bitfold"+suffix],
                          busy_ms=median(info["kernel_busy_ms"][size]))
    return info


def weighted(series, start, end):
    """Use the nearest reading within a phase, including the two partial edges."""
    selected = [(t,v) for t,v in series if start <= t < end]
    require(selected and end>start,"missing phase sample")
    times, values = zip(*selected)
    bounds = [start, *((a+b)/2 for a,b in zip(times,times[1:])), end]
    return sum(v*(b-a) for v,a,b in zip(values,bounds,bounds[1:]))/(end-start)


def distribution(rows):
    stats = []
    for phase,card_ids in ((0,range(4)),(1,[3])):
        cards = []
        for d in card_ids:
            by_card = {}
            for key,_ in power.FIELDS:
                means = []
                for r in rows:
                    start,end = r["window_us"][phase:phase+2]
                    means.append(weighted(r["cards"][d][key],start,end))
                by_card[key] = round(median(means),3)
            cards.append(by_card)
        stats.append(cards)
    return dict(leaf=stats[0], root_owner=stats[1][0])


def validate_samples(rows, strategy, offset):
    previous = None
    gaps = dict.fromkeys((k for k,_ in power.FIELDS),0)
    for row in rows:
        power.profile(row)
        start,mid,end = row["window_us"]
        if previous:
            require(start>=previous["window_us"][-1],"overlapping requests")
        expect = power.delays(strategy,offset,previous)
        require(row["offsets_ms"]==expect, "changed pacing")
        for event in row["leaves"]+[row["root"]]:
            a = event["start_ns"]//1000
            b = (event["start_ns"]+event["elapsed_ns"])//1000
            if event is row["root"]:
                require(mid<=a<b<=end+1000, "root timestamp mismatch")
            else:
                require(start<=a<b<=mid+1000,"leaf timestamp mismatch")
        for d in range(4):
            next_lane = min(x["start_ns"] for x in row["leaves"] if x["gpu"]==d and x["lane"]==1)
            require(next_lane//1000>=start+expect[d]*1000-1000, "second lane launched early")
            for key in gaps:
                ts = [start,*[v[0] for v in row["cards"][d][key]],end]
                gaps[key] = max(gaps[key],max(b-a for a,b in zip(ts,ts[1:])))
        previous = row
    return gaps


def fleet(folder, name, control):
    mode, strategy, offset = CASES[name]
    run, logs, data = direct_samples(folder,name,control,power.REGISTRY)
    require(run["placement"]==strategy and run["offset_ms"]==offset and run.get("duplex")=="duplex",
            "changed trial")
    require(run["sums"]["recovered"]==0 and 0<run["sums"]["blocks"]<=174*run["sums"]["consumed"],
            "wrong helper workload")
    work = t4_workload.events(mode,logs,data["batch"])
    require(work==run["work"], "wrong VM configuration")
    rows = run["samples"]
    gaps = validate_samples(rows,strategy,offset)
    # Compare the same seven signed cohorts even if clocks drift between runs.
    # Keep each card separate and preserve the measured spread between final leaves.
    tail = []
    for row in rows[1:8]:
        fins = [max(l["start_ns"]+l["elapsed_ns"] for l in row["leaves"] if l["gpu"]==d)
                for d in range(4)]
        tail.append((max(fins)-min(fins))/1e6)
    return dict(data,mode=mode, placement=strategy,carry=carries(logs[3],9),last_leaf_spread_ms=tail,
                max_sample_gap_us=gaps, warm_devices=distribution(rows[1:8]),
                dispatch_offsets_ms=[r["offsets_ms"] for r in rows])


def collect(folder):
    control = read(folder/"old1.json")
    require(fingerprint(folder/"old1.json")==CONTROL and len(control["samples"])==9 and
            len({r["input_sha256"] for r in control["samples"]})==9, "wrong reference")
    result = dict(guest=GUESTS["6"], donor=DONOR, revision=power.REVISION, control=CONTROL,
                  devices=control["devices"], corpus=t4_fresh.USERS,
                  batches=[{k:r[k] for k in KEYS} for r in control["samples"]],
                  qualification=qualification(folder,power.REGISTRY),
                  stages={k:trace(folder,k) for k in ("reference","tuned","tight")},
                  direct={k:fleet(folder,k,control) for k in CASES})
    for name,messages in (("smoke",("Six independently verified leaves, two rejected requests",)),
                          ("faults",("Independent CPU verification passed.","All 24 invalid batches rejected."))):
        path = folder/(name+".log")
        require(all(msg in path.read_text() for msg in messages),"incomplete fault checks")
        result[name] = fingerprint(path)
    return result


if __name__=="__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder",type=Path)
    print(json.dumps(collect(parser.parse_args().folder),indent=2))
