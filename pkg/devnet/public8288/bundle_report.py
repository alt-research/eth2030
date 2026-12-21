"""Summarize a closed four-payload run without publishing the signed corpus."""
import hashlib
import json
import math
from pathlib import Path
import sys

from cuda_service import bundle_hashes
from direct import validate, reconcile
from finalized_report import records


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def gpu_jobs(lines, blocks, mode):
    jobs = records(lines, "P0 aggregation timing")
    require(len(jobs) == 23, "expected three readiness probes and 20 workload calls")
    for job in jobs:
        require(job["success"] == "true" and job["ops"] == "AGG3"
                and job["small_cpu"] == job["local_hit"] == job["remote_hit"] == "false"
                and int(job["trees"]) > 0, "missing fresh CUDA work")
    for i, b in enumerate(blocks):
        start = 3+5*i
        group = jobs[start:start+5]
        require(group[-1]["proof_sha256"] == b["digest"]
                and [int(r["uploaded"]) for r in group] == [256 if mode == 0 else 0]*4+[0],
                "wrong root or witness mode")
    return [int(j["trees"]) for j in jobs]


def summary(root, log):
    setup = json.loads((root/"setup.json").read_text())
    result = json.loads((root/"direct.json").read_text())
    mode, blocks = result["mode"], result["blocks"]
    require(mode in (0, 1) and mode == setup["mode"] and setup["el_commit"] == result["source"]
            and setup["stream"] and setup["users"] == 4096 and not setup["preload"], "run identity")
    hashes = setup["sha256"]
    for name, digest in bundle_hashes(setup["service"], setup.get("cuda_worker")).items():
        require(hashes[name] == digest, "CUDA bundle mismatch")
    instances = setup["tenant_binding"]["instances"]+[setup["third_instance"]]
    require(len(set(instances)) == 3, "expected three GPU instances")
    checkpoints = result["checkpoints"]
    require(len(checkpoints) >= 2 and 0 < checkpoints[0]["epoch"] < checkpoints[-1]["epoch"]
            and len({row["finalized"] for row in checkpoints}) == len(checkpoints)
            and all(int(row["finalized"], 16) for row in checkpoints), "finality did not advance")
    validate(blocks, checkpoints[-1]["epoch"])
    require({b["producer"] for b in blocks} == {1, 2}, "missing second producer")
    require(len({b["hash"] for b in blocks}) == len({b["digest"] for b in blocks}) == 4,
            "repeated block or proof")
    rows = [json.loads(s) for s in (root/"submissions").read_text().splitlines()]
    require(len(rows) == 256 and len({tx for row in rows for tx in row["tx"]}) == 4096,
            "incomplete inventory")
    observed, sent = {}, {}
    for i, b in enumerate(blocks):
        t = 4*(b["slot"]-3)+2.5
        require(result["offsets"][i] == t and math.isfinite(b["wait"]), "offer clock")
        ids = []
        for j in range(i*64, (i+1)*64):
            row = rows[j]
            require(row["batch"] == j and len(row["tx"]) == 16 and
                    abs(row["sent"]-setup["genesis_time"]-t) < .001, "bad submission")
            ids.extend(row["tx"])
        sent.update(dict.fromkeys(ids, t))
        observed[b["number"]] = b["hash"], ids, b["wait"]
        require(0 < b["proof_bytes"] < b["count"]*5646, "proof size")
    original = [b.copy() for b in blocks]
    admissions = reconcile(root, blocks, setup["genesis_time"], observed, sent, [b["producer"] for b in blocks])
    require(original == blocks and result["admissions_us"] == admissions, "log mismatch")
    lines = log.read_text().splitlines()
    require(any(line.startswith("verified direct blocks ") for line in lines), "unclosed run")
    result["gpu_trees"] = gpu_jobs(lines, blocks, mode)
    result.update({k: setup[k] for k in ("genesis", "genesis_time", "genesis_validators_root",
                  "service", "cuda_worker", "groups_sha256", "sha256", "lookahead_ms")})
    result["instances"] = instances
    result["capture"] = {name: sha(root/name) for name in
                         ("setup.json", "direct.json", "submissions", "el1.log", "el2.log", "bn1.log", "bn2.log")}
    result["capture"]["launcher"] = sha(log)
    return result


if __name__ == "__main__":
    print(json.dumps(summary(Path(sys.argv[1]), Path(sys.argv[2])), indent=2))
