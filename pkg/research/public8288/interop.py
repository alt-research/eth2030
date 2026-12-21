"""Export the public P0 corpus, run Lighthouse's parser offline or compare a client receipt."""

import argparse
import hashlib
import json
import re
import subprocess
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FILES = ["profile.json", "genesis.json", "interop.json"] + [
    "fixtures/" + name for name in ("vectors.json", "invalid.json", "payloads.json", "v6.proof", "v7.proof")
]
CL = {
    "pq8288": "3ab31e98adf0e5296527642b06a8a06986c485ca957791139b539e06b8ca7df7",
    "public8288": "d31114dbf327dbecbb2bcdc6a135e6f884fc7aaad7d231a18c2c8f48cf5174c2",
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()


def unique(pairs):
    obj = dict(pairs)
    if len(pairs) != len(obj):
        raise ValueError("duplicate JSON member")
    return obj


def manifest():
    files = {name: digest((ROOT / name).read_bytes()) for name in FILES}
    if files != json.loads((ROOT / "interop.sha256.json").read_text()):
        raise ValueError("corpus digest mismatch")
    return {"schema": "public8288-interop-1", "files": files}


def expected():
    def load(name):
        return json.loads((ROOT / name).read_text())

    v = load("fixtures/vectors.json")
    extra = load("interop.json")
    checks = {
        "valid/" + row["name"]: {k: row[k] for k in ("hash40", "tx_hash", "deps", "proof_gas")}
        for row in v["cases"]
    }
    checks["control"] = True
    for group, rows in [("invalid", load("fixtures/invalid.json")), ("reject", extra["reject"])]:
        checks.update({group + "/" + name: False for name in rows})
    checks.update({"shape/{transactions}/{proof}".format(**x): x["commitments"] for x in extra["engine"]})
    checks.update({"payload/" + x[0]: x[-1] for x in load("fixtures/payloads.json")})
    for key in ["dependency_proof_hash", "block_deps_hash", "ssz_proof_root", "empty_ssz_proof_root"]:
        checks[key] = v[key]
    return {"manifest": digest(canonical(manifest())), "observed": checks}


def compare(raw):
    result = json.loads(raw, object_pairs_hook=unique)
    for key in ["client", "revision"]:
        value = result.pop(key)
        pattern = r"[a-zA-Z0-9._-]{1,64}" if key == "client" else r"[0-9a-f]{40}"
        if not isinstance(value, str) or not re.fullmatch(pattern, value):
            raise ValueError("invalid client identity")
    ref = expected()
    if canonical(result) != canonical(ref):
        bad = [k for k, v in ref["observed"].items() if canonical(result["observed"].get(k)) != canonical(v)]
        raise ValueError("unexpected schema, corpus or results " + ", ".join(bad))
    return len(ref["observed"])


def export(path):
    info = canonical(manifest())
    with zipfile.ZipFile(path, "x") as out:
        for name in FILES:
            out.writestr(zipfile.ZipInfo(name), (ROOT / name).read_bytes())
        out.writestr(zipfile.ZipInfo("manifest.json"), info)
        out.writestr(zipfile.ZipInfo("expected.json"), canonical(expected()))
        out.writestr(zipfile.ZipInfo("README.md"), (ROOT / "INTEROP.md").read_bytes())
    return digest(info)


def lighthouse(path):
    manifest()
    base = path / "beacon_node/execution_layer"
    for name in ("vectors.json", "invalid.json", "v6.proof"):
        if (base / "tests/testdata/public8288" / name).read_bytes() != (
            ROOT / "fixtures" / name
        ).read_bytes():
            raise ValueError("different Lighthouse fixture " + name)

    def source(name, start, end):
        data = (base / "src" / (name + ".rs")).read_bytes()
        if digest(data) != CL[name]:
            raise ValueError("unexpected Lighthouse source " + name)
        text = data.decode()
        return text[text.index(start) : text.index(end)]

    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        for name in ["interop.json", "fixtures", "lighthouse_adapter.rs"]:
            (work / name).symlink_to(ROOT / name)
        (work / "Cargo.toml").write_text(
            (ROOT / "Cargo.toml").read_text().replace('"payload.rs"', '"lighthouse_adapter.rs"')
            + 'alloy-rlp = "=0.3.16"\n'
        )
        (work / "Cargo.lock").write_bytes((ROOT / "Cargo.lock").read_bytes())
        (work / "rlp.inc").write_text(
            source("pq8288", "#[derive(Clone, Copy)]", "pub(super) fn transaction_dependencies")
        )
        (work / "commitments.inc").write_text(
            "use crate::keccak::keccak256; use std::collections::BTreeSet;\n"
            "use crate::pq8288::{bytes, children, integer, list, number, take, uint};\n"
            + source("public8288", "type Row", "#[cfg(test)]")
        )
        subprocess.run(["cargo", "test", "--offline"], cwd=work, check=True)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    g = cli.add_mutually_exclusive_group(required=True)
    for name in ("export", "lighthouse", "compare"):
        g.add_argument("--" + name, type=Path)
    args = cli.parse_args()
    if args.export:
        print(export(args.export))
    elif args.compare:
        print(compare(args.compare.read_bytes()), "matching observations (self-reported)")
    else:
        lighthouse(args.lighthouse)
