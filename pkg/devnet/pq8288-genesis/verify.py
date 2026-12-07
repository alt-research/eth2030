#!/usr/bin/env python3
"""Read-only acceptance of actual private PQ/8288 processes and retained proof.

Uses independent Python RLP/Keccak and the actual hash-pinned native worker.
No signature/proof fixture or mocked server is accepted as a live result.
"""
import argparse
import base64
import copy
import hashlib
import hmac
import json
from pathlib import Path
import subprocess
import time
import urllib.request

import rlp
from trie import HexaryTrie
from Crypto.Hash import keccak


def digest(value):
    return keccak.new(digest_bits=256, data=value).digest()


def data(value):
    if not isinstance(value, str) or not value.startswith('0x') or len(value) % 2:
        raise ValueError('expected hexadecimal DATA')
    return bytes.fromhex(value[2:])


def request(url, value=None, token=None):
    headers = {'Content-Type': 'application/json'}
    if token is not None:
        headers['Authorization'] = 'Bearer ' + token
    encoded = None if value is None else json.dumps(value).encode()
    with urllib.request.urlopen(urllib.request.Request(url, data=encoded, headers=headers), timeout=15) as response:
        raw = response.read((8 << 20) + 1)
    if len(raw) > 8 << 20:
        raise ValueError('response byte budget')
    return json.loads(raw)


def rpc(url, method, params, token=None):
    result = request(url, {'jsonrpc': '2.0', 'id': 1, 'method': method, 'params': params}, token)
    if result.get('error') is not None or 'result' not in result:
        raise ValueError(f'{method}: {result.get("error", "missing result")}')
    return result['result']


def jwt(secret):
    def encode(value):
        return base64.urlsafe_b64encode(json.dumps(value, separators=(',', ':')).encode()).rstrip(b'=')
    message = encode({'alg': 'HS256', 'typ': 'JWT'}) + b'.' + encode({'iat': int(time.time())})
    signature = base64.urlsafe_b64encode(hmac.new(secret, message, hashlib.sha256).digest()).rstrip(b'=')
    return (message + b'.' + signature).decode()


def check_header(block):
    fields = []
    names = ['parentHash', 'sha3Uncles', 'miner', 'stateRoot', 'transactionsRoot', 'receiptsRoot',
             'logsBloom', 'difficulty', 'number', 'gasLimit', 'gasUsed', 'timestamp', 'extraData',
             'mixHash', 'nonce', 'baseFeePerGas', 'withdrawalsRoot', 'blobGasUsed', 'excessBlobGas',
             'parentBeaconBlockRoot', 'requestsHash', 'blockAccessListHash', 'slotNumber',
             'dependencyProofHash', 'blockDepsHash']
    quantities = {'difficulty', 'number', 'gasLimit', 'gasUsed', 'timestamp', 'baseFeePerGas',
                  'blobGasUsed', 'excessBlobGas', 'slotNumber'}
    for name in names:
        fields.append(int(block[name], 16) if name in quantities else data(block[name]))
    if '0x' + digest(rlp.encode(fields)).hex() != block['hash']:
        raise ValueError('independent 25-field header hash mismatch')


def check_transactions_root(expected_root, transactions):
    # EIP-2718 trie values are the complete typed wire bytes carried by the
    # payload, including stripped encodings; signature-hash IDs are not values.
    trie = HexaryTrie({})
    for index, transaction in enumerate(transactions):
        wire = data(transaction)
        if not wire:
            raise ValueError('empty transaction wire value')
        trie[rlp.encode(index)] = wire
    if data(expected_root) != trie.root_hash:
        raise ValueError('independent transaction wire trie root mismatch')


def check_transaction(original, stripped, expected_id):
    complete = rlp.decode(data(original)[1:])
    if data(original)[0] != 6 or data(stripped)[0] != 6 or len(complete) != 6:
        raise ValueError('expected private six-field Frame transaction')
    canonical = copy.deepcopy(complete)
    frames = canonical[3]
    dependencies = []
    for frame in frames:
        if frame[0] != b'\x03':
            continue
        if frame[1] != b'' or frame[2] != bytes.fromhex('00' * 18 + '81a3') or len(frame[5]) != 64 + 7740:
            raise ValueError('unsupported bootstrap dependency declaration')
        key, message = frame[5][:32], frame[5][32:64]
        if key == bytes(32):
            raise ValueError('zero dependency key')
        frame[5] = [frame[5][:64], 7740]
        dependencies.append((key, message))
    encoded = b'\x06' + rlp.encode(canonical)
    signing = digest(encoded)
    if encoded != data(stripped) or '0x' + signing.hex() != expected_id or not dependencies:
        raise ValueError('stripped bytes or private signature-hash identity differ')
    claims = sorted({(signing if message == bytes(32) else message, key) for key, message in dependencies})
    return claims, digest(b''.join(message + key for message, key in claims))


def check_worker(binary, proof, claims, expected_sha256, expected_status='valid'):
    executable = Path(binary)
    if hashlib.sha256(executable.read_bytes()).hexdigest() != expected_sha256:
        raise ValueError('worker build receipt mismatch')
    job = {'Version': 2, 'Action': 'verify', 'Proof': base64.b64encode(proof).decode(),
           'Claims': [{'Key': list(key), 'Message': list(message)} for message, key in claims]}
    result = subprocess.run([str(executable), '--serve-one'], input=json.dumps(job).encode(),
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=120)
    if result.returncode != 0 or len(result.stdout) > 2 << 20:
        raise ValueError('actual native verifier failed locally')
    response = json.loads(result.stdout)
    if response.get('Version') != 2 or response.get('LeanVMRevision') != '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b' or response.get('Status') != expected_status:
        raise ValueError('actual SDK verification/control result differs')


def capture(root, transport, worker, worker_sha256):
    transaction = json.loads((root / 'bootstrap/transaction.json').read_text())
    secret = bytes.fromhex((root / 'jwt.hex').read_text().strip())
    records = json.loads((root / 'processes.json').read_text())
    for name in ['cl-1', 'cl-2', 'vc-1', 'vc-2']:
        record = records[name]
        arguments = record['argv']
        observed = subprocess.check_output(['ps', '-p', str(record['pid']), '-o', 'command='], text=True).strip()
        if observed != ' '.join(arguments) or arguments[arguments.index('--pq-aggregate-transport') + 1] != transport:
            raise ValueError('live process identity/transport differs: ' + name)
    observations = []
    for index in range(2):
        endpoint = f'http://127.0.0.1:{39001 + index * 10}'
        engine = f'http://127.0.0.1:{39002 + index * 10}'
        cl = f'http://127.0.0.1:{39152 + index * 100}'
        receipt = rpc(endpoint, 'eth_getTransactionReceipt', [transaction['id']])
        if receipt is None or receipt['status'] != '0x1':
            raise ValueError('PQ transaction is not successfully included')
        block = rpc(endpoint, 'eth_getBlockByNumber', [receipt['blockNumber'], False])
        finalized = rpc(endpoint, 'eth_getBlockByNumber', ['finalized', False])
        if block['hash'] != receipt['blockHash'] or int(finalized['number'], 16) < int(block['number'], 16):
            raise ValueError('PQ transaction is not canonical and finalized')
        check_header(block)
        bodies = rpc(engine, 'engine_getPayloadBodiesByHashV3', [[block['hash']]], jwt(secret))
        if len(bodies) != 1 or bodies[0] is None:
            raise ValueError('retained proof body unavailable')
        body = bodies[0]
        proof = data(body['dependencyProof'])
        if not proof or len(proof) > 1 << 20 or '0x' + digest(proof).hex() != block['dependencyProofHash']:
            raise ValueError('nonempty aggregate proof missing or commitment differs')
        if len(body['transactions']) != 1:
            raise ValueError('bootstrap block transaction count differs')
        claims, deps_hash = check_transaction(transaction['raw'], body['transactions'][0], transaction['id'])
        if '0x' + deps_hash.hex() != block['blockDepsHash']:
            raise ValueError('independent exact dependency commitment differs')
        check_worker(worker, proof, claims, worker_sha256)
        # Real-proof negative controls, independently of node acceptance.
        altered = bytes([proof[0] ^ 1]) + proof[1:]
        check_worker(worker, altered, claims, worker_sha256, 'invalid')
        changed_claim = [(bytes([claims[0][0][0] ^ 1]) + claims[0][0][1:], claims[0][1])] + claims[1:]
        check_worker(worker, proof, changed_claim, worker_sha256, 'invalid')
        if rpc(endpoint, 'eth_getTransactionCount', [transaction['sender'], 'latest']) != '0x1' or int(rpc(endpoint, 'eth_getStorageAt', [transaction['app'], '0x0', 'latest']), 16) != 7:
            raise ValueError('PQ account nonce/application state differs')
        syncing = request(cl + '/eth/v1/node/syncing')['data']
        checkpoints = request(cl + '/eth/v1/beacon/states/head/finality_checkpoints')
        if syncing['is_syncing'] or syncing['is_optimistic'] or syncing['el_offline'] or checkpoints['execution_optimistic']:
            raise ValueError('CL/EL is not fully verified and online')
        observation = {'node': index + 1, 'block': block, 'receipt': receipt,
                       'finalized_el': {'number': finalized['number'], 'hash': finalized['hash']},
                       'syncing': syncing, 'finalized_cl': checkpoints['data']['finalized'],
                       'proof_bytes': len(proof), 'proof_sha256': hashlib.sha256(proof).hexdigest(),
                       'claim_count': len(claims), 'sdk_status': 'valid',
                       'corrupted_proof_status': 'invalid', 'changed_claim_status': 'invalid'}
        observations.append(observation)
    if observations[0]['block']['hash'] != observations[1]['block']['hash'] or observations[0]['finalized_cl'] != observations[1]['finalized_cl'] or int(observations[0]['finalized_cl']['epoch']) == 0:
        raise ValueError('nodes lack common nonzero verified finality')
    # A restart must produce fresh finalized history, rather than merely expose
    # an already-finalized checkpoint retained from the preceding transport.
    started = max(records[name].get('started_at', 0) for name in records)
    genesis = request('http://127.0.0.1:39152/eth/v1/beacon/genesis')['data']
    genesis_time = int(genesis['genesis_time'])
    spec = request('http://127.0.0.1:39152/eth/v1/config/spec')['data']
    if spec['CONSENSUS_PROFILE'] != 'pq8288-87000095-sighash-v1':
        raise ValueError('CL is running another consensus profile')
    epoch_seconds = int(spec['SECONDS_PER_SLOT']) * int(spec['SLOTS_PER_EPOCH'])
    minimum_epoch = max(1, (started - genesis_time) // epoch_seconds + 2)
    if int(observations[0]['finalized_cl']['epoch']) < minimum_epoch:
        raise ValueError(f'fresh post-restart finality has not reached epoch {minimum_epoch}')
    result = {'transport': transport, 'time': int(time.time()), 'worker_sha256': worker_sha256,
              'minimum_fresh_finalized_epoch': minimum_epoch,
              'committee_rotation': spec['X_COMMITTEE_COUNTS'],
              'profile': 'pq8288-87000095-sighash-v1', 'observations': observations}
    destination = root / f'capture-{transport}-{int(time.time())}.json'
    destination.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'capture': str(destination), 'transport': transport,
                      'transaction': transaction['id'], 'proof_bytes': observations[0]['proof_bytes'],
                      'finalized_cl': observations[0]['finalized_cl']}))
    return result


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--transport', choices=['gossipsub', 'waggle', 'announce-pull'], required=True)
    parser.add_argument('--worker', required=True)
    parser.add_argument('--worker-sha256', required=True)
    args = parser.parse_args()
    capture(args.root, args.transport, args.worker, args.worker_sha256)
