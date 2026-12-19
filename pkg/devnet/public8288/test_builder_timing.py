import unittest
from builder_timing import quantiles, summarize


class BuilderTimingTests(unittest.TestCase):
    def setUp(self):
        self.meta = dict(sessions=["pip3", "liv3"])
        self.blocks = [dict(number=5, proof_sha256="abc")]
        self.prepare = 'msg="P0 aggregation timing" configured=pip3 stage=prepare snapshot=aaa success=true\n'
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
