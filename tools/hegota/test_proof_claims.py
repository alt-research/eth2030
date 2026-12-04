import copy
import json
import unittest

import check_proof_claims as check


class LatestProofEvidenceTests(unittest.TestCase):
    def report(self):
        return json.loads((check.REVIEW / 'QUALIFICATION.json').read_text())

    def test_current_native_report(self):
        check.verify(self.report())

    def test_source_omission_rejected(self):
        report = self.report()
        report['source_files'].pop('pkg/core/vm/proof_claims.go')
        with self.assertRaisesRegex(ValueError, 'stale or incomplete'):
            check.verify(report)

    def test_missing_consumer_rejected(self):
        report = self.report()
        report['required_main_tests'].pop()
        with self.assertRaisesRegex(ValueError, 'consumers missing'):
            check.verify(report)

    def test_failed_or_inflated_scope_rejected(self):
        original = self.report()
        for name in ('failure', 'incomplete', 'public', 'independent'):
            report = copy.deepcopy(original)
            if name == 'failure':
                report['runs'][0]['named']['fail'] = 1
            elif name == 'incomplete':
                report['runs'][0]['completed_packages'] -= 1
            elif name == 'public':
                report['public_activation'] = True
            else:
                report['independent_client_devnet'] = True
            with self.subTest(name=name), self.assertRaises(ValueError):
                check.verify(report)
