import copy
import hashlib
import unittest

import transaction_confirmation as confirmation

TX = '0x'+'11'*32
RAW = '0x060102'


class ReorgRPC:
    """Deterministic orchestration fixture; it never qualifies cryptography."""
    def __init__(self, reorg=True, mine=True):
        self.stage, self.pending, self.sent = None, [False, False], []
        self.reorg, self.mine, self.now = reorg, mine, 0

    def receipt(self):
        return {'transactionHash': TX, 'transactionIndex': '0x0', 'blockNumber': '0x1',
                'blockHash': '0x'+self.stage*64} if self.stage else None

    def rpc(self, endpoint, method, *args):
        peer = int(endpoint)
        if method == 'eth_getTransactionReceipt':
            return self.receipt()
        if method == 'eth_getBlockByNumber':
            return {'hash': self.receipt()['blockHash'], 'number': '0x1', 'timestamp': '0x6', 'transactions': [TX]} if self.stage else None
        if method == 'eth_getTransactionByHash':
            return {'hash': TX, 'blockHash': self.receipt()['blockHash'] if self.stage else None} if self.stage or self.pending[peer] else None
        if method == 'eth_sendRawTransaction':
            self.sent.append((endpoint, args[0]))
            self.pending[peer] = True
            if self.mine and all(self.pending):
                self.stage = 'a' if len(self.sent) == 2 else 'c'
            return TX
        raise AssertionError(method)

    def fence(self, values):
        if self.stage == 'a' and self.reorg:
            self.stage, self.pending, self.reorg = None, [False, False], False
            return None
        return {'confirmed': True, 'scope': 'unit-only'}

    def readback(self, endpoint, signed):
        return {'receipt': self.receipt(), 'state': self.stage}

    def sleep(self, duration):
        self.now += max(duration, 0.01)

    def run(self, **kwargs):
        return confirmation.confirm(['0', '1'], {'raw': RAW, 'transaction': TX}, self.rpc,
            kwargs.pop('finality', self.fence), kwargs.pop('readback', self.readback),
            timeout=1, interval=0.1, clock=lambda: self.now, sleep=self.sleep, **kwargs)


class ConfirmationTests(unittest.TestCase):
    def test_short_reorg_resubmits_identical_bytes_and_waits_for_finality(self):
        rpc = ReorgRPC()
        result = rpc.run()
        self.assertEqual(rpc.sent, [('0', RAW), ('1', RAW)]*2)
        self.assertEqual(result['peers'][0]['state'], 'c')
        events = result['confirmation']['events']
        for peer in (0, 1):
            self.assertEqual([e['event'] for e in events if e['peer'] == peer],
                             ['submitted', 'included', 'orphaned', 'resubmitted', 'included', 'finalized'])
        self.assertTrue(all(e['raw_sha256'] == hashlib.sha256(bytes.fromhex(RAW[2:])).hexdigest() for e in events))

    def test_common_receipt_without_finality_never_completes(self):
        rpc = ReorgRPC(reorg=False)
        with self.assertRaises(TimeoutError):
            rpc.run(finality=lambda values: None)
        self.assertEqual(len(rpc.sent), 2)

    def test_pending_transaction_is_not_repeatedly_submitted_or_counted_as_included(self):
        rpc = ReorgRPC(mine=False)
        with self.assertRaises(TimeoutError):
            rpc.run()
        self.assertEqual(len(rpc.sent), 2)

    def test_nonce_error_requires_independent_exact_presence(self):
        for present in (False, True):
            rpc = ReorgRPC(reorg=False)
            original = rpc.rpc
            def raced(endpoint, method, *args):
                if method == 'eth_sendRawTransaction':
                    if present:
                        rpc.stage = 'a'
                    raise ValueError({'code': -32603, 'message': 'Frame public nonce must match the current sender nonce'})
                return original(endpoint, method, *args)
            rpc.rpc = raced
            if present:
                result = rpc.run()
                self.assertIn('submission-raced-presence', [e['event'] for e in result['confirmation']['events']])
            else:
                with self.assertRaisesRegex(ValueError, 'unexplained nonce'):
                    rpc.run()

    def test_invalid_signature_or_transport_error_is_not_reorg_recovery(self):
        for error in (ValueError({'code': -32603, 'message': 'invalid PQ signature'}), ConnectionError('RPC down')):
            rpc = ReorgRPC(reorg=False)
            original = rpc.rpc
            def rejected(endpoint, method, *args):
                if method == 'eth_sendRawTransaction':
                    rpc.stage = 'a'  # Even presence must not mask this error.
                    raise error
                return original(endpoint, method, *args)
            rpc.rpc = rejected
            with self.assertRaises(type(error)):
                rpc.run()

    def test_foreign_receipt_or_wrong_transaction_index_fails_immediately(self):
        for kind in ('receipt', 'index'):
            rpc = ReorgRPC(reorg=False)
            rpc.stage = 'a'
            original = rpc.rpc
            def foreign(endpoint, method, *args):
                result = original(endpoint, method, *args)
                if method == 'eth_getTransactionReceipt':
                    result['transactionHash' if kind == 'receipt' else 'transactionIndex'] = '0xforeign' if kind == 'receipt' else '0x1'
                return result
            rpc.rpc = foreign
            with self.assertRaises(ValueError):
                rpc.run()
            self.assertEqual(rpc.now, 0)

    def test_finality_error_or_changed_finalized_readback_is_not_retried(self):
        rpc = ReorgRPC(reorg=False)
        def invalid(values):
            raise ValueError('wrong finalized bid')
        with self.assertRaisesRegex(ValueError, 'wrong finalized bid'):
            rpc.run(finality=invalid)
        rpc = ReorgRPC(reorg=False)
        def changed(endpoint, signed):
            result = copy.deepcopy(rpc.readback(endpoint, signed))
            result['receipt']['blockHash'] = '0xwrong'
            return result
        with self.assertRaisesRegex(ValueError, 'finalized receipt changed'):
            rpc.run(readback=changed)

    def test_truthy_but_unqualified_fence_is_rejected(self):
        for fence in (True, {'confirmed': 'true'}, {}):
            with self.subTest(fence=fence), self.assertRaisesRegex(ValueError, 'finality fence'):
                ReorgRPC(reorg=False).run(finality=lambda values: fence)


if __name__ == '__main__':
    unittest.main()
