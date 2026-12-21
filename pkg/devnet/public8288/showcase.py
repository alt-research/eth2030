"""Render the digest-bound P6 historical replay. No logs or other files are published."""

import argparse
import hashlib
import json
import re
from pathlib import Path

HERE = Path(__file__).resolve().parent
REVIEWS = HERE.parents[2] / "docs/reviews"
SUMMARY = REVIEWS / "public8288-p6-clock.json"
PIN = "45e524a567f5268f34f37c1e68ba0493a7425f846d4bff3e7791c7413c089b7c"


def require(ok):
    if not ok:
        raise ValueError("historical replay mismatch")


def checked(raw, pin):
    require(hashlib.sha256(raw).hexdigest() == pin)
    return json.loads(raw)


def project(data, case):
    m = case["metrics"]
    require(
        data["users"] == 32768
        and data["epochs"] == list(range(2, 206))
        and case["accepted"] is True
        and case["peer_groups"] == 2048
        and data["finalized"] == case["finalized"]
    )
    blocks = data["blocks"]
    require(len(blocks) == m["proof_blocks"] == m["positive"] == 614)
    require(sorted(x["slot"] for x in blocks + data["empty"]) == list(range(1, 1638)))
    rows = []
    for b in blocks:
        vals = [
            b[k]
            for k in ("slot", "signatures", "size", "aggregate_us", "builder_us", "peer_envelope_import_ms")
        ]
        slot, n, size, elapsed, build, _delay = vals
        require(all(type(x) is int and x >= 0 for x in vals))
        require(
            (not rows or slot > rows[-1][0])
            and n in (48, 64)
            and n == 16 * b["groups"]
            and 0 < size < n * 5646
            and b["saved"] == n * 5646 - size
            and 0 < elapsed <= build
        )
        require(re.fullmatch("0x[0-9a-f]{64}", b["block"]) and re.fullmatch("[0-9a-f]{64}", b["sha256"]))
        rows.append(vals + [b["block"], b["sha256"]])
    require(sum(x[1] for x in rows) * 5646 == m["raw_bytes"] == data["raw_bytes"] == 32768 * 5646)
    require(sum(x[2] for x in rows) == m["proof_bytes"] == data["proof_bytes"] == 112226496)
    require(rows[-1][-1] == case["last_proof"])
    return rows


def render(raw):
    summary = checked(SUMMARY.read_bytes(), PIN)
    cases = {x["capture"]: x for x in summary["cases"]}
    case, control = cases["p6staged"], cases["p6control"]
    data = checked(raw, case["report_sha256"])
    silver = summary["silver"][0]
    require(
        control["accepted"] is False
        and control["missing"] == [1106]
        and control["transaction_ms"]["sent_to_peer"]["over_12s"] == 176
        and control["proofs"] - control["positive"] == 447
        and silver["positions"] == 43008
        and silver["slots"] == 7168
        and silver["duties"]["payload_publications"] == 42873
        and silver["finality_tail"]["last_epoch"] == 225
    )
    view = {
        "rows": project(data, case),
        "report": case["report_sha256"],
        "finality": case["finalized"],
        "el": case["el_revision"],
        "cl": summary["lighthouse"],
        "gpu": summary["cuda_revision"],
        "wait": data["transaction_ms"]["sent_to_peer"]["max"],
    }
    blob = json.dumps(view, separators=(",", ":"), allow_nan=False).replace("<", "\\u003c")
    template = (HERE / "showcase.template.html").read_text()
    require(template.count("@@DATA@@") == 1)
    return template.replace("@@DATA@@", blob)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    result = render(args.report.read_bytes())
    with args.output.open("x") as out:
        out.write(result)
