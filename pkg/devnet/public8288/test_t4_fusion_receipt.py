import unittest

from t4_fusion_receipt import summarize


class TimingTests(unittest.TestCase):
    def test_cold_and_reference_not_warm(self):
        rows = [dict(leaf_s=t-1,root_s=1,return_s=t,verify_s=0.1) for t in (9,2,2,2,2,3,4,5,20)]
        report = summarize(rows)
        self.assertEqual(report["cold_s"], 9)
        self.assertEqual(report["warm"]["return_s"], 2)
        self.assertEqual(report["warm_range_s"], [2,5])
        self.assertEqual(report["over_two"], 4)
        with self.assertRaises(ValueError):
            summarize(rows[:-1])
        rows[2]["root_s"] = 0.5
        with self.assertRaises(ValueError):
            summarize(rows)
