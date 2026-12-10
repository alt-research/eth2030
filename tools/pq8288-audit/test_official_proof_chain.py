"""Structural/tamper tests. Real cryptographic tests run with the official SDK."""
import base64
import importlib.util
import json
from pathlib import Path
import tempfile
from unittest import mock
import types
import urllib.error
import unittest

spec=importlib.util.spec_from_file_location('audit',Path(__file__).with_name('official_proof_chain.py'))
a=importlib.util.module_from_spec(spec);spec.loader.exec_module(a)


def claim(i):return {'Key':[i]+[0]*31,'Message':[i+10]+[0]*31}


def artifact(*indices):return {'Proof':base64.b64encode(b'public-test-placeholder').decode(),'Claims':[claim(i) for i in indices]}


class StructuralAuditTests(unittest.TestCase):
    def test_duplicate_json_fields_fail_before_verification(self):
        with tempfile.TemporaryDirectory() as temp:
            p=Path(temp)/'input.json';p.write_text('{"Proof": "a", "Proof": "b"}')
            with self.assertRaisesRegex(ValueError,'duplicate'):a.read(p)

    def test_boolean_octets_are_not_claim_bytes(self):
        c=claim(1);c['Key'][0]=True
        with self.assertRaisesRegex(ValueError,'octet'):a.claim(c)

    def test_duplicate_and_unsorted_claims_are_refused(self):
        for c in [[claim(1),claim(1)],[claim(2),claim(1)]]:
            with self.assertRaisesRegex(ValueError,'sorted'):a.claims(c)

    def test_invalid_base64_and_empty_proof_are_refused(self):
        for raw in ['***','']:
            with self.assertRaises(ValueError):a.artifact({'Proof':raw,'Claims':[claim(1)]})

    def test_requested_output_cannot_invent_a_claim(self):
        req={'Version':4,'Action':'prove','Children':[artifact(1,2)],'Keep':[claim(3)]}
        with self.assertRaisesRegex(ValueError,'uncovered'):a.expected_claims(req)

    def test_incremental_union_and_explicit_pruning_use_exact_claims(self):
        signed={'Claim':claim(3),'Signature':base64.b64encode(bytes(7740)).decode()}
        req={'Version':4,'Action':'prove','Children':[artifact(1,2)],'Signatures':[signed]}
        self.assertEqual(a.expected_claims(req),[a.claim(claim(i)) for i in [1,2,3]])
        req['Keep']=[claim(2),claim(3)]
        self.assertEqual(a.expected_claims(req),[a.claim(claim(i)) for i in [2,3]])

    def test_mutations_cannot_accidentally_select_a_real_claim(self):
        c=[a.claim(claim(1)),a.claim(claim(2))]
        for field in [0,1]:
            changed=a.changed(c,0,field)
            self.assertEqual(len(set(changed)),2);self.assertNotEqual(changed,sorted(c))

    def test_unavailability_is_not_a_negative_cryptographic_pass(self):
        class SDK:
            class LeanPqError(Exception):pass
        def unavailable():raise TimeoutError('worker timeout')
        with self.assertRaises(TimeoutError):a.rejection(SDK,unavailable)
        def rejected():raise SDK.LeanPqError('invalid signature')
        self.assertEqual(a.rejection(SDK,rejected)['kind'],'LeanPqError')
        with self.assertRaisesRegex(ValueError,'unexpectedly accepted'):a.rejection(SDK,lambda:None)

    def test_proof_file_substitution_cannot_reuse_old_receipt(self):
        with tempfile.TemporaryDirectory() as temp:
            p=Path(temp);(p/'proof').write_bytes(b'original')
            node={'proof_file':'proof','proof_sha256':a.sha(b'original'),'claims':[claim(1)]}
            self.assertEqual(a.node_material(p,node)[0],b'original')
            (p/'proof').write_bytes(b'replacement')
            with self.assertRaisesRegex(ValueError,'digest'):a.node_material(p,node)

    def test_proof_paths_cannot_escape_the_bundle(self):
        with tempfile.TemporaryDirectory() as temp:
            p=Path(temp)/'bundle';p.mkdir();(p.parent/'outside').write_bytes(b'proof')
            node={'proof_file':'../outside','proof_sha256':a.sha(b'proof'),'claims':[claim(1)]}
            with self.assertRaisesRegex(ValueError,'escaped'):a.node_material(p,node)

    def test_dag_cannot_launder_a_missing_or_new_claim(self):
        source={'id':'source','operation':'external','parents':[],'claims':[claim(1),claim(2)]}
        leaf={'id':'leaf','operation':'project','parents':['source'],'claims':[claim(1)]}
        end={'id':'final','operation':'union','parents':['leaf'],'claims':[claim(1),claim(2)]}
        with self.assertRaisesRegex(ValueError,'invents'):a.check_dag([source,leaf,end],'source','final')
        end['claims']=[claim(1)]
        with self.assertRaisesRegex(ValueError,'final statement'):a.check_dag([source,leaf,end],'source','final')
        leaf['claims']=[claim(3)]
        with self.assertRaisesRegex(ValueError,'invents'):a.check_dag([source,leaf],'source','leaf')

    def test_dag_cycles_duplicates_and_silent_union_pruning_are_rejected(self):
        source={'id':'source','operation':'external','parents':[],'claims':[claim(1),claim(2)]}
        end={'id':'final','operation':'union','parents':['source'],'claims':[claim(1)]}
        with self.assertRaisesRegex(ValueError,'union dropped'):a.check_dag([source,end],'source','final')
        with self.assertRaisesRegex(ValueError,'duplicate'):a.check_dag([source,source],'source','source')
        source['parents']=['source']
        with self.assertRaisesRegex(ValueError,'cyclic'):a.check_dag([source],'source','source')


class ReadinessTests(unittest.TestCase):
    def load_gpu(self):
        spec=importlib.util.spec_from_file_location('gpu_controls',Path(__file__).with_name('gpu_input_controls.py'))
        module=importlib.util.module_from_spec(spec)
        with mock.patch.dict('sys.modules',{'py_lean_pq':types.ModuleType('py_lean_pq')}):spec.loader.exec_module(module)
        return module

    def test_unavailable_startup_is_not_a_signature_rejection(self):
        g=self.load_gpu();r=mock.MagicMock();r.__enter__.return_value.read.return_value=json.dumps(
            {'status':'ready','backend':'cuda','proofProtocol':5,'workerSHA256':'a'*64}).encode()
        with mock.patch.object(g.urllib.request,'urlopen',side_effect=[urllib.error.URLError('starting'),r]), mock.patch.object(g.time,'sleep'):
            self.assertEqual(g.wait_ready('http://127.0.0.1:1','private','a'*64)['backend'],'cuda')

    def test_wrong_ready_identity_does_not_start_negative_tests(self):
        g=self.load_gpu();r=mock.MagicMock();r.__enter__.return_value.read.return_value=json.dumps(
            {'status':'ready','backend':'cpu','proofProtocol':5,'workerSHA256':'a'*64}).encode()
        with mock.patch.object(g.urllib.request,'urlopen',return_value=r):
            with self.assertRaisesRegex(ValueError,'pinned CUDA'):g.wait_ready('http://127.0.0.1:1','private','a'*64)

    def test_readiness_timeout_propagates_as_unavailability(self):
        g=self.load_gpu()
        with self.assertRaises(TimeoutError):g.wait_ready('http://127.0.0.1:1','private','a'*64,timeout=0)


class HashRoleTests(unittest.TestCase):
    def load_context(self):
        spec=importlib.util.spec_from_file_location('context_check',Path(__file__).with_name('check_private_context.py'))
        module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module);return module

    def test_service_sha256_is_not_compared_as_header_keccak(self):
        c=self.load_context();proof=b'public proof';statement=b'k'*32+b'm'*32
        values={proof:b'P'*32,statement:b'D'*32}
        block={'proof_hash':'0x'+(b'P'*32).hex(),'dependencies_hash':'0x'+(b'D'*32).hex()}
        result=c.check_commitments(proof,[(b'k'*32,b'm'*32)],block,values.__getitem__)
        self.assertEqual(result['proof_sha256'],a.sha(proof))
        self.assertNotEqual(result['proof_sha256'],result['proof_keccak256'])
        block['proof_hash']='0x'+a.sha(proof)
        with self.assertRaisesRegex(ValueError,'Keccak proof'):c.check_commitments(proof,[(b'k'*32,b'm'*32)],block,values.__getitem__)

    def test_dependency_hash_mismatch_is_not_hidden_by_a_valid_proof_hash(self):
        c=self.load_context();proof=b'public proof';statement=b'k'*32+b'm'*32
        values={proof:b'P'*32,statement:b'D'*32}
        block={'proof_hash':'0x'+(b'P'*32).hex(),'dependencies_hash':'0x'+(b'E'*32).hex()}
        with self.assertRaisesRegex(ValueError,'dependency union'):c.check_commitments(proof,[(b'k'*32,b'm'*32)],block,values.__getitem__)


class RetainedGPUCorpusTests(unittest.TestCase):
    def test_original_gpu_proof_bytes_and_exact_witness_coverage_are_preserved(self):
        root=Path(__file__).parent/'testdata'
        expected={'latest-gpu':'b78f48a6d940af4e4347eebc39640e9a77f074605768c700a69fdc353bddb182',
            'canonical-parent':'2fa0a27aad6242ff0a7756de81cbea5dba9b90e97ad9757abc4bb165ed3542d1',
            'canonical-incremental':'fc27e723f6c4aeb20a50e0e463137af9b99cd8b0c48d6c7bc7719d2c787e37bf'}
        for name,digest in expected.items():
            request=a.read(root/(name+'-request.json'));response=a.read(root/(name+'-response.json'))
            proof,claims=a.artifact(response)
            self.assertEqual(a.sha(proof),digest)
            self.assertEqual(claims,a.expected_claims(request))
            self.assertEqual(len(claims),16)
            pool=list(request.get('Signatures') or [])
            if name=='canonical-incremental':pool+=a.read(root/'canonical-all-original-witnesses.json')
            self.assertLessEqual(set(claims),{a.signature(s)[:2] for s in pool})


if __name__=='__main__':unittest.main()
