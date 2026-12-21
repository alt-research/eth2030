import unittest
from direct import validate


class FullBlockTest(unittest.TestCase):
    def test_exact_boundary_and_failure(self):
        blocks = [dict(number=n, slot=n+2, count=1024, wait=12) for n in range(1, 5)]
        validate(blocks, 1)
        for change in (dict(number=5), dict(slot=8), dict(wait=12.001), dict(count=1023)):
            with self.assertRaises(ValueError):
                validate(blocks[:3]+[dict(blocks[3], **change)], 1)
        with self.assertRaises(ValueError):
            validate(blocks, 0)
