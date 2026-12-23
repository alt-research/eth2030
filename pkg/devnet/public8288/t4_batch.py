"""Measure two live LPW1 lanes sharing one context on each isolated T4."""
from collections import Counter
from pathlib import Path
import os

WIDE = "53127f46e8370f1b30b6af42593c23af363b3579"
WIDE_REGISTRY = "2f0bd7be1c24212968361a0f39acd8b937f46a37d754c44a0ce8c42e001fb4e8"
DUAL = "ad7101d5a29875c8197c026ae39bc7c9883cb07b"
DUAL_REGISTRY = "3129d7ffedb660944ff675fa186e50073f4392fe1c329808fd12aa022cbe7e84"
MODES = ("control", "tables", "paired", "shared")


def configure(mode, tmp, device):
    if mode not in MODES or device not in range(4):
        raise ValueError("unknown trial")
    os.environ.pop("T4_PAIR", None)
    if mode in ("paired", "shared"):
        folder = Path(tmp)
        if folder.is_symlink() or folder.stat().st_mode & 0o077 or folder.stat().st_uid != os.getuid():
            raise ValueError("private socket directory required")
        os.environ["T4_PAIR"] = str(folder/f"card{device}.sock")
    os.environ.update(T4_TABLES=str(int(mode in ("tables", "shared"))), T4_BATCH_STATS="1")


def report(mode, logs, *, openings=0):
    cards = []
    owners = set()
    for log in logs:
        lanes = set()
        tables = Counter()
        work = Counter()
        for line in log.splitlines():
            if line.startswith("lane|"):
                _, pid, lane, kind = line.split("|")
                if kind not in ("leaf", "other") or lane not in ("0", "1"):
                    raise ValueError("unknown work")
                lanes.add((int(pid), int(lane)))
                work[kind] += 1
            if line.startswith("table|"):
                _, pid, domain, rate, result = line.split("|")
                if result not in ("build", "own", "other") or not 0 < int(rate) < int(domain) < 32:
                    raise ValueError("unexpected table")
                if int(pid) not in {p for p, _ in lanes}:
                    raise ValueError("table outside the measured workers")
                tables[result] += 1
        processes = {p for p, _ in lanes}
        if owners & processes:
            raise ValueError("aliased process")
        owners.update(processes)
        cards.append(dict(processes=len(processes), lanes=len(lanes), leaf=work["leaf"], root=work["other"],
                          builds=tables["build"], same=tables["own"], shared=tables["other"]))
    check(mode, cards, openings=openings)
    return cards


def check(mode, cards, *, openings=0):
    if mode not in MODES or not isinstance(cards, list) or len(cards) != 4:
        raise ValueError("wrong fleet")
    if type(openings) is not int or openings < 0 or (openings and mode != "shared"):
        raise ValueError("invalid helper count")
    for device, card in enumerate(cards):
        if not isinstance(card, dict) or set(card) != {"processes", "lanes", "leaf", "root", "builds", "same", "shared"}:
            raise ValueError("incomplete lane counters")
        if card["processes"] != (1 if mode in ("paired", "shared") else 2) or card["lanes"] != 2:
            raise ValueError("unexpected lane placement")
        if any(type(n) is not int or n < 0 for n in card.values()):
            raise ValueError("invalid counts")
        if bool(card["shared"]) != (mode == "shared"):
            raise ValueError("wrong cross-lane reuse")
        if mode in ("tables", "shared"):
            # The locked v6 policy issues five NTT encodes for each
            # complete LPW1 leaf or root, including the reference request.
            trials = card["builds"] + card["same"] + card["shared"]
            # Only the fixed-root direct test can enable the PCS peer.
            # GPU 3 sends each upper subtree to GPU 2 for one extra encode.
            extra = openings if device == 2 else 0
            if trials != 5 * (card["leaf"] + card["root"]) + extra:
                raise ValueError("incomplete table measurements")
            if not card["builds"] or not card["same"]:
                raise ValueError("missing cache activity")
        elif card["builds"] or card["same"]:
            raise ValueError("unrequested reuse")
    if sum(c["leaf"] for c in cards) != 144 or sum(c["root"] for c in cards) != 9:
        raise ValueError("expected exactly sixteen fresh leaves per root")


def reference(control, batches, devices):
    import json
    from gpu_compare import GUESTS, digest
    raw = control.read_bytes()
    if digest(raw) != "bee563ff4322de3dd64a5d9f785ca00d983e409b173e948134dc88e169729c98":
        raise ValueError("need the qualified RC3 control")
    run = json.loads(raw)
    if run["devices"] != devices or [digest(b) for b in batches] != [s["input_sha256"] for s in run["samples"]]:
        raise ValueError("changed batch order or devices")
    return dict(matrix=[dict(s, profile="6", guest=GUESTS["6"], verified=True) for s in run["samples"]])
