"""Recheck the root critical path against the actual per-request prepare events."""
import argparse
import json
from pathlib import Path
from statistics import median

from gpu_compare import GUESTS
import t4_fresh
import t4_stream as stream
import t4_workload
from t4_matrix import DONOR, fingerprint, require
from t4_fusion_receipt import KEYS, direct_samples, read
from t4_split_receipt import carries
from t4_work_receipt import CONTROL, qualification, stage
from t4_power_receipt import distribution, validate_samples


CASES = {
    "aheadstream": ("stream",12),
    "serial": ("serial",0),
    "aheadwitness": ("witness",12),
    "aheadserial": ("serial",12),
    "stream": ("stream",0),
    "serial2": ("serial",0),
    "aheadstream15": ("stream",15),
}
PHASES = ("Children","Execute program","Build witness","Commit","Prove bus","Prove constraints",
          "Keccak reduction","PCS open","Proof check","Request")


def root_phases(log, rows):
    # Each root owns GPU 3 exclusively after the final leaf. Select by
    # wall-clock window as both producer lanes share the same log.
    timings = []
    for line in log.splitlines():
        if line.startswith("phase|"):
            _,pid,phase,duration,stop = line.split("|")
            if phase in PHASES:
                timings.append((int(pid),phase,int(duration),int(stop)))
    result = []
    for row in rows:
        _,start,end = row["window_us"]
        found = {}
        for pid,phase,duration,stop in timings:
            if not start <= stop < end:
                continue
            require(pid==row["root"]["pid"] and 0<duration<=stop-start+10 and phase not in found,
                    "out-of-window or duplicate root phase")
            found[phase] = (stop-duration,stop)
        require(set(found)==set(PHASES),"missing root phase")
        begin = found["Request"][0]
        require(begin<=found["Children"][0]<=found["Children"][1]<=found["Execute program"][0],
                "wrong root execution order")
        item = {k:(found[k][1]-found[k][0])/1000 for k in PHASES}
        item["before_execution"] = (found["Execute program"][0]-begin)/1000
        result.append(item)
    return dict(ms=result,warm_ms={k:median(s[k] for s in result[1:8]) for k in result[0]})


def fleet(folder, name, control):
    mode,ahead = CASES[name]
    run,logs,data = direct_samples(folder,name,control,stream.REGISTRY)
    require(run["placement"]=="fixed" and run["offset_ms"]==300 and run["duplex"]=="duplex"
            and run["ahead"]==ahead, "wrong schedule")
    require(run["sums"]["recovered"]==0 and 0<run["sums"]["blocks"]<=174*run["sums"]["consumed"],
            "wrong helper work")
    require(t4_workload.events(mode,logs,data["batch"])==run["work"],"wrong settings")
    rows = run["samples"]
    gaps = validate_samples(rows,"fixed",300)
    events = stream.trace(logs[3],rows,mode,ahead)
    require(events==run["stream"],"worker handoff counters changed")
    return dict(data,mode=mode,ahead=ahead,events=events,phases=root_phases(logs[3],rows),
                carry=carries(logs[3],9),max_sample_gap_us=gaps,warm_devices=distribution(rows[1:8]))


def collect(folder):
    control = read(folder/"old1.json")
    require(fingerprint(folder/"old1.json")==CONTROL and len(control["samples"])==9 and
            len({r["input_sha256"] for r in control["samples"]})==9,"changed reference")
    replay = stage(folder,"stagestream","stream",stream.REGISTRY)
    lines = (folder/"stagestream/packed.log").read_text()
    replay["carry"] = carries(lines,4)
    require(lines.splitlines().count("prepared|16|16")==4,"wrong replay")
    result = dict(guest=GUESTS["6"], donor=DONOR, revision=stream.REVISION,control=CONTROL,
                  devices=control["devices"],corpus=t4_fresh.USERS,
                  batches=[{k:r[k] for k in KEYS} for r in control["samples"]],
                  qualification=qualification(folder,stream.REGISTRY), replay=replay,
                  direct={name:fleet(folder,name,control) for name in CASES})
    for name,messages in (("smoke",("Six independently verified leaves, two rejected requests",)),
                          ("faults",("Independent CPU verification passed.","All 24 invalid batches rejected.")),
                          ("recovery",("Stream recovery passed. Three matching CPU-verified roots and one invalid replacement rejected.",))):
        path=folder/(name+".log")
        require(all(msg in path.read_text() for msg in messages),"missing recovery check")
        result[name]=fingerprint(path)
    return result


if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder",type=Path)
    print(json.dumps(collect(parser.parse_args().folder),indent=2))
