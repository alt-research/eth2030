"""Tamper controls for a complete-source design, not protocol feature tests."""

import json
from pathlib import Path
import shutil
import tempfile
import unittest

from audit_eip8288_design import audit


class DesignCoverageTest(unittest.TestCase):
    def setUp(self):
        self.repo = Path(__file__).resolve().parents[1]
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.folder = Path(self.temp.name) / "design"
        shutil.copytree(self.repo / "docs/designs/eip8288-7188434f", self.folder)

    def edit_json(self, name, mutate):
        path = self.folder / name
        value = json.loads(path.read_text())
        mutate(value)
        path.write_text(json.dumps(value))

    def test_complete_source_and_explicitly_unqualified_runtime(self):
        result = audit(self.folder, self.repo)
        self.assertEqual(result["source_lines"], 597)
        self.assertFalse(result["runtime_conformance_claimed"])

    def test_source_tampering_rejected(self):
        path = self.folder / "eip-8288.snapshot.md"
        path.write_text(path.read_text().replace("`5`", "`4`", 1))
        with self.assertRaisesRegex(ValueError, "checksum"):
            audit(self.folder, self.repo)

    def test_companion_source_tampering_rejected(self):
        path = self.folder / "eip-7805.related.snapshot.md"
        path.write_text(path.read_text() + "\nchanged exclusion rule\n")
        with self.assertRaisesRegex(ValueError, "companion source"):
            audit(self.folder, self.repo)

    def test_missing_clause_span_rejected(self):
        self.edit_json("source-coverage.json", lambda spans: spans.pop(4))
        with self.assertRaisesRegex(ValueError, "gap"):
            audit(self.folder, self.repo)

    def test_removed_requirement_rejected(self):
        self.edit_json("requirements.json", lambda rows: rows.pop(0))
        with self.assertRaisesRegex(ValueError, "missing requirements|Incomplete"):
            audit(self.folder, self.repo)

    def test_tbd_cannot_be_silently_filled(self):
        self.edit_json("constants.json", lambda rows: rows[7].update(value="`0x1234`"))
        with self.assertRaisesRegex(ValueError, "Constants"):
            audit(self.folder, self.repo)

    def test_design_cannot_qualify_unrun_features(self):
        self.edit_json("requirements.json", lambda rows: rows[0].update(implementation_status="qualified"))
        with self.assertRaisesRegex(ValueError, "runtime qualification"):
            audit(self.folder, self.repo)

    def test_test_case_row_cannot_be_replaced_by_a_passing_mention(self):
        path = self.folder / "DESIGN.zh-CN.md"
        path.write_text("\n".join(line for line in path.read_text().splitlines() if not line.startswith("| TC02 ")))
        with self.assertRaisesRegex(ValueError, "scenario rows"):
            audit(self.folder, self.repo)

    def test_invented_implementation_path_rejected(self):
        path = self.folder / "DESIGN.zh-CN.md"
        path.write_text(path.read_text() + "\n`pkg/nonexistent_8288_implementation`\n")
        with self.assertRaisesRegex(ValueError, "does not exist"):
            audit(self.folder, self.repo)


if __name__ == "__main__":
    unittest.main()
