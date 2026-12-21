"""Offline interop only. All fixture keys are public. Never load a validator store."""

import argparse
import ctypes as c
import hashlib
import json
import platform
import runpy
import subprocess
import sys
import tempfile
import zipfile
from contextlib import ExitStack, closing
from pathlib import Path
from types import SimpleNamespace

ROOT = Path(__file__).resolve().parent
PIN = json.loads((ROOT / "profile.json").read_text())
VERIFIER = bytes.fromhex(PIN["verifier"])
ZERO = bytes(32)


def require(ok, message):
    if not ok:
        raise ValueError(message)


def checked(path, digest):
    data = path.read_bytes()
    require(hashlib.sha256(data).hexdigest() == digest, f"unexpected source {path}")
    return data


def integer(n):
    return n.to_bytes((n.bit_length() + 7) // 8, "big")


def rlp(x):
    if isinstance(x, int):
        x = integer(x)
    if isinstance(x, bytes):
        if len(x) == 1 and x[0] < 128:
            return x
        base, data = 128, x
    else:
        base, data = 192, b"".join(map(rlp, x))
    n = len(data)
    if n < 56:
        return bytes([base + n]) + data
    return bytes([base + 55 + len(integer(n))]) + integer(n) + data


class Buffer(c.Structure):
    _fields_ = [("data", c.c_void_p), ("length", c.c_size_t)]


def read(lib, fn, *args):
    out = Buffer()
    require(fn(*args, c.byref(out)) == 0, fn.__name__)
    try:
        return c.string_at(out.data, out.length)
    finally:
        lib.lpq_buffer_free(c.c_void_p(out.data), c.c_size_t(out.length))


def verdict(lib, proof, claims):
    require(len(claims) % 72 == 0, "statement width")
    handle = c.c_void_p()
    status = lib.lpq_aggregate_from_bytes(
        proof,
        c.c_size_t(len(proof)),
        None,
        c.c_size_t(0),
        claims,
        c.c_size_t(len(claims) // 72),
        c.byref(handle),
    )
    try:
        require((status, bool(handle)) in ((0, True), (1, False)), f"NuGet failure {status}")
        if status == 1:
            error = read(lib, lib.lpq_last_error)
            require(
                error
                in (
                    b"the aggregate does not prove the given claims",
                    b"malformed aggregate: the bytes are not a leanVM aggregate proof",
                ),
                f"unexpected verifier error {error!r}",
            )
        return status == 0
    finally:
        if handle:
            lib.lpq_aggregate_destroy(handle)


def native(lib, proof, claims, valid):
    require(verdict(lib, proof, claims) == valid, f"NuGet expected valid={valid}")


def payloads(lib, ref, deps, proofs):
    """Only the two header commitments and aggregate check, after tx validation."""
    rows = json.loads((ROOT / "fixtures/payloads.json").read_text())
    statements = {"empty": [], "all": deps, "subset": deps[1:]}
    bad = proofs["6"][:-1] + bytes([proofs["6"][-1] ^ 1])
    data = {
        "v6": proofs["6"],
        "v7": proofs["7"],
        "empty": b"",
        "changed": bad,
        "oversized": bytes((1 << 20) + 1),
    }

    def evaluate(which, body, deps_header, proof_header, worker):
        d, b = statements[which], data[body]
        if len(b) > 1 << 20 or bool(b) != bool(d):
            return "INVALID"
        if ref.keccak256(b"".join(d)) != ref.keccak256(b"".join(statements[deps_header])):
            return "INVALID"
        if ref.keccak256(b) != ref.keccak256(data[proof_header]):
            return "INVALID"
        if not d:
            return "VALID"
        if worker == "offline":
            return "SYNCING"
        claims = b"".join(row[22:] + bytes(4) for row in d)
        return "VALID" if verdict(lib, b, claims) else "INVALID"

    require(len(rows) == 12, "missing payload cases")
    for name, *inputs, expected in rows:
        require(evaluate(*inputs) == expected, name)
    print("12 payload checks passed")


def rows(lib, ref, batch):
    key = c.c_void_p()
    require(
        lib.lpq_sphincs_secret_key_from_seed(
            bytes(range(int(batch), 32 + int(batch))), c.c_size_t(32), c.byref(key)
        )
        == 0,
        "public fixture key",
    )
    try:
        pk = read(lib, lib.lpq_sphincs_secret_key_public_key, key)
        require(len(pk) == 36 and any(pk), "public key")
        prefix = b"\x24\x20" + pk
        literal = bytes(range(1, 33))
        proofs = {}

        def sign(msg):
            if msg not in proofs:
                padded = msg + bytes(4)
                sig = read(lib, lib.lpq_sphincs_secret_key_sign, key, padded, c.c_size_t(36))
                require(ref.verify(pk, padded, sig), "upstream leanSPHINCS rejected")
                require(not ref.verify(pk, msg + bytes.fromhex("00000001"), sig), "wrong padding")
                proofs[msg] = sig
            return proofs[msg]

        out = []
        for nonce, (name, inline, messages) in enumerate(
            [
                ("empty", False, []),
                ("inline", True, []),
                ("sentinel", False, [ZERO]),
                ("literal", False, [literal]),
                ("duplicate", False, [literal, ZERO, literal]),
                ("mixed", True, [ZERO, literal]),
                ("batch", False, [literal] + [bytes([i]) * 32 for i in range(1, 12)]),
            ]
        ):
            if batch != (name == "batch"):
                continue
            frames = []
            if inline:
                frames.append([3, 0, VERIFIER, [21300, 0], 0, [prefix + ZERO, 5646]])
            if messages:
                data = b"".join(VERIFIER + prefix + m for m in messages)
                frames.append([5, 0, b"", [3000 * len(messages), 0], 0, data])
            frames.append([1, 3, b"", [50000, 0], 0, b""])
            tx = [8288001, [], nonce, b"\x11" * 20, frames, [10**18, 1], []]
            signing = b"\x06" + rlp(tx)
            h = ref.sponge(signing, 1, 40)
            witness = b""
            if inline:
                sig = sign(h[:32])
                frames[0][-1] = prefix + ZERO + sig
                witness = ref.keccak256(sig)
            wh = ref.keccak256(witness)
            txid = ref.keccak256(b"\x06" + rlp([h[:32], wh]))
            deps = sorted({VERIFIER + prefix + (h[:32] if m == ZERO else m) for m in messages})
            for d in deps:
                sign(d[-32:])
            out.append(
                {
                    "name": name,
                    "wire": (b"\x06" + rlp(tx)).hex(),
                    "preimage": signing.hex(),
                    "hash40": h.hex(),
                    "witness_hash": wh.hex(),
                    "tx_hash": txid.hex(),
                    "deps": [d.hex() for d in deps],
                    "proof_gas": 30000 * len(messages),
                }
            )
        return out, {pk + msg: sig for msg, sig in proofs.items()}
    finally:
        lib.lpq_sphincs_secret_key_destroy(key)


def check_small(service, backend, work, session, lib, claims, records, blob):
    # Pinned Metal build refuses to advertise CPU-only results as accelerated.
    small, raw = claims[: 4 * 72], records[: 4 * 5718]
    (work / "small").write_bytes(small)
    (work / "raw").write_bytes(raw)
    tool = service / "scripts/gpu-prover"
    result = subprocess.run(
        [tool, "--backend", backend, "prove", "6", "small", "raw"],
        cwd=work,
        capture_output=True,
        check=True,
        timeout=60,
    )
    native(lib, result.stdout, small, True)
    import client

    try:
        returned = session.call(b"AGG3", blob(small) + blob(raw))
    except client.Rejected as err:
        require(
            err.args == (3,) and b"GPU Merkle trees: 0" in result.stderr, "unexpected small-batch failure"
        )
        print("4 records: standalone valid, zero GPU trees, service unavailable")
    else:
        native(lib, returned, small, True)
        print("4 records: service available")


def exercise(service, backend, lib, claims, records):
    revision = subprocess.check_output(["git", "-C", service, "rev-parse", "HEAD"], text=True).strip()
    require(revision == PIN["service"], "unexpected service revision")
    subprocess.run(
        [
            "git",
            "-C",
            service,
            "diff",
            "--quiet",
            "HEAD",
            "--",
            "services",
            "scripts/gpu-prover",
            "gpu/protocols",
        ],
        check=True,
    )
    sys.path.insert(0, str(service / "services/profiles"))
    import client

    harness = SimpleNamespace(**runpy.run_path(str(service / "services/profiles/test.py")))
    from verification import verify

    pin = client.PINS["6"]
    require(
        pin["guest"] == PIN["guest"]
        and pin["source"] == PIN["verifier_source"]
        and pin["pcs"] == PIN["pcs"]
        and pin["version"] == PIN["protocol"],
        "v6 identity",
    )
    for p, guest in PIN["negative_guests"].items():
        require(client.PINS[p]["guest"] == guest, "negative guest")
    hello = client.hello("6", PIN["guest"], harness.REGION, backend)
    require(hello[44:76].hex() == PIN["format_id"], "format id")
    blob = client.blob
    with ExitStack() as stack:
        work = Path(stack.enter_context(tempfile.TemporaryDirectory(dir="/tmp")))
        sock, _, _ = harness.start(stack, work, backend)
        sessions, proofs = {}, {}
        for p in ("6", "7"):
            s = sessions[p] = client.Session(sock)
            stack.enter_context(closing(s.socket))
            s.open(p, client.PINS[p]["guest"], harness.REGION, backend)
            s.call(b"CHK3", records)
            print("checked", p, len(claims) // 72, flush=True)
            harness.rejected(s, b"CHK3", records[:-1] + bytes([records[-1] ^ 1]))
            proof = proofs[p] = s.call(b"AGG3", blob(claims) + blob(records))
            verify(*s.route, claims, proof)
            s.call(b"VFY3", blob(claims) + proof)
            harness.rejected(s, b"VFY3", blob(claims[72:]) + proof)
            native(lib, proof, claims, p == "6")
        for p, other in (("6", "7"), ("7", "6")):
            harness.rejected(sessions[p], b"VFY3", blob(claims) + proofs[other])
        proof = proofs["6"]
        native(lib, proof, claims[72:], False)
        # The proof authenticates a set. The wire reader must separately require
        # a canonical sequence and reject duplicate or reordered entries.
        native(lib, proof, claims[72:] + claims[:72] * 2, True)
        native(lib, proof, claims[:-1] + b"\x01", False)
        native(lib, proof, claims + claims[:36] + bytes(36), False)
        native(lib, proof[:-1] + bytes([proof[-1] ^ 1]), claims, False)
        child = blob(claims) + blob(proof)
        sub = sessions["6"].call(b"AGG3", blob(claims[:72]) + blob(b"") + child)
        native(lib, sub, claims[:72], True)
        native(lib, sub, claims, False)
        (work / "claims").write_bytes(claims)
        (work / "proof").write_bytes(proof)
        result = subprocess.run(
            [service / "scripts/gpu-prover", "--backend", backend, "verify", "6-port", "claims", "proof"],
            check=False,
            cwd=work,
            capture_output=True,
            timeout=60,
        )
        require(result.returncode > 0 and b"AggregateRejected" in result.stderr, "wrong v6 guest")
        check_small(service, backend, work, sessions["6"], lib, claims, records, blob)
        return proofs


def negatives(pk, inline):
    """Malformed encodings, separate from valid bytes with a changed commitment."""
    entry = VERIFIER + b"\x24\x20" + pk + ZERO
    verify = [1, 3, b"", [50000, 0], 0, b""]
    dep = [5, 0, b"", [3000, 0], 0, entry]
    direct = [3, 0, VERIFIER, [21300, 0], 0, entry[20:] + inline]
    cases = {}

    def add(name, *frames):
        tx = [8288001, [], 0, b"\x11" * 20, list(frames) + [verify], [10**18, 1], []]
        cases[name] = (b"\x06" + rlp(tx)).hex()

    for name, data in {
        "truncated": entry[:-1],
        "trailing": entry + b"\x00",
        "zero_key": entry[:22] + bytes(68),
        "wrong_verifier": bytes(20) + entry[20:],
        "changed_lengths": VERIFIER + b"\x20\x24" + entry[22:],
        "zero40": entry[:58] + bytes(40),
        "old_triple": bytes(31) + b"\x10" + bytes(32) + pk[:32],
        "empty_dep": b"",
        "too_many": entry * 257,
    }.items():
        add(name, [5, 0, b"", [3000 * (257 if name == "too_many" else 1), 0], 0, data])
    for name, i, value in [
        ("target_zero", 2, bytes(20)),
        ("state", 3, [3000, 1]),
        ("gas", 3, [2999, 0]),
        ("value", 4, 1),
        ("flags", 1, 4),
    ]:
        altered = dep.copy()
        altered[i] = value
        add(name, altered)
    add("late_proof", dep, direct)
    add("previous_atomic", [0, 4, b"", [3000, 0], 0, b""], dep)
    add("stripped", direct[:-1] + [entry[20:]])
    add("digest_only", direct[:-1] + [entry[20:] + bytes(32)])
    add("proof_entry_gas", [3, 0, VERIFIER, [21299, 0], 0, direct[-1]])
    return cases


def proof_root(data):
    require(len(data) <= 1 << 20, "ByteList limit")
    padded = data.ljust(1 << 20, b"\x00")
    while len(padded) > 32:
        padded = b"".join(hashlib.sha256(padded[i : i + 64]).digest() for i in range(0, len(padded), 64))
    return hashlib.sha256(padded + len(data).to_bytes(32, "little")).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--service", type=Path)
    parser.add_argument("reference", type=Path)
    parser.add_argument("package", type=Path)
    parser.add_argument("--backend", default="metal")
    parser.add_argument("--write", action="store_true")
    args = parser.parse_args()
    require(not args.write or args.service, "regeneration requires live workers")
    checked(args.reference, PIN["python_reference_sha256"])
    checked(args.package, PIN["nuget_sha256"])
    ref = SimpleNamespace(**runpy.run_path(str(args.reference)))
    with tempfile.TemporaryDirectory() as tmp:
        runtime = {
            "darwin": "osx",
            "linux": "linux-" + ("arm64" if platform.machine() in ("arm64", "aarch64") else "x64"),
        }[sys.platform]
        with zipfile.ZipFile(args.package) as z:
            (path,) = [p for p in z.namelist() if p.startswith(f"runtimes/{runtime}/native/")]
            lib = c.CDLL(z.extract(path, tmp))
        cases, signatures = rows(lib, ref, False)
        more, other = rows(lib, ref, True)
        cases.extend(more)
        signatures.update(other)
        deps = sorted({bytes.fromhex(d) for row in cases for d in row["deps"]})
        claims = b"".join(d[22:] + bytes(4) for d in deps)
        records = b"".join(d[22:] + bytes(4) + signatures[d[22:]] for d in deps)
        if args.service:
            proofs = exercise(args.service.resolve(), args.backend, lib, claims, records)
        else:
            proofs = {p: (ROOT / "fixtures" / f"v{p}.proof").read_bytes() for p in ("6", "7")}
        payloads(lib, ref, deps, proofs)
        files = {f"v{p}.proof": proof for p, proof in proofs.items()}
        files["records.bin"] = records
        vectors = {
            "cases": cases,
            "claims": claims.hex(),
            "block_deps_hash": ref.keccak256(b"".join(deps)).hex(),
            "dependency_proof_hash": ref.keccak256(proofs["6"]).hex(),
            "sha256": {k: hashlib.sha256(v).hexdigest() for k, v in files.items()},
        }
        txs = [bytes.fromhex(row["wire"]) for row in sorted(cases, key=lambda x: x["tx_hash"]) if row["deps"]]
        direct = [signatures[d[22:]] for d in deps]
        vectors["wrapper_hashes"] = [
            ref.keccak256(rlp([txs, mode, [deps, payload]])).hex()
            for mode, payload in enumerate([direct, proofs["6"]])
        ]
        vectors["ssz_proof_root"] = proof_root(proofs["6"])
        vectors["empty_ssz_proof_root"] = proof_root(b"")
        first_key = bytes.fromhex(cases[2]["deps"][0])[22:58]
        invalid = negatives(first_key, signatures[first_key + bytes.fromhex(cases[1]["hash40"])[:32]])
        files["invalid.json"] = (json.dumps(invalid, indent=2) + "\n").encode()
        files["vectors.json"] = (json.dumps(vectors, indent=2) + "\n").encode()
        for name, data in files.items():
            target = ROOT / "fixtures" / name
            if args.write:
                target.write_bytes(data)
            require(target.read_bytes() == data, f"drift in {target}")
            print(name, len(data), hashlib.sha256(data).hexdigest())


if __name__ == "__main__":
    main()
