import struct
import unittest

from t4_peers import replay
from t4_timeline import peer_links, blob


class PeerTests(unittest.TestCase):
    def test_reciprocal_devices_and_lanes(self):
        links = dict(peer_links())
        self.assertEqual(len(links), 8)
        names = list(links)
        for i, name in enumerate(names):
            peer = links[name]
            self.assertEqual(links[peer], name)
            self.assertEqual(names.index(peer)//2, (i//2)^1)
            self.assertEqual(names.index(peer)%2, 1-i%2)

    @staticmethod
    def wire(body):
        return (struct.pack(">4sII", b"AGG3", 1, len(body))+body)*3

    def test_root_requires_all_children_and_claim_order(self):
        children = [bytes([i])*72*256 for i in range(16)]
        statement = blob(b"".join(children))
        prefix = statement+blob(b"")
        proofs = [blob(child)+blob(b"proof") for child in children]
        body = prefix+b"".join(proofs)
        wire = self.wire(body)
        self.assertEqual(replay(wire, "root"), (statement, body))
        for invalid in (wire[:11], wire[:-1], wire+b"x", self.wire(body[:-1]),
                        self.wire(prefix+b"".join(reversed(proofs))),
                        self.wire(body+b"x"), self.wire(prefix+b"".join(proofs[:-1]))):
            with self.assertRaises(ValueError):
                replay(invalid, "root")

    def test_single_requires_signed_record_width(self):
        claims = blob(bytes(72*256))
        body = claims+blob(bytes(5718*256))
        self.assertEqual(replay(self.wire(body), "single"), (claims, body))
        with self.assertRaises(ValueError):
            replay(self.wire(claims+blob(bytes(5718*255))), "single")

    def test_reject_zero_activity_partial_or_mixed_reports(self):
        from t4_timeline import peer_counts
        idle = "CUDA peer PCS opened=0 recovered=0 input_bytes=0"
        active = "CUDA peer PCS opened=1 recovered=0 input_bytes=2097152"
        gkr = "CUDA peer GKR sums consumed=2 dual=0 waited=1 recovered=0 blocks=12"
        self.assertEqual(peer_counts("PCS", [active, idle], 2)["opened"], 1)
        self.assertEqual(peer_counts("GKR", [gkr, gkr], 2)["blocks"], 24)
        for rows in ([idle], [idle, idle], [active, gkr], [active+" bad", active]):
            with self.assertRaises(ValueError):
                peer_counts("PCS", rows, 2)
        with self.assertRaises(ValueError):
            peer_counts("PCS", [active], 1, True)
