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
        for message, cause in (("fallback=true", "fallback"),
                               ("P1 optional proof unavailable err=unavailable", "fallback"),
                               ("P1 optional proof unavailable err=context deadline exceeded", "deadline")):
            with self.assertRaisesRegex(ValueError, cause):
                check_publication(self.block, [self.logs, []], [[message], []])

    def test_peer_gossip_and_import_must_match_same_slot_and_root(self):
        from publication import peer_publication
        root = "0x"+"a"*64
        arrival = f"Dec 31 23:59:59.045 INFO New block received slot: 1, root: {root}"
        envelope = ("Jan 01 00:00:00.200 INFO Execution payload envelope imported "
                    f"block_root: {root}, slot: 1, source: gossip, envelope_source: gossip")

        def measure(lines):
            return peer_publication(self.block, [self.logs, lines], 31535995)[1]

        result = measure([arrival, envelope])
        self.assertEqual((result["peer_block_ms"], result["peer_envelope_import_ms"]), (45, 1200))
        for bad in ([arrival], [envelope], [arrival.replace(root, "0x"+"b"*64), envelope],
                    [arrival, envelope.replace("gossip", "http_api")],
                    [arrival, envelope.replace("00:00:00.200", "00:00:03.000")]):
            with self.assertRaises(ValueError):
                measure(bad)
