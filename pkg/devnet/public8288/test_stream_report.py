import unittest

from stream_report import measure


class StreamTests(unittest.TestCase):
    def test_wait_includes_gossip_and_retries(self):
        rows = [dict(sent=0.25, admitted=2, tx=list(range(384)))]
        blocks = [dict(slot=s, peer_envelope_import_ms=250, transactions=list(range(i*128, (i+1)*128)))
                  for i, s in enumerate((2, 3, 5))]
        result = measure(0, rows, blocks)
        self.assertEqual((result["over_12s"], result["max_ms"], result["longest_consecutive_128"]),
                         (128, 20000, 2))
        self.assertEqual(result["slots"][1]["max_wait_ms"], 12000)
        for bad in (blocks[1:], blocks[::-1], blocks + [blocks[0]],
                    [dict(blocks[0], transactions=[0, 0]), *blocks[1:]]):
            with self.assertRaises(ValueError):
                measure(0, rows, bad)
        with self.assertRaises(ValueError):
            measure(1, rows, blocks)
