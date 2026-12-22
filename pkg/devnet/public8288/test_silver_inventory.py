import struct
import unittest

from silver_inventory import check


class SilverInventoryTests(unittest.TestCase):
    def setUp(self):
        self.state = bytearray(2752621)
        self.public = bytearray()
        self.vrf = bytearray()
        struct.pack_into("<II", self.state, 524468, 2716877, 2746253)
        for i in range(192):
            key = (i+1).to_bytes(48, "little")
            root = (i+1).to_bytes(32, "big")
            pos = 2716877 + 153*i
            self.state[pos:pos+80] = key + root
            self.public.extend(key + root)
            self.vrf.extend(bytes(8) + root + bytes(2568))

    def test_match_and_wrong_network(self):
        check(self.state, bytes(self.public), self.vrf)
        self.state[2716877] ^= 1
        with self.assertRaisesRegex(ValueError, "validator 0"):
            check(self.state, bytes(self.public), self.vrf)

    def test_vrf_cache_is_bound_to_every_index(self):
        self.vrf[191*2608+8] ^= 1
        with self.assertRaisesRegex(ValueError, "validator 191"):
            check(self.state, bytes(self.public), self.vrf)

    def test_repeated_identity_even_when_all_files_match(self):
        self.public[80:160] = self.public[:80]
        self.state[2717030:2717110] = self.public[:80]
        self.vrf[2608:5216] = self.vrf[:2608]
        with self.assertRaisesRegex(ValueError, "validator 1"):
            check(self.state, bytes(self.public), self.vrf)

    def test_malformed_registry_and_incomplete_inputs(self):
        args = [self.state, self.public, self.vrf]
        for i in range(3):
            with self.assertRaises(ValueError):
                check(*[data[:20] if j == i else data for j, data in enumerate(args)])
        self.state[524472] ^= 1
        with self.assertRaises(ValueError):
            check(*args)
