"""Use synthetic, closed SQLite archives only."""

import hashlib
import sqlite3
import tempfile
import unittest
from pathlib import Path

from qualification import genesis_validators, validator_history


class ValidatorArchive(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        self.keys = [bytes([i]) * 48 for i in range(1, 33)]
        self.genesis = self.root / "network/genesis.ssz"
        self.genesis.parent.mkdir()
        # Minimal fixed section before the two registry offsets. A tiny
        # synthetic suffix is sufficient to exercise the registry reader.
        records = b"".join(key + bytes(73) for key in reversed(self.keys))
        self.genesis.write_bytes(
            bytes(4360)
            + (4400).to_bytes(4, "little")
            + (4400 + len(records)).to_bytes(4, "little")
            + bytes(32)
            + records
            + bytes(256)
        )
        self.paths = []
        for i, group in enumerate((self.keys[:23], self.keys[23:]), 1):
            path = self.root / f"vc{i}/validators/slashing_protection.sqlite"
            path.parent.mkdir(parents=True)
            self.paths.append(path)
            table = sqlite3.connect(path)
            table.executescript("""CREATE TABLE validators (id INTEGER PRIMARY KEY, public_key TEXT);
                CREATE TABLE signed_blocks (validator_id INTEGER);
                CREATE TABLE signed_attestations (validator_id INTEGER);
                INSERT INTO signed_blocks VALUES (1);""")
            for j, k in enumerate(group, 1):
                table.execute("INSERT INTO validators VALUES (?,?)", (j, "0x" + k.hex()))
                table.execute("INSERT INTO signed_attestations VALUES (?)", (j,))
            table.commit()
            table.close()

    def test_closed_archives(self):
        before = [path.read_bytes() for path in self.paths]
        report = validator_history(self.root)
        self.assertEqual(
            report["validator_fingerprints"], sorted(hashlib.sha256(k).hexdigest() for k in self.keys)
        )
        self.assertEqual(before, [path.read_bytes() for path in self.paths])
        Path(str(self.paths[0]) + "-wal").touch()
        with self.assertRaises(ValueError):
            validator_history(self.root)

    def test_unrelated_key(self):
        db = sqlite3.connect(self.paths[1])
        db.execute("UPDATE validators SET public_key=? WHERE id=1", ("0x" + "fa" * 48,))
        db.commit()
        db.close()
        with self.assertRaises(ValueError):
            validator_history(self.root)

    def test_partial_archive(self):
        db = sqlite3.connect(self.paths[0])
        db.execute("DELETE FROM signed_attestations WHERE validator_id=4")
        db.commit()
        db.close()
        with self.assertRaises(ValueError):
            validator_history(self.root)

    def test_wrong_registry(self):
        data = self.genesis.read_bytes()
        for bad in (data[:40], data[:4400], data.replace(self.keys[0], self.keys[1])):
            with self.assertRaises(ValueError):
                genesis_validators(bad)
