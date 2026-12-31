import io
import struct
import unittest
from unittest.mock import patch
from types import SimpleNamespace

import t4_intervals as spans
import t4_timeline as timeline


class TraceTests(unittest.TestCase):
    def test_kernel_and_upload_union(self):
        k = [(8, 10), (0, 4), (3, 5), (0, 1)]
        h = [(1, 4), (4, 9)]
        self.assertEqual(spans.duration(k), 7)
        self.assertEqual(spans.duration(h), 8)
        self.assertEqual(spans.overlap(k, h), 5)
        self.assertEqual(spans.duration(k+h), 10)
        self.assertEqual(spans.duration([]), 0)
        with self.assertRaises(ValueError):
            spans.duration([(4, 2)])

    @patch("t4_timeline.counters", return_value=(1, 2, 3))
    def test_worker_validates_reply(self, counters):
        def call(seq=0, trees=5, n=1, proof=b"x"):
            reply = struct.pack(">4sIII", b"OKW1", seq, trees, n) + proof
            proc = SimpleNamespace(stdin=io.BytesIO(), stdout=io.BytesIO(reply), pid=3)
            return timeline.request(dict(proc=proc, gpu=1, lane=0, seq=0), bytes(5718))
        proof, stats = call()
        self.assertEqual((proof, stats["trees"], stats["threads"]), (b"x", 5, 3))
        for args in (dict(seq=1), dict(trees=0), dict(n=0), dict(n=2), dict(n=1<<23)):
            with self.assertRaises(ValueError):
                call(**args)

    def test_statement_and_blob(self):
        a = b"a"*72 + b"s"*5646
        b = b"b"*72 + b"r"*5646
        self.assertEqual(timeline.statement(a+b), a[:72]+b[:72])
        self.assertEqual(timeline.blob(b"abc"), b"\x00\x00\x00\x03abc")
