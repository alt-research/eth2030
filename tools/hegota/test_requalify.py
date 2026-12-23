import json
from pathlib import Path
import subprocess
import tempfile
import unittest

from requalify import RUNTIME_FIXTURES, archive_reports, execution, go_host, sha, verify_inputs


class FreshEvidenceTests(unittest.TestCase):
    def test_go_host_matches_recorded_toolchain(self):
        for system, arch in [('linux', 'amd64'), ('darwin', 'arm64')]:
            version = f'go version go1.26.8 {system}/{arch}'
            self.assertEqual(go_host(version), {'os': system, 'architecture': arch, 'go': version})
        with self.assertRaisesRegex(ValueError, 'invalid Go version platform'):
            go_host('go version go1.26.8')

    def test_history_is_immutable_across_failed_attempts(self):
        with tempfile.TemporaryDirectory() as directory:
            history = Path(directory)/'history'
            reports = {'evidence/old.json': b'{"original":true}\n'}
            archive_reports(history, reports, 'a'*40)
            archive_reports(history, reports, 'b'*40)
            with self.assertRaisesRegex(ValueError, 'historical receipt differs'):
                archive_reports(history, {'evidence/old.json': b'replacement'}, 'b'*40)
            self.assertEqual((history/'evidence/old.json').read_bytes(), reports['evidence/old.json'])
            (history/'evidence/old.json').write_bytes(b'tampered')
            with self.assertRaisesRegex(ValueError, 'historical report changed'):
                archive_reports(history, reports, 'a'*40)

    def test_complete_execution_retains_actual_skip_explanation(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)/'events.jsonl'
            events = [{'Action': 'start', 'Package': 'p'},
                      {'Action': 'output', 'Package': 'p', 'Test': 'TestOptional', 'Output': 'fixture absent\n'},
                      {'Action': 'skip', 'Package': 'p', 'Test': 'TestOptional'},
                      {'Action': 'pass', 'Package': 'p', 'Test': 'TestRequired'},
                      {'Action': 'pass', 'Package': 'p'}]
            path.write_text(''.join(json.dumps(event)+'\n' for event in events))
            passed, run, skipped = execution(path)
            self.assertEqual(passed, {'p::TestRequired'})
            self.assertEqual(run['named_test_or_subtest_events'], {'pass': 1, 'fail': 0, 'skip': 1})
            self.assertEqual(skipped, [{'package': 'p', 'test': 'TestOptional', 'reason': 'fixture absent\n'}])
            with self.assertRaisesRegex(ValueError, 'package coverage'):
                execution(path, ['p', 'omitted'])
            events.pop()
            path.write_text(''.join(json.dumps(event)+'\n' for event in events))
            with self.assertRaisesRegex(ValueError, 'incomplete'):
                execution(path)

    def test_failure_cannot_be_relabelled_as_a_fresh_receipt(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)/'events.jsonl'
            path.write_text('\n'.join(json.dumps(event) for event in [
                {'Action': 'start', 'Package': 'p'},
                {'Action': 'fail', 'Package': 'p', 'Test': 'TestRequired'},
                {'Action': 'fail', 'Package': 'p'}]))
            with self.assertRaisesRegex(ValueError, 'failed'):
                execution(path)

    def test_missing_and_modified_tested_inputs_are_rejected(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            subprocess.run(['git', 'init', '-q', str(root)], check=True)
            (root/'pkg').mkdir()
            source = root/'pkg/a.go'
            source.write_text('package a\n')
            subprocess.run(['git', 'add', 'pkg/a.go'], cwd=root, check=True)
            manifest = {'files': {'pkg/a.go': sha(source)}}
            for name in RUNTIME_FIXTURES:
                fixture = root/name
                fixture.parent.mkdir(parents=True, exist_ok=True)
                fixture.write_text('{}')
                manifest['files'][name] = sha(fixture)
            verify_inputs(root, manifest)
            with self.assertRaisesRegex(ValueError, 'omits tracked'):
                verify_inputs(root, {'files': {'unrelated': '0'*64}})
            source.write_text('package changed\n')
            with self.assertRaisesRegex(ValueError, 'tested source changed'):
                verify_inputs(root, manifest)


if __name__ == '__main__':
    unittest.main()
