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
