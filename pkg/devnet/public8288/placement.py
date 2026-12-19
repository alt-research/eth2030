"""Read-only placement checks for the isolated Silver and Linux Builder trial."""
from collections import Counter
import json
import os
from pathlib import Path
import subprocess
import sys
import time

GIB = 1 << 30
BUILDER = {0, 1, 8, 9}
VC, NODES = set(range(3, 8)), set(range(3))


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def tasks(pid):
    proc = Path("/proc") / str(pid)
    name = (proc/"comm").read_text().strip()
    masks = []
    for task in (proc/"task").iterdir():
        try:
            masks.append(os.sched_getaffinity(int(task.name)))
        except ProcessLookupError:
            continue
    return name, masks


def check_masks(masks, allowed):
    require(masks and all(mask and mask <= allowed for mask in masks), "out-of-pool or missing thread")
    return len(masks)


def check_limits(values, events):
    require(values["high"] == 14*GIB and values["max"] == 16*GIB and
            values["swap.max"] == values["swap.current"] == 0, "memory isolation changed")
    require(0 < values["current"] <= values["peak"] <= values["max"], "invalid usage")
    require(all(events[k] == 0 for k in ("high", "max", "oom", "oom_kill")), "memory pressure")


def builder(unit):
    group = subprocess.check_output(["systemctl", "--user", "show", unit, "-p", "ControlGroup",
                                     "--value"], text=True).strip()
    require(group.endswith("/app.slice/"+unit), "inactive Builder")
    root = Path("/sys/fs/cgroup")/group.lstrip("/")
    memory = {k: int((root/("memory."+k)).read_text())
              for k in ("high", "max", "swap.max", "swap.current", "current", "peak")}
    events = {k: int(v) for k, v in (line.split() for line in (root/"memory.events").read_text().splitlines())}
    check_limits(memory, events)
    counts = Counter()
    total = 0
    for pid in (root/"cgroup.procs").read_text().split():
        try:
            name, masks = tasks(pid)
        except (FileNotFoundError, ProcessLookupError):
            continue
        total += check_masks(masks, BUILDER)
        counts[name] += 1
    require(counts["el"] == 2 and counts["lighthouse"] == 4, "missing Builder network")
    return dict(cpus=sorted(BUILDER), processes=counts, threads=total, memory=memory, events=events)


def silver(directory):
    result = {}
    for role in ("vc", "bn1", "bn2", "bn3", "geth1", "geth2", "geth3"):
        pid = int((directory/(role+".pid")).read_text())
        name, masks = tasks(pid)
        expected = "silver-vc" if role == "vc" else "geth" if role.startswith("geth") else (
            "silver" if role == "bn1" else "silver-peer")
        require(name == expected, "unexpected Silver process "+name)
        result[role] = check_masks(masks, VC if role == "vc" else NODES)
    mem = {k.rstrip(":"): int(v) for k, v, *_ in
           (line.split() for line in Path("/proc/meminfo").read_text().splitlines())}
    require(11*1024**2 <= mem["MemTotal"] <= 12*1024**2 and mem["SwapTotal"] == 0, "guest memory")
    return dict(threads=result, vc=sorted(VC), nodes=sorted(NODES), available_kib=mem["MemAvailable"])


def coverage(rows, start, end):
    for side in ("silver", "builder"):
        samples = [r for r in rows if r["role"] == side]
        times = [r["time"] for r in samples]
        require(times and times[0] < start < end < times[-1] and
                all(0 < b-a <= 60 for a, b in zip(times, times[1:])), "incomplete "+side+" coverage")
        if side == "builder":
            for row in samples:
                require(set(row["cpus"]) == BUILDER, "changed Builder CPUs")
                check_limits(row["memory"], row["events"])
        else:
            for row in samples:
                require(set(row["vc"]) == VC and set(row["nodes"]) == NODES, "changed Silver CPUs")
    return dict(samples=dict(Counter(r["role"] for r in rows)),
                max_builder_bytes=max(r["memory"]["peak"] for r in rows if r["role"] == "builder"),
                min_silver_available_kib=min(r["available_kib"] for r in rows if r["role"] == "silver"),
                builder=sorted(BUILDER), vc=sorted(VC), nodes=sorted(NODES))


if __name__ == "__main__":
    role, target = sys.argv[1:]
    require(role in ("silver", "builder"), "unknown role")
    print(json.dumps(dict(role=role, time=time.time(),
                          **(builder(target) if role == "builder" else silver(Path(target))))))
