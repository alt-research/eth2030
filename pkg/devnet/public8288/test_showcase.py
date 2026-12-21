import json
import re
import unittest

import showcase as app


class PublicReplay(unittest.TestCase):
    def setUp(self):
        self.page = (app.REVIEWS / "public8288-mode1.html").read_text()
        self.blob = re.search('<script type="application/json" id="data">(.*)</script>', self.page)[1]
        self.view = json.loads(self.blob)
        self.case = next(
            c for c in app.checked(app.SUMMARY.read_bytes(), app.PIN)["cases"] if c["capture"] == "p6staged"
        )

    def test_public_artifact(self):
        self.assertEqual(
            self.page, (app.HERE / "showcase.template.html").read_text().replace("@@DATA@@", self.blob)
        )
        self.assertEqual(set(self.view), {"rows", "report", "finality", "el", "cl", "gpu", "wait"})
        self.assertEqual(self.view["report"], self.case["report_sha256"])
        rows = self.view["rows"]
        self.assertEqual([sum(row[1] == n for row in rows) for n in (48, 64)], [408, 206])
        self.assertEqual(sum(row[2] for row in rows), 112226496)
        self.assertEqual(sorted(row[3] for row in rows)[583], 1411997)
        self.assertNotRegex(
            self.page, r"https?://|/Users/|/project/|10\.1\.1\.|cert\.pem|key\.pem|<script src="
        )
        self.assertIn("The control failed", self.page)

    def test_allowlist_and_bad_block(self):
        blocks = [
            {
                "slot": s,
                "signatures": n,
                "size": z,
                "aggregate_us": a,
                "builder_us": b,
                "peer_envelope_import_ms": t,
                "block": h,
                "sha256": p,
                "groups": n // 16,
                "saved": n * 5646 - z,
                "private": "DO NOT EXPORT",
            }
            for s, n, z, a, b, t, h, p in self.view["rows"]
        ]
        slots = {x["slot"] for x in blocks}
        data = {
            "users": 32768,
            "epochs": list(range(2, 206)),
            "finalized": self.view["finality"],
            "blocks": blocks,
            "empty": [{"slot": i} for i in range(1, 1638) if i not in slots],
            "raw_bytes": 185008128,
            "proof_bytes": 112226496,
        }
        self.assertEqual(app.project(data, self.case), self.view["rows"])
        for key, value in [
            ("slot", 0),
            ("sha256", "</script>"),
            ("size", 0),
            ("signatures", 32),
            ("aggregate_us", True),
        ]:
            before = blocks[0][key]
            blocks[0][key] = value
            with self.assertRaises(ValueError):
                app.project(data, self.case)
            blocks[0][key] = before

    def test_unbound_source(self):
        with self.assertRaises(ValueError):
            app.render(b'{"blocks":[]}')
