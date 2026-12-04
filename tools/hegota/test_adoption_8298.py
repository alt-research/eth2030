import copy
import json
import unittest

import check_adoption_8298 as check


class LatestAdoptionEvidenceTests(unittest.TestCase):
    def report(self):
        manifest = json.loads(check.MANIFEST.read_text())
        return json.loads((check.ROOT/manifest['review']/'QUALIFICATION.json').read_text())

    def test_current_adoption_evidence(self):
        check.verify(self.report())

    def test_protocol_and_sync_source_omission_rejected(self):
        original = self.report()
        for path in ('pkg/core/execution/system_calls.go', 'pkg/sync/statesync/pivot_rebase.go'):
            report = copy.deepcopy(original)
            report['source_files'].pop(path)
            with self.subTest(path=path), self.assertRaisesRegex(ValueError, 'stale or incomplete'):
                check.verify(report)

    def test_missing_mode_consumer_and_invalid_scope_rejected(self):
        original = self.report()
        for mutation in ('consumer', 'pq-restart', 'mode', 'failure', 'incomplete', 'public', 'revision'):
            report = copy.deepcopy(original)
            if mutation == 'consumer':
                report['runs'][0]['required_passes'].pop(next(iter(check.required())))
            elif mutation == 'pq-restart':
                report['runs'][2]['required_passes'].pop(check.PQ+'/adopted-wallet-authorizes-after-restart')
            elif mutation == 'mode':
                report['runs'].pop()
            elif mutation == 'failure':
                report['runs'][0]['named']['fail'] = 1
            elif mutation == 'incomplete':
                report['runs'][1]['completed_packages'] += 1
            elif mutation == 'public':
                report['public_activation'] = True
            else:
                report['revision'] = 'latest'
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                check.verify(report)
