import base64
import copy
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import rlp
import native_workload as workload
import verify


class NativeWorkloadTests(unittest.TestCase):
    def test_rerun_namespace_preserves_old_binding_and_single_use_domains(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory)
            (root/'captures').mkdir()
            metadata={'phase':'running','genesis_validators_root':'public-root','el':{'id':'old-image'}}
            with patch.object(workload.native,'metadata',return_value=metadata), patch.object(workload.native,'aggregator_status'):
                original=workload.Campaign(root,600)
                binding=(original.directory/'binding.json').read_bytes()
                metadata['el']={'id':'new-image'}
                with self.assertRaises(ValueError):workload.Campaign(root,600)
                rerun=workload.Campaign(root,600,'verifier-fix')
                self.assertNotEqual(rerun.directory,original.directory)
                self.assertEqual((original.directory/'binding.json').read_bytes(),binding)
                self.assertEqual(workload.Campaign(root,600,'verifier-fix').directory,rerun.directory)
                metadata['el']={'id':'third-image'}
                with self.assertRaises(ValueError):workload.Campaign(root,600,'verifier-fix')
            bases=['0x82880001','0x82880002','0x82880003','0x82880004']
            keys=[workload.run_nonce_key('verifier-fix',base) for base in bases]
            self.assertEqual(len(set(keys)),4)
            for base,key in zip(bases,keys):
                self.assertEqual(workload.run_nonce_key(None,base),base)
                self.assertEqual(workload.run_nonce_key('verifier-fix',base),key)
                self.assertNotEqual(workload.run_nonce_key('another-run',base),key)
                self.assertLess(int(key,0),2**256)
                self.assertGreaterEqual(int(key,0),2**95)
                self.assertEqual(int(key,0)&0xffffffff,int(base,0))

    def test_rerun_identifier_cannot_escape_its_owned_directory(self):
        for bad in ['', '.', '..', '../run', 'a/b', '/tmp/run', 'a.b', 'x'*65, '非ASCII', 7]:
            with self.assertRaises(ValueError):workload.workload_directory(Path('/owned'),bad)
            with self.assertRaises(ValueError):workload.run_nonce_key(bad,'0x82880003')
        for good in ['one','run-2','run_3']:
            self.assertEqual(workload.workload_directory(Path('/owned'),good).parent,Path('/owned/captures'))

    def test_signing_helper_uses_selected_namespace_without_rewriting_wire(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory)
            campaign=workload.Campaign.__new__(workload.Campaign)
            campaign.root=root
            campaign.directory=workload.workload_directory(root,'verifier-fix')
            campaign.directory.mkdir(parents=True)
            campaign.value={'el':{'id':'image'},'offline_signer_sha256':'pinned-signer'}
            signed=self.signed();signed['wrapper']=workload.wrapper(signed)
            output=campaign.directory/'case-signed.json'
            def execute(*args):
                output.write_text(json.dumps(signed))
                return ''
            with patch.object(workload.native,'docker',side_effect=execute) as docker, patch.object(workload.audit,'worker') as sdk:
                actual=campaign.signed('case',{'kind':'dependency'})
            self.assertEqual(actual,signed)
            args=docker.call_args.args
            self.assertEqual(args[args.index('--input')+1],'/campaign/captures/native-workload-v1-verifier-fix/case-input.json')
            self.assertEqual(args[args.index('--out')+1],'/campaign/captures/native-workload-v1-verifier-fix/case-signed.json')
            self.assertEqual(sdk.call_count,1)
            self.assertFalse((root/'captures/native-workload-v1').exists())

    def signed(self):
        path=Path(__file__).resolve().parents[2]/'core/types/testdata/dependency8288-independent.json'
        vector=json.loads(path.read_text())['cases'][-1]
        # Wire-only fixture: never passed off as a real signature or live SDK result.
        return {'profile':workload.native.PROFILE,'sdk_revision':workload.native.SDK,'kind':'dependency',
                'transaction':vector['wire'],'id':vector['transaction_hash'],'signature_hash':vector['signing_hash'],
                'signature':{'Claim':{'Key':[0x42]*32,'Message':list(verify.data(vector['signing_hash']))},
                             'Signature':base64.b64encode(bytes(7740)).decode()}}

    def test_wrapper_preserves_frozen_witness_bound_identity_and_resolved_statement(self):
        signed=self.signed()
        signed['wrapper']=workload.wrapper(signed)
        workload.validate_signed(signed,'dependency')
        for reference in [False,True]:
            for proof in [None,b'opaque-transport-only']:
                wire=rlp.decode(verify.data(workload.wrapper(signed,proof,reference)))
                self.assertEqual(wire[0],[verify.data(signed['id'] if reference else signed['transaction'])])
                self.assertEqual(int.from_bytes(wire[1],'big'),0 if proof is None else 1)
                self.assertEqual(wire[2][0],[[b'\x10',verify.data(signed['signature_hash']),bytes([0x42])*32]])

    def test_signed_receipt_rejects_identity_statement_and_sdk_substitution(self):
        signed=self.signed();signed['wrapper']=workload.wrapper(signed)
        for field,value in [('id','0x'+'99'*32),('signature_hash','0x'+'99'*32),('sdk_revision','old'),('profile','old'),('kind','proof')]:
            changed=copy.deepcopy(signed);changed[field]=value
            with self.assertRaises(ValueError):workload.validate_signed(changed,'dependency')
        changed=copy.deepcopy(signed);changed['signature']['Claim']['Message'][0]^=1
        with self.assertRaises(ValueError):workload.validate_signed(changed,'dependency')

    def test_rejection_cannot_succeed_on_admission_or_backend_unavailability(self):
        with tempfile.TemporaryDirectory() as directory:
            campaign=workload.Campaign.__new__(workload.Campaign)
            campaign.directory=Path(directory);campaign.value={'port_offset':0}
            for response in [{'result':['accepted']},{'error':{'code':-32000,'message':'mode5 native worker unavailable'}},{'error':{'code':-32000,'message':'native verifier timed out'}},{'error':{'code':-32000,'message':'mode5 worker admission budget exhausted'}}]:
                with patch.object(workload.verify,'request',return_value=response):
                    with self.assertRaises(ValueError):campaign.reject('control','method',[])
                self.assertFalse((Path(directory)/'control-rejected.json').exists())
            with patch.object(workload.verify,'request',return_value={'error':{'code':-32000,'message':'invalid direct signature'}}) as request:
                result=campaign.reject('control','method',['bytes'])
                self.assertTrue(result['both_execution_clients_rejected'])
                self.assertEqual(request.call_count,2)
            with self.assertRaises(ValueError):campaign.reject('control','method',['changed'])

    def test_public_journal_refuses_overwrite_and_retains_exact_input(self):
        with tempfile.TemporaryDirectory() as directory:
            path=Path(directory)/'input.json'
            workload.new_json(path,{'nonce_seq':17})
            self.assertEqual(path.stat().st_mode&0o777,0o600)
            with self.assertRaises(FileExistsError):workload.new_json(path,{'nonce_seq':0})
            self.assertEqual(json.loads(path.read_text()),{'nonce_seq':17})


if __name__=='__main__':unittest.main()
