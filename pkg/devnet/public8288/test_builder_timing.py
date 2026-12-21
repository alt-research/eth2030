import unittest
from builder_timing import quantiles, summarize, transitions


class BuilderTimingTests(unittest.TestCase):
    def setUp(self):
        self.meta = dict(sessions=["pip3", "liv3"])
        self.blocks = [dict(number=5, proof_sha256="abc")]
        self.prepare = ('msg="P0 aggregation timing" configured=pip3 stage=prepare snapshot=aaa '
                        'success=true gate_us=1 validate_us=2 remote_us=50 connect_us=2 inventory_us=1 upload_us=20 total_us=53\n')
        self.final = ('msg="P0 aggregation timing" configured=pip3 stage=final snapshot=aaa proof_sha256=abc '
                      'success=true prepared=exact session=LIV3 ops=SEL3 decision=joined remote_hit=true '
                      'local_hit=false trees=0 gate_us=4 wait_us=70 validate_us=3 cache_us=0 remote_us=10 '
                      'connect_us=0 inventory_us=0 upload_us=0 select_us=10 verify_us=7 total_us=94\n')
        self.build = ('msg="P0 builder timing" number=5 proof_sha256=abc inputs_us=5 aggregate_us=100 '
                      'attach_us=6 block_verify_us=1 total_us=112\n')

    def test_actual_route(self):
        result = summarize(self.meta, self.blocks, [self.prepare+self.final+self.build, ""])
        self.assertEqual(result["actual_sessions"], {"el1/LIV3": 1})
        self.assertEqual(result["duration_us"]["final_wait"]["max"], 70)
        self.assertEqual(result["duration_us"]["builder_total"]["max"], 112)
        self.assertEqual(result["duration_us"]["prepare_upload"]["max"], 20)

    def test_timeout_selection_hit_can_follow_upload(self):
        for ops, sent, restored in [("GET3", 0, 16), ("GET3,PRE3,SEL3", 16, 0),
                                    ("GET3,SEL3", 1, 15)]:
            final = self.final.replace("prepared=exact", "prepared=none").replace(
                "decision=joined", f"decision=timeout uploaded={sent} restored={restored}").replace("ops=SEL3", "ops="+ops)
            result = summarize(self.meta, self.blocks, [final+self.build, ""])
            self.assertEqual(result["remote_hit"], {"true": 1})
            self.assertEqual(result["timeout_recoveries"], [
                dict(number=5, producer=1, configured="pip3", session="LIV3", ops=ops,
                     uploaded=sent, restored=restored, wait_us=70, remote_us=10, upload_us=0, total_us=94)])
            with self.assertRaises(ValueError):
                summarize(self.meta, self.blocks, [final.replace("uploaded="+str(sent), "uploaded=-1")+self.build, ""])

    def test_transitions_use_receipt_times_and_count_exact_limit(self):
        def receipt(second, mode, digest):
            return (f'time=2026-12-19T12:00:{second:02}+00:00 level=INFO msg="verified P0 sidecar selection" '
                    f'session={mode} trees=0 claims=16 proof_sha256={digest}\n')

        a, b, c = ("a"*64, "b"*64, "c"*64)
        logs = [receipt(0, "LIV3", a)+receipt(5, "PIP3", b), receipt(9, "LIV3", c)]
        rows = [(0, a, "LIV3"), (0, b, "PIP3"), (1, c, "LIV3")]
        result = transitions(logs, rows)
        self.assertEqual(result["LIV3-PIP3"]["reached_limit"], 1)
        self.assertEqual(result["LIV3-PIP3"]["same_node"], 1)
        self.assertEqual(result["PIP3-LIV3"]["same_node"], 0)
        self.assertEqual(result["PIP3-LIV3"]["gap_us"]["max"], 4_000_000)
        for broken in [rows[::-1], [(1, b, "PIP3")], [(0, b, "LIV3")]]:
            with self.assertRaises(ValueError):
                transitions(logs, broken)
        with self.assertRaises(ValueError):
            transitions([logs[0]*2, logs[1]], rows)

    def test_paired_control_checks_the_producing_node(self):
        logs = [self.prepare+self.final+self.build, ""]
        meta = dict(self.meta, session_control="paired")
        with self.assertRaises(ValueError):
            summarize(meta, self.blocks, logs)
        logs[0] = logs[0].replace("session=LIV3", "session=PIP3").replace("ops=SEL3", "ops=FIN3")
        self.assertEqual(summarize(meta, self.blocks, logs)["actual_sessions"], {"el1/PIP3": 1})

    def test_missing_and_wrong_node(self):
        for logs in [[self.final+self.build, ""], [self.prepare+self.build, ""],
                     [self.prepare+self.final, self.build], [self.prepare+self.final+self.build, self.build]]:
            with self.assertRaises(ValueError):
                summarize(self.meta, self.blocks, logs)
        with self.assertRaises(ValueError):
            summarize(dict(self.meta, session_control="pip3"), self.blocks,
                      [self.prepare+self.final+self.build, ""])
        with self.assertRaises(ValueError):
            quantiles([0, -1])
