import unittest
from pathlib import Path

from cuda_service import HASHES, REVISION, bundle_files, validate_capture


class DeploymentTests(unittest.TestCase):
    def setUp(self):
        self.meta = dict(backend="cuda", service=REVISION,
                         sessions=["liv3", "pip3"], sha256=HASHES.copy())

    def test_both_orders(self):
        validate_capture(self.meta)
        self.meta["sessions"].reverse()
        validate_capture(self.meta)
        self.assertEqual(set(bundle_files("dir", 2)), {Path("dir") / k for k in HASHES})

    def test_no_implicit_downgrade(self):
        for change in [dict(backend="cpu"), dict(backend="metal"), dict(service="0"*40),
                       dict(sessions=["liv3"]*2), dict(sha256={})]:
            with self.assertRaises(ValueError):
                validate_capture({**self.meta, **change})
        for key in HASHES:
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, sha256={**HASHES, key: "0"*64}))
        for path, n in [("", 2), ("dir", 0), ("dir", 1)]:
            with self.assertRaises(ValueError):
                bundle_files(path, n)

    def test_explicit_control_only(self):
        for mode in ("pip3", "liv3"):
            validate_capture(dict(self.meta, sessions=[mode]*2, session_control=mode))
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, sessions=[mode]*2))
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, session_control=mode))
        with self.assertRaises(ValueError):
            validate_capture(dict(self.meta, sessions=["rsm3"]*2, session_control="rsm3"))

    def test_old_capture(self):
        old = Path(__file__).with_name("silver-service.txt").read_text().strip()
        validate_capture(dict(service=old))
        with self.assertRaises(ValueError):
            validate_capture(dict(service=REVISION))
