import tempfile
import unittest
import zipfile
from pathlib import Path

import interop as api


class Exchange(unittest.TestCase):
    def test_export(self):
        with tempfile.TemporaryDirectory() as tmp:
            a, b = (Path(tmp) / x for x in ("a.zip", "b.zip"))
            identifier = api.export(a)
            api.export(b)
            self.assertEqual(a.read_bytes(), b.read_bytes())
            self.assertEqual(api.check_archive(a), api.MANIFEST)
            with zipfile.ZipFile(b, "a") as archive:
                archive.writestr("unlisted", b"")
            with self.assertRaises(ValueError):
                api.check_archive(b)
            with self.assertRaises(FileExistsError):
                api.export(a)
            with zipfile.ZipFile(a) as archive:
                self.assertEqual(
                    set(archive.namelist()), set(api.FILES) | {"README.md", "manifest.json", "expected.json"}
                )
                self.assertEqual(identifier, api.digest(archive.read("manifest.json")))
                for name, sha in api.manifest()["files"].items():
                    self.assertEqual(api.digest(archive.read(name)), sha)

    def test_receipt(self):
        result = dict(api.expected(), client="reader", revision="a" * 40)
        self.assertEqual(api.compare(api.canonical(result)), 84)
        for bad in (
            [],
            {},
            dict(result, observed=[]),
            dict(result, manifest="x"),
            dict(result, revision="main"),
            dict(result, extra=1),
            dict(result, observed={}),
            dict(result, observed=dict(result["observed"], control=1)),
        ):
            with self.assertRaises(ValueError):
                api.compare(api.canonical(bad))
        with self.assertRaises(ValueError):
            api.compare('{"x":1,"x":2}')
