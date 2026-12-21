import unittest

from bundle_report import gpu_jobs


class ProofBinding(unittest.TestCase):
    def test_required_calls_and_replay(self):
        blocks = [dict(digest=str(i)) for i in range(4)]
        def line(i, uploaded=0):
            return (f"P0 aggregation timing success=true ops=AGG3 small_cpu=false remote_hit=false "
                    f"local_hit=false trees=5 uploaded={uploaded} proof_sha256={i}")
        for mode in (0, 1):
            lines = [line("probe")]*3
            for i in range(4):
                lines.extend([line("leaf", 0 if mode else 256)]*4+[line(i)])
            self.assertEqual(gpu_jobs(lines, blocks, mode), [5]*23)
            with self.assertRaises(ValueError):
                gpu_jobs(lines, blocks, 1-mode)
            for bad in (lines[:-1], lines+[line(3)], lines[:-1]+[line("wrong")],
                        [lines[0].replace("trees=5", "trees=0")]+lines[1:],
                        [lines[0].replace("local_hit=false", "local_hit=true")]+lines[1:]):
                with self.assertRaises(ValueError):
                    gpu_jobs(bad, blocks, mode)
