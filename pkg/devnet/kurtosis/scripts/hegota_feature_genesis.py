#!/usr/bin/env python3
"""Qualification-image wrapper: select existing fork rules in a private genesis.

Never imported by the node. The input genesis remains unchanged; native
startup consumes an owned temporary copy. No unresolved proof/SSZ or
Profile 2 combination is enabled.
"""
import copy
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile

PROFILES = ("base", "extensions", "keyed", "local-v1", "pr12041")
OPTIONAL = ("eip8250Time", "eip8151Time", "eip8298Time", "eip7906Time", "eip8504Time")


def select_genesis(original, profile):
    if profile not in PROFILES:
        raise ValueError("unknown private feature profile")
    result = copy.deepcopy(original)
    config = result["config"]
    times = [config[name] for name in ("bogotaTime", "hegotaTime", "hogotaTime")
             if config.get(name) is not None]
    if len(times) != 1 or type(times[0]) is not int or times[0] < 0:
        raise ValueError("one explicit private Hegota activation is required")
    if any(config.get(name) is not None for name in OPTIONAL):
        raise ValueError("input already selects an optional composition")
    if config.get("chainId") != 3151908:
        raise ValueError("feature wrapper requires the prefunded private chain")
    # EIP-8141 depends on the selected 2780/7778/7976/8037 schedule; EIP-8151
    # additionally requires 8038. The pinned package emits Amsterdam/Bogota,
    # not this client's separate private gas-repricing timestamp. Select the
    # existing prerequisite explicitly instead of bypassing native validation.
    parents = [config[name] for name in ("glamsterdamTime", "glamsterdanTime") if config.get(name) is not None]
    if any(type(value) is not int or value < 0 or value > times[0] for value in parents) or len(set(parents)) > 1:
        raise ValueError("private Frame profile requires a prior or simultaneous selected gas schedule")
    if not parents:
        config["glamsterdamTime"] = times[0]
    if profile == "extensions":
        for key in ("eip8151Time", "eip8298Time", "eip7906Time"):
            config[key] = times[0]
    elif profile == "keyed":
        config["eip8250Time"] = times[0]
    return result


def main():
    arguments = sys.argv[1:]
    profile = os.environ["ETH2030_QUALIFICATION_PROFILE"]
    if profile not in PROFILES:
        raise ValueError("unknown image profile")
    proxy = "/usr/local/bin/geth-engine-proxy"
    candidates = []
    for index, value in enumerate(arguments):
        if value.startswith("--override.genesis="):
            candidates.append((index, value.split("=", 1)[1], True))
        elif value == "--override.genesis":
            if index + 1 >= len(arguments):
                raise ValueError("private genesis argument is missing")
            candidates.append((index + 1, arguments[index + 1], False))
    # The pinned package directly launches native --override.genesis=PATH.
    # Positional init is retained for callers using that separate interface.
    if "init" in arguments:
        candidates += [(i, value, False) for i, value in enumerate(arguments)
                       if value.endswith(".json") and Path(value).is_file()]
    if not candidates:
        os.execv(proxy, [proxy, *arguments])
        return
    if len(candidates) != 1:
        raise ValueError("ambiguous private genesis arguments")
    index, value, joined = candidates[0]
    selected = select_genesis(json.loads(Path(value).read_text()), profile)
    with tempfile.TemporaryDirectory(prefix="eth2030-feature-genesis-") as directory:
        target = Path(directory) / "genesis.json"
        target.write_text(json.dumps(selected) + "\n")
        arguments[index] = "--override.genesis=" + str(target) if joined else str(target)
        return invoke_proxy(proxy, arguments)


def invoke_proxy(proxy, arguments):
    child = subprocess.Popen([proxy, *arguments], start_new_session=True)
    previous = {}
    def forward(signum, _frame):
        os.killpg(child.pid, signum)
    try:
        for signum in (signal.SIGINT, signal.SIGTERM):
            previous[signum] = signal.signal(signum, forward)
        return child.wait()
    finally:
        for signum, handler in previous.items():
            signal.signal(signum, handler)


if __name__ == "__main__":
    sys.exit(main())
