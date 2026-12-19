"""Explicit, process-lifetime affinity for the dedicated CUDA devnet services."""
import argparse
import json
import os
from pathlib import Path
import subprocess


def layout(cores, host):
    # Group siblings, even when the logical CPU ids are interleaved.
    groups = [set(cores[k]) for k in sorted(cores)]
    if len(groups) != 8 or any(len(g) != 2 for g in groups) or len(set.union(*groups)) != 16:
        raise ValueError("expected eight physical cores with SMT2")
    if host == "p40":
        return {"builder": set.union(*groups[2:5]), "mixed": set.union(*groups[5:])}
    if host == "silver":
        return {"silver": set.union(*groups[2:])}
    raise ValueError("unknown device layout")


def topology():
    cores = {}
    for line in subprocess.check_output(["lscpu", "-p=CPU,CORE,SOCKET"], text=True).splitlines():
        if line and not line.startswith("#"):
            cpu, core, socket = map(int, line.split(","))
            cores.setdefault((socket, core), set()).add(cpu)
    return cores


def threads(role):
    unit = "pq-cuda-9bcb4e2cc-" + role + ".service"
    cg = subprocess.check_output(["systemctl", "--user", "show", unit,
                                  "--property=ControlGroup", "--value"], text=True).strip()
    if not cg.endswith("/app.slice/" + unit):
        raise RuntimeError("inactive or unexpected service")
    group = Path("/sys/fs/cgroup") / cg.lstrip("/")
    pids = (group / "cgroup.procs").read_text().split()
    result = {}
    for pid in pids:
        proc = Path("/proc") / pid
        if proc.stat().st_uid != os.getuid() or (proc/"comm").read_text().strip() not in (
                "leanvm-profiles", "profile-prover", "xmss-worker"):
            raise RuntimeError("unexpected process")
        for task in (proc/"task").iterdir():
            result[task] = os.sched_getaffinity(int(task.name))
    if not result or len(pids) < 2:
        raise RuntimeError("missing prover")
    return result


def set_masks(roles, apply):
    before = {role: threads(role) for role in roles}
    changed = {}
    try:
        if apply:
            for role, tasks in before.items():
                for task, mask in tasks.items():
                    if mask == roles[role]:
                        continue
                    if not roles[role] <= mask:
                        raise RuntimeError("refusing to widen an existing affinity")
                    if task.exists():
                        os.sched_setaffinity(int(task.name), roles[role])
                        changed[task] = mask
        report = {}
        for role, cpus in roles.items():
            tasks = threads(role)
            if any(actual != cpus for actual in tasks.values()):
                raise RuntimeError("affinity mismatch, repeat after service startup")
            report[role] = dict(cpus=sorted(cpus), threads=len(tasks))
        return report
    except BaseException:
        for task, mask in changed.items():
            if task.exists():
                os.sched_setaffinity(int(task.name), mask)
        raise


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("host", choices=["p40", "silver"])
    parser.add_argument("--apply", action="store_true")
    args = parser.parse_args()
    print(json.dumps(set_masks(layout(topology(), args.host), args.apply)))
