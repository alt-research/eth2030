#!/usr/bin/env python3
"""Read-only audit of a real nonempty mode5 block on our independent devnet.

Checks unchanged opaque transaction bytes, witness-bound IDs, the private SDK022
statement, header/MPT commitments and real SDK proof/signature verification.
No fixture, prover performance target, dummy proof or mocked endpoint can pass
this live path. Requires the pinned Python environment and reference module.
"""
import argparse
import base64
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import urllib.request

import rlp
import native_network as native
import verify


def transaction_statement(raw):
    if not raw or raw[0] != 6:
        return None
    fields = rlp.decode(raw[1:])
    if len(fields) != 7:
        raise ValueError('current native genesis requires reserved/keyed nonce_keys')
    canonical = copy.deepcopy(fields)
    digests, dependencies = bytearray(), []
    for frame in canonical[4]:
        if len(frame) != 6:
            raise ValueError('native six-field frame required')
        mode = int.from_bytes(frame[0], 'big')
        if mode == 3:
            if not isinstance(frame[5], bytes) or len(frame[5]) < 64:
                raise ValueError('inline latest PROOF data required')
            data = frame[5]
            proof_hash = verify.digest(data[64:])
            digests.extend(proof_hash)
            frame[5] = [data[:64], len(data)-64]
            if int.from_bytes(frame[1], 'big') & 8:
                frame[5].append(proof_hash)
        if mode == 5:
            data = frame[5]
            if not isinstance(data, bytes) or not data or len(data) % 96:
                raise ValueError('mode5 triple shape differs')
            for start in range(0, len(data), 96):
                triple = data[start:start+96]
                if triple[:32] != bytes(31)+b'\x10':
                    raise ValueError('reserved/unknown dependency scheme')
                dependencies.append((triple[64:96], triple[32:64]))
    signing = verify.digest(b'\x06'+rlp.encode(canonical))
    identity = verify.digest(b'\x06'+rlp.encode([signing, verify.digest(digests)]))
    return {'id': '0x'+identity.hex(), 'signature_hash': '0x'+signing.hex(),
            'claims': [(key, signing if message == bytes(32) else message) for key, message in dependencies]}


def dependency_digest(claims):
    ordered = sorted(set(claims))
    return ordered, verify.digest(b''.join(key+message for key, message in ordered))


def worker(value, job, expected):
    result = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '-i', '--entrypoint',
                             '/usr/local/bin/eth2030-dependency8288-worker', value['el']['id'], '--serve-one'],
                            input=json.dumps(job), capture_output=True, text=True, timeout=180)
    if result.returncode:
        raise ValueError('real pinned native worker failed; retain operator logs')
    response = json.loads(result.stdout)
    if (response.get('Version') != 3 or response.get('ProofProtocol') != 5
            or response.get('LeanVMRevision') != native.SDK or response.get('Profile') != native.EL_PROFILE
            or response.get('Status') != expected or response.get('VerifyingKey') != list(verify.data(value['verifying_key']))):
        raise ValueError('real SDK response or expected verification result differs')
    return response



def merkleize(chunks):
    width = 1
    while width < len(chunks):
        width *= 2
    nodes = list(chunks)+[bytes(32)]*(width-len(chunks))
    while len(nodes) > 1:
        nodes = [hashlib.sha256(nodes[i]+nodes[i+1]).digest() for i in range(0, len(nodes), 2)]
    return nodes[0]


def header_message_root(message):
    chunks = [int(message[name]).to_bytes(8, 'little')+bytes(24) for name in ['slot', 'proposer_index']]
    chunks += [verify.data(message[name]) for name in ['parent_root', 'state_root', 'body_root']]
    if any(len(chunk) != 32 for chunk in chunks):
        raise ValueError('header roots must be32 bytes')
    return merkleize(chunks)


def verify_beacon_proposer(root, value, slot):
    response = native.rest(value, 1, '/eth/v1/beacon/headers/'+str(slot))
    header = response['data']
    if response.get('execution_optimistic') or not header['canonical']:
        raise ValueError('canonical nonoptimistic signed beacon header required')
    message, signature = header['header']['message'], verify.data(header['header']['signature'])
    message_root = header_message_root(message)
    if '0x'+message_root.hex() != header['root'] or len(signature) != 1556 or not any(signature):
        raise ValueError('actual signed native beacon header root/signature differs')
    peer = native.rest(value, 2, '/eth/v1/beacon/headers/'+header['root'])
    if peer.get('execution_optimistic') or peer['data']['root'] != header['root']:
        raise ValueError('both CLs must retain the same nonoptimistic beacon block')
    state = native.rest(value, 1, '/eth/v2/debug/beacon/states/'+message['state_root'])['data']
    key = verify.data(state['validators'][int(message['proposer_index'])]['pubkey'])
    if len(key) == 48 and key[:16] == bytes(16):
        key = key[16:]
    if len(key) != 32:
        raise ValueError('native proposer key must be32 bytes')
    fork = verify.data(state['fork']['current_version'])
    if len(fork) != 4:
        raise ValueError('fork version length differs')
    fork_root = hashlib.sha256(fork+bytes(28)+verify.data(value['genesis_validators_root'])).digest()
    signing = hashlib.sha256(message_root+bytes(4)+fork_root[:28]).digest()
    leaf = int.from_bytes(signature[:4], 'little')
    job = {'Version': 3, 'Action': 'verify_xmss', 'Xmss': {'Key': list(key), 'Message': list(signing),
           'Signature': base64.b64encode(signature).decode(), 'ExpectedLeaf': leaf}}
    worker(value, job, 'valid')
    job['Xmss']['Message'][0] ^= 1
    worker(value, job, 'invalid')
    return {'beacon_root': header['root'], 'slot': int(message['slot']), 'proposer': int(message['proposer_index']),
            'signature_bytes': len(signature), 'carried_leaf': leaf, 'real_sdk_xmss_verified': True,
            'changed_signed_message_rejected': True, 'both_cl_clients_retain_same_block': True}


def audit(root, block_hash):
    value = native.metadata(root)
    if len(verify.data(block_hash)) != 32:
        raise ValueError('exact execution block hash required')
    block = native.rpc(value, 1, 'eth_getBlockByHash', [block_hash, False])
    if not block or block['hash'] != block_hash or int(block['number'], 16) == 0:
        raise ValueError('actual non-genesis block required')
    verify.check_header(block)
    for index in [1, 2]:
        canonical = native.rpc(value, index, 'eth_getBlockByNumber', [block['number'], False])
        if not canonical or canonical['hash'] != block_hash:
            raise ValueError('both execution clients must confirm canonical inclusion')
    engine = f'http://127.0.0.1:{50002+value["port_offset"]}'
    bodies = verify.rpc(engine, 'engine_getPayloadBodiesByHashV3', [[block_hash]],
                        verify.jwt(verify.data('0x'+(root/'jwt.hex').read_text().strip())))
    if len(bodies) != 1 or not bodies[0]:
        raise ValueError('actual Engine body required')
    body = bodies[0]
    wires = body['transactions']
    verify.check_transactions_root(block['transactionsRoot'], wires)
    identities, claims = [], []
    for encoded in wires:
        raw = verify.data(encoded)
        statement = transaction_statement(raw)
        identities.append(statement['id'] if statement else '0x'+verify.digest(raw).hex())
        if statement:
            claims.extend(statement['claims'])
    if identities != block['transactions']:
        raise ValueError('actual witness-bound transaction IDs differ')
    ordered, digest = dependency_digest(claims)
    proof = verify.data(body['dependencyProof'])
    if not ordered or not proof or len(proof) > 1048576:
        raise ValueError('actual mode5 dependencies and nonempty recursive proof required')
    if '0x'+digest.hex() != block['blockDepsHash'] or '0x'+verify.digest(proof).hex() != block['dependencyProofHash']:
        raise ValueError('actual private proof/dependency commitments differ')
    key = verify.data(value['verifying_key'])
    job = {'Version': 3, 'Action': 'verify_header', 'Proof': base64.b64encode(proof).decode(),
           'DepsHash': list(digest), 'VerifyingKey': list(key)}
    worker(value, job, 'valid')
    changed = copy.deepcopy(job)
    damaged = bytearray(proof); damaged[-1] ^= 1
    changed['Proof'] = base64.b64encode(damaged).decode()
    worker(value, changed, 'invalid')
    changed = copy.deepcopy(job); changed['DepsHash'][0] ^= 1
    worker(value, changed, 'invalid')
    return {'profile': native.PROFILE, 'sdk': native.SDK, 'execution_block': block_hash,
            'number': int(block['number'], 16), 'transactions': identities, 'claim_count': len(ordered),
            'proof_bytes': len(proof), 'proof_hash': block['dependencyProofHash'], 'dependencies_hash': block['blockDepsHash'],
            'both_execution_clients_canonical': True, 'independent_header_and_mpt': True,
            'real_sdk_proof_verified': True, 'corrupt_proof_rejected': True, 'changed_statement_rejected': True,
            'prover_performance_target': 'deferred by user',
            'consensus': verify_beacon_proposer(root, value, int(block['slotNumber'], 16))}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--block-hash', required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    report = audit(args.root.resolve(), args.block_hash)
    native.write_json(args.output, report, True)
    print(json.dumps(report))


if __name__ == '__main__':
    main()
