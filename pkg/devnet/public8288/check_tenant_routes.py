"""Compile the generated registry against the qualified Rust router, with no listeners."""

import argparse
import os
import subprocess
import tempfile
from pathlib import Path

from tenant_ops import AGGREGATE_SPEED, emit, load


def check(repo, policy, prior):
    def source(*args):
        return subprocess.check_output(["git", *args], cwd=repo)

    paths = source(
        "ls-tree",
        "-r",
        "--name-only",
        AGGREGATE_SPEED,
        "--",
        "services/profiles/src",
        "services/profiles/Cargo.toml",
        "services/sidecar/src",
        "services/sidecar/Cargo.toml",
        "services/Cargo.lock",
        "gpu/protocols/profiles.json",
        "gpu/silver/profiles.json",
        "gpu/silver/device.rs",
    )
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        emit(policy, prior, root / "plan", None)
        for name in paths.decode().splitlines():
            target = root / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(source("show", AGGREGATE_SPEED + ":" + name))
        work = root / "services"
        (work / "Cargo.toml").write_text('[workspace]\nmembers=["profiles","sidecar"]\nresolver="3"\n')
        with (work / "profiles/src/routes.rs").open("a") as out:
            out.write(Path(__file__).with_name("tenant_grants.rs").read_text())
        env = dict(os.environ, PUBLIC8288_ROUTES=str(root / "plan/routes.json"))
        subprocess.run(["cargo", "test", "--offline", "-p", "leanvm-profiles"], env=env, cwd=work, check=True)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("service", type=Path)
    cli.add_argument("policy", type=Path)
    cli.add_argument("--prior", type=Path)
    args = cli.parse_args()
    check(args.service, load(args.policy), load(args.prior) if args.prior else None)
