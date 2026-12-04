"""Bounded confirmation of complete signed transactions across short reorgs.

This is an experiment-runner confirmation policy, not a transaction validity
rule. Callers supply their actual finality/readback adapters. No nonce, witness,
transaction byte or fork choice is changed by this module.
"""
import hashlib
import time


def need(condition, message):
    if not condition:
        raise ValueError(message)


def candidate(rpc, endpoint, transaction):
    receipt = rpc(endpoint, 'eth_getTransactionReceipt', transaction)
    if receipt is None:
        return None
    need(isinstance(receipt, dict) and receipt.get('transactionHash') == transaction, 'foreign confirmation receipt')
    block = rpc(endpoint, 'eth_getBlockByNumber', receipt['blockNumber'], False)
    if not block or block.get('hash') != receipt.get('blockHash'):
        return None  # An observation of a provisional, now-orphaned block.
    index = int(receipt['transactionIndex'], 16)
    transactions = block.get('transactions')
    need(isinstance(transactions, list) and 0 <= index < len(transactions) and
         transactions[index] == transaction, 'receipt transaction is absent from its canonical block')
    need(block.get('number') == receipt['blockNumber'], 'receipt block number mismatch')
    return {'receipt': receipt, 'block': block, 'timestamp': block['timestamp']}


def confirm(endpoints, signed, rpc, finality, readback, *, timeout=600, interval=2,
            clock=time.monotonic, sleep=time.sleep, event=None):
    """Resubmit only identical bytes and return only after a real finality fence.

    RPC/validation errors fail immediately except a known/nonce race that is
    independently accompanied by this exact transaction in the pool or chain.
    A timeout, foreign receipt or finality error never becomes a successful run.
    """
    raw, transaction = signed['raw'], signed['transaction']
    need(isinstance(raw, str) and raw.startswith('0x'), 'complete transaction bytes required')
    need(isinstance(transaction, str) and transaction.startswith('0x') and len(transaction) == 66 and
         len(bytes.fromhex(transaction[2:])) == 32, 'complete transaction hash required')
    raw_hash = hashlib.sha256(bytes.fromhex(raw[2:])).hexdigest()
    need(len(endpoints) == 2 and len(set(endpoints)) == 2, 'two distinct confirmation endpoints required')
    deadline = clock()+timeout
    events, previous, attempts = [], [None, None], [0, 0]

    def emit(kind, peer, **fields):
        need(len(events) < 256, 'confirmation observation budget exceeded')
        row = {'event': kind, 'peer': peer, 'transaction': transaction,
               'raw_sha256': raw_hash, **fields}
        events.append(row)
        if event is not None:
            event(dict(row))

    def submit(peer):
        endpoint = endpoints[peer]
        pending = rpc(endpoint, 'eth_getTransactionByHash', transaction)
        if pending is not None:
            need(isinstance(pending, dict) and pending.get('hash') == transaction, 'foreign pending transaction')
            if pending.get('blockHash') is None:
                return
        attempts[peer] += 1
        try:
            need(rpc(endpoint, 'eth_sendRawTransaction', raw) == transaction, 'submission hash changed')
            emit('submitted' if attempts[peer] == 1 else 'resubmitted', peer)
        except ValueError as exc:
            error = exc.args[0] if exc.args else None
            if not (isinstance(error, dict) and type(error.get('code')) is int and
                    any(word in error.get('message', '').lower() for word in ('nonce', 'already known'))):
                raise
            present = candidate(rpc, endpoint, transaction)
            pending = rpc(endpoint, 'eth_getTransactionByHash', transaction)
            need(present is not None or (isinstance(pending, dict) and pending.get('hash') == transaction and
                 pending.get('blockHash') is None), 'unexplained nonce/known-transaction rejection: '+str(error))
            emit('submission-raced-presence', peer, error=error)

    while clock() < deadline:
        need(signed['raw'] == raw and signed['transaction'] == transaction, 'confirmation changed signed transaction')
        values = []
        for peer, endpoint in enumerate(endpoints):
            value = candidate(rpc, endpoint, transaction)
            block_hash = value['block']['hash'] if value is not None else None
            if previous[peer] is not None and previous[peer] != block_hash:
                emit('orphaned', peer, block_hash=previous[peer], replacement=block_hash)
            if block_hash is not None and previous[peer] != block_hash:
                emit('included', peer, block_hash=block_hash)
            previous[peer] = block_hash
            if value is None:
                submit(peer)
            values.append(value)
        if all(values) and values[0]['receipt'] == values[1]['receipt']:
            fence = finality(values)
            if fence is not None:
                need(isinstance(fence, dict) and fence.get('confirmed') is True, 'invalid confirmation finality fence')
                peers = [readback(endpoint, signed) for endpoint in endpoints]
                need(all(peers) and peers[0] == peers[1], 'finalized peer readbacks disagree')
                need(all(peer['receipt'] == values[i]['receipt'] for i, peer in enumerate(peers)),
                     'finalized receipt changed during readback')
                for peer, value in enumerate(values):
                    emit('finalized', peer, block_hash=value['block']['hash'])
                return {'peers': peers, 'confirmation': {'schema': 1, 'transaction': transaction,
                        'raw_sha256': raw_hash, 'events': events, 'finality': fence}}
        sleep(interval)
    raise TimeoutError('complete signed transaction did not reach matching canonical finality: '+transaction)
