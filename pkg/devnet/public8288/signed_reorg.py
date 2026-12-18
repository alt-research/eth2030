"""Signed CUDA partition test. Keep the fixed-vector and soak paths separate."""

import base64
import hashlib
import json
import re
import subprocess
import time

from soak import canonical, retained, submit


def enabled(flag, batches, cuda):
    if flag == "0":
        return False
    if flag != "1" or batches != 4 or not cuda:
        raise ValueError("signed reorg requires CUDA and exactly four signed batches")
    return True


def open_window(genesis, slot, now):
    # The pinned minimal Lighthouse testnet uses four-second slots.
    return 0 <= now - genesis - slot * 4 < 1.25


def check_finality(epochs, last_slot):
    numbers = list(epochs)
    if (len(numbers) < 4 or numbers != list(range(numbers[0], numbers[-1] + 1))
            or len(set(epochs.values())) != len(numbers) or last_slot >= numbers[-1] * 8):
        raise ValueError("incomplete signed reorg finality")


def admissions(log, ids):
    observed = set(re.findall(r'p0dep wrapper admitted" transactions=\[(0x[0-9a-f]{64})\]', log))
    if observed != set(ids):
        raise ValueError("missing or foreign peer admission")
    return len(observed)


class SignedReorg:
    def __init__(self, base, keys, producer, rpc, bodies, get):
        self.base, self.keys = base, keys
        self.rpc, self.bodies, self.get = rpc, bodies, get
        self.rows = list(producer)
        self.ids = [tx for tx, _, _ in self.rows]
        if len(self.rows) != 4 or len(set(self.ids)) != 4 or len({r[2] for r in self.rows}) != 4:
            raise ValueError("expected four distinct signed batches")
        self.submissions = []
        self.snapshots = {}

    def reject_invalid_signature(self):
        # The last field of the direct wrapper is the signature list. Change
        # only its final byte so the RLP, transaction and dependency set match.
        tx, raw, _ = self.rows[0]
        corrupt = raw[:-2] + format(int(raw[-2:], 16) ^ 1, "02x")
        try:
            self.rpc(2, "eth_sendDependencyWrapper8288", corrupt)
        except ValueError as exc:
            error = exc.args[0]
            reason = "mode5 cryptographic verification rejected: public8288: invalid public input or proof"
            if not isinstance(error, dict) or error.get("code") != -32603 or error.get("message") != reason:
                raise
        else:
            raise ValueError("invalid signature accepted")
        for node in (1, 2):
            for method in ("eth_getTransactionReceipt", "eth_getTransactionByHash"):
                if self.rpc(node, method, tx) is not None:
                    raise ValueError("rejected wrapper left transaction state")
        return dict(tx=tx, code=error["code"], reason=reason)

    def send(self, batch):
        if batch != len(self.submissions):
            raise ValueError("unexpected signing batch")
        tx, raw, digest = self.rows[batch]
        retries = submit(self.rpc, raw, tx, time.monotonic() + .8)
        self.submissions.append(dict(tx=tx, signing=digest, retries=retries))
        return tx

    def verify(self, block, proof):
        ids = block["transactions"]
        batches = [self.ids.index(tx) for tx in ids]
        request = dict(batches=batches, transactions=ids, keys=base64.b64encode(self.keys).decode(),
                       proof=base64.b64encode(proof).decode(), deps=block["deps"],
                       commitment=block["commitment"])
        answer = subprocess.run([self.base/"workload", "verify", self.base/"n.nupkg"],
                                input=json.dumps(request)+"\n", text=True, stdout=subprocess.PIPE,
                                timeout=15, check=True)
        if answer.stdout.splitlines() != [block["commitment"]]:
            raise ValueError("independent v6 commitment mismatch")
        return dict(block, batches=batches, size=len(proof), proof_sha256=hashlib.sha256(proof).hexdigest())

    def branch(self, node, batch):
        tx = self.ids[batch]
        block = canonical(node, tx, self.rpc, self.bodies, self.get)
        if not block or block["transactions"] != [tx]:
            raise ValueError("missing contested transaction on branch")
        return self.verify(block, retained(node, block, self.bodies, self.get))

    def displaced(self, node, original):
        current = self.rpc(node, "eth_getBlockByNumber", hex(original["number"]), False)
        if current["hash"] == original["block"]:
            raise ValueError("side block is still canonical")
        body = self.bodies(node, original["block"])
        if not body or not body["dependencyProof"].startswith("0x"):
            raise ValueError("missing displaced proof")
        check = self.verify(original, bytes.fromhex(body["dependencyProof"][2:]))
        if check != original:
            raise ValueError("displaced proof changed")
        return dict(node=node, old=original["block"], new=current["hash"],
                    proof_sha256=check["proof_sha256"])

    def audit(self, batch):
        subset = self.ids[2:] if batch == 2 else [self.ids[batch]]
        results = []
        for i in (1, 2):
            receipt = self.rpc(i, "eth_getTransactionReceipt", subset[0])
            if not receipt:
                raise ValueError("missing signed receipt")
            header = self.rpc(i, "eth_getBlockByNumber", receipt["blockNumber"], False)
            ids = header["transactions"]
            if sorted(ids) != sorted(subset):
                raise ValueError("wrong signed transaction union")
            block = canonical(i, ids[0], self.rpc, self.bodies, self.get)
            if not block or block["transactions"] != ids or block["block"] != receipt["blockHash"]:
                raise ValueError("unstable signed head")
            for j, tx in enumerate(ids[1:], 1):
                other = self.rpc(i, "eth_getTransactionReceipt", tx)
                if (not other or other["status"] != "0x1" or other["transactionHash"] != tx
                        or other["blockHash"] != block["block"]
                        or int(other["blockNumber"], 16) != block["number"]
                        or int(other["transactionIndex"], 16) != j):
                    raise ValueError("invalid signed receipt")
            results.append((block, retained(i, block, self.bodies, self.get)))
        if results[0] != results[1]:
            raise ValueError("signed proof or block disagreement")
        record = self.verify(*results[0])
        if self.snapshots.setdefault(batch, record) != record:
            raise ValueError("canonical proof changed across restart")
        print("signed audit", batch, record["slot"], record["proof_sha256"], flush=True)
        return record
