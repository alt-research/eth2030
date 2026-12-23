"""Offline Lane 1 test using the real v6 verifier and a local Unix socket."""
import json
from pathlib import Path
import socket
import struct
import subprocess
import sys
import tempfile

pkg = Path(__file__).resolve().parents[3] / "pkg"
dev = pkg / "devnet/public8288"
sys.path.insert(0, str(dev))
import tenant_ops  # noqa: E402
from cuda_service import T4_WORKER  # noqa: E402


def receive(conn):
    def read(n):
        data = conn.recv(n, socket.MSG_WAITALL)
        assert len(data) == n
        return data

    size, = struct.unpack(">I", read(4))
    assert 0 < size < 1 << 20
    return read(size)


def frame(payload):
    return struct.pack(">I", len(payload)) + payload


with tempfile.TemporaryDirectory(dir="/tmp") as tmp:
    run = Path(tmp)
    policy = tenant_ops.load(dev / "tenants.example.json")
    policy.update(cuda_worker=T4_WORKER, silver_gpu=3)
    _, plan = tenant_ops.plan(policy, runtime=run / "rt")
    # Test-only deployment plan, with no live routes, identities or keys.
    plan["certificates_checked"] = True
    (run / "plan").mkdir()
    (run / "plan/plan.json").write_text(json.dumps(plan))
    (run / "build").mkdir()
    (run / "build/n.nupkg").symlink_to(Path(sys.argv[1]).resolve(strict=True))
    path = run / "rt/beta/1.sock"
    path.parent.mkdir(parents=True)
    exe = run / "lanecheck"
    subprocess.run(["go", "build", "-mod=readonly", "-o", exe, "./devnet/public8288/lanecheck"],
                   cwd=pkg, check=True)
    vector = (pkg / "core/public8288/readiness.v6").read_bytes()
    claims, proof = vector[:16*72], vector[16*72:]
    with socket.socket(socket.AF_UNIX) as sidecar:
        sidecar.bind(str(path))
        sidecar.listen(1)
        sidecar.settimeout(15)
        with subprocess.Popen([exe, "-run", run], stderr=subprocess.PIPE,
                              stdout=subprocess.PIPE, text=True) as client:
            conn, _ = sidecar.accept()
            with conn:
                conn.settimeout(10)
                hello = receive(conn)
                assert hello[:4] == b"OPN3" and hello[-8:] == b"\0\0\0\2LIV3"
                limits = struct.pack(">9I", 36, 36, 5646, 16, 256, 32, 8192, (2 << 20)-32, 48 << 20)
                conn.sendall(frame(b"ACK3" + hello[4:120] + bytes(16) + limits + bytes(16)
                                   + b"CHK3VFY3AGG3PRE3SEL3" + struct.pack(">I", 1) + b"LIV3"))
                req = receive(conn)
                assert req[:4] == b"AGG3"
                assert req[28:] == frame(claims[72:]) + frame(b"") + frame(claims) + frame(proof)
                # A valid 16-claim proof must fail verification for the 15-claim request.
                conn.sendall(frame(b"RES3" + req[4:24] + struct.pack(">II", 0, 1) + proof))
            out, err = client.communicate(timeout=15)
            assert client.returncode != 0 and "verified=true" not in out and "produced proof failed local verification" in err, (out, err)
print("Lane 1 sent only the planned AGG3 request and rejected a mismatched proof")
