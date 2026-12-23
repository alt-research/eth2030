import socket
import struct
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor

from t4_overlap import REGISTRY, check, events, submit


class LookaheadTests(unittest.TestCase):
    def test_private_only(self):
        check(REGISTRY, True, "compact", 3500, True)
        for args in (("unknown", True, None, 0, True), (REGISTRY, False, "full", 0, False),
                     (REGISTRY, True, None, 1, False), (REGISTRY, True, "full", 10001, False)):
            with self.assertRaises(ValueError):
                check(*args)

    def test_ack_and_failure(self):
        with tempfile.TemporaryDirectory() as tmp, socket.socket(socket.AF_UNIX) as server, ThreadPoolExecutor(1) as pool:
            path = tmp+"/early"
            self.assertIsNone(submit(path, 0, 2, b"x"))
            server.bind(path)
            server.listen()
            server.settimeout(2)
            for ack in (b"", b"\0", b"\1"):
                result = pool.submit(submit, path, 4, 2, b"abc")
                with server.accept()[0] as s:
                    self.assertEqual(s.recv(19, socket.MSG_WAITALL), struct.pack(">QII", 4, 2, 3)+b"abc")
                    s.sendall(ack)
                self.assertEqual(result.result() is not None, ack == b"\1")

    def test_missing_or_stale_generation(self):
        logs = ["fusion|42|single|834"]*3+["fusion|43|pair|834\nearly|43|12"]
        samples = [dict(accepted=12,before_barrier=11)]
        self.assertEqual(events(logs, samples, "compact", 3500, True)["hits"], [12])
        for accepted, wait in ((13,3500), (12,0), (10,3500)):
            with self.assertRaises(ValueError):
                events(logs, [dict(accepted=accepted,before_barrier=11)], "compact", wait, True)
