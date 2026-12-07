"""Negative controls for retained CL request/proof integrity, not crypto qualification."""
import base64
import copy
import hashlib
import json
from pathlib import Path
import unittest
from unittest.mock import patch

import full_acceptance as acceptance
import verify


class EnvelopeControls(unittest.TestCase):
    def fixture(self):
        key, credentials, vrf = b'k'*32, b'w'*32, b'v'*32
        raw = bytes([7])+key+credentials+vrf
        expected = acceptance.expected_requests([{'expected_requests': [base64.b64encode(raw).decode()]}])
        proof = b'retained-proof-transport-control'
        block = {'hash': '0x'+'12'*32, 'dependencyProofHash': '0x'+verify.digest(proof).hex(),
                 'transactionsRoot': 'existing-independent-root-checked-by-separate-wire-controls',
                 'requestsHash': '0x'+hashlib.sha256(hashlib.sha256(raw).digest()).hexdigest()}
        requests = {'validator_preregistrations': [{'pubkey': '0x'+key.hex(), 'withdrawal_credentials': '0x'+credentials.hex(), 'vrf_root': '0x'+vrf.hex()}],
                    'builder_preregistrations': [], 'voluntary_exits': [], 'deposits': []}
        envelope = {'payload': {'block_hash': block['hash'], 'dependency_proof': '0x'+proof.hex(), 'transactions': ['unchanged-wire']}, 'execution_requests': requests}
        return block, envelope, expected

    def test_full_request_bytes_proof_and_block_commitments_are_required(self):
        block, envelope, expected = self.fixture()
        with patch.object(verify, 'check_transactions_root') as trie:
            acceptance.check_envelope(block, envelope, expected)
            trie.assert_called_once_with(block['transactionsRoot'], ['unchanged-wire'])
            variants = []
            changed = copy.deepcopy(envelope); changed['payload']['block_hash'] = '0x'+'34'*32; variants.append(changed)
            changed = copy.deepcopy(envelope); changed['payload']['dependency_proof'] = '0x00'; variants.append(changed)
            changed = copy.deepcopy(envelope); changed['execution_requests']['validator_preregistrations'][0]['vrf_root'] = '0x'+'00'*32; variants.append(changed)
            changed = copy.deepcopy(envelope); changed['execution_requests']['deposits'] = [{}]; variants.append(changed)
            changed = copy.deepcopy(envelope); changed['execution_requests']['validator_preregistrations'][0]['pubkey'] = '0x00'; variants.append(changed)
            for changed in variants:
                with self.subTest(envelope=changed), self.assertRaises(ValueError):
                    acceptance.check_envelope(block, changed, expected)
            block['requestsHash'] = '0x'+'00'*32
            with self.assertRaisesRegex(ValueError, 'committed request hash'):
                acceptance.check_envelope(block, envelope, expected)

    def test_repeated_request_groups_preserve_order_and_refuse_other_profile_tags(self):
        def tx(raw): return {'expected_requests': [base64.b64encode(raw).decode()]}
        a, b = bytes([9])+b'a'*32, bytes([9])+b'b'*32
        self.assertEqual(acceptance.expected_requests([tx(a), tx(b)]), {9: b'a'*32+b'b'*32})
        for raw in [b'', bytes([6])+b'a'*96, bytes([9])+b'a'*31, bytes([7])]:
            with self.subTest(raw=raw), self.assertRaises(ValueError):
                acceptance.expected_requests([tx(raw)])

    def test_inline_statement_uses_unchanged_complete_codec_vectors_and_shared_id(self):
        cases = json.loads((Path(__file__).resolve().parents[3]/'specs/hegota/experiments/pq8288-genesis/codec-vectors.json').read_text())['cases']
        for name, vector in cases.items():
            transaction = {'raw': vector['complete'], 'id': vector['private_transaction_id']}
            claims, signatures = acceptance.inline_statement(transaction)
            self.assertEqual(claims, [(verify.data(vector['resolved_message']), verify.data(vector['key']))])
            self.assertEqual(len(base64.b64decode(signatures[0]['Signature'])), 7740)
            self.assertEqual(bytes(signatures[0]['Claim']['Message']), verify.data(vector['resolved_message']))
            for raw, tx_id in [(vector['stripped'], vector['private_transaction_id']),
                               (vector['complete'], vector['merged_proof_id'])]:
                with self.subTest(name=name, raw=raw[:20]), self.assertRaises(ValueError):
                    acceptance.inline_statement({'raw': raw, 'id': tx_id})

    def test_inline_fallback_never_accepts_nonempty_aggregate_commitments(self):
        with patch.object(acceptance.network, 'rpc', side_effect=AssertionError('must refuse before network')):
            with self.assertRaisesRegex(ValueError, 'nonempty aggregate commitments'):
                acceptance.check_inline_block(None, {}, {'dependencyProofHash': '0x'+'00'*32, 'blockDepsHash': '0x'+'00'*32}, {})
