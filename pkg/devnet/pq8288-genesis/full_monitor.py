#!/usr/bin/env python3
"""Append public network samples and execute the frozen nonce-ordered workload."""
import argparse
import json
import os
from pathlib import Path
import time

import rlp
import full_network as network
import verify


def next_transactions(transactions, nonces, receipts, exit_index, epoch, eligible_epoch):
    """At most one current-nonce transaction per wallet; hold eligible exit."""
    chosen = {}
    for index, transaction in enumerate(transactions):
        if transaction['id'] in receipts or (index == exit_index and epoch < eligible_epoch):
            continue
        sender = transaction['sender']
        nonce = int.from_bytes(rlp.decode(verify.data(transaction['raw'])[1:])[1], 'big')
        if sender not in chosen and nonce == nonces[sender]:
            chosen[sender] = (index, transaction)
    return list(chosen.values())


def submit_current_transaction(target, transaction, expected_nonce):
    """Reconcile a proven nonce race without counting it as admission/receipt."""
    known = network.rpc(target, 'eth_getTransactionByHash', [transaction['id']])
    if known is not None:
        if known.get('hash') != transaction['id']:
            raise ValueError('transaction lookup changed the frozen private transaction ID')
        return {'status': 'known'}
    params = [transaction['sender'], 'latest']
    observed = int(network.rpc(target, 'eth_getTransactionCount', params), 16)
    if observed != expected_nonce:
        return {'status': 'deferred', 'expected_nonce': expected_nonce, 'observed_nonce': observed}
    try:
        accepted = network.rpc(target, 'eth_sendRawTransaction', [transaction['raw']])
    except ValueError as error:
        # An import/reorg can occur after the preceding read. Re-read only for
        # this exact rejection; unchanged state and every other failure remain
        # errors. Complete acceptance still requires every frozen receipt.
        if 'Frame public nonce must match the current sender nonce' not in str(error):
            raise
        observed = int(network.rpc(target, 'eth_getTransactionCount', params), 16)
        if observed == expected_nonce:
            raise
        return {'status': 'deferred', 'expected_nonce': expected_nonce, 'observed_nonce': observed}
    if accepted != transaction['id']:
        raise ValueError('submission changed the frozen private transaction ID')
    return {'status': 'submitted', 'id': accepted}


def monitor(root, duration, interval):
    network.metadata(root)
    transactions = json.loads((root/'bootstrap/transactions.json').read_text())
    receipt = json.loads((root/'bootstrap/receipt.json').read_text())
    spec = network.rest(1, '/eth/v1/config/spec')['data']
    exit_index = receipt.get('exit_transaction_index', -1)
    eligible_epoch = int(spec['SHARD_COMMITTEE_PERIOD'])
    destination = root/'captures'/f'monitor-{time.time_ns()}.jsonl'
    deadline = time.monotonic()+duration
    with destination.open('x') as output:
        while time.monotonic() < deadline:
            sample = {'time': int(time.time()), 'receipts': {}, 'submitted': [], 'admission_deferred': []}
            try:
                sample['status'] = network.status(root)
                nodes = sample['status']['nodes']
                epoch = min(int(node['syncing']['head_slot'])//int(spec['SLOTS_PER_EPOCH']) for node in nodes)
                for transaction in transactions:
                    result = network.rpc(1, 'eth_getTransactionReceipt', [transaction['id']])
                    if result is not None:
                        if result['status'] != '0x1':
                            raise ValueError('workload execution reverted: '+transaction['id'])
                        sample['receipts'][transaction['id']] = {'block': result['blockHash'], 'number': result['blockNumber']}
                nonces = {sender: int(network.rpc(1, 'eth_getTransactionCount', [sender, 'latest']), 16)
                          for sender in {tx['sender'] for tx in transactions}}
                limit = network.metadata(root).get('workload_limit', len(transactions))
                if type(limit) is not int or not 0 <= limit <= len(transactions):
                    raise ValueError('invalid frozen workload admission limit')
                for index, transaction in next_transactions(transactions[:limit], nonces, sample['receipts'], exit_index, epoch, eligible_epoch):
                    if index == exit_index:
                        validator = network.rest(1, f'/eth/v1/beacon/states/head/validators/{receipt["exit_validator_index"]}')['data']
                        if validator['status'] != 'active_ongoing' or int(validator['validator']['activation_epoch'])+eligible_epoch > epoch:
                            raise ValueError('exit-only validator is not actually eligible')
                    target = 1+index%2
                    result = submit_current_transaction(target, transaction, nonces[transaction['sender']])
                    if result['status'] == 'submitted':
                        sample['submitted'].append({'index': index, 'id': result['id']})
                    elif result['status'] == 'deferred':
                        sample['admission_deferred'].append({'index': index, 'id': transaction['id'], **result})
                sample['wallet_nonces'] = nonces
                if exit_index >= 0:
                    sample['exit_validator'] = network.rest(1, f'/eth/v1/beacon/states/head/validators/{receipt["exit_validator_index"]}')['data']
            except Exception as error:
                sample['error'] = f'{type(error).__name__}: {error}'
            output.write(json.dumps(sample)+'\n')
            output.flush()
            time.sleep(min(interval, max(0, deadline-time.monotonic())))
    print(json.dumps({'monitor': str(destination)}), flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', required=True, type=lambda p: Path(p).resolve(strict=True))
    parser.add_argument('--duration', type=int, default=7200)
    parser.add_argument('--interval', type=int, default=6)
    args = parser.parse_args()
    if args.duration <= 0 or args.interval <= 0:
        parser.error('duration and interval must be positive')
    os.umask(0o077)
    monitor(args.root, args.duration, args.interval)
