import io
import unittest
from types import SimpleNamespace

from soak import canonical, check_block, retained


class CanonicalTests(unittest.TestCase):
    def setUp(self):
        self.block = dict(slot=7, number=7, block="A", transactions=["a"], deps="d", commitment="c")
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

    def test_block_order_binds_each_receipt_and_batch(self):
        import json
        b = dict(self.block, transactions=["b", "a"])
        def rpc(*args):
            return dict(transactionHash="a", blockHash="A", blockNumber="0x7", transactionIndex="0x1", status="0x1")
        out = check_block(b, 0, bytes(576), [dict(tx="a"),dict(tx="b")], rpc,
                          self.body, self.beacon, self.verifier)
        self.assertEqual(out["batches"], [1, 0])
        self.assertEqual(json.loads(self.verifier.stdin.getvalue())["batches"], [1, 0])
        for invalid in (["a", "a"], ["a", "foreign"]):
            with self.assertRaisesRegex(ValueError, "membership"):
                check_block(dict(b, transactions=invalid), 0, bytes(576), [dict(tx="a"),dict(tx="b")],
                            rpc, self.body, self.beacon, self.verifier)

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


class CadenceTests(unittest.TestCase):
    def test_first_canonical_import_on_each_node(self):
        from check_soak import accepted_times, cadence
        a, b = "0x"+"a"*64, "0x"+"b"*64
        blocks = [dict(number=1, block=a), dict(number=2, block=b)]

        def event(second, height, digest):
            return (f'time=2026-01-01T00:00:0{second}.000+08:00 level=INFO '
                    f'msg="engine_newPayload: accepted" blockNumber={height} blockHash={digest}\n')

        log = event(1, 1, a) + event(2, 1, a) + event(5, 2, a) + event(5, 1, b)
        with self.assertRaisesRegex(ValueError, "missing canonical"):
            accepted_times(log, blocks)
        times = accepted_times(log + event(6, 2, b), blocks)
        self.assertEqual(cadence(times)["reached_limit_after"], [1])


    def test_report_checkpoint_jumps_and_straddling_intervals(self):
        from check_soak import checkpoint_gaps, window_cadence
        def series(epochs):
            return [dict(epoch=n, finalized=str(n)) for n in epochs]
        self.assertEqual(checkpoint_gaps(series([2, 3, 5, 6])), [4])
        self.assertEqual(checkpoint_gaps(series([3, 4])), [2])
        for invalid in ([2, 4, 3], [2, 2], []):
            with self.assertRaises(ValueError):
                checkpoint_gaps(series(invalid))
        result = window_cadence([0, 7, 12, 16, 22, 30], 10, 17)
        self.assertEqual(result, dict(max_ms=6000, reached_limit_after=[2, 4]))

    def test_threshold_order_and_invalid_clock(self):
        from check_soak import cadence
        self.assertEqual(cadence([1, 5.999, 10.999, 16])["reached_limit_after"], [2, 3])
        for values in ([], [1], [1, 1], [2, 1], [0, float("nan")], [1, float("inf")]):
            with self.assertRaises(ValueError):
                cadence(values)

    def test_reject_inconsistent_receipt_in_shared_block(self):
        block = dict(slot=7, number=7, block="A", transactions=["a","b"], deps="d", commitment="c")
        receipt = dict(transactionHash="b", blockNumber="0x7", status="0x1", blockHash="A", transactionIndex="0x1")
        for field, value in (("transactionHash","c"), ("status","0x0"), ("blockHash","B"), ("transactionIndex","0x0")):
            def rpc(*args):
                return dict(receipt, **{field:value})
            with self.assertRaisesRegex(ValueError, "invalid receipt"):
                check_block(block, 0, bytes(576), [dict(tx="a"),dict(tx="b")], rpc, None, None, None)


class AdmissionTests(unittest.TestCase):
    def test_redelivery_only_for_missing_acknowledged_wrapper(self):
        from unittest.mock import Mock
        from soak import redeliver_missing
        for pos in range(4):
            rpc = Mock(side_effect=[None]*pos + [{"seen": True}])
            self.assertFalse(redeliver_missing(rpc, "id", "wire"))
            self.assertEqual(rpc.call_count, pos+1)
        rpc = Mock(side_effect=[None]*4 + [["id"]])
        self.assertTrue(redeliver_missing(rpc, "id", "wire"))
        self.assertEqual(rpc.call_args.args, (2, "eth_sendDependencyWrapper8288", "wire"))
        for replies in ([None, TimeoutError()], [None]*4 + [TimeoutError()], [None]*4 + [["wrong"]]):
            rpc = Mock(side_effect=replies)
            with self.assertRaises((TimeoutError, ValueError)):
                redeliver_missing(rpc, "id", "wire")
            self.assertEqual(rpc.call_count, len(replies))

    def test_retry_identical_bytes_only_for_definitive_nonce_rejection(self):
        from unittest.mock import Mock, patch
        from soak import submit
        import time

        nonce = ValueError({"code":-32603,"message":"mode5 wrapper not eligible on current pool state: Frame public nonce must match the current sender nonce"})
        changed = ValueError({"code": -32603, "message": "mode5 wrapper not eligible on current pool state: mode5 wrapper head generation changed; retry"})
        for rejection in (nonce, changed):
            rpc = Mock(side_effect=[rejection, ["tx"]])
            with patch("soak.time.sleep"):
                self.assertEqual(submit(rpc, "wrapper", "tx", time.monotonic()+10), 1)
            self.assertEqual(rpc.call_args_list[0], rpc.call_args_list[1])
        for fault, end in ((nonce, 0), (changed, 0), (TimeoutError(), 10), (ValueError("unavailable"), 10),
                           (ValueError({"code":-32603,"message":"wrong signature"}), 10)):
            rpc = Mock(side_effect=fault)
            with self.assertRaises(type(fault)):
                submit(rpc, "wrapper", "tx", time.monotonic()+end)
            self.assertEqual(rpc.call_count, 1)
        with patch("soak.time.sleep"):
            rpc = Mock(side_effect=nonce)
            with self.assertRaises(ValueError):
                submit(rpc, "wrapper", "tx", time.monotonic()+10)
            self.assertEqual(rpc.call_count, 16)


class RecursiveTests(unittest.TestCase):
    def test_orphan_requires_same_tenant_digest_recovery_and_payload(self):
        from pathlib import Path
        from tempfile import TemporaryDirectory
        from check_soak import recursive_selection
        tag, other, proof = "1"*64, "2"*64, "3"*64
        tx, old, h = ("0x"+n*64 for n in "abc")
        block = dict(number=5, block=h, transactions=[tx, "second"], proof_sha256=proof)
        prefix = "time=2026-01-01T00:00:01+00:00 level=INFO "
        log = (prefix + f'msg="restored public P0 transaction" hash={tx} origin={old}\n'
               + prefix + f'msg="engine_forkchoiceUpdated: built payload" payloadID=0x42 blockNumber=5 blockHash={h} txCount=2\n')
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            for i, key in enumerate((tag, other), 3):
                (root/f"client{i}.tag").write_text(key)
            (root/"server").write_text(f"final seq=1 proof_sha256={proof} peer={tag}\n")
            self.assertEqual(recursive_selection(block, [log, ""], root)[1:], (1, 32))
            for bad in (log.replace(old, h), log.replace(tx, old), log.replace(h, old),
                        log.replace("txCount=2", "txCount=1"), log.replace("Number=5", "Number=6")):
                with self.assertRaises(ValueError):
                    recursive_selection(block, [bad, log], root)
            with self.assertRaises(ValueError):
                recursive_selection(dict(block, proof_sha256="f"*64), [log, log], root)
