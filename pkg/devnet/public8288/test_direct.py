import unittest
from direct import validate, choose_window, prefix


class FullBlockTest(unittest.TestCase):
    def test_exact_boundary_and_failure(self):
        blocks = [dict(number=n, slot=n+2, count=1024, wait=12) for n in range(1, 5)]
        validate(blocks, 1)
        for change in (dict(number=5), dict(slot=8), dict(wait=12.001), dict(wait=float("nan")), dict(count=1023)):
            with self.assertRaises(ValueError):
                validate(blocks[:3]+[dict(blocks[3], **change)], 1)
        with self.assertRaises(ValueError):
            validate(blocks, 0)

    def test_prefer_alternation_and_reject_missing_producer(self):
        owners = dict(a=1, b=2)
        self.assertEqual(choose_window(dict(enumerate("aaababa", 4)), owners), (6, [1, 2, 1, 2]))
        self.assertEqual(choose_window(dict(enumerate("abbba", 4)), owners), (4, [1, 2, 2, 2]))
        for sequence in ("aaaaaa", "abxb", "aba"):
            with self.assertRaises(ValueError):
                choose_window(dict(enumerate(sequence, 4)), owners)

    def test_extended_window_and_finality(self):
        duties = dict(enumerate("abababababab", 4))
        self.assertEqual(choose_window(duties, dict(a=1, b=2), 8), (4, [1, 2]*4))
        blocks = [dict(number=i, slot=i, count=1024, wait=11) for i in range(8, 16)]
        validate(blocks, 2, 8)
        for bad, epoch in ((blocks[:4], 2), (blocks, 1), (blocks+[blocks[-1]], 3)):
            with self.assertRaises(ValueError):
                validate(bad, epoch, 8)

    def test_origin_stream_boundaries(self):
        self.assertEqual(prefix([b"x"]*64), b"PB01"+b"\0\0\0\1x"*64)
        for group in ([b"x"]*63, [b""]*64, [bytes((2 << 20)+1)]*64, [bytes(1 << 18)]*64):
            with self.assertRaises(ValueError):
                prefix(group)
