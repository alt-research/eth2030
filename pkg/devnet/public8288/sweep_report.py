"""Summarize closed CUDA sweeps without publishing signed transactions."""
import base64
import hashlib
import json
import sys
from pathlib import Path


def summarize(capture, timing):
    with capture.open() as f:
        rows = [json.loads(line) for line in f]
    calls = [dict(pair.split("=", 1) for pair in line.split() if "=" in pair)
             for line in timing.read_text().splitlines() if "P0 aggregation timing" in line]
    if any(c["success"] != "true" or c["small_cpu"] != "false" or c["local_hit"] != "false"
           for c in calls):
        raise ValueError("failed or substituted provider")
    leaves = [r for r in rows if r["kind"] == "leaf"]
    size = 16*len(leaves)
    if (size < 16 or size > 1024 or size & (size-1) or rows[:len(leaves)] != leaves
            or [r["first"] for r in leaves] != list(range(0, size, 16))
            or len({tx for r in leaves for tx in r["tx"]}) != size):
        raise ValueError("wrong inventory")
    for leaf in leaves:
        wrapper = base64.b64decode(leaf["wrapper"], validate=True)
        if (len(leaf["tx"]) != 16 or not 0 < leaf["bytes"] < len(wrapper) or not calls
                or hashlib.sha256(wrapper[-leaf["bytes"]:]).hexdigest() != calls.pop(0)["proof_sha256"]):
            raise ValueError("leaf proof mismatch")
    result = []
    scheduled = any("budget_us" in row for row in rows)
    prepared = [dict(pair.split("=", 1) for pair in line.split() if "=" in pair)
                for line in timing.read_text().splitlines() if "P1 prepared recursive selection" in line]
    for row in rows[len(leaves):]:
        kind, n, count = row["kind"], row["n"], row["selected"]
        if kind not in ("direct", "recursive", "pruned") or not 16 <= n <= size:
            raise ValueError("unexpected candidate")
        if count != (n*3//4 if kind == "pruned" else n) or row["raw_bytes"] != count*5646:
            raise ValueError("wrong selection size")
        proof = base64.b64decode(row.pop("proof"), validate=True)
        if len(proof) != row["bytes"] or hashlib.sha256(proof).hexdigest() != row["sha256"]:
            raise ValueError("proof mismatch")
        groups = (n+15)//16
        steps = 1 if kind == "direct" else max(1, (groups+13)//15)
        warm = scheduled and groups > 5 and kind != "pruned"
        if scheduled:
            steps = 1
            if row.get("budget_us") != 2400000 or not 0 < row["us"] <= row["budget_us"]:
                raise ValueError("final selection exceeded P1 deadline")
            if warm:
                if not prepared:
                    raise ValueError("missing P1 preparation")
                plan = prepared.pop(0)
                k = int(plan["calls"])
                if (not 1 <= k <= 5 or len(calls) < k or plan["proof_sha256"] != row["sha256"]
                        or calls[k-1]["proof_sha256"] != row["sha256"]
                        or int(plan["children"]) != (groups if kind == "recursive" else 0)
                        or not 0 < int(plan["elapsed_us"]) <= row["prepare_us"]
                        or sum(int(c["trees"]) for c in calls[:k]) != row["prepare_trees"]
                        or int(plan["trees"]) != row["prepare_trees"]):
                    raise ValueError("wrong prepared root or timing")
                if kind == "recursive" and not all(c["ops"] == "AGG3" and int(c["trees"]) > 0
                                                   and c["uploaded"] == "0" for c in calls[:k]):
                    raise ValueError("missing proof-only preparation")
                row["prepare_calls"] = k
                calls = calls[k:]
            elif kind == "direct":
                if not calls or calls[0]["stage"] != "prepare" or int(calls[0]["trees"]) != row["prepare_trees"]:
                    raise ValueError("missing direct inventory")
                calls.pop(0)
        trace, calls = calls[:steps], calls[steps:]
        if len(trace) != steps or trace[-1]["proof_sha256"] != row["sha256"]:
            raise ValueError("missing matching final proof")
        if warm and (trace[0]["ops"] != '""' or trace[0]["trees"] != "0"):
            raise ValueError("prepared selection was recomputed")
        recursive = kind == "pruned" or kind == "recursive" and n > 16 and not warm
        if recursive and any(c["ops"] != "AGG3" or int(c["trees"]) <= 0 for c in trace):
            raise ValueError("missing recursive CUDA work")
        result.append(dict(row, saved=count*5646-len(proof), trees=sum(int(c["trees"]) for c in trace),
                           agg3=steps if recursive else 0))
    widths = [16, 32, 33, 34, 35, 36, 37, 38, 40, 48, 64, 128, 256, 512, 1024]
    if size == 64:
        widths = list(range(16, 41))+[48, 64]
    expected = [(n, k) for n in widths if n <= size for k in ("direct", "recursive", "pruned")
                if k != "pruned" or not n & (n-1)]
    if prepared or calls or [(r["n"], r["kind"]) for r in result] != expected:
        raise ValueError("missing or extra comparisons")
    return dict(capture=hashlib.sha256(capture.read_bytes()).hexdigest(),
                timing=hashlib.sha256(timing.read_bytes()).hexdigest(),
                leaf_us=sum(r["us"] for r in leaves), users=size, results=result)


if __name__ == "__main__":
    print(json.dumps(summarize(Path(sys.argv[1]), Path(sys.argv[2])), indent=2))
