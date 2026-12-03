from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

import check_pq_8288 as check
import run_pq_8288_e2e as e2e


def encoding_fixture(directory):
    # Encoding-only unit fixture. It cannot pass native proof verification.
    rows = []
    for i in (1, 2):
        payload = [1337, 0, '0x'+'ab'*19+f'{i:02x}',
                   [[4, 0, '0x'+'00'*18+'1003', [13300, 0], 0,
                     '0x'+f'{i:02x}'*32+'00'*32+'01'*7740],
                    [1, 3, '0x', [50000, 0], 0, '0x']], [1000000000, 1], []]
        p = check.decode(check.encode(payload)[1:])
        row = {'Key': '0x'+f'{i:02x}'*32}
        e2e.rewrite_case(row, p)
        rows.append(row)
    for name in ('aggregate.proof', 'pruned.proof'):
        (directory/name).write_bytes(b'encoding-only-not-a-valid-proof')
    e2e.write_manifest(directory, dict(Schema=1, Scope='I0-I2-components-only',
        ProofRevision='8141-'+check.PINS[8141], AggregationRevision='8288-'+check.PINS[8288],
        BackendRevision=check.BACKEND, Bindings='0.19.2', Protocol=1, GOOS='fixture', GOARCH='fixture',
        ActivationBlocked=True, Cases=rows, DurationsNS={},
        ProofSHA256=check.digest(directory/'aggregate.proof'), PrunedSHA256=check.digest(directory/'pruned.proof')))


class SubprocessE2EControls(unittest.TestCase):
    def test_all_mutators_reach_the_intended_oracle_depth(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            valid = root/'valid'
            valid.mkdir()
            encoding_fixture(valid)
            self.assertEqual(check.oracle(valid)['cases'], 2)
            for name, oracle_accepts in e2e.NEGATIVES.items():
                with self.subTest(name=name):
                    probe = root/name
                    shutil.copytree(valid, probe)
                    e2e.mutate(probe, name)
                    if oracle_accepts:
                        check.oracle(probe)
                    else:
                        with self.assertRaises((ValueError, OSError)):
                            check.oracle(probe)

    def test_native_probes_cannot_be_shallow_hash_mismatches(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            encoding_fixture(directory)
            original = check.read_json(directory/'bundle.json')['Cases'][0]
            e2e.mutate(directory, 'signature-mutation')
            modified = check.read_json(directory/'bundle.json')['Cases'][0]
            self.assertEqual(original['SigningHash'], modified['SigningHash'])
            self.assertEqual(original['Stripped'], modified['Stripped'])
            self.assertNotEqual(original['Complete040ID'], modified['Complete040ID'])
            self.assertNotEqual(original['Raw'], modified['Raw'])
            check.oracle(directory)

    def test_panic_signal_or_empty_failure_is_not_validation_rejection(self):
        # Actual subprocess exits, independent of a native crypto dependency.
        for code, diagnostic, output in ((0, 'error', ''), (2, 'panic', ''), (1, '', ''), (1, 'error', 'Verified 2 cases')):
            process = subprocess.run([sys.executable, '-c',
                'import sys; print(sys.argv[2],file=sys.stderr,end=""); print(sys.argv[3],end=""); sys.exit(int(sys.argv[1]))',
                str(code), diagnostic, output], capture_output=True, text=True, check=False)
            with self.subTest(code=code, diagnostic=diagnostic, output=output):
                with self.assertRaises(ValueError):
                    check.require_rejection(process, 'negative control')
        with self.assertRaises(ValueError):
            check.require_rejection(subprocess.CompletedProcess([], -11, '', 'signal'), 'signal')
        check.require_rejection(subprocess.CompletedProcess([], 1, '', 'invalid proof'), 'clean rejection')

    def test_no_op_command_cannot_complete_the_e2e_runner(self):
        true = shutil.which('true')
        self.assertIsNotNone(true)
        with tempfile.TemporaryDirectory() as temporary:
            with self.assertRaisesRegex(ValueError, 'fresh real PQ generation failed'):
                e2e.run(Path(true), Path(true), Path(temporary)/'run')

    def test_unknown_mutation_is_never_silently_ignored(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            encoding_fixture(directory)
            with self.assertRaisesRegex(ValueError, 'unknown end-to-end control'):
                e2e.mutate(directory, 'not-a-scenario')


if __name__ == '__main__':
    unittest.main()
