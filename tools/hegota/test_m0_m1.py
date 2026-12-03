import copy
import json
import tempfile
import unittest
from pathlib import Path
import check_m0_m1 as check
from proof12714_cases import artifacts
from proof12714_goldens import vectors

class M0M1Controls(unittest.TestCase):
    def test_source_and_independent_contracts(self):
        self.assertEqual(check.check()['independent_goldens'],14)

    def test_manifest_mutations_reject(self):
        original=check.read_json(check.ROOT/check.BASE/'manifest.json')
        for change in [lambda x:x.update(public_activation=True),lambda x:x['profiles'].pop(),lambda x:x['sources'][0].update(sha256='0'*64),lambda x:x['profiles'][1].update(revision='master'),lambda x:x['sources'].append(x['sources'][0]),lambda x:x['profiles'][1].update(not_qualified=[])]:
            mutated=copy.deepcopy(original);change(mutated)
            with self.assertRaises((ValueError,KeyError)):check.validate_manifest(manifest=mutated)

    def test_result_mutations_cannot_promote_primitives(self):
        requests,manifest=artifacts();expected=manifest['cases'][0];raw=requests[expected['path']].encode()
        result=dict(schema_version=1,case_id=expected['case_id'],profile=check.PROFILE,source_revision=check.REVISION,scope='offline-proof-primitives',request_sha256=expected['request_sha256'],transaction_validity='not_evaluated',account_authorization='not_evaluated',public_activation=False,proofs=[dict(index=0,scheme='leansphincs',precompile_gas_used=13200)])
        for field in ('transaction_hash','signing_hash','budget','outcome','builtin_verification'):result[field]=expected[field]
        check.validate_result(result,expected,raw)
        for field,bad in [('public_activation',True),('transaction_validity','valid'),('account_authorization','authorized'),('profile','8504'),('source_revision','master'),('request_sha256','0'*64),('proofs',[]),('budget',{}),('outcome','pass'),('error','hidden failure')]:
            mutated=copy.deepcopy(result);mutated[field]=bad
            with self.assertRaises(ValueError):check.validate_result(mutated,expected,raw)

    def test_missing_duplicate_json_and_cases_fail(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'bad.json';p.write_text('{"profile":"x","profile":"y"}')
            with self.assertRaises(ValueError):check.read_json(p)
        requests,_=artifacts();self.assertEqual(len(requests),4)

    def test_oracle_relations(self):
        by={x['id']:x for x in vectors()['cases']}
        self.assertEqual(by['canonical']['signing_hash'],by['same-length-replacement']['signing_hash'])
        self.assertNotEqual(by['canonical']['hash'],by['same-length-replacement']['hash'])
        self.assertEqual(by['explicit-message']['signing_hash'],by['explicit-message-replacement']['signing_hash'])
        self.assertNotEqual(by['committed']['signing_hash'],by['committed-replacement']['signing_hash'])
        self.assertEqual(by['canonical']['budget'],by['same-length-replacement']['budget'])

    def test_native_import_of_research_is_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d);p=root/'pkg/node/import.go';p.parent.mkdir(parents=True)
            p.write_text('package node\nimport "github.com/eth2030/eth2030/research/hegota/proof12714"\n')
            with self.assertRaises(ValueError):check.validate_isolation(root)
            p.unlink();check.validate_isolation(root)

if __name__=='__main__':unittest.main()
