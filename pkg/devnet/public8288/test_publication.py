import unittest

from publication import check_publication


class PublicationTests(unittest.TestCase):
    def setUp(self):
        self.block = [dict(slot=1, producer=1)]
        root = "0x"+"a"*64
        self.logs = [f"Valid block from HTTP API block_delay: 30.5ms, root: {root}, proposer_index: 2, slot: 1",
                     f"Execution payload envelope imported block_root: {root}, slot: 1"]

    def test_timing_and_identity(self):
        self.assertEqual(check_publication(self.block, [self.logs, []], [[], []]), {1: 30.5})
        for bad in ("500ms", "1.01s", "unknown"):
            with self.assertRaises(ValueError):
                check_publication(self.block, [[self.logs[0].replace("30.5ms", bad), self.logs[1]], []], [[], []])
        for logs in ([self.logs[0]], [], self.logs*2, self.logs+["Block broadcast was delayed"]):
            with self.assertRaises(ValueError):
                check_publication(self.block, [logs, []], [[], []])
        with self.assertRaises(ValueError):
            check_publication(self.block, [[], self.logs], [[], []])
        with self.assertRaises(ValueError):
            check_publication(self.block, [self.logs, []], [["fallback=true"], []])
