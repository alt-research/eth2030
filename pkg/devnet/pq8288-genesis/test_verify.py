"""Immutable codec controls only; cryptographic acceptance is the live SDK run."""
import copy
import json
from pathlib import Path
import unittest

import rlp

import restart
import verify


FIXTURES = Path(__file__).resolve().parents[3] / 'specs/hegota/experiments/pq8288-genesis'


class CodecControls(unittest.TestCase):
    def test_complete_stripped_private_identity_and_exact_dependencies(self):
        vectors = json.loads((FIXTURES / 'codec-vectors.json').read_text())
        for name, case in vectors['cases'].items():
            with self.subTest(case=name):
                claims, dependency_hash = verify.check_transaction(case['complete'], case['stripped'], case['private_transaction_id'])
                self.assertEqual(claims, [(verify.data(case['resolved_message']), verify.data(case['key']))])
                self.assertEqual('0x' + dependency_hash.hex(), case['deps_hash'])
                with self.assertRaises(ValueError):
                    verify.check_transaction(case['complete'], case['complete'], case['private_transaction_id'])
                with self.assertRaises(ValueError):
                    verify.check_transaction(case['complete'], case['stripped'], case['merged_proof_id'])

    def test_header_commitments_use_the_unchanged_independent_vector(self):
        vector = json.loads((FIXTURES / 'header-vectors.json').read_text())
        fields = rlp.decode(verify.data(vector['header_rlp']))
        names = ['parentHash', 'sha3Uncles', 'miner', 'stateRoot', 'transactionsRoot', 'receiptsRoot',
                 'logsBloom', 'difficulty', 'number', 'gasLimit', 'gasUsed', 'timestamp', 'extraData',
                 'mixHash', 'nonce', 'baseFeePerGas', 'withdrawalsRoot', 'blobGasUsed', 'excessBlobGas',
                 'parentBeaconBlockRoot', 'requestsHash', 'blockAccessListHash', 'slotNumber',
                 'dependencyProofHash', 'blockDepsHash']
        integers = {7, 8, 9, 10, 11, 15, 17, 18, 22}
        block = {name: hex(int.from_bytes(value, 'big')) if index in integers else '0x' + value.hex()
                 for index, (name, value) in enumerate(zip(names, fields))}
        block['hash'] = vector['header_hash']
        verify.check_header(block)
        for name in ['dependencyProofHash', 'blockDepsHash']:
            changed = copy.deepcopy(block)
            changed[name] = '0x' + '00' * 32
            with self.assertRaises(ValueError):
                verify.check_header(changed)

    def test_restart_preserves_signing_paths_and_forbids_reinitialization(self):
        original = ['/binary', 'vc', '--validators-dir', '/private/keys/vc-1', '--pq-aggregate-transport', 'gossipsub']
        changed = restart.resume_arguments(original, 'waggle')
        self.assertEqual(changed[:-1], original[:-1])
        self.assertEqual(changed[-1], 'waggle')
        self.assertEqual(original[-1], 'gossipsub')
        for initializer in ['--init-slashing-protection', '--initialize-unused-pq-keys']:
            with self.assertRaises(ValueError):
                restart.resume_arguments(original + [initializer], 'waggle')


if __name__ == '__main__':
    unittest.main()
