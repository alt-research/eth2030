"""Local v6 reduction trials. Never transmit secrets or speculative results to a service."""
import socket
import struct
import time

REVISION = "985bfcc0cb262c45dabc90e3da576bce902efde3"
REGISTRY = "c2582f46f96b4eebf7153d112730b5655056f28123967dba4d434ca23b2ae6f3"


def submit(path, generation, index, child):
    try:
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as sock:
            sock.settimeout(1)
            sock.connect(str(path))
            sock.sendall(struct.pack(">QII", generation, index, len(child)) + child)
            if sock.recv(1) == b"\x01":
                return time.monotonic()
    except OSError:
        pass
    # Speculation may fail. The normal request always carries all children.
    return None


def check(registry, paired, mode, wait, early):
    if mode or early or wait:
        if registry != REGISTRY or not paired or not 0 <= wait <= 10000 or (wait and not mode):
            raise ValueError("need private paired fusion worker and bounded wait")


def events(cards, samples, mode, wait, early):
    launches, hits = [], []
    for device, log in enumerate(cards):
        counts = dict(pair=0, single=0)
        for line in log.splitlines():
            if line.startswith("fusion|"):
                _, pid, event, tasks = line.split("|")
                if not mode or int(tasks) <= 0 or int(pid) <= 0 or event not in counts or (event == "pair" and not wait):
                    raise ValueError("unexpected launch")
                counts[event] += 1
            if line.startswith("early|"):
                _, pid, used = line.split("|")
                if device != 3 or int(pid) <= 0 or not early:
                    raise ValueError("unexpected early check")
                hits.append(int(used))
        if mode and not sum(counts.values()):
            raise ValueError("no fused work")
        launches.append(counts)
    if early and (hits != [s["accepted"] for s in samples] or
                  any(not 0 <= s["before_barrier"] <= s["accepted"] <= 16 for s in samples)):
        raise ValueError("missing or stale child")
    return dict(fusion=mode, wait_us=wait, launches=launches, hits=hits)


def validate(stats, cards, *, service=False):
    if not isinstance(stats, dict) or not {"fusion", "wait_us", "launches", "hits"} == set(stats):
        raise ValueError("missing reduction report")
    mode, wait = stats["fusion"], stats["wait_us"]
    if (mode not in (None, "compact", "full") or type(wait) is not int or
            len(stats["launches"]) != 4 or len(cards) != 4 or (service and stats["hits"])):
        raise ValueError("invalid trial configuration")
    check(REGISTRY, True, mode, wait, False)
    for card, counts in zip(cards, stats["launches"]):
        if (set(counts) != {"single", "pair"} or any(type(v) is not int or v < 0 for v in counts.values())
                or (counts["pair"] and not wait) or 2*counts["pair"] > 12*card["leaf"]):
            raise ValueError("invalid pair count")
        # Each locked 256-record leaf and 16-child root performs 12 rounds.
        if 2*counts["pair"] + counts["single"] != (12*(card["leaf"]+card["root"]) if mode else 0):
            raise ValueError("incomplete reduction counts")
