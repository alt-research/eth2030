"""Plan paired CUDA grants and reconcile closed Builder logs. Never starts a service."""

import argparse
import hashlib
import json
import math
import re
import ssl
from pathlib import Path

from cuda_service import AGGREGATE_SPEED, T4_WORKER, WORKER_BUNDLES, bundle_hashes


def require(ok, message):
    if not ok:
        raise ValueError(message)


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs), "duplicate JSON member")
    return result


def load(path):
    return json.loads(path.read_bytes(), object_pairs_hook=unique)


def fields(value, keys):
    require(type(value) is dict and set(value) == set(keys.split()), "unexpected policy fields")


def number(value, maximum):
    require(type(value) is int and 1 <= value <= maximum, "invalid positive integer")
    return value


def fingerprint(value):
    require(
        type(value) is str and re.fullmatch("[0-9a-f]{64}", value) and value != "0" * 64,
        "expected lowercase SHA-256",
    )
    return value


def validate(policy):
    keys = "revision service lanes silver_gpu limits tenants revoked retired_regions"
    if isinstance(policy, dict) and "cuda_worker" in policy:
        worker = policy["cuda_worker"]
        require(isinstance(worker, str) and worker in WORKER_BUNDLES, "unknown CUDA worker")
        if worker == T4_WORKER:
            require(policy.get("lanes") == [0, 1] and policy.get("silver_gpu") == 3,
                    "T4 requires lanes 0 and 1, direct GPU 2 and reserved Silver GPU 3")
        keys += " cuda_worker"
    fields(policy, keys)
    require(policy["service"] == AGGREGATE_SPEED, "wrong service revision")
    number(policy["revision"], 2**64 - 1)
    lanes = policy["lanes"]
    require(type(lanes) is list and len(lanes) == 2, "two CUDA lanes required")
    devices = lanes if policy["silver_gpu"] == "separate-host" else [policy["silver_gpu"]] + lanes
    require(
        all(type(g) is int and 0 <= g <= 255 for g in devices) and len(set(devices)) == len(devices),
        "EL and Silver must use distinct GPU indices on one host",
    )
    limits = policy["limits"]
    fields(limits, "peer_jobs peer_rate peer_burst upload_credits sessions_per_client")
    for key, bound in (
        ("peer_jobs", 128),
        ("peer_rate", 2**32 - 1),
        ("peer_burst", 2**32 - 1),
        ("upload_credits", 32),
        ("sessions_per_client", 32),
    ):
        number(limits[key], bound)
    tenants = policy["tenants"]
    require(type(tenants) is list and tenants, "empty tenants")
    revoked = policy["revoked"]
    require(
        type(revoked) is list and len({fingerprint(x) for x in revoked}) == len(revoked),
        "invalid revocation list",
    )
    retired = policy["retired_regions"]
    require(
        type(retired) is list and len({fingerprint(x) for x in retired}) == len(retired),
        "invalid retired regions",
    )
    owners, names, regions = {}, set(), set(retired)
    for t in tenants:
        fields(t, "name region generation session certificates")
        name = t["name"]
        require(
            type(name) is str
            and re.fullmatch("[a-z][a-z0-9-]{0,23}", name)
            and name not in names
            and name not in ("server", "admission"),
            "invalid or duplicate tenant",
        )
        names.add(name)
        region = fingerprint(t["region"])
        require(region not in regions, "shared region")
        regions.add(region)
        number(t["generation"], 2**64 - 1)
        require(t["session"] in ("pip3", "liv3"), "unknown session")
        certs = t["certificates"]
        require(type(certs) is list and 1 <= len(certs) <= 2, "one active and optional rotation grant")
        for cert in certs:
            require(fingerprint(cert) not in owners and cert not in revoked, "shared or revoked certificate")
            owners[cert] = name
    number(len(owners) * limits["sessions_per_client"], 32)
    return owners


def transition(policy, prior):
    current = validate(policy)
    if prior is None:
        require(policy["revision"] == 1, "missing previous policy")
        return
    old = validate(prior)
    require(policy["revision"] == prior["revision"] + 1, "out of order policy")
    require(
        set(policy["revoked"]) == set(prior["revoked"]) | (set(old) - set(current)),
        "revocations must carry forward every removed certificate",
    )
    require(all(old.get(k, v) == v for k, v in current.items()), "certificate reassignment")
    before = {t["name"]: t for t in prior["tenants"]}
    removed = {x["region"] for x in prior["tenants"]} - {x["region"] for x in policy["tenants"]}
    require(
        set(policy["retired_regions"]) == set(prior["retired_regions"]) | removed,
        "retired regions must carry forward",
    )
    for t in policy["tenants"]:
        prev = before.get(t["name"])
        if prev:
            require(
                t["region"] == prev["region"] and t["generation"] >= prev["generation"],
                "region change or generation rollback",
            )
        require(
            all(p["region"] != t["region"] or p["name"] == t["name"] for p in before.values()),
            "region reassignment",
        )


DEFAULT_RUNTIME = Path("/run/public8288")


def plan(policy, prior=None, cert_dir=None, runtime=DEFAULT_RUNTIME):
    transition(policy, prior)
    return deployment(policy, cert_dir, runtime)


def deployment(policy, cert_dir, runtime):
    validate(policy)
    require(runtime.is_absolute() and ".." not in runtime.parts, "invalid runtime directory")
    routes, tenants, builders = [], [], {}
    limits = policy["limits"]
    sessions = limits["sessions_per_client"]
    total = 0
    for i, t in enumerate(policy["tenants"]):
        name = t["name"]
        routes.append({"name": name, "profile": "6", "region": t["region"], "generation": t["generation"]})
        clients = [{"certificate": cert, "routes": [name]} for cert in t["certificates"]]
        total += sessions * len(clients)
        tenants.append({"name": name, "clients": clients})
        if cert_dir:
            pem = (cert_dir / name / "cert.pem").read_text()
            require(
                pem.count("-----BEGIN CERTIFICATE-----") == 1
                and hashlib.sha256(ssl.PEM_cert_to_DER_cert(pem)).hexdigest() == t["certificates"][0],
                "active client certificate mismatch",
            )
        sockets = [str(runtime / name / f"{j}.sock") for j in range(2)]
        require(all(len(s.encode()) <= 103 for s in sockets), "Unix socket path too long")
        relays = [
            [
                "leanvm-sidecar",
                "--socket",
                socket,
                "--max-sessions",
                str(sessions),
                "--upstream",
                f"127.0.0.1:{9445 + j}",
                "--server-name",
                "aggregator.test",
                "--identity",
                f"tls/{name}",
            ]
            for j, socket in enumerate(sockets)
        ]
        primary = i % 2
        builders[name] = {
            "relays": relays,
            "el_flags": [
                "--experimental.public8288",
                "--public8288.scheduled",
                "--public8288.economic",
                "--public8288.backend",
                "cuda",
                "--public8288.session",
                t["session"],
                "--public8288.region",
                t["region"],
                "--public8288.generation",
                str(t["generation"]),
                "--public8288.socket",
                sockets[primary],
                "--public8288.pair-socket",
                sockets[1 - primary],
                "--public8288.pair-dir",
                str(runtime / "admission"),
            ],
        }
    services = []
    for i, gpu in enumerate(policy["lanes"]):
        args = [
            "leanvm-profiles",
            "--backend",
            "cuda",
            "--profiles",
            "6",
            "--routes",
            "routes.json",
            "--identity",
            "tls/server",
            "--listen",
            f"127.0.0.1:{9445 + i}",
            "--gpu-slots",
            "1",
            "--workers-per-profile",
            "1",
            "--max-sessions",
            str(total),
        ]
        for k in ("peer_jobs", "peer_rate", "peer_burst", "upload_credits"):
            args.extend(["--" + k.replace("_", "-"), str(limits[k])])
        services.append({"CUDA_VISIBLE_DEVICES": str(gpu), "argv": args})
    return {"routes": routes, "tenants": tenants}, {
        "revision": policy["revision"],
        "runtime_dir": str(runtime),
        "service": AGGREGATE_SPEED,
        "binaries": bundle_hashes(policy["service"], policy.get("cuda_worker")),
        "certificates_checked": cert_dir is not None,
        "services": services,
        "builders": builders,
    }


def emit(policy, prior, path, cert_dir, runtime=DEFAULT_RUNTIME):
    registry, deployment = plan(policy, prior, cert_dir, runtime)
    path.mkdir(mode=0o700, exist_ok=False)
    for name, data in (("routes", registry), ("plan", deployment), ("policy", policy)):
        (path / (name + ".json")).write_text(json.dumps(data, indent=2) + "\n")


def timings(lines, session):
    samples, alerts, validation = [], set(), []
    recoveries = handoffs = hits = preemptions = 0
    modes = {}
    for line in lines:
        tags = [
            tag
            for tag in ("P0 aggregation timing", "P3 worker recovery", "P8 paired handoff")
            if 'msg="' + tag + '"' in line
        ]
        if not tags:
            continue
        require(len(tags) == 1, "ambiguous timing event")
        row = unique([item.split("=", 1) for item in line.split(" error=", 1)[0].split() if "=" in item])
        require(row.get("success") in ("true", "false"), "malformed status")
        if "preempted" in row:
            require(row["preempted"] in ("true", "false"), "malformed cancellation")
        if row.get("preempted") == "true":
            require(tags[0] == "P0 aggregation timing" and row.get("stage") == "prepare"
                    and row.get("configured") == session and row["success"] == "false"
                    and row.get("proof_sha256") == '""' and re.fullmatch(r"[1-9][0-9]*", row.get("job", "")),
                    "invalid pair preemption")
            preemptions += 1
            continue
        if row["success"] != "true":
            alerts.add(tags[0] + " failed")
        if tags[0] == "P3 worker recovery":
            recoveries += 1
        elif tags[0] == "P8 paired handoff":
            handoffs += 1
        elif row.get("stage") == "final":
            require(row.get("configured") == session, "unexpected session")
            require(row.get("local_hit") in ("true", "false"), "malformed cache indicator")
            hits += row["local_hit"] == "true"
            mode = row.get("session")
            require(mode in ("LIV3", "PIP3", "RSM3", '""'), "unexpected effective session")
            modes[mode] = modes.get(mode, 0) + 1
            values = [int(row[key]) for key in ("total_us", "gate_us", "remote_us", "verify_us")]
            require(values[0] > 0 and all(0 <= n <= values[0] for n in values), "bad timing")
            if "validate_us" in row:
                duration = int(row["validate_us"])
                require(0 <= duration <= values[0], "invalid input validation time")
                validation.append(duration)
            samples.append(values)
        else:
            require(row.get("stage") in ("prepare", "recovery"), "unexpected aggregation stage")
    require(samples, "missing final aggregation samples")
    over = sum(x[0] > 5000000 for x in samples)
    if over:
        alerts.add("final aggregation over 5s")
    times = {}
    for key, vals in zip(("total", "gate", "remote", "verify"), zip(*samples)):
        times[key] = {"p95": sorted(vals)[math.ceil(0.95 * len(vals)) - 1], "maximum": max(vals)}
    if validation:
        times["validate"] = {"p95": sorted(validation)[math.ceil(.95*len(validation))-1],
                             "maximum": max(validation), "count": len(validation)}
    return {
        "attempts": len(samples),
        "effective_sessions": modes,
        "local_hits": hits,
        "recoveries": recoveries,
        "handoffs": handoffs,
        **({"pair_preemptions": preemptions} if preemptions else {}),
        "latency_us": times,
        "over_5s": over,
        "alerts": sorted(alerts),
    }


def report(policy, logs):
    validate(policy)
    require(set(logs) == {t["name"] for t in policy["tenants"]}, "incomplete tenant log mapping")
    seen, result = set(), {}
    for t in policy["tenants"]:
        name = t["name"]
        path = logs[name]
        st = path.stat()
        key = (st.st_dev, st.st_ino)
        require(key not in seen, "aliased tenant logs")
        seen.add(key)
        with path.open() as stream:
            result[name] = timings(stream, t["session"])
    return {
        "revision": policy["revision"],
        "tenants": result,
        "healthy": not any(row["alerts"] for row in result.values()),
    }


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("policy", type=Path)
    cli.add_argument("--prior", type=Path)
    cli.add_argument("--cert-dir", type=Path)
    cli.add_argument("--runtime-dir", type=Path)
    action = cli.add_mutually_exclusive_group(required=True)
    action.add_argument("--out", type=Path)
    action.add_argument("--log", action="append", metavar="TENANT=FILE")
    args = cli.parse_args()
    policy = load(args.policy)
    if args.out:
        emit(
            policy,
            load(args.prior) if args.prior else None,
            args.out,
            args.cert_dir,
            args.runtime_dir or DEFAULT_RUNTIME,
        )
    else:
        require(not args.prior and not args.cert_dir and not args.runtime_dir, "plan options used with logs")
        result = report(policy, {k: Path(v) for k, v in unique([s.split("=", 1) for s in args.log]).items()})
        print(json.dumps(result, indent=2))
        raise SystemExit(0 if result["healthy"] else 2)
