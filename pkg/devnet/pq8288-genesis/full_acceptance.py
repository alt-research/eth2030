#!/usr/bin/env python3
"""Audit our frozen genesis-128 workload on all three live private peers."""
import argparse
import base64
from collections import Counter
import copy
import hashlib
import json
import os
from pathlib import Path
import time
import subprocess

import rlp

import full_capture as capture
import full_network as network
import verify


# Private pq-fe2a31bd-xmss-v1 fixed-width request layouts. These are not the
# separately versioned EIP-8483 registration layouts.
REQUEST_FIELDS = {
    7: ('validator_preregistrations', ('pubkey', 'withdrawal_credentials', 'vrf_root')),
    8: ('builder_preregistrations', ('pubkey', 'withdrawal_credentials')),
    9: ('voluntary_exits', ('pubkey',)),
}


def expected_requests(transactions):
    grouped = {}
    for transaction in transactions:
        for encoded in transaction['expected_requests']:
            raw = base64.b64decode(encoded, validate=True)
            if not raw or raw[0] not in REQUEST_FIELDS:
                raise ValueError('request does not belong to the selected private workload')
            width = 32*len(REQUEST_FIELDS[raw[0]][1])
            if len(raw) <= 1 or (len(raw)-1) % width:
                raise ValueError('private request payload has an invalid width')
            grouped.setdefault(raw[0], bytearray()).extend(raw[1:])
    return {tag: bytes(payload) for tag, payload in grouped.items()}


def check_envelope(block, envelope, expected):
    payload = envelope['payload']
    if payload['block_hash'] != block['hash']:
        raise ValueError('CL retained a different execution block')
    if verify.digest(verify.data(payload['dependency_proof'])) != verify.data(block['dependencyProofHash']):
        raise ValueError('CL retained a different aggregate proof')
    verify.check_transactions_root(block['transactionsRoot'], payload['transactions'])
    requests = envelope['execution_requests']
    actual = {}
    for tag, (name, fields) in REQUEST_FIELDS.items():
        if requests[name]:
            values = [verify.data(item[field]) for item in requests[name] for field in fields]
            if any(len(value) != 32 for value in values):
                raise ValueError('CL private request field width differs')
            actual[tag] = b''.join(values)
    if any(values for name, values in requests.items() if name not in {row[0] for row in REQUEST_FIELDS.values()}):
        raise ValueError('unexpected requests outside the frozen private workload')
    if actual != expected:
        raise ValueError('CL retained requests differ from frozen transaction outputs')
    commitments = [hashlib.sha256(bytes([tag])+expected[tag]).digest() for tag in sorted(expected)]
    if hashlib.sha256(b''.join(commitments)).digest() != verify.data(block['requestsHash']):
        raise ValueError('CL request bytes differ from the committed request hash')


def inline_statement(transaction):
    complete = rlp.decode(verify.data(transaction['raw'])[1:])
    canonical = copy.deepcopy(complete)
    signatures = []
    for frame in canonical[3]:
        if frame[0] != b'\x03':
            continue
        if not isinstance(frame[5], bytes) or len(frame[5]) != 64+7740:
            raise ValueError('inline witness is not the fixed private SPHINCS declaration')
        key, message, signature = frame[5][:32], frame[5][32:64], frame[5][64:]
        signatures.append((key, message, signature))
        frame[5] = [frame[5][:64], 7740]
    stripped = '0x'+(b'\x06'+rlp.encode(canonical)).hex()
    claims, _ = verify.check_transaction(transaction['raw'], stripped, transaction['id'])
    signing_hash = verify.data(transaction['id'])
    inputs = [{'Claim': {'Key': list(key), 'Message': list(signing_hash if message == bytes(32) else message)},
               'Signature': base64.b64encode(signature).decode()} for key, message, signature in signatures]
    return claims, inputs


def check_inline_block(root, campaign, block, transactions):
    """Keep strict aggregate capture strict; qualify full-witness fallback separately."""
    empty = '0x'+verify.digest(b'').hex()
    if block['dependencyProofHash'] != empty or block['blockDepsHash'] != empty:
        raise ValueError('inline-only fallback has nonempty aggregate commitments')
    secret = bytes.fromhex((root/'jwt.hex').read_text().strip())
    claims, signatures = set(), []
    originals = [transactions[tx_id] for tx_id in block['transactions']]
    for transaction in originals:
        current, inputs = inline_statement(transaction)
        claims.update(current)
        signatures.extend(inputs)
    for index in (1, 2, 3):
        canonical = network.rpc(index, 'eth_getBlockByNumber', [block['number'], False])
        finalized = network.rpc(index, 'eth_getBlockByNumber', ['finalized', False])
        if canonical['hash'] != block['hash'] or int(finalized['number'], 16) < int(block['number'], 16):
            raise ValueError('inline fallback is not canonical and finalized')
        body = verify.rpc(f'http://127.0.0.1:{49002+network.PORT_OFFSET+(index-1)*10}',
                          'engine_getPayloadBodiesByHashV3', [[block['hash']]], verify.jwt(secret))[0]
        if body is None or verify.data(body['dependencyProof']) or body['transactions'] != [row['raw'] for row in originals]:
            raise ValueError('inline fallback did not retain exact complete original witnesses')
        verify.check_header(canonical)
        verify.check_transactions_root(block['transactionsRoot'], body['transactions'])
        capture.check_application_state(index, canonical, transactions)
    # Prove public inline witnesses in an isolated local worker, then verify the
    # resulting exact statement. This is crypto evidence for those witnesses,
    # never a replacement for the block's deliberately empty aggregate.
    job = {'Version': 2, 'Action': 'prove', 'Signatures': signatures}
    run = subprocess.run(['docker', 'run', '--rm', '-i', '--network', 'none', '--entrypoint',
                          'pq8288-worker', campaign['el']['id'], '--serve-one'], input=json.dumps(job),
                         text=True, capture_output=True, timeout=120)
    if run.returncode or len(run.stdout) > 2 << 20:
        raise ValueError('isolated inline-witness native proving failed')
    response = json.loads(run.stdout)
    expected = [{'Key': list(key), 'Message': list(message)} for message, key in sorted(claims)]
    if (response.get('Version') != 2 or response.get('Status') != 'proved'
            or response.get('LeanVMRevision') != '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b'
            or response.get('Claims') != expected):
        raise ValueError('inline-witness native statement differs')
    proof = base64.b64decode(response['Proof'], validate=True)
    capture.check_sdk(campaign['el']['id'], proof, sorted(claims))
    capture.check_sdk(campaign['el']['id'], bytes([proof[0] ^ 1])+proof[1:], sorted(claims), 'invalid')
    changed = sorted(claims)
    changed[0] = (bytes([changed[0][0][0] ^ 1])+changed[0][0][1:], changed[0][1])
    capture.check_sdk(campaign['el']['id'], proof, changed, 'invalid')


def audit(root):
    campaign = network.metadata(root)
    receipt = json.loads((root/'bootstrap/receipt.json').read_text())
    if receipt['validator_count'] != 128 or not campaign.get('observer'):
        raise ValueError('this acceptance requires our genesis-128 campaign and a live observer')
    transactions = json.loads((root/'bootstrap/transactions.json').read_text())
    by_id = {row['id']: row for row in transactions}
    if len(by_id) != len(transactions):
        raise ValueError('duplicate frozen transaction IDs')
    blocks = {}
    for transaction in transactions:
        receipts = [network.rpc(index, 'eth_getTransactionReceipt', [transaction['id']]) for index in (1, 2, 3)]
        if any(row is None or row['status'] != '0x1' or row != receipts[0] for row in receipts):
            raise ValueError('three peers lack identical successful receipts')
        block_hash = receipts[0]['blockHash']
        if block_hash in blocks:
            continue
        block = network.rpc(1, 'eth_getBlockByHash', [block_hash, False])
        expected = expected_requests([by_id[tx_id] for tx_id in block['transactions']])
        slot = int(block['slotNumber'], 16)
        roots = []
        for index in (1, 2, 3):
            header = network.rest(index, f'/eth/v1/beacon/headers/{slot}')['data']
            if header['canonical'] is not True:
                raise ValueError('CL history contains a noncanonical workload slot')
            roots.append(header['root'])
            envelope = network.rest(index, f'/eth/v1/beacon/execution_payload_envelopes/{slot}')['data']['message']
            check_envelope(block, envelope, expected)
        if len(set(roots)) != 1:
            raise ValueError('CL peers disagree on retained canonical beacon roots')
        # One native positive/corrupt-proof/changed-claim set per unique block;
        # capture checks every transaction in it, each EL and fresh finality.
        if block['dependencyProofHash'] == '0x'+verify.digest(b'').hex():
            check_inline_block(root, campaign, block, by_id)
            representation = 'complete-inline-witnesses'
        else:
            capture.capture(root, transaction['id'])
            representation = 'on-chain-aggregate'
        blocks[block_hash] = {'number': block['number'], 'slot': slot, 'beacon_root': roots[0],
                              'representation': representation}
    nonces = Counter(row['sender'] for row in transactions)
    states = []
    for index in (1, 2, 3):
        for sender, expected in nonces.items():
            if int(network.rpc(index, 'eth_getTransactionCount', [sender, 'latest']), 16) != expected:
                raise ValueError('wallet nonce differs from complete frozen workload')
        validators = network.rest(index, '/eth/v1/beacon/states/finalized/validators')['data']
        if len(validators) != 128 or any(row['status'] != 'active_ongoing' or row['validator']['slashed'] for row in validators):
            raise ValueError('finalized genesis-128 validator inventory differs')
        states.append({'node': index, 'validators': 128, 'active_unslashed': True})
    result = {'profile': campaign['profile'], 'time': int(time.time()), 'receipts_per_peer': len(transactions),
              'peers': 3, 'wallet_nonces': dict(nonces), 'verified_workload_blocks': blocks, 'validators': states,
              'eligible_validator_exit': False,
              'request_scope': 'Private preregistrations and unknown-key exit bytes; eligible-validator exit requires the separate genesis-129 campaign.'}
    output = root/'captures'/f'full-acceptance-{time.time_ns()}.json'
    network.write_json(output, result, exclusive=True)
    return {'capture': str(output), 'receipts_per_peer': len(transactions),
            'block_representations': dict(Counter(row['representation'] for row in blocks.values()))}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', required=True, type=lambda value: Path(value).resolve(strict=True))
    args = parser.parse_args()
    os.umask(0o077)
    print(json.dumps(audit(args.root)), flush=True)
