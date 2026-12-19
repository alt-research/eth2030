"""Explicit CPU affinity for the dedicated CUDA devnet services."""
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


def unit_name(role):
    return "pq-cuda-9bcb4e2cc-" + role + ".service"


def threads(role):
    unit = unit_name(role)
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


def set_masks(roles, apply, *, persist_root=None):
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
        if persist_root is not None:
            # Keep live affinity and managed startup settings in one rollback scope.
            install(roles, persist_root)
        return report
    except BaseException:
        for task, mask in changed.items():
            if task.exists():
                os.sched_setaffinity(int(task.name), mask)
        raise


def install(roles, root):
    # Keep sibling services and pre-existing user overrides untouched.
    added = []
    try:
        for role, cpus in roles.items():
            unit = unit_name(role)
            if not (root/unit).is_file():
                raise RuntimeError("missing dedicated user unit")
            folder = root/(unit+".d")
            if folder.is_symlink():
                raise RuntimeError("unexpected drop-in symlink")
            folder.mkdir(exist_ok=True)
            target = folder/"60-public8288-cpu.conf"
            text = "[Service]\nCPUAffinity=" + " ".join(map(str, sorted(cpus))) + "\n"
            if target.exists():
                if target.is_symlink() or target.read_text() != text:
                    raise RuntimeError("conflicting affinity override")
                continue
            with target.open("x") as f:
                added.append(target)
                f.write(text)
        reload_units()
        for role, cpus in roles.items():
            actual = subprocess.check_output(["systemctl", "--user", "show", unit_name(role),
                                              "-p", "CPUAffinity", "--value"], text=True)
            if expand(actual) != cpus:
                raise RuntimeError("systemd did not load the requested mask")
    except BaseException:
        for path in added:
            path.unlink()
        if added:
            reload_units()
        raise


def reload_units():
    subprocess.run(["systemctl", "--user", "daemon-reload"], check=True)


def expand(mask):
    cpus = set()
    for field in mask.replace(",", " ").split():
        parts = field.split("-")
        cpus.update(range(int(parts[0]), int(parts[-1])+1))
    return cpus


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("host", choices=["p40", "silver"])
    parser.add_argument("--apply", action="store_true")
    parser.add_argument("--persist", action="store_true", help="install per-unit systemd user drop-ins")
    args = parser.parse_args()
    roles = layout(topology(), args.host)
    root = Path.home()/".config/systemd/user" if args.persist else None
    report = set_masks(roles, args.apply, persist_root=root)
    print(json.dumps(report))
