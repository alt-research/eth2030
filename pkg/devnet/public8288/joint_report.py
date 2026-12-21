"""Compare three locally recomputed qualification reports before publishing a summary."""
import json
import math
import sys
from pathlib import Path


def validate_trial(r, silver):
    pattern = r["pattern"]
    first, last = r["epochs"]
    start, end = r["genesis_time"], r["genesis_time"] + last*32
    if (first != 2 or last < 2 or not silver["genesis"] <= start < end <= silver["genesis"]+2*silver["slots"]
            or r["gas"] != (3000000 if pattern == "sparse" else 3300000)
            or r["seed"] != ("8288" if pattern == "irregular" else None)
            or len(r["devices"]) != 3 or len(r["history"]["validator_fingerprints"]) != 32):
        raise ValueError(f"{pattern} has inconsistent trial controls")
    wait = r["sent_to_peer_ms"]
    if (r["users"] != 32768 or wait["count"] != 32768 or wait["over_12s"] or not 0 < wait["max"] <= 12000
            or not 0 <= r["publication_ms"]["maximum"] < 500):
        raise ValueError(f"{pattern} missed a latency or publication gate")
    if (not 0 < r["savings_pct"] < 100 or r["signature_bytes"] != 5646*r["users"]
            or not 0 < r["proof_bytes"] < r["signature_bytes"]
            or not math.isclose(r["savings_pct"], 100*(1-r["proof_bytes"]/r["signature_bytes"]), abs_tol=.000501)
            or not 0 <= r["nonpositive_blocks"] < r["proof_blocks"]
            or pattern == "staggered" and r["nonpositive_blocks"]
            or not 0 < r["sample"]["slot"] < last*8):
        raise ValueError(f"{pattern} has inconsistent proof measurements")
    tenants = list(r["tenants"].values())
    if (len(tenants) != 2 or sum(t["users"] for t in tenants) != r["users"]
            or sum(t["blocks"] for t in tenants) != r["proof_blocks"]
            or {t["configured"] for t in tenants} != {"pip3", "liv3"}
            or len(r["handoffs"]) != 2 or any(type(n) is not int or n < 0 for n in r["handoffs"])
            or sum(r["handoffs"]) > r["proof_blocks"]):
        raise ValueError(f"{pattern} has inconsistent tenant measurements")
    if (not 0 < silver["ptc_expected"] == silver["duties"]["payload_publications"]
            or silver["duties"]["aggregate_headers"] != 4*silver["slots"]
            or silver["positions"] != 6*silver["slots"] or silver["final_epoch"]*32 != silver["slots"]+32
            or silver["signing_records"] != 1344):
        raise ValueError(f"{pattern} has incomplete Silver duties or finality")


def compare(reports):
    rows = [r["public8288"] for r in reports]
    if len(rows) != 3 or {r["pattern"] for r in rows} != {"sparse", "staggered", "irregular"}:
        raise ValueError("need the three separate arrival patterns")
    for key in ("source", "binaries", "service", "corpus", "profile"):
        if any(r[key] != rows[0][key] for r in rows):
            raise ValueError("mixed build or corpus: "+key)
    fingerprints = [v for r in rows for v in r["history"]["validator_fingerprints"]]
    # Staggered and irregular runs use identical EL genesis allocations
    # and gas. Their independent beacon genesis roots distinguish the chains.
    if len({r["beacon_genesis"] for r in rows}) != 3 or len(fingerprints) != 96 or len(set(fingerprints)) != 96:
        raise ValueError("reused chain or signing identities")
    for report in reports:
        validate_trial(report["public8288"], report["silver"])
    # Publish only aggregate measurements, build identifiers and public proofs.
    return dict(source=rows[0]["source"], service=rows[0]["service"], binaries=rows[0]["binaries"],
                corpus=rows[0]["corpus"], profile=rows[0]["profile"],
                trials=[dict(**{key: r[key] for key in (
                    "pattern", "seed", "gas", "genesis", "genesis_time", "beacon_genesis", "users", "epochs", "finalized", "tenants",
                    "proof_blocks", "nonpositive_blocks", "signature_bytes", "proof_bytes", "savings_pct",
                    "sent_to_peer_ms", "publication_ms", "sample", "handoffs", "clock")},
                    silver={k: report["silver"][k] for k in ("genesis", "slots", "positions", "finalized",
                                                              "duties", "ptc_expected", "final_epoch")})
                        for r, report in zip(rows, reports)])


if __name__ == "__main__":
    print(json.dumps(compare([json.loads(Path(p).read_text()) for p in sys.argv[1:]]), indent=2, allow_nan=False))
