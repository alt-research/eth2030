"""Public-pool current nonce and live eligible-exit workload selection."""
import unittest

import rlp
from full_monitor import next_transactions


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
