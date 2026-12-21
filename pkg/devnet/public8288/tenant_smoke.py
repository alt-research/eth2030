"""Local Metal smoke test using ephemeral mTLS, the real service and P0 Go tests."""

import argparse
import hashlib
import os
import ssl
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack, closing
from copy import deepcopy
from pathlib import Path
from threading import Barrier

from tenant_binding import bind, check_binding
from tenant_ops import AGGREGATE_SPEED, emit, load, require

HERE = Path(__file__).resolve().parent


def run(service, protocols, package):
    require(
        subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=service, text=True).strip()
        == AGGREGATE_SPEED,
        "wrong service commit",
    )
    subprocess.run(["git", "diff", "--quiet", "HEAD", "--", "services", "gpu"], cwd=service, check=True)
    subprocess.run(
        [
            "cargo",
            "build",
            "--offline",
            "--locked",
            "--release",
            "-p",
            "leanvm-profiles",
            "-p",
            "leanvm-sidecar",
        ],
        cwd=service / "services",
        check=True,
    )
    sys.path.insert(0, str(service / "services/profiles"))
    from client import PINS, Rejected, Session, blob, claims
    from test import coordinator, relay

    with tempfile.TemporaryDirectory(dir="/tmp") as tmp, ExitStack() as stack:
        root = Path(tmp)
        tls = root / "tls"
        subprocess.run(["bash", service / "services/test-identity.sh", tls, "multi"], check=True)
        policy = load(HERE / "tenants.example.json")
        a, b = policy["tenants"]
        a["region"] = bytes(range(32)).hex()  # TestP2Native
        for t, identity in zip((a, b), ("client", "client2")):
            folder = tls / t["name"]
            (tls / identity).rename(folder)
            der = ssl.PEM_cert_to_DER_cert((folder / "cert.pem").read_text())
            t["certificates"] = [hashlib.sha256(der).hexdigest()]

        def launch(version, prior=None, suffix=""):
            directory = root / (str(version["revision"]) + suffix)
            runtime = root / ("s" + directory.name)
            (runtime / "admission").mkdir(parents=True)
            emit(version, prior, directory, tls, runtime)
            limits = version["limits"]
            routing = ["--routes", directory / "routes.json"]
            for key in ("peer_jobs", "peer_rate", "peer_burst"):
                routing.extend(["--" + key.replace("_", "-"), str(limits[key])])
            for name in ("alpha", "beta"):
                (runtime / name).mkdir()
            for lane in range(2):
                address, workers, _ = coordinator(
                    stack, tls, protocols, "metal", ["6"], routing, limits["upload_credits"]
                )
                require(set(workers) == {"6"}, "v6 worker unavailable")
                for name in ("alpha", "beta"):
                    relay(stack, tls / name, runtime / name / f"{lane}.sock", address)
            flags, binding = bind(directory, tls, ["pip3", "liv3"], "metal")
            check_binding(binding)
            print("Verified four tenant relays and two distinct coordinator instances.", flush=True)
            paths = [Path(f[f.index("--public8288.socket") + 1]) for f in flags]
            extra = "old" if (tls / "old").exists() else "client3"
            paths.append(relay(stack, tls / extra, directory / "other.sock", address))
            return paths

        sockets = launch(policy)

        def connect(index, t, grant, generation=None):
            if generation is None:
                generation = t["generation"]
            session = Session(sockets[index])
            with closing(session.socket):
                session.socket.settimeout(15)
                try:
                    session.open(
                        "6",
                        PINS["6"]["guest"],
                        bytes.fromhex(t["region"]),
                        "metal",
                        generation,
                        live=True,
                        window=8 if t["session"] == "pip3" else 0,
                    )
                except Rejected as error:
                    require(not grant and error.args == (4,), "unexpected route rejection")
                else:
                    require(grant, "ungranted route accepted")

        connect(0, a, True)
        connect(1, b, True)
        connect(0, b, False)
        connect(1, a, False)
        connect(2, a, False)
        connect(0, a, False, generation=2)
        connect(0, a, True)
        print(
            "Accepted both tenants and reconnect. Rejected cross-grants, unknown cert and wrong generation.",
            flush=True,
        )
        fixtures = HERE.parents[1] / "research/public8288/fixtures"
        records = (fixtures / "records.bin").read_bytes()
        statement = claims(records, "6")
        require(statement.hex() == load(fixtures / "vectors.json")["claims"], "wrong P0 records")

        def prove(index, tenant, barrier):
            s = Session(sockets[index].with_name("0.sock"))
            with closing(s.socket):
                s.socket.settimeout(45)
                s.open(
                    "6",
                    PINS["6"]["guest"],
                    bytes.fromhex(tenant["region"]),
                    "metal",
                    tenant["generation"],
                    live=True,
                    window=8 if tenant["session"] == "pip3" else 0,
                )
                barrier.wait(timeout=15)
                result, stats = s.stream_for_el(records)
                require(stats["verification"] == "pending_el" and stats["leaves"] == 1, "wrong selection")
                proof = result.data
                require(not s.call(b"VFY3", blob(statement) + proof), "bad remote proof verdict")
                return proof

        def exercise():
            barrier = Barrier(2)
            with ThreadPoolExecutor(2) as pool:
                proofs = [pool.submit(prove, i, t, barrier) for i, t in enumerate((a, b))]
                for i, future in enumerate(proofs):
                    (root / f"{i}.proof").write_bytes(future.result())
            subprocess.run(
                [
                    "go",
                    "test",
                    "-mod=readonly",
                    "-count=1",
                    "-tags",
                    "public8288_native",
                    "-run",
                    "^TestInteropNativeOffline$",
                    "./research/public8288",
                ],
                cwd=HERE.parents[1],
                env=env,
                check=True,
                timeout=90,
            )
            print(
                "Two concurrent 16-record PIP3/LIV3 results passed independent EL block verification.",
                flush=True,
            )

        env = dict(
            os.environ,
            P1_PACKAGE=str(package),
            P1_SOCKET=str(sockets[0]),
            P10_RESULTS=str(root),
            GOPROXY="off",
        )
        subprocess.run(
            [
                "go",
                "test",
                "-mod=readonly",
                "-count=1",
                "-v",
                "-tags",
                "public8288_native",
                "-run",
                "^TestP2Native$",
                "./research/public8288",
            ],
            cwd=HERE.parents[1],
            env=env,
            check=True,
            timeout=300,
        )

        # TestP2Native asserts a cold first upload. Keep that independent from the
        # concurrent replay of the same corpus, which populates the route cache.
        stack.close()
        sockets = launch(policy, suffix="-replay")
        exercise()

        # Stop all old relays and listeners before reading the next registry.
        stack.close()
        previous = deepcopy(policy)
        (tls / "alpha").rename(tls / "old")
        (tls / "client3").rename(tls / "alpha")
        der = ssl.PEM_cert_to_DER_cert((tls / "alpha/cert.pem").read_text())
        policy["revision"] += 1
        policy["revoked"] = a["certificates"]
        a["certificates"] = [hashlib.sha256(der).hexdigest()]
        a["generation"] += 1
        sockets = launch(policy, previous)
        connect(0, a, True)
        connect(0, a, False, generation=1)
        connect(2, a, False)
        connect(1, b, True)
        exercise()
        print("Restart accepted replacement and unaffected tenant. Old grant and generation rejected.")


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    for name in ("service", "protocols", "package"):
        cli.add_argument(name, type=Path)
    args = cli.parse_args()
    run(args.service.resolve(), args.protocols.resolve(), args.package.resolve())
