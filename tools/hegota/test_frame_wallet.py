import copy
import json
import unittest

import check_frame_wallet as check


class WalletEvidenceTests(unittest.TestCase):
    def report(self):
        return json.loads(check.REPORT.read_text())

    def test_current_wallet_evidence(self):
        check.verify(self.report())

    def test_missing_source_stage_mode_and_failed_execution_rejected(self):
        for mutation in ('source','stage','mode','failure','incomplete','revision'):
            report = copy.deepcopy(self.report())
            if mutation == 'source':
                report['source_files'].pop('pkg/core/framewallet/wallet.go')
            elif mutation == 'stage':
                report['runs'][2]['required_passes'].pop(check.PARENT+'/sponsored-token-payment-with-zero-eth')
            elif mutation == 'mode':
                report['runs'].pop()
            elif mutation == 'failure':
                report['runs'][2]['named']['fail'] = 1
            elif mutation == 'incomplete':
                report['runs'][1]['completed_packages'] += 1
            else:
                report['proof_revision'] = 'latest'
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                check.verify(report)

    def test_scope_inflation_rejected(self):
        for scope in ('public_activation','independent_cl_finality','ecosystem_qualified'):
            report = self.report(); report[scope] = True
            with self.subTest(scope=scope), self.assertRaises(ValueError):
                check.verify(report)
