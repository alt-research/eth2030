#!/usr/bin/env python3
"""Read-only public-01 checks. Run on the client host after a controlled resume."""
import argparse
import json
import re
import time
import urllib.request

GENESIS = "0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd"
ANCHOR = 16127
ANCHOR_HASH = "0x23d4b6f8e32654951891a4456b373e45b6e8765d3415c884e3be6f2a71ed8340"
LOCAL = ("http://127.0.0.1:8545", "http://127.0.0.1:8546")
METHOD = "eth_getBlockAggregation8288"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def client(url):
    opener = (urllib.request.build_opener(urllib.request.ProxyHandler({}))
              if url in LOCAL else urllib.request.build_opener())

    def call(method, *params):
        data = json.dumps(dict(jsonrpc="2.0", id=1, method=method, params=params)).encode()
        req = urllib.request.Request(url, data, {"Content-Type": "application/json"})
        with opener.open(req, timeout=10) as response:
            body = json.load(response)
        require(body.get("id") == 1 and body.get("result") is not None and "error" not in body,
                f"{method} failed: {body.get('error', 'missing result')}")
        return body["result"]
    return call


def block(call, tag):
    b = call("eth_getBlockByNumber", tag, False)
    if tag.startswith("0x"):
        require(b["number"] == tag, f"wrong height for {tag}")
    return b


def body(b):
    return tuple(b[key] for key in ("number", "hash", "transactions", "size",
                                     "gasUsed", "dependencyProofHash", "blockDepsHash"))


def check_tags(call):
    require(call("eth_chainId") == "0x7e7702" and block(call, "0x0")["hash"] == GENESIS,
            "wrong chain or EL genesis")
    final, safe, head = [block(call, tag) for tag in ("finalized", "safe", "latest")]
    heights = [int(b["number"], 16) for b in (final, safe, head)]
    require(heights == sorted(heights), "inconsistent fork choice")
    require(-4 <= time.time() - int(head["timestamp"], 16) <= 32, "stale or future head")
    require(heights[-1] - heights[0] <= 40, "finality lags by more than five public-01 epochs")
    require(int(head["gasLimit"], 16) == 60_000_000, "unexpected public-01 head gas limit")
    for tag, b in (("safe", safe), ("finalized", final)):
        require(body(b) == body(block(call, b["number"])) ==
                body(call("eth_getBlockByHash", b["hash"], False)), f"{tag} body mismatch")
        require(b["transactions"] or int(b["gasUsed"], 16) == 0, f"{tag} missing transactions")
    print("finalized, safe, latest", *heights, "tag tx counts",
          len(final["transactions"]), len(safe["transactions"]))
    return heights[0]


def check_batch(call, height, historical=False):
    b = block(call, hex(height))
    txs = b["transactions"]
    require(len(txs) == len(set(txs)) == 16, "expected a single 16-transaction batch")
    require(int(b["size"], 16) > 792, "header-only size on a transaction block")
    if historical:
        require(b["hash"] == ANCHOR_HASH and int(b["size"], 16) == 3249,
                "public-01 anchor hash or encoded block size mismatch")
    require(body(b) == body(call("eth_getBlockByHash", b["hash"], False)), "hash lookup mismatch")
    receipts = call("eth_getBlockReceipts", b["number"])
    require([r["transactionHash"] for r in receipts] == txs and
            all(r["status"] == "0x1" and r["blockHash"] == b["hash"] and
                r["blockNumber"] == b["number"] and r["type"] == "0x6" and
                [f["status"] for f in r["frameResults"]] == ["0x1", "0x1"] for r in receipts),
            "receipt or frame mismatch")
    meta = call(METHOD, b["hash"])
    require(meta["profile"] == "eth2030-8288-p0-v6" and
            meta["blockNumber"] == b["number"] and meta["blockHash"] == b["hash"] and
            meta["uniqueClaims"] == meta["declarations"] == "0x10" and
            re.fullmatch(r"0x[0-9a-f]{2880}", meta["dependencies"]) and
            "dependencyProof" not in meta, "wrong v6 metadata or unexpected raw proof")
    for key in ("blockDepsHash", "dependencyProofHash"):
        require(meta[key] == b[key] and int(b[key], 16) != 0, f"{key} mismatch")
    if meta["proofAvailable"] is True:
        require(0 < int(meta["proofBytes"], 16) <= 1 << 20, "invalid proof size")
    else:
        require(historical and meta["proofAvailable"] is False and "proofBytes" not in meta,
                "missing proof on a fresh batch or inconsistent availability")
    print(height, b["hash"], "block bytes", int(b["size"], 16),
          "retained proof bytes", int(meta["proofBytes"], 16) if meta["proofAvailable"] else "unavailable")
    return body(b), meta


def check(endpoints, after=None):
    heights = []
    reference = None
    for label, call in endpoints:
        print(label, flush=True)
        heights.append(check_tags(call))
        anchor = check_batch(call, ANCHOR, historical=True)
        require(reference is None or anchor[0] == reference, "historical block disagreement")
        reference = anchor[0]
    common = min(heights)
    require(common >= ANCHOR, "finality behind the anchor")
    canonical = body(block(endpoints[0][1], hex(common)))
    for label, call in endpoints[1:]:
        require(body(block(call, hex(common))) == canonical, f"{label}: finalized block disagreement")
    if after is None:
        print("Historical checks only. Fresh batch acceptance is pending.")
        return
    require(ANCHOR <= after < common, "wait for finality beyond the recorded pre-sender head")
    for height in range(common, max(common - 8, after), -1):
        if block(endpoints[0][1], hex(height))["transactions"]:
            break
    else:
        raise ValueError("no new finalized batch in the sampled window")
    reference = None
    for label, call in endpoints:
        print(label, flush=True)
        fresh = check_batch(call, height)
        require(reference is None or fresh == reference, f"{label}: fresh block or metadata disagreement")
        reference = fresh
    print("Fresh finalized batch and aggregation metadata agree.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--gateway", action="store_true", help="also check the public HTTPS allowlist")
    parser.add_argument("--after", type=int, help="decimal head height recorded before resuming the sender")
    args = parser.parse_args()
    urls = LOCAL + (("https://eth2030-rpc.alt.technology",) if args.gateway else ())
    try:
        check([(url, client(url)) for url in urls], args.after)
    except (KeyError, TypeError, ValueError, OSError, AttributeError) as exc:
        raise SystemExit(f"public-01 check failed: {exc}") from exc
