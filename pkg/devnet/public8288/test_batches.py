import base64
import json
import tempfile
import unittest
from pathlib import Path

from batches import allocate, load_groups
from soak import submit


class BatchTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.path = Path(temp.name) / "groups"
        self.rows = [dict(kind="leaf", first=i,
                          keys=base64.b64encode(b"".join(j.to_bytes(36, "big")
                                                       for j in range(i+1, i+17))).decode(),
                          tx=[f"0x{j:064x}" for j in range(i+1, i+17)], wrapper="AQ==")
                     for i in (0, 16)]

    def load(self):
        self.path.write_text("".join(json.dumps(row)+"\n" for row in self.rows))
        return load_groups(self.path, 2)

    def test_alloc_and_exact_admission(self):
        keys, groups = self.load()
        genesis = dict(alloc={})
        allocate(genesis, keys)
        self.assertEqual(len(set(x["code"] for x in genesis["alloc"].values())), 32)
        self.assertLess(int(genesis["gasLimit"], 16), 32*(30000+12000+64*90))
        with self.assertRaises(ValueError):
            allocate(genesis, keys)
        ids, raw = groups[0]
        self.assertEqual(submit(lambda *args: ids, raw, ids, 0), 0)
        for wrong in (ids[::-1], ids[:-1], ids*2):
            with self.assertRaises(ValueError):
                submit(lambda *args: wrong, raw, ids, 0)

    def test_reject_ambiguous_group(self):
        old = self.rows[1]
        for field, value in (("kind", "direct"), ("first", 0), ("tx", self.rows[0]["tx"]),
                             ("keys", self.rows[0]["keys"]), ("wrapper", "")):
            self.rows[1] = dict(old, **{field: value})
            with self.assertRaises(ValueError):
                self.load()
