"""Bind the optional two-Builder devnet to the deployed Revision 3 tenant plan."""

import hashlib
import json
import re
from contextlib import closing
from pathlib import Path

from tenant_ops import deployment, load, require


def digest(obj):
    return hashlib.sha256(
        json.dumps(obj, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()
    ).hexdigest()


def _read(directory, sessions, tls=None, *, legacy_cap=False):
    policy = load(directory / "policy.json")
    plan = load(directory / "plan.json")
    registry = load(directory / "routes.json")
    runtime = Path(plan["runtime_dir"])
    require(plan["certificates_checked"] is True, "need verified tenant identities")
    expected = deployment(policy, tls, runtime)
    if tls is None:
        # A closed archive has the original policy and registry, never the TLS directory.
        expected[1]["certificates_checked"] = True
        if legacy_cap:
            # Only reconstruct the exact archived RC1 plan. Live launches
            # always validate against the current adaptive flags.
            for builder in expected[1]["builders"].values():
                flags = builder["el_flags"]
                flags.insert(flags.index("--public8288.backend"), "--public8288.pair-low-capacity")
    require(digest([registry, plan]) == digest(expected), "stale or altered deployment")
    tenants = policy["tenants"]
    require(
        len(tenants) == 2
        and [t["session"] for t in tenants] == sessions
        and sorted(sessions) == ["liv3", "pip3"],
        "need the ordered mixed tenant pair",
    )
    if tls is not None:
        require((runtime / "admission").is_dir(), "shared pair admission directory unavailable")
    return policy, plan, digest([policy, registry, plan])


def read_plan(directory, tls, sessions):
    require(tls.is_dir(), "missing active identities")
    return _read(directory, sessions, tls)


def check_archive(directory, sessions, binding, *, legacy_cap=False, worker=None):
    check_binding(binding)
    require(not (worker and legacy_cap), "legacy plan cannot use policy worker")
    policy, _, sha = _read(directory, sessions, legacy_cap=legacy_cap)
    require(policy.get("cuda_worker") == worker, "archive worker mismatch")
    require(
        sha == binding["plan_sha256"] and policy["revision"] == binding["revision"],
        "wrong captured tenant plan",
    )


def handshake(path, tenant, backend, grant):
    # Use the same pinned client as the service smoke test. A transport error
    # is never evidence of a denied grant.
    from client import PINS, Rejected, Session

    s = Session(path)
    with closing(s.socket):
        s.socket.settimeout(10)
        try:
            s.open(
                "6",
                PINS["6"]["guest"],
                bytes.fromhex(tenant["region"]),
                backend,
                tenant["generation"],
                live=True,
                window=8 if tenant["session"] == "pip3" else 0,
            )
        except Rejected as err:
            require(not grant and err.args == (4,), "unexpected route rejection")
            return None
        require(grant and len(s.instance) == 16, "ungranted route accepted")
        return s.instance


def bind(directory, tls, sessions, backend="cuda", *, worker=None):
    policy, plan, binding = read_plan(directory, tls, sessions)
    require(policy.get("cuda_worker") == worker, "tenant worker mismatch")
    instances, seen, args = {}, set(), []
    for index, t in enumerate(policy["tenants"]):
        builder = plan["builders"][t["name"]]
        args.append(builder["el_flags"])
        for lane, relay in enumerate(builder["relays"]):
            path = Path(relay[relay.index("--socket") + 1])
            require(path.is_socket(), "missing tenant socket")
            stat = path.stat()
            seen.add((stat.st_dev, stat.st_ino))
            instance = handshake(path, t, backend, True)
            require(instances.setdefault(lane, instance) == instance, "inconsistent lane mapping")
            handshake(path, policy["tenants"][1 - index], backend, False)
            other = dict(t, generation=2 if t["generation"] == 1 else t["generation"] - 1)
            handshake(path, other, backend, False)
    require(len(seen) == 4 and len(set(instances.values())) == 2, "aliased service lanes or relays")
    return args, {
        "revision": policy["revision"],
        "plan_sha256": binding,
        "instances": [hashlib.sha256(instances[i]).hexdigest() for i in (0, 1)],
    }


def check_binding(value):
    require(
        type(value) is dict
        and set(value) == {"revision", "plan_sha256", "instances"}
        and type(value["revision"]) is int
        and 0 < value["revision"] < 2**64
        and type(value["instances"]) is list
        and len(value["instances"]) == 2
        and all(
            type(x) is str and re.fullmatch("[0-9a-f]{64}", x)
            for x in [value["plan_sha256"], *value["instances"]]
        )
        and len(set(value["instances"])) == 2,
        "invalid paired route evidence",
    )
