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

    def test_active_clock_filter(self):
        from pathlib import Path
        from tempfile import TemporaryDirectory
        from t4_fusion_receipt import clocks
        with TemporaryDirectory() as tmp:
            path = Path(tmp)/"test.gpu"
            path.write_text("t,0,0,0,0,9,300,405\n")
            with self.assertRaises(ValueError):
                clocks(path)
            with path.open("a") as f:
                for device in range(4):
                    f.write(f"t,{device},50,0,0,9,{1000+device},405\n")
            self.assertEqual(clocks(path), [1000,1001,1002,1003])
