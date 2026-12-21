"""Run both live CUDA recovery checks against the planned PIP3 tenant and require two passes."""

import argparse
import hashlib
import json
import os
import subprocess
import sys
from pathlib import Path

from tenant_binding import read_plan
from tenant_ops import load, require

HERE = Path(__file__).resolve().parent
TESTS = {"TestPublicPairLiveRecovery", "TestPublicPairLiveHandoff"}


def live_environment(plan, tls, groups, package):
    policy = load(plan / "policy.json")
    sessions = [t["session"] for t in policy["tenants"]]
    current, deployment, digest = read_plan(plan, tls, sessions)
    tenant = current["tenants"][sessions.index("pip3")]
    args = deployment["builders"][tenant["name"]]["el_flags"]

    def flag(name):
        return args[args.index("--public8288." + name) + 1]

    primary = Path(flag("socket"))
    partner = Path(flag("pair-socket"))
    require(
        primary.is_socket() and partner.is_socket() and not primary.samefile(partner),
        "need distinct live routes",
    )
    pin = load(HERE.parents[1] / "research/public8288/profile.json")
    require(
        hashlib.sha256(package.read_bytes()).hexdigest() == pin["nuget_sha256"], "unexpected verifier package"
    )
    return digest, {
        "P3_RECOVERY_GROUPS": str(groups.resolve(strict=True)),
        "P3_RECOVERY_PACKAGE": str(package.resolve()),
        "P3_RECOVERY_SOCKET": str(primary),
        "P8_HANDOFF_SOCKET": str(partner),
        "P3_RECOVERY_REGION": flag("region"),
        "P3_RECOVERY_GENERATION": flag("generation"),
    }


def checked_actions(lines):
    passed = set()
    for line in lines:
        row = json.loads(line)
        test = row.get("Test")
        if test in TESTS and row["Action"] in ("pass", "skip", "fail"):
            require(row["Action"] == "pass" and test not in passed, "skipped, failed or repeated live check")
            passed.add(test)
    require(passed == TESTS, "incomplete recovery evidence")
    return sorted(passed)


def check_receipt(receipt, binding, source):
    require(
        receipt == {"plan_sha256": binding["plan_sha256"], "source": source, "passed": sorted(TESTS)},
        "missing or mismatched live recovery checks",
    )


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    for name in ("plan", "tls", "groups", "package"):
        cli.add_argument(name, type=Path)
    args = cli.parse_args()
    binding, routes = live_environment(args.plan, args.tls, args.groups, args.package)
    source = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=HERE, text=True).strip()
    env = dict(os.environ, **routes)
    env.pop("P4_RETIRED_WORKER", None)
    proc = subprocess.run(
        [
            "go",
            "test",
            "-json",
            "-mod=readonly",
            "-count=1",
            "-run",
            "^TestPublicPairLive(Recovery|Handoff)$",
            ".",
        ],
        cwd=HERE,
        env=env,
        stdout=subprocess.PIPE,
        text=True,
        timeout=300,
        check=False,
    )
    if proc.returncode:
        for line in proc.stdout.splitlines():
            print(json.loads(line).get("Output", ""), end="", file=sys.stderr)
        proc.check_returncode()
    print(
        json.dumps(
            {"plan_sha256": binding, "source": source, "passed": checked_actions(proc.stdout.splitlines())}
        )
    )
