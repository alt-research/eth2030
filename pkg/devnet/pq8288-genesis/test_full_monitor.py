"""Public-pool current nonce and live eligible-exit workload selection."""
import unittest
from unittest.mock import patch

import rlp
from full_monitor import next_transactions, submit_current_transaction
import full_monitor


class SubmissionRaceControls(unittest.TestCase):
    transaction = {'id': '0x1234', 'raw': '0x06abcd', 'sender': 'wallet'}
    nonce_error = ValueError('eth_sendRawTransaction: Frame public nonce must match the current sender nonce')

    def test_import_between_nonce_read_and_submission_is_deferred_not_success(self):
        with patch.object(full_monitor.network, 'rpc', side_effect=[None, '0x0', self.nonce_error, '0x1']) as rpc:
            result = submit_current_transaction(2, self.transaction, 0)
        self.assertEqual(result['status'], 'deferred')
        self.assertEqual(result['observed_nonce'], 1)
        self.assertEqual(rpc.call_args_list[-1].args[1], 'eth_getTransactionCount')

    def test_reorg_to_lower_nonce_is_also_deferred(self):
        with patch.object(full_monitor.network, 'rpc', side_effect=[None, '0x1', self.nonce_error, '0x0']):
            self.assertEqual(submit_current_transaction(1, self.transaction, 1)['status'], 'deferred')

    def test_unchanged_nonce_rejection_remains_an_error(self):
        with patch.object(full_monitor.network, 'rpc', side_effect=[None, '0x0', self.nonce_error, '0x0']):
            with self.assertRaisesRegex(ValueError, 'current sender nonce'):
                submit_current_transaction(1, self.transaction, 0)

    def test_crypto_or_policy_rejection_cannot_be_hidden_as_a_race(self):
        with patch.object(full_monitor.network, 'rpc', side_effect=[None, '0x0', ValueError('invalid proof')]) as rpc:
            with self.assertRaisesRegex(ValueError, 'invalid proof'):
                submit_current_transaction(1, self.transaction, 0)
        self.assertEqual(rpc.call_count, 3)

    def test_frozen_identifying_hash_is_still_mandatory(self):
        with patch.object(full_monitor.network, 'rpc', side_effect=[None, '0x0', 'wrong-id']):
            with self.assertRaisesRegex(ValueError, 'frozen private transaction ID'):
                submit_current_transaction(1, self.transaction, 0)

    def test_exact_submission_and_preexisting_pool_entry(self):
        with patch.object(full_monitor.network, 'rpc', side_effect=[None, '0x0', self.transaction['id']]):
            self.assertEqual(submit_current_transaction(1, self.transaction, 0)['status'], 'submitted')
        with patch.object(full_monitor.network, 'rpc', return_value={'hash': self.transaction['id']}) as rpc:
            self.assertEqual(submit_current_transaction(1, self.transaction, 0)['status'], 'known')
        self.assertEqual(rpc.call_count, 1)


class WorkloadOrdering(unittest.TestCase):
    def transaction(self, sender, nonce):
        return {'sender': sender, 'id': f'{sender}-{nonce}',
                'raw': '0x06'+rlp.encode([1337, nonce, b'\x11'*20, [], [], []]).hex()}

    def test_concurrent_accounts_never_queue_future_nonces(self):
        transactions = [self.transaction(sender, nonce) for nonce in [0, 1, 2] for sender in ['a', 'b']]
        chosen = next_transactions(transactions, {'a': 1, 'b': 0}, {'a-0': {}}, -1, 2, 64)
        self.assertEqual([tx['id'] for _, tx in chosen], ['b-0', 'a-1'])

    def test_exit_waits_for_duration_and_exact_current_nonce(self):
        transactions = [self.transaction('a', 0), self.transaction('a', 1)]
        for epoch, nonce in [(63, 1), (64, 0)]:
            self.assertEqual(next_transactions(transactions, {'a': nonce}, {'a-0': {}}, 1, epoch, 64), [])
        self.assertEqual(next_transactions(transactions, {'a': 1}, {'a-0': {}}, 1, 64, 64)[0][1]['id'], 'a-1')
