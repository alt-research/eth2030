import io
import unittest
from types import SimpleNamespace

from soak import canonical, check_block, retained


class CanonicalTests(unittest.TestCase):
    def setUp(self):
        self.block = dict(slot=7, block="A", transactions=["a"], deps="d", commitment="c")
        self.verifier = SimpleNamespace(stdin=io.StringIO(), stdout=io.StringIO("c\n"))
        self.body = lambda i, block: dict(dependencyProof="0x1234")
        self.beacon = lambda i, path: dict(message=dict(payload=dict(block_hash="A", dependency_proof="0x1234")))

    def test_receipt_must_be_canonical(self):
        receipt = dict(status="0x1", transactionHash="a", blockNumber="0x7", blockHash="A")
        for changed in (dict(status="0x0"), dict(transactionHash="b"), dict(blockHash="B")):
            def rpc(i, method, *args):
                if method == "eth_getTransactionReceipt":
                    return dict(receipt, **changed)
                return dict(hash="A", transactions=["a"])
            with self.assertRaises(ValueError):
                canonical(1, "a", rpc, self.body, self.beacon)

    def test_reject_missing_or_inconsistent_proof(self):
        for proof in ("0x", "0x0123", "0x"+"00"*1048577):
            with self.assertRaises(ValueError):
                retained(1, self.block, lambda *_: dict(dependencyProof=proof), self.beacon)
        with self.assertRaises(ValueError):
            retained(1, dict(self.block, block="B"), self.body, self.beacon)

    def test_local_verifier_and_exact_membership(self):
        def run(tx):
            return check_block(self.block, 0, bytes(576), [dict(tx=tx)], None,
                               self.body, self.beacon, self.verifier)
        with self.assertRaises(ValueError):
            run("incorrect")
        self.assertEqual(run("a")["size"], 2)
        with self.assertRaises(ValueError):
            run("a")
