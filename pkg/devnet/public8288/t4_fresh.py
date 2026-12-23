"""Offline EL-only v6 kernel A/B with disjoint signed RC3 transaction batches."""
import subprocess
from pathlib import Path

from gpu_compare import digest


TILES = "0ff079ea053703d89e509c073b9ca4ddbafb7776"
TILES_REGISTRY = "c1451e4f80539899d738c67bcffa99ce06a94869b0cd5de3b21179949fa45cd7"
RECURSION = "ea706bc9ca24d01be1568f6e82d7f6435f23b8d8"
RECURSION_REGISTRY = "61558ebbba6f5956dc3f4ebbba014411a9b388cc4df23cd8ace9519307986011"
PIPELINE = "5f3a7bc82f7edeab5d0bded1fa226c65a233d686"
OFFSET_FLEET = "43831cc16739e5969a96ea88884f20ed3d2748d995037d00a8df43cff75eb529"
PIPELINE_FLEET = "0bf65cecbfca5668efec2f75c051983b7a983f68b7843fe694838f728e586c35"
PIPELINE_REGISTRY = "a2782afc2e3706d70bc29abd299792f0acbbfae395ac6aee613f31f056a88498"
WORKLOAD = "ccd0cd64e9f01d5134c7e2786d38e3dc05bc00ebf2b8d00e2533a1aff7e7a083"
USERS = "79cf83010adce55f3d09ed1cdf0f0001ae188ae255ce9a5ad5dbae9d3b8e2601"
REVISION = "a781ebba681c48c18c23edf5f19efe1ec01e4145"
REGISTRY = "64185de0c9dc7750522a6d24e73f25101502a4031dde3af57fee14042c585ff7"
CONTROL = "87de1414fc741c6c483f7805fb3e8884e71669a723dd6285fd3c0507753ab62f"
CPU = "1f8d5ffab1409e3c1ae7521fe5b1553f184245e0edb908a847a03e34642a30d1"


def unpack(data, hashes, count=32768, width=4096):
    if count <= 0 or width <= 0 or count % width or len(data) != count*5682 or len(hashes) != count*32:
        raise ValueError("incomplete RC3 user data")
    keys = [data[i:i+36] for i in range(0, count*36, 36)]
    if any(a >= b for a, b in zip(keys, keys[1:])):
        raise ValueError("expected sorted distinct RC3 public keys")
    signatures = memoryview(data)[count*36:]
    return [b"".join(keys[i] + hashes[32*i:32*i+32] + bytes(4) + signatures[5646*i:5646*(i+1)]
                     for i in range(start, start+width)) for start in range(0, count, width)]


def batches(folder: Path):
    data = (folder/"users.bin").read_bytes()
    tool = (folder/"build/workload").resolve()
    if digest(data) != USERS or digest(tool.read_bytes()) != WORKLOAD:
        raise ValueError("unexpected RC3 signed corpus or transaction generator")
    hashes = subprocess.check_output([tool, "users"], input=data[:32768*36], timeout=90)
    return unpack(data, hashes)


def check_config(args):
    checks = 16 if getattr(args, "pipeline_worker", None) else 8
    if not (args.candidate == "shared" and args.checks == checks and args.threads == 0 and args.lanes == 2
            and args.pack == "auto" and args.sizes == [4096] and args.rounds == 9):
        raise ValueError("use the pinned 8-session configuration with one reference and eight fresh batches")


def check_work(row):
    actual = {(v["device"], v["lane"]) for v in row["leaves"]}
    expected = {(d, lane) for d in range(4) for lane in range(2)}
    if (len(row["leaves"]) != 16 or actual != expected or row["root_trees"] <= 0
            or any(v["trees"] <= 0 for v in row["leaves"])):
        raise ValueError("expected sixteen new GPU leaves and a GPU root")


def compare(control, candidate):
    """Validate the A/B before reporting. Exclude cold start and the repeated P1 vector from warm medians."""
    from statistics import median
    import t4_matrix
    import t4_policy

    import t4_batch
    import t4_overlap
    import t4_workload
    work = candidate["kernel_worker"] == t4_workload.REVISION
    if work:
        if candidate.get("batch") != "shared":
            raise ValueError("work trial requires shared worker")
        t4_workload.validate(candidate.get("work"), candidate.get("batch_cards", []))
        if candidate["work"]["mode"] not in t4_workload.SERVICE_OPTIONS:
            raise ValueError("direct trial used with old service registry")
    elif "work" in candidate:
        raise ValueError("unexpected work statistics")
    fusion = candidate["kernel_worker"] == t4_overlap.REVISION
    if fusion:
        if candidate.get("batch") != "shared":
            raise ValueError("fusion requires shared worker")
        t4_overlap.validate(candidate.get("overlap"), candidate.get("batch_cards", []), service=True)
    elif "overlap" in candidate:
        raise ValueError("unexpected reduction report")
    batch = work or fusion or candidate["kernel_worker"] == t4_batch.DUAL
    if batch:
        t4_batch.check(candidate.get("batch"), candidate.get("batch_cards", []))
        for device, card in enumerate(candidate["batch_cards"]):
            leaves = sum(l["device"] == device for row in candidate["samples"] for l in row["leaves"])
            roots = sum(row.get("root_device") == device for row in candidate["samples"])
            if (leaves, roots) != (card["leaf"], card["root"]):
                raise ValueError("worker counters disagree with dispatch")
    elif "batch" in candidate or "batch_cards" in candidate:
        raise ValueError("unqualified batch mode")
    tiles = candidate["kernel_worker"] == TILES
    recursion = batch or tiles or candidate["kernel_worker"] == RECURSION
    if (candidate.get("pack_root", False) is not recursion or control.get("pack_root", False) is not False
            or (recursion and candidate.get("offset_ms") != 300)):
        raise ValueError("wrong root packing configuration")
    pipeline = recursion or candidate["kernel_worker"] == PIPELINE
    if pipeline:
        if ((candidate.get("fleet_sha256"), candidate.get("offset_ms", 0))
                not in ((PIPELINE_FLEET, 0), (OFFSET_FLEET, 300)) or candidate.get("precheck") != 2
                or any(row.get("root_device") not in range(4) or not 0 < row.get("root_call_s", 0) <= row["root_s"]
                       for row in candidate["samples"])):
            raise ValueError("wrong pipeline measurement")
    if candidate["host_plan"] != vars(t4_matrix.HostPlan(16 if pipeline else 8, 0, "shared")):
        raise ValueError("wrong plan")
    common = ("devices", "worker", "service", "layout", "profile", "lanes", "packing", "corpus")
    if any(control[k] != candidate[k] for k in common):
        raise ValueError("changed service or host")
    if (control["worker"] != t4_matrix.CANDIDATE or control["service"] != t4_matrix.SERVICE
            or control["host_plan"] != vars(t4_matrix.HostPlan(8, 0, "shared"))
            or (control["layout"], control["profile"], control["lanes"], control["packing"], control["corpus"])
            != ("el", "6", 2, "auto", USERS)):
        raise ValueError("unexpected trial configuration")
    baseline = t4_policy.reference()
    reports = []
    variant = (candidate, PIPELINE_REGISTRY, PIPELINE) if pipeline else (candidate, REGISTRY, REVISION)
    if recursion:
        variant = (candidate, TILES_REGISTRY, TILES) if tiles else (candidate, RECURSION_REGISTRY, RECURSION)
    if work:
        variant = (candidate, t4_workload.REGISTRY, t4_workload.REVISION)
    elif fusion:
        variant = (candidate, t4_overlap.REGISTRY, t4_overlap.REVISION)
    elif batch:
        variant = (candidate, t4_batch.DUAL_REGISTRY, t4_batch.DUAL)
    for run, registry, revision in ((control, CONTROL, t4_matrix.CANDIDATE), variant):
        rows = run["samples"]
        if (run["kernel_worker"] != revision or run["inventory"]["registry"] != registry
                or run["inventory"]["6/cpu"] != CPU or not run["resident"] or run["registered"]
                or len(run["telemetry"]) != 4 or len(set(run["devices"])) != 4
                or any(not (0 < d["mib"] <= 13312 and 0 < d["utilization"] <= 100) for d in run["telemetry"])):
            raise ValueError("unqualified run")
        if ([s["trial"] for s in rows] != list(range(9)) or len({s["input_sha256"] for s in rows}) != 9):
            raise ValueError("missing or repeated batch")
        for row in rows:
            check_work(row)
            if (row["n"] != 4096 or row["proof_bytes"] <= 0 or not 0 < row["verify_s"] <= 31
                    or not 0 < row["return_s"] <= 30 or min(row["leaf_s"], row["root_s"]) <= 0
                    or abs(row["return_s"] - row["leaf_s"] - row["root_s"]) > 1e-6):
                raise ValueError("incomplete proof or timing")
        t4_policy.match(rows[-1], "6", baseline)
        warm = rows[1:-1]
        reports.append(dict(cold_s=rows[0]["return_s"], warm={k: median(r[k] for r in warm)
                            for k in ("leaf_s", "root_s", "return_s", "verify_s")},
                            misses=sum(r["return_s"] > 2 for r in rows[:-1]),
                            maximum_s=max(r["return_s"] for r in rows[:-1])))
    for key in ("7/cpu", "7/profile-prover", "7/liblean_pq_native.so", "leanvm-sidecar", "leanvm-profiles"):
        if control["inventory"][key] != candidate["inventory"][key]:
            raise ValueError("unrelated runtime change")
    for old, new in zip(control["samples"], candidate["samples"]):
        if any(old[k] != new[k] for k in ("input_sha256", "proof_bytes", "proof_sha256")):
            raise ValueError("input or proof differs")
    return dict(control=reports[0], candidate=reports[1])


if __name__ == "__main__":
    import argparse
    import json

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("control", type=Path)
    parser.add_argument("candidate", type=Path)
    args = parser.parse_args()
    print(json.dumps(compare(json.loads(args.control.read_bytes()), json.loads(args.candidate.read_bytes())), indent=2))
