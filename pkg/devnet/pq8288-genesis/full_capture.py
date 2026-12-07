#!/usr/bin/env python3
"""Verify retained aggregate proofs and finalized receipts on real Docker peers."""
import argparse
import base64
import calendar
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

import full_network as network
import verify


def service_proof_receipt(root, campaign, proof_sha256, claim_count, block_timestamp):
    selected = network.proving.record(campaign)
    if selected is None:
        raise ValueError('independent aggregation service is not selected')
    container = network.compose(root, 'ps', '-q', 'pq-aggregator').strip()
    if not container:
        raise ValueError('independent aggregation service container is missing')
    info = json.loads(network.docker('inspect', container))[0]
    state = info['State']
    if not state['Running'] or state['OOMKilled'] or info['Image'] != selected['image']['id']:
        raise ValueError('actual aggregation service image or runtime state differs')
    started = calendar.timegm(time.strptime(state['StartedAt'][:19], '%Y-%m-%dT%H:%M:%S'))
    if block_timestamp <= started:
        raise ValueError('historical block does not qualify current-service generation')
    matching = []
    for line in network.docker('logs', '--tail', '5000', container).splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if (isinstance(event, dict) and event.get('msg') == 'PQ8288 proof generated'
                and event.get('proof_sha256') == proof_sha256 and event.get('claim_count') == claim_count
                and event.get('worker_sha256') == selected['worker_sha256']):
            matching.append(event)
    if not matching:
        raise ValueError('canonical proof has no matching current-service generation receipt')
    return {'container': container, 'image': info['Image'], 'started_at': state['StartedAt'],
            'proof_sha256': proof_sha256, 'claim_count': claim_count, 'generation_receipt': matching[-1]}


def check_sdk(image, proof, claims, expected='valid'):
    job = {'Version': 2, 'Action': 'verify', 'Proof': base64.b64encode(proof).decode(),
           'Claims': [{'Key': list(key), 'Message': list(message)} for message, key in claims]}
    result = subprocess.run(['docker', 'run', '--rm', '-i', '--network', 'none', '--entrypoint',
                             'pq8288-worker', image, '--serve-one'], input=json.dumps(job),
                            text=True, capture_output=True, timeout=120)
    if result.returncode or len(result.stdout) > 2 << 20:
        raise ValueError('isolated native SDK verification process failed')
    value = json.loads(result.stdout)
    if value.get('Version') != 2 or value.get('Status') != expected or value.get('LeanVMRevision') != '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b':
        raise ValueError('genuine SDK verification/control result differs')


def check_application_state(node, block, transactions):
    # The fixed workload publishes the expected slot after each transaction.
    # If a block contains successive calls to one app, compare its final call,
    # at that historical block rather than the later head.
    expected = {}
    for tx_id in block['transactions']:
        transaction = transactions[tx_id]
        expected[transaction['app']] = transaction['expected_storage_value']
    observed = {}
    for app, wanted in expected.items():
        actual = network.rpc(node, 'eth_getStorageAt', [app, '0x0', block['number']])
        if int(actual, 16) != int(wanted, 16):
            raise ValueError('historical application storage differs from frozen workload')
        observed[app] = actual
    return observed


def capture_service_status(root, campaign, require_service_proving):
    # Historical verification uses the independent local EL verifier. Only
    # transport availability is optional; deployment/SDK identity is not.
    network.proving.record(campaign)
    try:
        service = network.proving.status(root, campaign)
    except OSError:
        if require_service_proving:
            raise ValueError('independent aggregation service is unavailable')
        return {'status': 'unavailable'}
    if require_service_proving and (service is None or service['proofRequests'] == 0 or service['completedProofs'] == 0):
        raise ValueError('the configured independent service has not completed real proof generation since startup')
    return service


def capture(root, transaction_id, require_service_proving=False):
    campaign = network.metadata(root)
    service = capture_service_status(root, campaign, require_service_proving)
    spec = network.rest(1, '/eth/v1/config/spec')['data']
    if spec.get('CONSENSUS_PROFILE') != campaign['profile']:
        raise ValueError('live consensus profile differs from the frozen campaign')
    genesis_time = int(network.rest(1, '/eth/v1/beacon/genesis')['data']['genesis_time'])
    epoch_seconds = int(spec['SLOTS_PER_EPOCH'])*int(spec['SECONDS_PER_SLOT'])
    latest_start = campaign.get('restarted_at', campaign['started_at'])
    minimum_epoch = max(1, (latest_start-genesis_time)//epoch_seconds+2)
    for index in range(1, 4 if campaign['observer'] else 3):
        for kind in ['cl']+(['vc'] if index <= 2 else []):
            container = network.compose(root, 'ps', '-q', f'{kind}-{index}').strip()
            info = json.loads(network.docker('inspect', container))[0]
            args = info['Config']['Cmd']
            if not info['State']['Running'] or args[args.index('--pq-aggregate-transport')+1] != campaign['transport']:
                raise ValueError('actual container transport differs from the campaign')
            if '--allow-unbound-pq-devnet-leaf-indices' in args:
                raise ValueError('unsafe leaf-index exception is enabled')
            if campaign['phase'] != 'running-initial' and any(flag in args for flag in ['--init-slashing-protection', '--initialize-unused-pq-keys']):
                raise ValueError('resumed signer is using first-use initialization')
    transactions = {tx['id']: tx for tx in json.loads((root/'bootstrap/transactions.json').read_text())}
    if transaction_id not in transactions:
        raise ValueError('transaction does not belong to the frozen campaign')
    secret = bytes.fromhex((root/'jwt.hex').read_text().strip())
    observations = []
    sdk_checked = set()
    for index in range(1, 4 if campaign['observer'] else 3):
        receipt = network.rpc(index, 'eth_getTransactionReceipt', [transaction_id])
        if receipt is None or receipt['status'] != '0x1':
            raise ValueError(f'EL{index} has no successful receipt')
        block = network.rpc(index, 'eth_getBlockByNumber', [receipt['blockNumber'], False])
        finalized = network.rpc(index, 'eth_getBlockByNumber', ['finalized', False])
        if block['hash'] != receipt['blockHash'] or int(finalized['number'], 16) < int(block['number'], 16):
            raise ValueError('receipt is not canonical and finalized')
        verify.check_header(block)
        bodies = verify.rpc(f'http://127.0.0.1:{49002+network.PORT_OFFSET+(index-1)*10}', 'engine_getPayloadBodiesByHashV3',
                            [[block['hash']]], verify.jwt(secret))
        if len(bodies) != 1 or bodies[0] is None:
            raise ValueError('retained Engine proof body missing')
        body = bodies[0]
        verify.check_transactions_root(block['transactionsRoot'], body['transactions'])
        proof = verify.data(body['dependencyProof'])
        if not proof or len(proof) > 1 << 20 or '0x'+verify.digest(proof).hex() != block['dependencyProofHash']:
            raise ValueError('aggregate proof commitment differs')
        if len(block['transactions']) != len(body['transactions']):
            raise ValueError('RPC transaction inventory differs from Engine body')
        claims = set()
        for tx_id, stripped in zip(block['transactions'], body['transactions'], strict=True):
            original = transactions.get(tx_id)
            if original is None:
                raise ValueError('block includes a transaction outside the frozen workload')
            tx_claims, _ = verify.check_transaction(original['raw'], stripped, tx_id)
            claims.update(tx_claims)
        application_storage = check_application_state(index, block, transactions)
        claims = sorted(claims)
        if '0x'+verify.digest(b''.join(message+key for message, key in claims)).hex() != block['blockDepsHash']:
            raise ValueError('independent aggregate dependency commitment differs')
        proof_sha = hashlib.sha256(proof).hexdigest()
        if proof_sha not in sdk_checked:
            check_sdk(campaign['el']['id'], proof, claims)
            check_sdk(campaign['el']['id'], bytes([proof[0] ^ 1])+proof[1:], claims, 'invalid')
            changed = [(bytes([claims[0][0][0] ^ 1])+claims[0][0][1:], claims[0][1])] + claims[1:]
            check_sdk(campaign['el']['id'], proof, changed, 'invalid')
            sdk_checked.add(proof_sha)
        syncing = network.rest(index, '/eth/v1/node/syncing')['data']
        checkpoint = network.rest(index, '/eth/v1/beacon/states/head/finality_checkpoints')
        if syncing['is_syncing'] or syncing['is_optimistic'] or syncing['el_offline'] or checkpoint['execution_optimistic']:
            raise ValueError('CL/EL is not fully verified and online')
        if int(checkpoint['data']['finalized']['epoch']) < minimum_epoch:
            raise ValueError(f'fresh post-restart finality has not reached epoch {minimum_epoch}')
        observations.append({'node': index, 'block': block, 'receipt': receipt, 'finalized_el': finalized['hash'],
                             'finalized_cl': checkpoint['data']['finalized'], 'proof_bytes': len(proof),
                             'proof_sha256': proof_sha, 'claim_count': len(claims), 'sdk_status': 'valid',
                             'corrupted_proof_status': 'invalid', 'changed_claim_status': 'invalid',
                             'application_storage': application_storage})
    if len({item['block']['hash'] for item in observations}) != 1 or len({item['proof_sha256'] for item in observations}) != 1:
        raise ValueError('peers disagree on the canonical proof-bearing block')
    result = {'profile': campaign['profile'], 'transport': campaign['transport'], 'time': int(time.time()),
              'transaction': transaction_id, 'minimum_fresh_finalized_epoch': minimum_epoch, 'observations': observations}
    if service is not None:
        result['independent_aggregation_service'] = service
    if require_service_proving:
        result['independent_service_generation'] = service_proof_receipt(
            root, campaign, observations[0]['proof_sha256'], observations[0]['claim_count'],
            int(observations[0]['block']['timestamp'], 16))
    destination = root/'captures'/f'proof-{campaign["transport"]}-{time.time_ns()}.json'
    network.write_json(destination, result, True)
    print(json.dumps({'capture': str(destination), 'peers': len(observations),
                      'proof_bytes': observations[0]['proof_bytes'], 'claims': observations[0]['claim_count']}), flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', required=True, type=lambda p: Path(p).resolve(strict=True))
    parser.add_argument('--transaction', required=True)
    parser.add_argument('--require-service-proving', action='store_true',
                        help='require successful generation in the current independent service instance')
    args = parser.parse_args()
    os.umask(0o077)
    capture(args.root, args.transaction, args.require_service_proving)
