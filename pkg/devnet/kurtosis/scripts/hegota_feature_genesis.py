#!/usr/bin/env python3
"""Qualification-image wrapper: select existing fork rules in a private genesis.

Never imported by the node. The input genesis remains unchanged; the native
init command consumes an owned temporary copy. No unresolved proof/SSZ or
Profile 2 combination is enabled.
"""
import copy
import json
import os
from pathlib import Path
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
    if "init" not in arguments:
        os.execv(proxy, [proxy, *arguments])
    # The package passes the genesis path as init's positional argument.
    candidates = [(i, Path(value)) for i, value in enumerate(arguments)
                  if value.endswith(".json") and Path(value).is_file()]
    if len(candidates) != 1:
        raise ValueError("ambiguous private genesis init arguments")
    index, path = candidates[0]
    selected = select_genesis(json.loads(path.read_text()), profile)
    with tempfile.TemporaryDirectory(prefix="eth2030-feature-genesis-") as directory:
        target = Path(directory) / "genesis.json"
        target.write_text(json.dumps(selected) + "\n")
        arguments[index] = str(target)
        return subprocess.call([proxy, *arguments])


if __name__ == "__main__":
    sys.exit(main())
