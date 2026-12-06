#!/usr/bin/env python3
"""Qualify real EL processes with an explicit Engine-driven consensus harness.

This is an EL integration devnet, not BLS/PQ consensus-finality qualification.
Every process/database belongs to a newly created campaign; artifacts survive.
"""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import signal
import socket
import subprocess
import sys
import time
import urllib.error

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'pq8288-genesis'))
import verify
import rlp
from trie import HexaryTrie


def require(condition, message):
    if not condition:
        raise ValueError(message)


def wait(action, description, timeout=90):
    deadline = time.monotonic() + timeout
    last = None
    while time.monotonic() < deadline:
        try:
            result = action()
            if result:
                return result
        except (OSError, ValueError, urllib.error.URLError) as error:
            last = str(error)
        time.sleep(.2)
    raise TimeoutError(description + ': ' + str(last))


def identity(raw):
    fields = rlp.decode(verify.data(raw)[1:])
    require(len(fields) == 7 and isinstance(fields[1], list), 'not keyed PROOF wire')
    elided = copy.deepcopy(fields)
    digests = []
    for frame in elided[4]:
        if frame[0] != b'\x03':
            continue
        data = frame[5]
        claim, proof = data[:64], data[64:]
        require(len(claim) == 64, 'short claim')
        digest = verify.digest(proof)
        digests.append(digest)
        frame[5] = [claim, len(proof)] + ([digest] if int.from_bytes(frame[1], 'big') & 8 else [])
    signing = verify.digest(b'\x06' + rlp.encode(elided))
    return '0x' + verify.digest(b'\x06' + rlp.encode([signing, verify.digest(b''.join(digests))])).hex()


def check_header(block):
    names = ['parentHash', 'sha3Uncles', 'miner', 'stateRoot', 'transactionsRoot', 'receiptsRoot',
             'logsBloom', 'difficulty', 'number', 'gasLimit', 'gasUsed', 'timestamp', 'extraData',
             'mixHash', 'nonce', 'baseFeePerGas', 'withdrawalsRoot', 'blobGasUsed', 'excessBlobGas',
             'parentBeaconBlockRoot', 'requestsHash', 'blockAccessListHash', 'slotNumber']
    quantities = {'difficulty', 'number', 'gasLimit', 'gasUsed', 'timestamp', 'baseFeePerGas',
                  'blobGasUsed', 'excessBlobGas', 'slotNumber'}
    fields = [int(block[name], 16) if name in quantities else verify.data(block[name]) for name in names]
    require('0x' + verify.digest(rlp.encode(fields)).hex() == block['hash'], 'independent header hash mismatch')


class Network:
    def __init__(self, root, binary, bootstrap, port):
        self.root, self.binary, self.bootstrap, self.port = root, binary, bootstrap, port
        self.secret = os.urandom(32)
        self.jwt = root / 'jwt.hex'
        self.jwt.write_text(self.secret.hex())
        self.jwt.chmod(0o600)
        self.processes, self.logs, self.attempts = {}, [], {}

    def rpc(self, index, method, params):
        return verify.rpc(f'http://127.0.0.1:{self.port + index * 10}', method, params)

    def engine(self, index, method, params):
        return verify.rpc(f'http://127.0.0.1:{self.port + index * 10 + 1}', method, params, verify.jwt(self.secret))

    def start(self, index):
        self.attempts[index] = self.attempts.get(index, 0) + 1
        log = (self.root / f'el-{index}-{self.attempts[index]}.log').open('x')
        self.logs.append(log)
        port = self.port + index * 10
        args = [str(self.binary), '--datadir', str(self.root / f'el-{index}'),
                '--override.genesis', str(self.bootstrap / 'el-genesis.json'), '--networkid', '1337',
                '--http.addr', '127.0.0.1', '--http.port', str(port), '--http.api', 'eth,net,web3,txpool,admin',
                '--rpc.rate_limit', '0', '--authrpc.addr', '127.0.0.1', '--authrpc.port', str(port+1),
                '--authrpc.jwtsecret', str(self.jwt), '--port', str(port+2), '--discovery.port', str(port+3),
                '--nat', 'extip:127.0.0.1', '--bootnodes', '', '--maxpeers', '4', '--syncmode', 'full', '--gcmode', 'archive']
        self.processes[index] = subprocess.Popen(args, stdout=log, stderr=subprocess.STDOUT,
                                                 env={**os.environ, 'GOMAXPROCS': '2'})
        wait(lambda: self.rpc(index, 'eth_chainId', []) == '0x539', f'EL{index} startup')

    def stop(self, index):
        process = self.processes.pop(index)
        process.send_signal(signal.SIGINT)
        process.wait(timeout=60)
        require(process.returncode == 0, f'EL{index} did not stop cleanly: {process.returncode}')

    def connect(self, index, target):
        enode = self.rpc(target, 'admin_nodeInfo', [])['enode']
        self.rpc(index, 'admin_addPeer', [enode])
        wait(lambda: int(self.rpc(index, 'net_peerCount', []), 16) > 0, 'actual encrypted EL peer')


def run(root, binary, bootstrap, port):
    for i in range(1, 4):
        for delta in range(4):
            with socket.socket() as check:
                check.bind(('127.0.0.1', port+i*10+delta))
    root.mkdir(mode=0o700)
    manifest = json.loads((bootstrap/'manifest.json').read_text())
    rows = json.loads((bootstrap/'transactions.json').read_text())
    report = {'scope': 'real native EL processes with Engine-driven consensus harness',
              'real_consensus_finality_claimed': False, 'binary_sha256': hashlib.sha256(binary.read_bytes()).hexdigest(),
              'manifest': manifest, 'blocks': [], 'rejected': [], 'completed': False}
    network = Network(root, binary, bootstrap, port)
    baseline_receipts = {}

    def readback(index, row, number):
        receipt = network.rpc(index, 'eth_getTransactionReceipt', [row['id']])
        require(receipt is not None, 'canonical receipt missing')
        canonical = network.rpc(index, 'eth_getBlockByNumber', [hex(number), False])
        require(receipt['blockHash'] == canonical['hash'], 'receipt refers to another block')
        check_header(canonical)
        trie = HexaryTrie({})
        trie[rlp.encode(0)] = verify.data(row['raw'])
        require(trie.root_hash.hex() == canonical['transactionsRoot'][2:], 'transaction trie does not commit to actual wire')
        require(int(network.rpc(index, 'eth_getStorageAt', [manifest['app'], '0x0', hex(number)]), 16) == row['app_value'], 'historical application state/ASSERT rollback differs')
        frames = rlp.decode(verify.data(row['raw'])[1:])[4]
        results = receipt['frameResults']
        require(len(results) == len(frames), 'missing frame receipt')
        expected_proof_gas = 3100 if row['name'] == 'secp-legacy' else 7000 if row['name'] == 'p256' else 13300
        require(int(results[0]['gasUsed'], 16) == expected_proof_gas, 'protocol proof charge differs')
        first_assertion = next(i for i, frame in enumerate(frames) if frame[0] == b'\x04')
        require(int(results[first_assertion]['status'], 16) == row['assertion_status'], 'ASSERT status differs')
        if row['assertion_status'] == 0:
            require(results[-1]['status'] == '0x2' and int(results[-1]['gasUsed'], 16) == 0, 'remaining ASSERT was executed')
            require(not receipt.get('logs'), 'reverted execution body retained logs')
            require(all(int(result['stateGasUsed'], 16) == 0 for result in results[first_assertion-1:]), 'reverted body retained state gas')
        for key in row['keys'] or []:
            slot = verify.digest(verify.data(row['sender']).rjust(32, b'\x00')+int(key).to_bytes(32, 'big'))
            stored = network.rpc(index, 'eth_getStorageAt', ['0x8250968c12e01a19d6f667b9b2f3b3a4d0e51cb7', '0x'+slot.hex(), hex(number)])
            sequence = row['sequence']
            require(int(stored, 16) == min(sequence+1, 2**64-1), 'keyed nonce consumption differs')
        return receipt

    try:
        network.start(1)
        network.start(2)
        network.connect(1, 2)
        for i in [1, 2]:
            require(network.rpc(i, 'eth_getBlockByNumber', ['0x0', False])['hash'] == manifest['genesis_hash'], 'native genesis differs')
        head = manifest['genesis_hash']
        accepted = [row for row in rows if row['accepted']]
        for number, row in enumerate(accepted, 1):
            require(identity(row['raw']) == row['id'], 'independent official identifying hash differs')
            actual = network.rpc(1, 'eth_sendRawTransaction', [row['raw']])
            require(actual == row['id'], 'submission ID differs')
            wait(lambda: network.rpc(2, 'eth_getTransactionByHash', [actual]), 'peer transaction gossip')
            state = {'headBlockHash': head, 'safeBlockHash': head, 'finalizedBlockHash': head}
            parent = '0x' + number.to_bytes(32, 'big').hex()
            attrs = {'timestamp': hex(number), 'prevRandao': '0x'+'11'*32,
                     'suggestedFeeRecipient': '0x'+'00'*19+'ee', 'withdrawals': [],
                     'parentBeaconBlockRoot': parent, 'slotNumber': hex(number),
                     'targetGasLimit': hex(30000000)}
            response = network.engine(1, 'engine_forkchoiceUpdatedV4', [state, attrs])
            require(response['payloadStatus']['status'] == 'VALID', 'build forkchoice rejected')
            payload = network.engine(1, 'engine_getPayloadV6', [response['payloadId']])
            block = payload['executionPayload']
            require(block['transactions'] == [row['raw']], 'builder omitted/changed the selected transaction')
            for i in [1, 2]:
                status = network.engine(i, 'engine_newPayloadV5', [block, [], parent, payload['executionRequests']])
                require(status['status'] == 'VALID', 'actual payload import rejected: '+str(status))
                new = {k: block['blockHash'] for k in state}
                response = network.engine(i, 'engine_forkchoiceUpdatedV4', [new, None])
                require(response['payloadStatus']['status'] == 'VALID', 'canonical forkchoice rejected')
                receipt = readback(i, row, number)
                if i == 1:
                    baseline_receipts[actual] = receipt
                else:
                    require(receipt == baseline_receipts[actual], 'peer frame receipt differs')
                try:
                    network.rpc(i, 'eth_sendRawTransaction', [row['raw']])
                except ValueError:
                    pass
                else:
                    raise ValueError('included transaction replay accepted')
            head = block['blockHash']
            report['blocks'].append({'case': row['name'], 'number': number, 'hash': head, 'transaction': actual,
                                     'state_root': block['stateRoot'], 'app_value': row['app_value']})
            print(json.dumps({'included': row['name'], 'block': number, 'both_peers_verified': True}), flush=True)
        for row in rows:
            if row['accepted']:
                continue
            try:
                network.rpc(1, 'eth_sendRawTransaction', [row['raw']])
            except ValueError as error:
                report['rejected'].append({'case': row['name'], 'error': str(error)})
            else:
                raise ValueError('invalid workload admitted: '+row['name'])
        network.stop(2)
        network.start(2)
        network.connect(2, 1)
        for number, row in enumerate(accepted, 1):
            require(readback(2, row, number) == baseline_receipts[row['id']], 'receipt/history changed after disk restart')
        require(network.rpc(2, 'eth_getBlockByNumber', ['latest', False])['hash'] == head, 'restart changed head')
        report['disk_restart_receipts'] = len(accepted)
        network.start(3)
        network.connect(3, 1)
        state = {'headBlockHash': head, 'safeBlockHash': head, 'finalizedBlockHash': head}
        network.engine(3, 'engine_forkchoiceUpdatedV4', [state, None])
        wait(lambda: network.rpc(3, 'eth_getBlockByNumber', ['latest', False])['hash'] == head, 'empty observer history recovery', 180)
        for number, row in enumerate(accepted, 1):
            require(readback(3, row, number) == baseline_receipts[row['id']], 'cold observer receipt/history differs')
        report['cold_observer_receipts'] = len(accepted)
        report['completed'] = True
        report['baseline_receipts'] = baseline_receipts
    finally:
        errors = []
        for index in list(network.processes):
            try:
                network.stop(index)
            except Exception as error:
                errors.append(str(error))
        for log in network.logs:
            log.close()
        report['shutdown_errors'] = errors
        (root/'results.json').write_text(json.dumps(report, indent=2)+'\n')
        require(not errors, 'owned process shutdown failed: '+str(errors))
    print(json.dumps({'accepted': len(report['blocks']), 'rejected': len(report['rejected']), 'restart': True, 'cold_observer': True}), flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--bootstrap', type=Path, required=True)
    parser.add_argument('--port-base', type=int, default=52000)
    args = parser.parse_args()
    run(args.root.resolve(), args.binary.resolve(strict=True), args.bootstrap.resolve(strict=True), args.port_base)
