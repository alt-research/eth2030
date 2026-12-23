import contextlib
import io
import sys
import time
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "operations"))
import check_public01 as probe


def fixture(change=None):
    def call(method, *params):
        tag = params[0] if params else ""
        if method == "eth_chainId":
            return "0x7e7702"
        if tag == "0x0":
            return {"hash": probe.GENESIS, "number": "0x0"}
        old = tag in (hex(probe.ANCHOR), probe.ANCHOR_HASH)
        digest = probe.ANCHOR_HASH if old else "0x" + "aa" * 32
        number = hex(probe.ANCHOR if old else 17000)
        hashes = ["0x%064x" % i for i in range(16)]
        if method == "eth_getBlockReceipts":
            return [dict(status="0x1", blockHash=digest, blockNumber=number, type="0x6",
                         transactionHash=h, frameResults=[{"status": "0x1"}] * 2) for h in hashes]
        fields = dict(blockDepsHash="0x" + "bb" * 32, dependencyProofHash="0x" + "cc" * 32)
        if method == probe.METHOD:
            if len(params) != 1:
                raise AssertionError("unexpected proof request")
            obj = dict(fields, profile="eth2030-8288-p0-v6", blockHash=digest,
                       blockNumber=number, uniqueClaims="0x10", declarations="0x10",
                       dependencies="0x" + "ab" * 1440, proofAvailable=not old)
            if not old:
                obj["proofBytes"] = "0x400"
        else:
            obj = dict(fields, hash=digest, number=number, gasUsed="0xc0900",
                       gasLimit=hex(60_000_000), timestamp=hex(int(time.time())),
                       transactions=hashes, size=hex(3249))
        if change:
            change(method, tag, obj)
        return obj
    return call


class CheckPublic01(unittest.TestCase):
    def run_check(self, second, after=16999):
        with contextlib.redirect_stdout(io.StringIO()):
            probe.check([("alpha", fixture()), ("beta", second)], after)

    def test_success(self):
        self.run_check(fixture(), None)
        self.run_check(fixture())

    def test_no_new_finality(self):
        with self.assertRaisesRegex(ValueError, "wait for finality"):
            self.run_check(fixture(), 17000)

    def test_reject_regressions(self):
        for tag, changes in [
            ("finalized", {"transactions": []}), ("safe", {"transactions": []}),
            ("latest", {"number": hex(17041)}),
            ("latest", {"gasLimit": hex(30_000_000)}), ("latest", {"timestamp": "0x1"}),
            (hex(probe.ANCHOR), {"size": hex(792)}),
            (hex(probe.ANCHOR), {"hash": "0x00"}),
        ]:
            def mutate(method, key, obj):
                if key == tag:
                    obj.update(changes)
            with self.subTest(tag=tag, changes=changes), self.assertRaises(ValueError):
                self.run_check(fixture(mutate))

    def test_reject_fresh_proof_errors(self):
        for changes in [{"proofAvailable": False}, {"blockDepsHash": "0x01"},
                        {"proofBytes": "0x0"}, {"uniqueClaims": "0xf"},
                        {"dependencies": "0x00"}, {"profile": "wrong"},
                        {"dependencyProof": "0xaaaa"}, {"dependencies": "0x" + "aa" * 1440}]:
            def mutate(method, tag, obj):
                if method == probe.METHOD and tag != probe.ANCHOR_HASH:
                    obj.update(changes)
            with self.subTest(keys=list(changes)), self.assertRaises(ValueError):
                self.run_check(fixture(mutate))

    def test_receipt_failure_and_gateway_denial(self):
        for fail in ("eth_getBlockReceipts", probe.METHOD):
            def call(method, *params):
                if method == fail == probe.METHOD:
                    raise OSError("HTTP 403")
                obj = fixture()(method, *params)
                if method == fail:
                    obj[2]["frameResults"][0]["status"] = "0x0"
                return obj
            with self.subTest(method=fail), self.assertRaises((ValueError, OSError)):
                self.run_check(call)


if __name__ == "__main__":
    unittest.main()
