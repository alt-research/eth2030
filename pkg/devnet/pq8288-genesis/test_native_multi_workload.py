import base64
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import rlp
import native_multi_workload as multi
import verify


class NativeMultiWorkloadTests(unittest.TestCase):
    def template(self):
        path=Path(__file__).resolve().parents[2]/'core/types/testdata/dependency8288-independent.json'
        return verify.data(json.loads(path.read_text())['cases'][-1]['wire'])

    def test_two_distinct_wildcard_keys_and_exact_frame_gas_keep_original_oracle(self):
        original=self.template()
        wire,statement=multi.add_dependency(original,bytes.fromhex('41'*32))
        fields=rlp.decode(wire[1:]);frame=fields[4][0]
        # Follow the independent EIP8141 frame layout, including its scalar
        # value position. The original oracle file is never rewritten.
        self.assertEqual(int.from_bytes(frame[3][0],'big'),6000)
        self.assertEqual(frame[3][1],b'')
        self.assertEqual(frame[4],b'')
        self.assertEqual(len(frame[5]),192)
        self.assertEqual(frame[5][:64],bytes(31)+b'\x10'+bytes(32))
        self.assertEqual([key for key,_ in statement['claims']],[bytes.fromhex('41'*32),bytes.fromhex('42'*32)])
        self.assertEqual(len({message for _,message in statement['claims']}),1)
        self.assertNotEqual(wire,original)
        self.assertEqual(original,self.template())
        for key in [bytes.fromhex('42'*32),bytes(32),bytes(31),bytes(33)]:
            with self.assertRaises(ValueError):multi.add_dependency(original,key)

    def test_noncanonical_frame_limits_value_target_and_flags_are_not_resigned(self):
        original=self.template()
        for index,value in [(1,b'\x01'),(2,bytes(20)),(3,[b'\x01',b'']),
                            (3,b''),(4,b'\x01'),(4,[b'\x17\x70',b''])]:
            fields=rlp.decode(original[1:]);fields[4][0][index]=value
            with self.assertRaises(ValueError):
                multi.add_dependency(b'\x06'+rlp.encode(fields),bytes.fromhex('41'*32))

    def test_both_wrapper_modes_require_exact_witnesses_and_preserve_raw_transaction(self):
        wire,statement=multi.add_dependency(self.template(),bytes.fromhex('43'*32))
        # Wire-only fixture: zero signatures are never passed off as native SDK acceptance.
        signatures=[{'Claim':{'Key':list(key),'Message':list(message)},'Signature':base64.b64encode(bytes(7740)).decode()} for key,message in statement['claims']]
        for proof in [None,b'opaque-proof-transport-fixture']:
            encoded=multi.multi_wrapper([wire],list(reversed(signatures)),proof)
            wrapper=rlp.decode(verify.data(encoded))
            self.assertEqual(wrapper[0],[wire])
            self.assertEqual(int.from_bytes(wrapper[1],'big'),0 if proof is None else 1)
            self.assertEqual(len(wrapper[2][0]),2)
            if proof is not None:self.assertEqual(wrapper[2][1],proof)
        for wrong in [signatures[:1],signatures+[signatures[0]],signatures+[{'Claim':{'Key':[99]*32,'Message':[88]*32},'Signature':base64.b64encode(bytes(7740)).decode()}]]:
            with self.assertRaises(ValueError):multi.multi_wrapper([wire],wrong)

    def test_offline_private_input_uses_immutable_helper_stdin_and_is_cleared(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);wallet=root/'keys/wallet-0';wallet.mkdir(parents=True)
            path=wallet/'wallet.seed';path.write_bytes(bytes([0x31])*32);path.chmod(0o600)
            key,message=bytes([0x42])*32,bytes([0x43])*32
            signature={'Claim':{'Key':list(key),'Message':list(message)},'Signature':base64.b64encode(bytes(7740)).decode()}
            c=SimpleNamespace(root=root,value={'offline_signer_sha256':'ab'*32,'el':{'id':'immutable-image'},'wallets':[{'public_key':'0x'+key.hex()}]})
            def child(args,**kwargs):
                self.assertNotIn(bytes([0x31])*32,[arg for arg in args if isinstance(arg,bytes)])
                self.assertEqual(bytes(kwargs['input']),bytes([0x31])*32+message)
                self.assertIn('--read-only',args);self.assertIn('--network',args)
                self.private_buffer=kwargs['input']
                return SimpleNamespace(returncode=0,stdout=json.dumps(signature).encode())
            with patch.object(multi.native,'docker',return_value='ab'*32+' helper'),patch.object(multi.subprocess,'run',side_effect=child),patch.object(multi.audit,'worker') as worker:
                result=multi.offline_signature(c,0,message)
                self.assertEqual(result,signature);worker.assert_called_once()
                self.assertEqual(self.private_buffer,bytearray(64))
            path.chmod(0o644)
            with patch.object(multi.native,'docker',return_value='ab'*32+' helper'),patch.object(multi.subprocess,'run') as child:
                with self.assertRaises(ValueError):multi.offline_signature(c,0,message)
                child.assert_not_called()


if __name__=='__main__':unittest.main()
