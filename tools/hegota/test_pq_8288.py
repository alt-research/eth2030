import copy
import json
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

import check_pq_8288 as check


class SourceAndOracleControls(unittest.TestCase):
    def test_source_inventory_and_gates_cannot_be_omitted(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            shutil.copytree(check.ROOT/check.SPEC, root/check.SPEC)
            (root/'pkg/research/pq8288').mkdir(parents=True)
            for name in ('go.mod', 'go.sum'):
                shutil.copyfile(check.ROOT/'pkg/research/pq8288'/name, root/'pkg/research/pq8288'/name)
            path = root/check.SPEC/'source-lock.json'
            original = check.read_json(path)
            changes = [lambda r: r.update(archived_file_sha256={}),
                       lambda r: r.update(blockers=['B01']*8),
                       lambda r: r['candidates'].append(r['candidates'][0]),
                       lambda r: r['candidates'][0].update(sha256='0'*64),
                       lambda r: r['candidates'].pop(),
                       lambda r: r['candidates'][-1].update(revision='0'*40),
                       lambda r: r['crypto'].update(ethlib_target='0'*40),
                       lambda r: r['crypto'].update(bindings='unversioned'),
                       lambda r: r.update(upstream_file_provenance={}),
                       lambda r: r['upstream_file_provenance']['CanonicalPaymaster.sol'].update(git_blob='0'*40)]
            for change in changes:
                with self.subTest(change=changes.index(change)):
                    lock = copy.deepcopy(original)
                    change(lock)
                    path.write_text(json.dumps(lock))
                    with self.assertRaises(ValueError):
                        check.sources(root)

    def test_self_consistent_archive_hash_cannot_hide_upstream_byte_drift(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            shutil.copytree(check.ROOT/check.SPEC, root/check.SPEC)
            (root/'pkg/research/pq8288').mkdir(parents=True)
            for name in ('go.mod', 'go.sum'):
                shutil.copyfile(check.ROOT/'pkg/research/pq8288'/name, root/'pkg/research/pq8288'/name)
            archive = root/check.SPEC/'CanonicalPaymaster.sol'
            archive.write_bytes(archive.read_bytes()+b'\n')
            path = root/check.SPEC/'source-lock.json'
            lock = check.read_json(path)
            lock['archived_file_sha256']['CanonicalPaymaster.sol'] = check.digest(archive)
            path.write_text(json.dumps(lock))
            with self.assertRaisesRegex(ValueError, 'upstream Git blob'):
                check.sources(root)

    def test_no_op_executable_cannot_qualify(self):
        # Real executable identity parsing, not a mocked exit code.
        true = shutil.which('true')
        self.assertIsNotNone(true)
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises((ValueError, subprocess.CalledProcessError)):
                check.qualify_binary(Path(true), Path(tmp))

    def test_evidence_schema_and_fresh_cases(self):
        # Synthetic encoding-only fixture: this never qualifies crypto.
        payload = [1337, 0, '0x'+'ab'*20,
                   [[4, 0, '0x'+'00'*18+'1003', [13300, 0], 0, '0x'+'11'*32+'00'*(32+7740)],
                    [1, 3, '0x', [50000, 0], 0, '0x']], [1000000000, 1], []]
        p = check.decode(check.encode(payload)[1:])
        stripped = copy.deepcopy(p)
        stripped[3][0][5] = ['0x'+'11'*32+'00'*32, 7740]
        row = dict(Raw='0x'+check.encode(p).hex(), Stripped='0x'+check.encode(stripped).hex(),
                   Key='0x'+'11'*32, SigningHash='0x'+check.signing(p).hex(),
                   Complete040ID='0x'+check.identity(p).hex())
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            for name in ('aggregate.proof', 'pruned.proof'):
                (directory/name).write_bytes(b'encoding-only-not-a-proof')
            r = dict(Schema=1, Scope='I0-I2-components-only', ActivationBlocked=True,
                     BackendRevision=check.BACKEND, Protocol=1, Bindings='0.19.2',
                     ProofRevision='8141-'+check.PINS[8141], AggregationRevision='8288-'+check.PINS[8288],
                     GOOS='fixture', GOARCH='fixture', DurationsNS={}, Cases=[row],
                     ProofSHA256=check.digest(directory/'aggregate.proof'), PrunedSHA256=check.digest(directory/'pruned.proof'))
            manifest = directory/'bundle.json'
            manifest.write_text(json.dumps(r))
            self.assertEqual(check.oracle(directory)['distinct_dependencies'], 1)
            changes = [lambda r: r.update(Schema=2), lambda r: r.update(Schema=True),
                       lambda r: r.update(Extra='ignored'), lambda r: r.update(GOOS=None),
                       lambda r: r.update(DurationsNS={'work': True}),
                       lambda r: r['Cases'].append(r['Cases'][0]),
                       lambda r: r['Cases'][0].update(extra='ignored')]
            for change in changes:
                with self.subTest(change=changes.index(change)):
                    q = copy.deepcopy(r)
                    change(q)
                    manifest.write_text(json.dumps(q))
                    with self.assertRaises(ValueError):
                        check.oracle(directory)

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
        rows = []
        for package, names in check.REQUIRED_BY_PACKAGE.items():
            rows.append(dict(Action='start', Package=package))
            for name in sorted(names):
                rows += [dict(Action=action, Package=package, Test=name)
                         for action in ('run', 'output', 'pause', 'cont', 'pass')]
            rows.append(dict(Action='pass', Package=package))
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'tests.jsonl'
            path.write_text('\n'.join(map(json.dumps, rows)))
            self.assertEqual(check.tests(path), len(check.REQUIRED))
            variants = {
                'missing-completion': rows[:-1], 'replayed-log': rows*2,
                'duplicate-package-pass': rows+[rows[-1]],
                'duplicate-test-pass': rows[:6]+[rows[5]]+rows[6:],
                'orphan-pass': [r for r in rows if r['Action'] != 'run'],
                'missing-start': rows[1:], 'empty': [],
                'unexpected-package': [dict(Action='start', Package='unrelated')]+rows,
                'unfinished-test': rows[:-1]+[dict(Action='run', Package=rows[-1]['Package'], Test='TestUnfinished'), rows[-1]],
                'skip': rows[:-1]+[dict(Action='skip', Package=rows[-1]['Package'], Test='required')],
                'fail': rows[:-1]+[dict(Action='fail', Package=rows[-1]['Package'])],
                'unknown-action': rows[:-1]+[dict(Action='ignored', Package=rows[-1]['Package'])],
                'continue-without-pause': rows[:2]+[dict(rows[2], Action='cont')]+rows[2:],
                'non-object': rows+[[]],
            }
            for label, bad in variants.items():
                with self.subTest(label=label):
                    path.write_text('\n'.join(map(json.dumps, bad)))
                    with self.assertRaises(ValueError):
                        check.tests(path)

    def test_worker_and_genesis_packages_require_executed_native_cases(self):
        # Controller-only synthetic events; actual SDK qualification must use
        # the genuine complete run, never these generated validation controls.
        additions = {
            'pqlab/cmd/pq8288-worker': 'TestXMSSNativeStatusRetainsCompletedRejectionAndLocalFailure',
            'pqlab/cmd/pq-genesis-keys': 'TestFreshSDKKeysEncryptedIdentityAndRealVRFArtifact',
            'pqlab/cmd/pq-devnet-genesis': 'TestFreshPublicBootstrapMatchesActualNodeGenesisAndExecutesPQRequests',
            'pqlab/cmd/bogota3-workload': 'TestBogota3ActualSDKAllSchemesAndStatefulComposition/six-field-envelope',
            'pqlab/integration': 'TestPrivatePQ8288GenesisRequestsEngineHTTPAggregationAndRestart',
        }
        rows = []
        for package, names in check.REQUIRED_BY_PACKAGE.items():
            rows.append(dict(Action='start', Package=package))
            for name in sorted(names):
                rows.extend(dict(Action=action, Package=package, Test=name) for action in ('run', 'pass'))
            rows.append(dict(Action='pass', Package=package))
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'tests.jsonl'
            path.write_text('\n'.join(map(json.dumps, rows)))
            self.assertEqual(check.tests(path), len(check.REQUIRED))
            for suffix, required in additions.items():
                package = check.MODULE + suffix
                self.assertIn(required, check.REQUIRED_BY_PACKAGE[package])
                for label, bad in [
                    ('missing-package', [r for r in rows if r['Package'] != package]),
                    ('unrelated-pass', [dict(r, Test='TestUnrelatedPassingCase')
                                        if r.get('Test') == required and r['Package'] == package else r for r in rows]),
                ]:
                    with self.subTest(package=package, case=label):
                        path.write_text('\n'.join(map(json.dumps, bad)))
                        with self.assertRaises(ValueError):
                            check.tests(path)

    def test_log_size_budget(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'tests.jsonl'
            path.write_bytes(b' ' * ((16 << 20)+1))
            with self.assertRaisesRegex(ValueError, 'size budget'):
                check.tests(path)

    def test_json_unicode_scalars_match_native_parser(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'report.json'
            for value in (r'"\ud834\udd1e"', '"𝄞"', r'"\ufffd"', r'"\\ud800"', r'"quoted\"\\ud800"'):
                for raw in (value, '{'+value+':1}'):
                    path.write_text(raw)
                    check.read_json(path)
            for value in (r'"\ud800"', r'"\udc00"', r'"\ud800\u0041"', r'"\ud800\\udc00"', r'"\ud800\ud800"', r'"\udc00\ud800"'):
                for raw in (value, '{'+value+':1}', '['+value+']'):
                    path.write_text(raw)
                    with self.assertRaisesRegex(ValueError, 'unpaired JSON surrogate'):
                        check.read_json(path)

    def test_duplicate_json_keys_rejected(self):
        with self.assertRaises(ValueError):
            json.loads('{"Scope":"devnet", "Scope":"components"}', object_pairs_hook=check.unique)

    def test_hex_data_cannot_have_whitespace_or_odd_digits(self):
        for value in ('0x01 02', '0x1', ' 0x01', '0X01'):
            with self.assertRaises(ValueError):
                check.unhex(value)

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
