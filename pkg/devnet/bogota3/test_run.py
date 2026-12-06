import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('bogota3_run', HERE/'run.py')
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)
ROOT = HERE.parents[2]


class OfficialIdentityTests(unittest.TestCase):
    def test_all_unchanged_official_keyed_vectors(self):
        vectors = json.loads((ROOT/'specs/hegota/experiments/bogota-devnet3/keyed-transaction-hash-vectors.json').read_text())
        self.assertEqual(len(vectors), 7)
        for vector in vectors:
            with self.subTest(vector['name']):
                self.assertEqual(runner.identity(vector['rawTransaction']), vector['txHash'])

    def test_signature_list_is_not_reinterpreted_as_keyed_proof(self):
        vectors = json.loads((ROOT/'specs/hegota/experiments/proof-claims-75fa26cc/transaction-hash-vectors.json').read_text())
        for vector in vectors:
            with self.subTest(vector['name']), self.assertRaises(ValueError):
                runner.identity(vector['rawTransaction'])

    def test_existing_campaign_is_not_overwritten(self):
        with tempfile.TemporaryDirectory() as path:
            root = Path(path)
            marker = root/'original'
            marker.write_bytes(b'preserve owned data')
            with self.assertRaises(FileExistsError):
                runner.run(root, root/'unused-node', root/'unused-bootstrap', 53000)
            self.assertEqual(marker.read_bytes(), b'preserve owned data')
            self.assertEqual(sorted(p.name for p in root.iterdir()), ['original'])


if __name__ == '__main__':
    unittest.main()
