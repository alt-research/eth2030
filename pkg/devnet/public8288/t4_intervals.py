"""Join direct LPW1 intervals with Rust phases and per-process Nsight Systems events."""
from collections import defaultdict
import json
from pathlib import Path
import sqlite3
from statistics import median


def merged(spans):
    result = []
    for start, end in sorted(spans):
        if end < start:
            raise ValueError("negative interval")
        if result and start <= result[-1][1]:
            result[-1] = result[-1][0], max(result[-1][1], end)
        else:
            result.append((start, end))
    return result


def duration(spans):
    return sum(b-a for a, b in merged(spans))


def overlap(left, right):
    return duration(left) + duration(right) - duration(left+right)


def gpu_trace(path):
    events = defaultdict(list)
    db = sqlite3.connect(path.resolve().as_uri()+"?mode=ro", uri=True)
    try:
        epoch = db.execute("SELECT * FROM TARGET_INFO_SESSION_START_TIME").fetchone()[0]
        for table, extra in [("KERNEL", "0"), ("MEMCPY", "bytes")]:
            query = f"SELECT globalPid,start,end,{extra} FROM CUPTI_ACTIVITY_KIND_{table}"
            if table == "MEMCPY":
                query += " WHERE copyKind=1"
            for pid, start, end, size in db.execute(query):
                events[(pid >> 24) & 0xffffff].append((epoch+start, epoch+end, size))
    finally:
        db.close()
    return events


def analyze(path):
    trace = path.with_suffix(".sqlite")
    gpu = gpu_trace(trace) if trace.exists() else {}
    phases = defaultdict(list)
    for line in path.with_suffix(".log").read_text().splitlines():
        if line.startswith("phase|"):
            _, pid, name, us, stamp = line.split("|")
            phases[int(pid)].append((int(stamp)*1000, name, int(us)))
    report = json.loads(path.read_bytes())
    groups = {"leaf": defaultdict(list), "root": defaultdict(list)}
    devices = defaultdict(list)
    for sample in report["samples"][1:]:
        waves = defaultdict(list)
        for r in [*sample["leaves"], sample["root"]]:
            root = r is sample["root"]
            rows = groups["root" if root else "leaf"]
            pid = r["pid"]
            start = r["start_ns"]
            end = start + r["elapsed_ns"]
            for field in ("elapsed_ns", "cpu_ns", "wait_ns"):
                rows[field[:-3]].append(r[field]/1e6)
            for stamp, name, us in phases[pid]:
                if start <= stamp <= end:
                    rows[name].append(us/1000)
            if not root:
                waves[r["gpu"]].append((start, end))
            if gpu:
                selected = [(a, b, n) for a,b,n in gpu[pid] if start <= a < end]
                kernels = [(a,b) for a,b,n in selected if not n]
                uploads = [(a,b) for a,b,n in selected if n]
                if not kernels or not uploads:
                    raise ValueError("missing CUDA range for live request")
                rows["kernels"].append(duration(kernels)/1e6)
                rows["upload"].append(duration(uploads)/1e6)
                rows["upload_MiB"].append(sum(n for a,b,n in selected)/(1<<20))
                rows["first_upload"].append((min(a for a,b in uploads)-start)/1e6)
        if len(waves) != 4:
            raise ValueError("expected four active devices")
        for d, spans in waves.items():
            pids = {r["pid"] for r in sample["leaves"] if r["gpu"] == d}
            if len(pids) != 2:
                raise ValueError("missing GPU lane")
            a, b = min(x for x,y in spans), max(y for x,y in spans)
            item = dict(start=a, end=b, leaves=len(spans))
            if gpu:
                events = [(x,y,n) for pid in pids for x,y,n in gpu[pid] if a <= x < b]
                k = [(x,y) for x,y,n in events if not n]
                u = [(x,y) for x,y,n in events if n]
                item.update(kernel_ms=duration(k)/1e6, upload_ms=duration(u)/1e6,
                            overlap_ms=overlap(k,u)/1e6, other_ms=((b-a)-duration(k+u))/1e6)
            devices[d].append(item)
    if phases:
        for g in groups.values():
            for name in ("Request", "Raw checks", "Proof check", "Execute program", "Build witness",
                         "Children", "Commit", "Keccak reduction", "PCS open"):
                if len(g[name]) != len(g["elapsed"]):
                    raise ValueError(f"incomplete {name} measurements")

    def metrics(g):
        return {name: round(median(vals), 3) for name, vals in g.items()}
    return dict(leaf_ms=metrics(groups["leaf"]), root_ms=metrics(groups["root"]), devices=devices)


if __name__ == "__main__":
    import sys
    print(json.dumps(analyze(Path(sys.argv[1])), indent=2))
