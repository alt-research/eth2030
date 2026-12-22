"""Signed P0 admission and canonical inclusion on the independent Lighthouse pair."""
import base64
import hashlib
import json
import subprocess
import time
from concurrent.futures import ThreadPoolExecutor
from threading import Event


def canonical(i, tx, rpc, bodies, get):
    receipt = rpc(i, "eth_getTransactionReceipt", tx)
    if not receipt:
        return None
    number = receipt["blockNumber"]
    b = rpc(i, "eth_getBlockByNumber", number, False)
    if (receipt["transactionHash"] != tx or receipt["status"] != "0x1"
            or b["hash"] != receipt["blockHash"] or b["transactions"][0] != tx
            or int(receipt["transactionIndex"], 16) != 0 or b["number"] != number):
        raise ValueError(("noncanonical or unsuccessful transaction", i, tx))
    slot = int(b["slotNumber"], 16)
    return dict(slot=slot, number=int(number, 16), block=b["hash"], parent=b["parentHash"],
                state=b["stateRoot"], receipts=b["receiptsRoot"], transactions=b["transactions"],
                commitment=b["dependencyProofHash"], deps=b["blockDepsHash"])


def retained(i, block, bodies, get):
    proof = bodies(i, block["block"])["dependencyProof"]
    env = get(i, "beacon/execution_payload_envelopes/" + str(block["slot"]))
    payload = env["message"]["payload"]
    if (payload["block_hash"] != block["block"] or payload.get("dependency_proof") != proof
            or not proof.startswith("0x") or not 2 < len(proof) <= 2 + 2*(1 << 20)):
        raise ValueError(("incorrect historical proof", i, block["slot"]))
    return bytes.fromhex(proof[2:])


def check_block(block, first, keys, rows, rpc, bodies, get, verifier, *, multi=False, sample=None):
    ids = block["transactions"]
    by_id = {row["tx"]: i for i, row in enumerate(rows)}
    if not ids or len(set(ids)) != len(ids) or any(tx not in by_id for tx in ids):
        raise ValueError("candidate order or membership")
    batches = [by_id[tx] for tx in ids]
    proofs = []
    for i in (1, 2):
        for j, tx in enumerate(ids[1:], 1):
            receipt = rpc(i, "eth_getTransactionReceipt", tx)
            if (not receipt or receipt["transactionHash"] != tx or receipt["status"] != "0x1"
                    or receipt["blockHash"] != block["block"] or int(receipt["transactionIndex"], 16) != j
                    or int(receipt["blockNumber"], 16) != block["number"]):
                raise ValueError(("invalid receipt", i, tx))
        proofs.append(retained(i, block, bodies, get))
    if proofs[0] != proofs[1]:
        raise ValueError("engine proof disagreement")
    proof = proofs[0]
    request = dict(multi=multi, first=first, batches=batches, keys=base64.b64encode(keys).decode(), transactions=ids,
                   proof=base64.b64encode(proof).decode(), deps=block["deps"], commitment=block["commitment"])
    verifier.stdin.write(json.dumps(request)+"\n")
    verifier.stdin.flush()
    if verifier.stdout.readline().strip() != block["commitment"]:
        raise ValueError(("local v6 check failed", block["slot"]))
    if sample is not None and multi and len(ids) >= 48 and len(proof) < len(ids)*5646:
        # Persist just one finalized, independently checked public statement.
        # Never serialize the working directory, private keys or RPC settings.
        with sample.open("x") as output:
            print(json.dumps(request), file=output)
    return dict(block, first=first, batches=batches, size=len(proof), proof_sha256=hashlib.sha256(proof).hexdigest())


def observe(root, keys, rows, rpc, bodies, get, head, done, abort, verifier, *, multi=False, sample=None):
    first, epoch, previous = 0, 0, None
    height, included = 1, set()
    deadline = None
    with (root/"canonical").open("x") as log, (root/"checkpoints").open("x") as checkpoints, (root/"heights").open("x") as heights:
        while not abort.wait(2):
            if done.is_set():
                deadline = deadline or time.monotonic()+230
                if time.monotonic() > deadline:
                    raise TimeoutError(("finality or inclusion", first, len(rows), epoch))
            if first == len(rows) and done.is_set():
                return
            if first == len(rows) and not multi:
                continue
            a, b = head(1), head(2)
            if (a["epoch"], a["finalized"]) != (b["epoch"], b["finalized"]):
                continue
            if a["epoch"] < epoch:
                raise ValueError("finality regression")
            if a["epoch"] > epoch:
                epoch = a["epoch"]
                print(json.dumps(a), file=checkpoints, flush=True)
            while first < len(rows) and epoch:
                # Independent senders need not be included in submission order.
                # Walk consecutive finalized heights, including empty blocks.
                b = rpc(1, "eth_getBlockByNumber", hex(height), False)
                if not b or int(b["slotNumber"], 16) >= epoch*8:
                    break
                other = rpc(2, "eth_getBlockByNumber", hex(height), False)
                if (int(b["number"], 16) != height or not other or any(
                        b[key] != other[key] for key in ("hash", "number", "slotNumber", "transactions"))):
                    raise ValueError(("finalized height disagreement", height))
                if multi:
                    if other["parentHash"] != b["parentHash"]:
                        raise ValueError("parent mismatch")
                    print(json.dumps(dict(height=height, slot=int(b["slotNumber"], 16),
                                          parent=b["parentHash"], block=b["hash"],
                                          count=len(b["transactions"]))), file=heights, flush=True)
                height += 1
                if not b["transactions"]:
                    continue
                tx = b["transactions"][0]
                block, peer = [canonical(i, tx, rpc, bodies, get) for i in (1,2)]
                if not block or block["block"] != b["hash"] or block != peer:
                    raise ValueError(("finalized block disagreement", first))
                if previous and block["number"] == previous["number"]+1 and block["parent"] != previous["block"]:
                    raise ValueError("broken canonical ancestry")
                if included.intersection(block["transactions"]):
                    raise ValueError("repeated canonical transaction")
                included.update(block["transactions"])
                checked = check_block(block, first, keys, rows, rpc, bodies, get, verifier, multi=multi, sample=sample)
                if sample is not None and sample.exists():
                    sample = None
                print(json.dumps(checked), file=log, flush=True)
                previous = block
                first += len(block["transactions"])


def submit(rpc, raw, tx, deadline):
    # Only a definitive pre-admission rejection can be retried. A lost
    # response may hide a successful submission. Keep the original bytes.
    retries = 0
    while True:
        try:
            result = rpc(2, "eth_sendDependencyWrapper8288", raw)
        except ValueError as exc:
            error = exc.args[0] if exc.args else None
            if (not isinstance(error, dict) or error.get("code") != -32603
                    or error.get("message") not in (
                        "mode5 wrapper not eligible on current pool state: Frame public nonce must match the current sender nonce",
                        "mode5 wrapper not eligible on current pool state: mode5 wrapper head generation changed; retry",
                        "mode5 wrapper not eligible on current pool state: mode5 active dependency capacity exceeded; retry later",
                    )
                    or retries >= 15 or time.monotonic() + .05 >= deadline):
                raise
            time.sleep(.05)
            retries += 1
            continue
        if result != (tx if isinstance(tx, list) else [tx]):
            raise ValueError(("unexpected admission", result, tx))
        return retries


def redeliver_missing(rpc, tx, raw):
    # Only called for acknowledged submissions, well before the next
    # nonce. Fail closed on ambiguous replies. Never mint a new signature.
    for node in (1, 2):
        for method in ("eth_getTransactionReceipt", "eth_getTransactionByHash"):
            if rpc(node, method, tx) is not None:
                return False
    if rpc(2, "eth_sendDependencyWrapper8288", raw) != [tx]:
        raise ValueError("unexpected redelivery result")
    return True


def exercise(base, root, genesis, producer, keys, rpc, bodies, get, head, evidence):
    evidence.update(public_keys=keys.hex())
    (root/"setup.json").write_text(json.dumps(evidence, indent=2))
    done, abort = Event(), Event()
    rows = []
    recent = {}
    with subprocess.Popen([base/"workload", "verify", base/"n.nupkg"],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as verifier:
        with ThreadPoolExecutor(1) as pool, (root/"submissions").open("x") as log:
            audit = pool.submit(observe, root, keys, rows, rpc, bodies, get, head, done, abort, verifier)
            try:
                for batch, (tx, raw, h) in enumerate(producer):
                    if audit.done():
                        audit.result()
                        raise ValueError("observer stopped before producer")
                    # Acknowledged input may disappear from both pools on
                    # a branch change. Check batch i before sending i+8.
                    resent = None
                    if batch >= 8:
                        old_tx, old_raw = recent.pop(batch-8)
                        if redeliver_missing(rpc, old_tx, old_raw):
                            resent = old_tx
                            print("redelivered", batch-8, old_tx, flush=True)
                    planned = genesis + batch*4 + .65
                    while (left := planned - time.time()) > 0:
                        time.sleep(left)
                    start = time.time()
                    retries = submit(rpc, raw, tx, time.monotonic()+.8)
                    recent[batch] = tx, raw
                    row = dict(batch=batch, redelivered=resent, nonce=batch//16, sender=2+batch%16, retries=retries,
                               tx=tx, signing=h, sent=start, admitted=time.time())
                    print(json.dumps(row), file=log, flush=True)
                    rows.append(row)
                    print("admitted", batch, start-genesis, tx, flush=True)
                done.set()
                audit.result()
            finally:
                abort.set()
        verifier.stdin.close()
        if verifier.wait(timeout=10):
            raise ValueError("independent verifier exited")
    print("finalized signed transactions", len(rows), flush=True)
