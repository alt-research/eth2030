import base64
import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from sweep_report import summarize


class SweepReportTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.capture = Path(temp.name)/"test.jsonl"
        self.timing = Path(temp.name)/"timing"
        digest = hashlib.sha256(b"x").hexdigest()
        self.rows = [dict(kind="leaf", tx=list(range(16)), first=0, wrapper="YXg=", bytes=1, us=1)]
        for kind, count in (("direct", 16), ("recursive", 16), ("pruned", 12)):
            self.rows.append(dict(kind=kind, selected=count, n=16, raw_bytes=count*5646, us=1,
                                  proof=base64.b64encode(b"x").decode(), bytes=1, sha256=digest))
        line = f"P0 aggregation timing success=true small_cpu=false local_hit=false proof_sha256={digest}"
        self.calls = [line + " trees=1 ops=PRE3", line+" trees=0 ops=GET3",
                      line+' trees=0 ops=""', line+" trees=2 ops=AGG3"]

    def read(self):
        self.capture.write_text("".join(json.dumps(row)+"\n" for row in self.rows))
        self.timing.write_text("\n".join(self.calls))
        return summarize(self.capture, self.timing)

    def test_exact_reuse_and_pruning(self):
        self.assertEqual([x["agg3"] for x in self.read()["results"]], [0, 0, 1])
        self.calls[-1] = self.calls[1]
        with self.assertRaisesRegex(ValueError, "recursive"):
            self.read()

    def test_p1_budget_and_inventory(self):
        for row in self.rows[1:]:
            row.update(prepare_us=1, prepare_trees=0, budget_us=2400000)
        self.calls.insert(1, self.calls[1]+" stage=prepare")
        self.assertEqual(len(self.read()["results"]), 3)
        self.rows[1]["us"] = 2400001
        with self.assertRaisesRegex(ValueError, "deadline"):
            self.read()
        self.rows[1]["us"] = 1
        self.rows[1]["prepare_trees"] = 1
        with self.assertRaisesRegex(ValueError, "inventory"):
            self.read()

    def test_mismatch_or_truncation(self):
        self.rows[-1]["proof"] = "YQ=="
        with self.assertRaisesRegex(ValueError, "proof mismatch"):
            self.read()
        self.rows.pop()
        self.calls.pop()
        with self.assertRaisesRegex(ValueError, "comparisons"):
            self.read()
