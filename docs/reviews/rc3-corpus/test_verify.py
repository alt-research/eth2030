import base64
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import verify

sys.path.insert(0, str(Path(__file__).resolve().parents[3] / "pkg/devnet/public8288"))
from batches import iter_groups


class CorpusTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.source = Path(self.tmp.name) / "groups.jsonl"
        self.rows = []
        for lane in range(2):
            indices = range(16 * lane + 1, 16 * lane + 17)
            public = b"".join(i.to_bytes(36, "big") for i in indices)
            self.rows.append(dict(kind="leaf", lane=lane, first=16*lane, bytes=1,
                                  tx=[f"0x{i:064x}" for i in indices],
                                  keys=base64.b64encode(public).decode(),
                                  wrapper=base64.b64encode(bytes([1, lane])).decode()))

    def run_check(self, *, tail=b"", version=None, valid=True):
        self.source.write_bytes(b"".join(json.dumps(row).encode() + b"\n" for row in self.rows) + tail)

        def verdict(proof, claims):
            lane = proof[0]
            expected = b"".join(i.to_bytes(36, "big") + bytes([i])*32 + bytes(4)
                                for i in range(16*lane+1, 16*lane+17))
            return valid and claims == expected

        hashes = b"".join(bytes([i])*32 for i in range(1, 33))
        with patch("verify.subprocess.run"), patch("verify.subprocess.check_output", return_value=hashes):
            return verify.check(self.source.parent, self.source, version or verify.sha(self.source),
                                2, iter_groups, verdict)

    def test_claims_use_global_user_index(self):
        result = self.run_check()
        self.assertEqual((result["users"], result["proofs"], result["lanes"]), (32, 2, {0: 1, 1: 1}))

    def test_reject_unknown_bytes(self):
        with self.assertRaisesRegex(ValueError, "SHA-256"):
            self.run_check(version="0"*64)
        with self.assertRaisesRegex(ValueError, "trailing"):
            self.run_check(tail=b"\n")

    def test_reject_duplicate_users(self):
        self.rows[1]["keys"] = self.rows[0]["keys"]
        with self.assertRaisesRegex(ValueError, "duplicate"):
            self.run_check()

    def test_reject_failed_proof(self):
        with self.assertRaisesRegex(ValueError, "native verification"):
            self.run_check(valid=False)

    def test_require_two_lanes(self):
        self.rows[1]["lane"] = 0
        with self.assertRaisesRegex(ValueError, "coverage"):
            self.run_check()


if __name__ == "__main__":
    unittest.main()
