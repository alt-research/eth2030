"""Summarize a closed full-inventory run without publishing the signed corpus."""
import hashlib
import json
import math
from pathlib import Path
import sys

from batches import STRESS_GAS
from cuda_service import T4_WORKER, bundle_hashes
from direct import validate, reconcile
from finalized_report import records
from qualification import gpu_samples, validator_history


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def gpu_jobs(lines, blocks, mode):
    jobs = records(lines, "P0 aggregation timing")
    require(len(blocks) in (4, 8) and len(jobs) == 3+5*len(blocks), "incomplete workload calls")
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


def offer_timings(lines, result):
    timings = [line.split() for line in lines if line.startswith("bundle GPU ")]
    bundles = [line.split() for line in lines if line.startswith("bundle ") and not line.startswith("bundle GPU ")]
    require(len(timings) == len(bundles) == len(result["preparation"]) == len(result["blocks"])
            and len(timings) in (4, 8), "missing offers")
    services = [line.split() for line in lines if line.startswith("cold service us ")]
    if services or any("service_us" in row for row in result["preparation"]) or len(timings) == 8:
        require(len(services) == len(timings), "missing service times")
        for i, (row, fields) in enumerate(zip(result["preparation"], services)):
            service = row.get("service_us", 0)
            require(fields == ["cold", "service", "us", str(i), str(service)] and
                    0 < service <= row["offer_to_ready_s"]*1e6 and
                    max(row["leaf_us"])+row["root_us"] <= service and
                    row["offer_to_ready_s"] <= 5, "invalid or late cold preparation")
    require([line for line in lines if line.startswith("three GPU readiness us ")]
            == [f"three GPU readiness us {result['warm_us']}"] and result["warm_us"] > 0,
            "missing readiness")
    for i, (row, fields) in enumerate(zip(result["preparation"], timings)):
        leaves = row["leaf_us"]
        require(len(leaves) == 4 and min(*leaves, row["root_us"]) > 0
                and 0 < row["offer_to_ready_s"] <= result["blocks"][i]["wait"]
                and fields[2] == str(i) and json.loads(" ".join(fields[3:-2])) == leaves
                and int(fields[-2]) == row["root_us"] and float(fields[-1]) == row["offer_to_ready_s"]
                and bundles[i] == ["bundle", str(i), row["bundle_sha256"]], "offer timing mismatch")


def execution_timings(lines, blocks, node):
    schedules = records(lines, "P1 candidate schedule")
    require(len(schedules) == sum(b["producer"] == node for b in blocks)
            and all(r.get("fallback") == "false" and r.get("pool") == r.get("kept") == "1024"
                    for r in schedules), "partial or fallback selection")
    staged = records(lines, "P0 staged block timing")
    persistence = []
    for b in blocks:
        rows = [r for r in staged if r["blockHash"] == b["hash"] and int(r["blockNumber"]) == b["number"]]
        require(len(rows) == 1 and int(rows[0]["persist_us"]) >= 0, "missing block persistence")
        persistence.append(int(rows[0]["persist_us"]))
    checks = records(lines, "public bundle verification")
    require(len(checks) == len(blocks) and all(int(r["read_verify_us"]) > 0 and int(r["fifo_us"]) >= 0
                                     for r in checks), "incomplete local verification")
    detail = {}
    installs = records(lines, "public bundle install")
    handoffs = records(lines, "public bundle handoff")
    # Older RC2 logs contain only the read and FIFO samples. New bundles
    # publish exactly one successful installation and handoff in FIFO order.
    if installs or handoffs:
        require(len(installs) == len(handoffs) == len(blocks), "incomplete installation trace")
        detail["install"] = []
        for install, handoff in zip(installs, handoffs):
            sample = {k: int(install.get(k, -1)) for k in ("lock_us", "stage_us", "journal_us", "added")}
            elapsed = int(handoff.get("elapsed_us", -1))
            require(min(sample.values()) >= 0 and sample["added"] <= 1024
                    and elapsed >= sum(sample[k] for k in ("lock_us", "stage_us", "journal_us")),
                    "inconsistent installation trace")
            sample["handoff_us"] = elapsed
            detail["install"].append(sample)
    return dict(**detail, fifo_us=[int(r["fifo_us"]) for r in checks],
                persist_us=persistence, peer_retries=len(records(lines, "p0dep retrying admission")),
                candidates=len(schedules), read_verify_us=[int(r["read_verify_us"]) for r in checks])


def check_genesis(root, setup):
    net = root/"network"
    for path in (root/"genesis.json", net/"genesis.ssz", net/"config.yaml"):
        require(sha(path) == setup["sha256"][path.name], "changed genesis or configuration")
    require(int(json.loads((root/"genesis.json").read_text())["gasLimit"], 16) == STRESS_GAS,
            "wrong full-block gas limit")
    state = (net/"genesis.ssz").read_bytes()
    require(len(state) >= 40 and int.from_bytes(state[:8], "little") == setup["genesis_time"]
            and "0x"+state[8:40].hex() == setup["genesis_validators_root"], "wrong beacon genesis")


def check_observations(lines, result):
    observed = [line.split() for line in lines if line.startswith("both ELs ")]
    require(len(observed) == len(result["blocks"]) in (4, 8), "missing dual EL observation")
    for fields, b in zip(observed, result["blocks"]):
        require(len(fields) == 5 and int(fields[2]) == b["number"] and int(fields[3]) == b["count"]
                and float(fields[4]) == b["wait"], "dual EL observation mismatch")


def margins(result):
    """Keep socket, open-loop, final-call and propagation clocks distinct."""
    blocks = result["blocks"]
    admissions = result["admissions_us"]
    require(len(admissions) == 2 and all(len(row) == len(blocks) and
            all(0 < t <= 7_500_000 for t in row) for row in admissions),
            "missing or late bundle admission")
    return dict(admission=7_500_000-max(map(max, admissions)),
                preparation=5_000_000-math.ceil(1e6*max(p["offer_to_ready_s"] for p in result["preparation"])),
                builder=5_000_000-max(b["aggregate_us"] for b in blocks),
                dual=12_000_000-math.ceil(1e6*max(b["wait"] for b in blocks)),
                peer=12_000_000-math.ceil(1e6*max(b["peer_wait"] for b in blocks)))


def summary(root, log):
    setup = json.loads((root/"setup.json").read_text())
    result = json.loads((root/"direct.json").read_text())
    mode, blocks = result["mode"], result["blocks"]
    count = setup["users"]//1024
    require(mode in (0, 1) and mode == setup["mode"] and setup["el_commit"] == result["source"]
            and setup["stream"] and setup["users"] in ((4096, 8192) if mode else (4096,)) and not setup["preload"], "run identity")
    require(setup["block_stress"] and setup["scheduled"] and setup["backend"] == "cuda"
            and setup["fresh_test_keys"] and setup["lookahead_ms"] == 2100, "unexpected test profile")
    check_genesis(root, setup)
    hashes = setup["sha256"]
    for name, digest in bundle_hashes(setup["service"], setup.get("cuda_worker")).items():
        require(hashes[name] == digest, "CUDA bundle mismatch")
    instances = setup["tenant_binding"]["instances"]+[setup["third_instance"]]
    require(len(set(instances)) == 3, "expected three GPU instances")
    checkpoints = result["checkpoints"]
    require(len(checkpoints) >= 2 and 0 < checkpoints[0]["epoch"]
            and all(a["epoch"] < b["epoch"] and a["slot"] < b["slot"]
                    for a, b in zip(checkpoints, checkpoints[1:]))
            and len({row["finalized"] for row in checkpoints}) == len(checkpoints)
            and all(int(row["finalized"], 16) for row in checkpoints), "finality did not advance")
    validate(blocks, checkpoints[-1]["epoch"], count)
    require({b["producer"] for b in blocks} == {1, 2}, "missing second producer")
    require(len({b["hash"] for b in blocks}) == len({b["digest"] for b in blocks}) == count,
            "repeated block or proof")
    rows = [json.loads(s) for s in (root/"submissions").read_text().splitlines()]
    require(len(rows) == count*64 and len({tx for row in rows for tx in row["tx"]}) == setup["users"],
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
    offer_timings(lines, result)
    check_observations(lines, result)
    result["minimum_margin_us"] = margins(result)
    result["execution"] = [execution_timings((root/f"el{i}.log").read_text().splitlines(), blocks, i)
                           for i in (1, 2)]
    result["gpu_trees"] = gpu_jobs(lines, blocks, mode)
    result.update({k: setup[k] for k in ("genesis", "genesis_time", "genesis_validators_root",
                  "service", "cuda_worker", "groups_sha256", "sha256", "lookahead_ms")})
    result["instances"] = instances
    result["signing"] = validator_history(root, full_blocks=True)
    result["capture"] = {name: sha(root/name) for name in
                         ("setup.json", "direct.json", "submissions", "el1.log", "el2.log", "bn1.log", "bn2.log")}
    result["capture"]["launcher"] = sha(log)
    return result


def pair(directories, layout="lab"):
    runs = []
    for directory in directories:
        result = json.loads((directory/"summary.json").read_text())
        start = result["genesis_time"]
        end = start + result["offsets"][-1] + result["blocks"][-1]["wait"]
        single = layout == "gcp-t4-single"
        require(single == (result.get("cuda_worker") == T4_WORKER), "wrong layout for CUDA worker")
        if single:
            for key, digest in bundle_hashes(result["service"], T4_WORKER).items():
                require(result["sha256"].get(key) == digest, "wrong T4 bundle")
        result["devices"] = gpu_samples(directory, start+result["offsets"][0], end, layout, direct=True)
        runs.append(result)
    require(sorted(r["mode"] for r in runs) == [0, 1], "need one trial per mode")
    require(all(len(r["blocks"]) == len(r["offsets"]) == 4 and
                all(b["count"] == 1024 for b in r["blocks"]) for r in runs),
            "paired comparison requires four full inventories per mode")
    a, b = runs
    if layout != "lab":
        require(all(d["uuid_sha256"] == b["devices"][k]["uuid_sha256"] for k, d in a["devices"].items()),
                "changed GPU assignment")
    require(all(a[k] == b[k] for k in ("source", "service", "cuda_worker"))
            and all(a["sha256"][k] == b["sha256"][k] for k in
                    ("el", "workload", "lighthouse", "lcli", "profile.json", "v6.proof",
                     *bundle_hashes(a["service"], a.get("cuda_worker")))), "inconsistent builds")
    keys = [set(r["signing"]["validator_fingerprints"]) for r in runs]
    require(len(keys[0]) == len(keys[1]) == 32 and not keys[0].intersection(keys[1])
            and a["genesis_validators_root"] != b["genesis_validators_root"], "reused validator set")
    return dict(runs=sorted(runs, key=lambda r:r["mode"]))


if __name__ == "__main__":
    layouts = {"--pair": "lab", "--pair-t4": "gcp-t4", "--pair-t4-single": "gcp-t4-single"}
    if len(sys.argv) == 4 and sys.argv[1] in layouts:
        output = pair([Path(s) for s in sys.argv[2:]], layouts[sys.argv[1]])
    elif len(sys.argv) == 3:
        output = summary(Path(sys.argv[1]), Path(sys.argv[2]))
    else:
        raise SystemExit("expected ROOT LOG or (--pair | --pair-t4 | --pair-t4-single) RUN1 RUN2")
    print(json.dumps(output, indent=2))
