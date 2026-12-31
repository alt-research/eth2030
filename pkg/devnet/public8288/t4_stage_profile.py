"""Attribute an isolated LPW1 replay to CUDA kernels using an Nsight Systems export."""
import argparse
from collections import defaultdict
import json
from pathlib import Path
import sqlite3
from statistics import median

from t4_matrix import fingerprint, require

STAGES = ("Keccak reduction", "Commit", "PCS open")


def requests(lines, *, include_total=False):
    result = []
    current = {}
    owner = None
    for line in lines:
        if not line.startswith("phase|"):
            continue
        _, process, name, duration, end = line.split("|")
        pid = int(process)
        if owner is None:
            owner = pid
        require(owner == pid, "mixed prover processes")
        if name in STAGES or name == "Request":
            require(name not in current and int(duration) > 0, "bad phase")
            current[name] = ((int(end)-int(duration))*1000, int(end)*1000)
        if name == "Request":
            require(all(stage in current for stage in STAGES), "missing phase")
            start, stop = current.pop(name)
            require(all(start <= a < b <= stop for a, b in current.values()), "phase outside request")
            if include_total:
                current["Request"] = (start, stop)
            result.append(current)
            current = {}
    require(not current and result, "truncated run")
    return owner, result


def busy_ns(kernels, start, end):
    """Union of GPU kernel intervals in this request. Kernels are ordered by start."""
    total = 0
    cursor = start
    for left, right, *_ in kernels:
        if left >= end:
            break
        right = min(right, end)
        total += max(0, right - max(left, cursor))
        cursor = max(cursor, right)
    return total


def profile(folder, trace, mode="packed"):
    receipt = json.loads((folder/(mode+".json")).read_bytes())
    log = folder/(mode+".log")
    require(fingerprint(log) == receipt["log"], "incorrect phase log")
    pid, intervals = requests(log.read_text().splitlines(), include_total=True)
    samples = receipt["samples"]
    require(len(samples) == len(intervals), "wrong request count")
    db = sqlite3.connect(trace.resolve().as_uri()+"?mode=ro", uri=True)
    try:
        epoch = db.execute("SELECT utcEpochNs FROM TARGET_INFO_SESSION_START_TIME").fetchone()[0]
        kernels = list(db.execute("""
            SELECT start+?, end+?, value, registersPerThread, staticSharedMemory, blockX, blockY
            FROM CUPTI_ACTIVITY_KIND_KERNEL JOIN StringIds ON shortName=id
            WHERE ((globalPid >> 24) & 16777215) = ?
            ORDER BY start""", (epoch, epoch, pid)))
        copies = list(db.execute("""
            SELECT start+?, end+?, copyKind, bytes
            FROM CUPTI_ACTIVITY_KIND_MEMCPY
            WHERE ((globalPid >> 24) & 16777215) = ? AND copyKind IN (1, 2)
            ORDER BY start""", (epoch,epoch,pid)))
    finally:
        db.close()
    groups = defaultdict(list)
    busy = defaultdict(list)
    launches = {}
    transfers = defaultdict(list)
    for sample, request in zip(samples, intervals):
        if not sample["trial"]:
            continue
        elapsed_ns = busy_ns(kernels, *request.pop("Request"))
        require(elapsed_ns > 0, "missing request kernels")
        busy[sample["stage"]].append(elapsed_ns/1e6)
        for stage, (a, b) in request.items():
            elapsed = defaultdict(int)
            for start, end, name, regs, shared, x, y in kernels:
                if end <= a or start >= b:
                    continue
                elapsed[name] += min(end,b)-max(start,a)
                if name in ("skip_sums", "skip_five", "skip_groups", "skip_full", "skip_compact", "ntt6", "ntt6_sparse"):
                    config = [regs, shared, x, y]
                    require(launches.setdefault(name, config) == config, "mixed CUDA launches")
            require(elapsed, "no CUDA work in phase")
            key = sample["stage"]+"/"+stage
            groups[key].append(elapsed)
            traffic = defaultdict(int)
            for start, end, kind, size in copies:
                if start >= b or end <= a:
                    continue
                direction = "H2D" if kind == 1 else "D2H"
                traffic[direction+"_ms"] += (min(end,b)-max(start,a))/1e6
                if start >= a:
                    traffic[direction+"_bytes"] += size
            transfers[key].append(traffic)
    require(len(launches) == 2 and len(groups) == 6, "incomplete kernel trace")
    summary = {}
    for group, rows in groups.items():
        names = set().union(*rows)
        summary[group] = {k: round(median(row.get(k,0) for row in rows)/1e6,3) for k in sorted(names)}
    io = {group:{k:round(median(row.get(k,0) for row in rows),4) for k in sorted(set().union(*rows))}
          for group,rows in transfers.items()}
    return dict(kernel_busy_ms=busy, median_transfers=io, trace_sha256=fingerprint(trace), log_sha256=receipt["log"], registry=receipt["registry"],
                launch=launches, median_kernel_ms=summary)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path)
    parser.add_argument("trace", type=Path)
    args = parser.parse_args()
    print(json.dumps(profile(args.folder,args.trace), indent=2))
