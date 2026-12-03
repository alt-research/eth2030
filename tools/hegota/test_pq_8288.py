import copy
import json
from pathlib import Path
import shutil
import tempfile
import unittest

import check_pq_8288 as check


class SourceAndOracleControls(unittest.TestCase):
    def test_source_lock_and_tamper(self):
        check.sources()
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            shutil.copytree(check.ROOT/check.SPEC, root/check.SPEC)
            (root/'pkg/research/pq8288').mkdir(parents=True)
            for name in ('go.mod', 'go.sum'):
                shutil.copyfile(check.ROOT/'pkg/research/pq8288'/name, root/'pkg/research/pq8288'/name)
            path = root/check.SPEC/'eip-8288-87000095.md'
            path.write_text(path.read_text()+'\nchanged\n')
            with self.assertRaisesRegex(ValueError, 'digest'):
                check.sources(root)

    def test_canonical_rlp_bounds(self):
        from codec_goldens import rlp
        for value in ([], ['0x', '0x01', []], ['0x'+'ff'*100, ['0x02']]):
            self.assertEqual(check.decode(rlp(value)), value)
        for raw in (b'', b'\x81\x01', b'\xb8\x01\x01', b'\xb9\x00\x38', b'\xc1\x82\x01\x02', b'\xc0\x00'):
            with self.assertRaises(ValueError):
                check.decode(raw)

    def test_required_log_cannot_omit_skip_or_fail(self):
        # Synthetic records test the validator, never qualify native crypto.
        rows = [{'Action': 'pass', 'Package': name.split('::')[0], 'Test': name.split('::')[1]} for name in sorted(check.REQUIRED)]
        rows += [{'Action': 'pass', 'Package': p} for p in check.REQUIRED_BY_PACKAGE]
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'tests.jsonl'
            path.write_text('\n'.join(map(json.dumps, rows)))
            self.assertEqual(check.tests(path), len(check.REQUIRED))
            variants = [rows[:-1], rows+[{'Action': 'skip', 'Test': 'required'}],
                        rows+[{'Action': 'fail', 'Package': 'native'}], []]
            for bad in variants:
                path.write_text('\n'.join(map(json.dumps, bad)))
                with self.assertRaises(ValueError):
                    check.tests(path)

    def test_duplicate_json_keys_rejected(self):
        with self.assertRaises(ValueError):
            json.loads('{"Scope":"devnet", "Scope":"components"}', object_pairs_hook=check.unique)

    def test_upstream_hashes_with_independent_python(self):
        data = json.loads((check.ROOT/check.SPEC/'transaction-hash-vectors.json').read_text())
        self.assertEqual(len(data), 5)
        for case in data:
            raw = check.unhex(case['rawTransaction'])
            payload = check.decode(raw[1:])
            self.assertEqual('0x'+check.signing(payload).hex(), case['sigHash'])
            self.assertEqual('0x'+check.identity(payload).hex(), case['txHash'])


if __name__ == '__main__':
    unittest.main()
