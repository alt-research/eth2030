import unittest

from finalized_report import reconcile


class FinalizedReportTests(unittest.TestCase):
    def setUp(self):
        self.rows = [dict(batch=i, tx=[f"{i}-{n}" for n in range(16)]) for i in range(2)]
        self.setup = dict(mode=1, users=32, genesis="genesis", genesis_time=1, wave=2)
        self.blocks = [dict(slot=n, number=n, block=str(n), proof_sha256=f"p{n}", size=50,
                            transactions=[t for r in self.rows for t in r["tx"][n-1::2]]) for n in (1, 2)]
        self.checkpoints = [dict(epoch=2, finalized="checkpoint")]
        self.logs = [[f"engine_newPayload: accepted blockHash={n}" for n in (1, 2)] for _ in range(2)]
        for row in self.rows:
            self.logs[0].append('p0dep wrapper admitted transactions="['+' '.join(row["tx"])+']"')
        for n in (1, 2):
            self.logs[n-1].extend([
                f"P0 builder timing proof_sha256=p{n} number={n} total_us=4 aggregate_us=3",
                f"P0 aggregation timing proof_sha256=p{n} success=true ops=AGG3 trees=1 uploaded=0 small_cpu=false"])

    def read(self):
        return reconcile(self.setup, self.rows, self.blocks, self.checkpoints, self.logs)

    def test_must_match_every_block(self):
        result = self.read()
        self.assertEqual((result["combined_blocks"], result["split_groups"]), (2, 2))
        self.assertEqual((result["raw_bytes"], result["proof_bytes"]), (32*5646, 100))
        for i, lines in enumerate(self.logs):
            for j in range(len(lines)):
                with self.subTest(node=i, line=j):
                    element = lines.pop(j)
                    with self.assertRaises(ValueError):
                        self.read()
                    lines.insert(j, element)

    def test_wrong_statement_or_provider(self):
        self.logs[0][-1] = self.logs[0][-1].replace("AGG3", "SEL3")
        with self.assertRaisesRegex(ValueError, "proof-only"):
            self.read()
        self.blocks[0]["transactions"][0] = self.blocks[1]["transactions"][0]
        with self.assertRaisesRegex(ValueError, "user set"):
            self.read()
        self.checkpoints.append(dict(epoch=4, finalized="gap"))
        with self.assertRaisesRegex(ValueError, "finality"):
            self.read()
