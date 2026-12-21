import unittest
from pathlib import Path
from unittest.mock import Mock, patch

from signed_reorg import SignedReorg, admissions, check_finality, enabled, open_window


class SignedPartitionTests(unittest.TestCase):
    def setUp(self):
        self.ids = ["0x"+str(i)*64 for i in range(4)]
        self.rows = [(tx, "0xaabb", str(i)) for i, tx in enumerate(self.ids)]
        self.trial = SignedReorg(Path("."), b"keys", self.rows, Mock(), Mock(), Mock())

    def test_no_partition_after_candidate_close_or_on_a_stale_head(self):
        for now in (112, 113.249):
            self.assertTrue(open_window(100, 3, now))
        for now in (111.99, 113.25, 116):
            self.assertFalse(open_window(100, 3, now))

    def test_explicit_only(self):
        self.assertFalse(enabled("0", 2084, "bundle"))
        self.assertTrue(enabled("1", 4, "bundle"))
        for args in [("true", 4, "bundle"), ("1", 4, None), ("1", 3, "bundle")]:
            with self.assertRaises(ValueError):
                enabled(*args)

    def test_finality_is_consecutive_and_past_last_inclusion(self):
        check_finality(dict(enumerate("abcd", 2)), 39)
        for values in [dict(enumerate("abcc", 2)), dict(enumerate("abc", 2)),
                       {2:"a", 3:"b", 5:"c", 6:"d"}]:
            with self.assertRaises(ValueError):
                check_finality(values, 39)
        with self.assertRaises(ValueError):
            check_finality(dict(enumerate("abcd", 2)), 40)

    def test_peer_evidence_must_be_admissions(self):
        lines = [f'p0dep wrapper admitted" transactions=[{x}]' for x in self.ids]
        self.assertEqual(admissions("\n".join(lines), self.ids), 4)
        with self.assertRaises(ValueError):
            admissions("\n".join(lines[:-1]+[self.ids[-1]]), self.ids)

    def test_displaced_block_and_proof_are_bound(self):
        t = self.trial
        old = dict(number=4, block="old", proof_sha256="digest")
        t.rpc.return_value = dict(hash="old")
        with self.assertRaisesRegex(ValueError, "still canonical"):
            t.displaced(2, old)
        t.rpc.return_value = dict(hash="new")
        t.bodies.return_value = dict(dependencyProof="0x1234")
        t.verify = Mock(return_value=dict(old, proof_sha256="other"))
        with self.assertRaisesRegex(ValueError, "changed"):
            t.displaced(2, old)
        t.verify.return_value = old
        self.assertEqual(t.displaced(2, old)["new"], "new")
        t.verify.assert_called_with(old, bytes.fromhex("1234"))

    @patch("signed_reorg.subprocess.run")
    def test_union_order_rebuilt_and_checked(self, run):
        run.return_value.stdout = "proof\n"
        block = dict(transactions=self.ids[2:][::-1], deps="deps", commitment="proof")
        self.assertEqual(self.trial.verify(block, b"bytes")["batches"], [3, 2])
        run.return_value.stdout = "different\n"
        with self.assertRaisesRegex(ValueError, "commitment"):
            self.trial.verify(block, b"bytes")

    def test_incomplete_post_restart_pair_fails(self):
        self.trial.rpc.side_effect = [dict(blockNumber="0x2"), dict(transactions=self.ids[2:3])]
        with self.assertRaisesRegex(ValueError, "union"):
            self.trial.audit(2)

    def test_bad_signature_must_be_rejected_without_side_effects(self):
        reason = "mode5 cryptographic verification rejected: public8288: invalid public input or proof"
        bad = ValueError(dict(code=-32603, message=reason))
        with self.assertRaisesRegex(ValueError, "accepted"):
            self.trial.reject_invalid_signature()
        self.trial.rpc.side_effect = [ValueError(dict(code=-32603, message="worker offline"))]
        with self.assertRaisesRegex(ValueError, "worker offline"):
            self.trial.reject_invalid_signature()
        self.trial.rpc.side_effect = [bad, None, None, None, {}]
        with self.assertRaisesRegex(ValueError, "transaction state"):
            self.trial.reject_invalid_signature()
        self.trial.rpc.side_effect = [bad] + [None]*4
        self.assertEqual(self.trial.reject_invalid_signature()["tx"], self.ids[0])
        self.assertEqual(self.trial.rpc.call_args_list[-5].args[-1], "0xaaba")

    def test_trace_requires_both_builders_and_same_restarted_side(self):
        from copy import deepcopy
        from signed_reorg import check_trace

        def block(name, slot, txs):
            return dict(block=name, slot=slot, transactions=txs, number=min(slot, 4), proof_sha256=name*64)

        def selection(b):
            return f'claims={16*len(b["transactions"])} proof_sha256={b["proof_sha256"]}'

        a, b = block("a", 1, self.ids[:1]), block("b", 4, self.ids[1:2])
        c, d = block("c", 5, self.ids[1:2]), block("d", 14, self.ids[2:])
        old = [dict(node=2, old="c", new="b", proof_sha256="c"*64)]
        report = dict(submissions=[dict(tx=x) for x in self.ids], peer_admissions=4,
                      transactions=[a,b,d], signed_branches=[b,c], displaced=old,
                      restored_side_bodies=deepcopy(old), before_partition=dict(slot=3),
                      convergence=dict(slot=7), post_restart=dict(slot=12),
                      finalized_epochs=dict(enumerate("abcd", 2)),
                      verified_selections={"1":[selection(a),selection(b)], "2":[selection(c),selection(d)]})
        check_trace(report)
        for key, value in [("restored_side_bodies", []), ("post_restart", dict(slot=14)),
                           ("verified_selections", {"1":[selection(a),selection(b)], "2":[selection(d)]})]:
            with self.assertRaises(ValueError):
                check_trace(dict(report, **{key:value}))
