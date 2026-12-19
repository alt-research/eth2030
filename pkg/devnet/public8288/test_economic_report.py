import unittest

from economic_report import operation, schedule


class EconomicReportTests(unittest.TestCase):
    def test_zero_work_requires_the_identical_submitted_leaf(self):
        leaf = dict(ops='""', trees="0", uploaded="0", small_cpu="false")
        block = dict(transactions=["a", "b"], proof_sha256="p")
        submitted = [dict(tx=["b", "a"], leaf="p")]
        self.assertEqual(operation([leaf], block, submitted), "verified_leaf")
        for bad in ([], [dict(tx=["a"], leaf="p")], [dict(tx=["b", "a"], leaf="q")]):
            with self.assertRaises(ValueError):
                operation([leaf], block, bad)
        for bad in (dict(leaf, uploaded="1"), dict(leaf, small_cpu="true"), dict(leaf, trees="1")):
            with self.assertRaises(ValueError):
                operation([bad], block, submitted)

    def test_full_chain_including_deferrals(self):
        setup = dict(genesis="g", economic=True, genesis_time=100)
        blocks = [dict(height=2, slot=2, block="b", producer=1, signatures=48,
                       sha256="p", size=194000, saved=77008)]
        heights = [dict(height=1, slot=1, parent="g", block="a", count=0),
                   dict(height=2, slot=2, parent="a", block="b", count=48)]
        accepted = ["engine_newPayload: accepted blockHash="+k for k in "ab"]
        logs = [accepted+[
            "engine_forkchoiceUpdated: built payload blockNumber=1 blockHash=a txCount=0",
            "engine_forkchoiceUpdated: built payload blockNumber=2 blockHash=b txCount=48",
            "P2 economic selection timestamp=104 pool=16 origins=0 claims=0 covered=0 aged=false",
            "P2 economic selection timestamp=108 pool=48 origins=3 claims=48 covered=48 units=3 "
            "estimated_saved=78008 aged=false remaining_us=2300000 budget_us=2080000",
            "P2 verified economics proof_sha256=p claims=48 proof_bytes=194000 saved_bytes=77008"],
            accepted]
        self.assertEqual(len(schedule(setup, heights, blocks, logs)), 2)
        for i in range(len(logs[0])):
            reduced = logs[0][:i]+logs[0][i+1:]
            with self.assertRaises(ValueError):
                schedule(setup, heights, blocks, [reduced, accepted])
        for bad in (heights[1:], [heights[0], dict(heights[1], parent="x")]):
            with self.assertRaises(ValueError):
                schedule(setup, bad, blocks, logs)
