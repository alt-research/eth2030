#!/usr/bin/env python3
"""Actual native transaction workload on our already provisioned independent network.

Uses the immutable image's offline stateless signer, real aggregation service and
both ELs. It never initializes XMSS material/history or changes a used genesis.
A completed workload is one acceptance gate, not whole-devnet/CI acceptance.
"""
import argparse
import base64
import copy
import json
import os
from pathlib import Path
import re
import time
import urllib.request

import rlp
import native_audit as audit
import native_network as native
import verify

NONCE_MANAGER = '0x8250968C12e01A19d6F667b9B2F3b3A4d0e51cB7'
RECENT_ROOT = '0x8272D9679689Ea2f307140CdF9002D27dC00Ffff'
EXPIRY = '0x81413f0cF12e9b6a49B1D0439E081c577D57FfFf'
MAX_SEQUENCE = (1 << 64)-1


def new_json(path, value):
    """No overwrite, with durable public inputs before signing/submission."""
    raw = (json.dumps(value, indent=2)+'\n').encode()
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, 'wb') as stream:
        stream.write(raw)
        stream.flush()
        os.fsync(stream.fileno())
    fd = os.open(path.parent, os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def claim_key(claim):
    key, message = bytes(claim['Key']), bytes(claim['Message'])
    if len(key) != 32 or len(message) != 32:
        raise ValueError('exact native key/message required')
    return key, message


def wrapper(signed, proof=None, reference=False):
    claim = signed['signature']['Claim']
    key, message = claim_key(claim)
    transactions = [verify.data(signed['id'] if reference else signed['transaction'])]
    return '0x'+rlp.encode([transactions, 0 if proof is None else 1,
                            [[[0x10, message, key]],
                             [base64.b64decode(signed['signature']['Signature'], validate=True)]
                             if proof is None else proof]]).hex()


def validate_signed(signed, kind):
    if signed.get('profile') != native.PROFILE or signed.get('sdk_revision') != native.SDK or signed.get('kind') != kind:
        raise ValueError('offline signed receipt identity differs')
    raw = verify.data(signed['transaction'])
    statement = audit.transaction_statement(raw)
    if not statement or statement['id'] != signed['id'] or statement['signature_hash'] != signed['signature_hash']:
        raise ValueError('independent native transaction/signature hash differs')
    key, message = claim_key(signed['signature']['Claim'])
    signature = base64.b64decode(signed['signature']['Signature'], validate=True)
    if message != verify.data(signed['signature_hash']) or len(signature) != 7740:
        raise ValueError('actual stateless signature statement/size differs')
    frames = rlp.decode(raw[1:])[4]
    if kind == 'dependency':
        if statement['claims'] != [(key, message)] or wrapper(signed) != signed['wrapper']:
            raise ValueError('mode0 wrapper/dependency differs from the signed transaction')
    elif (frames[0][0] != b'\x03' or frames[0][1] != b'' or
          frames[0][5] != key+bytes(32)+signature):
        raise ValueError('latest inline PROOF witness differs')
    return frames


def workload_directory(root, run_id=None):
    if run_id is not None and (not isinstance(run_id, str) or
                              re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9_-]{0,63}', run_id) is None):
        raise ValueError('run ID must be 1..64 ASCII letters, digits, underscores or hyphens')
    return root/'captures'/('native-workload-v1'+('' if run_id is None else '-'+run_id))


def run_nonce_key(run_id, base):
    if run_id is None:
        return base
    workload_directory(Path('.'), run_id)
    value = int(base, 0)
    if not 0 < value < 2**32:
        raise ValueError('workload nonce domain requires a nonzero 32-bit base')
    # A stable 96-bit test domain fits the existing key bound. Resume the same
    # run deterministically, without reusing another run's consumed single-use key.
    prefix = int.from_bytes(verify.digest(b'eth2030-native-workload-v1/'+run_id.encode())[:8], 'big') | (1 << 63)
    return hex((prefix << 32) | value)


class Campaign:
    def __init__(self, root, timeout, run_id=None):
        directory = workload_directory(root, run_id)
        self.root, self.timeout = root, timeout
        self.value = native.metadata(root)
        if self.value['phase'] != 'running':
            raise ValueError('start the same retained native campaign first')
        self.directory = directory
        if self.directory.is_symlink():
            raise ValueError('owned regular workload directory required')
        self.directory.mkdir(mode=0o700, exist_ok=True)
        binding = {'profile': native.PROFILE, 'sdk': native.SDK,
                   'genesis_validators_root': self.value['genesis_validators_root'],
                   'el': self.value['el'], 'root': str(root)}
        if run_id is not None:
            binding['run_id'] = run_id
        path = self.directory/'binding.json'
        if path.exists():
            if json.loads(path.read_text()) != binding:
                raise ValueError('retained workload identity differs')
        else:
            new_json(path, binding)
        native.aggregator_status(root, self.value)

    def rpc(self, index, method, params):
        return native.rpc(self.value, index, method, params)

    def integer(self, index, method, params):
        return int(self.rpc(index, method, params), 16)

    def prove(self, *, signatures=None, children=None, keep=None):
        job = {'Version': 3, 'Action': 'prove', 'Signatures': signatures or [], 'Children': children or []}
        if keep is not None:
            job['Keep'] = keep
        endpoint = f'http://127.0.0.1:{50488+self.value["port_offset"]}/v3/proofs'
        request = urllib.request.Request(endpoint, data=json.dumps(job).encode(), headers={
            'Content-Type': 'application/json',
            'Authorization': 'Bearer '+(self.root/'aggregator.token').read_text().strip()})
        with urllib.request.urlopen(request, timeout=180) as response:
            if response.headers.get('X-Eth2030-Worker-Sha256') != self.value['worker_sha256']:
                raise ValueError('actual proving service worker receipt differs')
            raw = response.read((32 << 20)+1)
        if len(raw) > 32 << 20:
            raise ValueError('proving response budget')
        result = json.loads(raw)
        if (result.get('Version') != 3 or result.get('ProofProtocol') != 5
                or result.get('LeanVMRevision') != native.SDK or result.get('Profile') != native.EL_PROFILE
                or result.get('VerifyingKey') != list(verify.data(self.value['verifying_key']))
                or result.get('Status') != 'proved'):
            raise ValueError('actual service proof identity/status differs')
        expected = sorted(set(claim_key(c) for c in (keep if keep is not None else
                         [s['Claim'] for s in job['Signatures']]+[c for child in job['Children'] for c in child['Claims']])))
        if [claim_key(c) for c in result['Claims']] != expected:
            raise ValueError('recursive output statement differs from exact keep/union')
        proof = base64.b64decode(result['Proof'], validate=True)
        if not proof or len(proof) > 1048576:
            raise ValueError('actual recursive proof shape differs')
        audit.worker(self.value, {'Version': 3, 'Action': 'verify', 'Claims': result['Claims'], 'Proof': result['Proof']}, 'valid')
        return {'Proof': result['Proof'], 'Claims': result['Claims']}

    def reject(self, name, method, params, *, reference_missing=False):
        path = self.directory/(name+'-rejected.json')
        request_hash = '0x'+verify.digest(json.dumps([method, params], sort_keys=True).encode()).hex()
        if path.exists():
            result = json.loads(path.read_text())
            if result.get('request_hash') != request_hash:
                raise ValueError('retained negative request changed: '+name)
            return result
        errors = []
        for index in [1, 2]:
            url = f'http://127.0.0.1:{50001+self.value["port_offset"]+(index-1)*10}'
            result = verify.request(url, {'jsonrpc': '2.0', 'id': 1, 'method': method, 'params': params})
            error = result.get('error')
            if not isinstance(error, dict) or 'result' in result or not isinstance(error.get('code'), int):
                raise ValueError('negative control unexpectedly admitted: '+name)
            message = str(error.get('message', '')).lower()
            if not message or any(word in message for word in ['timeout', 'timed out', 'busy', 'admission exhausted', 'worker exhausted', 'internal error']) or ('exhausted' in message and ('nonce' not in message or any(word in message for word in ['worker','admission','budget','queue']))) or ('unavailable' in message and not (reference_missing and 'transaction reference unavailable' in message)):
                raise ValueError('negative control hit unavailability instead of rejection: '+name)
            errors.append(error)
        result = {'case': name, 'method': method, 'request_hash': request_hash, 'both_execution_clients_rejected': True, 'errors': errors}
        new_json(path, result)
        return result

    def wrapper_negatives(self, name, signed, artifact):
        encoded = wrapper(signed, None if artifact is None else base64.b64decode(artifact['Proof'], validate=True))
        wire = rlp.decode(verify.data(encoded))
        bad = copy.deepcopy(wire)
        if artifact is None:
            proof = bytearray(bad[2][1][0]); proof[-1] ^= 1
            bad[2][1][0] = bytes(proof)
        else:
            proof = bytearray(bad[2][1]); proof[-1] ^= 1
            bad[2][1] = bytes(proof)
        self.reject(name+'-corrupt-witness', 'eth_sendDependencyWrapper8288', ['0x'+rlp.encode(bad).hex()])
        bad = copy.deepcopy(wire); bad[2][0].append(copy.deepcopy(bad[2][0][0]))
        if artifact is None: bad[2][1].append(bad[2][1][0])
        self.reject(name+'-duplicate-dependency', 'eth_sendDependencyWrapper8288', ['0x'+rlp.encode(bad).hex()])
        bad = copy.deepcopy(wire); bad[2][0][0][0] = b'\x11'
        self.reject(name+'-reserved-scheme', 'eth_sendDependencyWrapper8288', ['0x'+rlp.encode(bad).hex()])
        bad = copy.deepcopy(wire); bad[0][0] = verify.digest(b'never-submitted-native-wrapper-reference')
        self.reject(name+'-unknown-reference', 'eth_sendDependencyWrapper8288', ['0x'+rlp.encode(bad).hex()], reference_missing=True)

    def signed(self, name, spec):
        path = self.directory/(name+'-signed.json')
        if not path.exists():
            native.docker('run', '--rm', '--network', 'none', '--entrypoint', '/usr/local/bin/dependency8288-devnet',
                          '-v', f'{self.root}:/campaign', self.value['el']['id'], 'sign',
                          '--signer', '/usr/local/bin/dependency8288-offline-signer',
                          '--signer-sha256', self.value['offline_signer_sha256'],
                          '--wallet', '/campaign/keys/wallet-'+str(0 if spec['kind'] == 'dependency' else 1),
                          '--genesis', '/campaign/bootstrap/el-genesis.json',
                          '--input', '/campaign/'+(self.directory/(name+'-input.json')).relative_to(self.root).as_posix(),
                          '--out', '/campaign/'+path.relative_to(self.root).as_posix())
        signed = json.loads(path.read_text())
        validate_signed(signed, spec['kind'])
        audit.worker(self.value, {'Version': 3, 'Action': 'verify_direct', 'Signatures': [signed['signature']]}, 'valid')
        return signed

    def receipt(self, tx_id):
        deadline = time.monotonic()+self.timeout
        while time.monotonic() < deadline:
            receipts = [self.rpc(i, 'eth_getTransactionReceipt', [tx_id]) for i in [1, 2]]
            if all(receipts):
                first = receipts[0]
                if any(x['blockHash'] != first['blockHash'] or x['transactionHash'] != tx_id for x in receipts):
                    raise ValueError('both EL receipts disagree')
                for index in [1, 2]:
                    block = self.rpc(index, 'eth_getBlockByNumber', [first['blockNumber'], False])
                    if block['hash'] != first['blockHash'] or tx_id not in block['transactions']:
                        raise ValueError('receipt is not canonical on both ELs')
                return first, block
            time.sleep(2)
        raise ValueError('actual canonical receipt deadline exceeded: '+tx_id)

    def artifact(self, name, *, signatures=None, children=None, keep=None):
        path = self.directory/(name+'.json')
        if not path.exists():
            new_json(path, self.prove(signatures=signatures, children=children, keep=keep))
        result = json.loads(path.read_text())
        expected = sorted(set(claim_key(c) for c in (keep if keep is not None else
                         [s['Claim'] for s in signatures or []]+[c for child in children or [] for c in child['Claims']])))
        if [claim_key(c) for c in result['Claims']] != expected:
            raise ValueError('retained recursive artifact statement changed: '+name)
        audit.worker(self.value, {'Version':3,'Action':'verify','Proof':result['Proof'],'Claims':result['Claims']}, 'valid')
        return result

    def audit_block(self, row, signed):
        block=self.rpc(1,'eth_getBlockByHash',[row['block_hash'],False])
        verify.check_header(block)
        bodies=[]
        token=verify.jwt(verify.data('0x'+(self.root/'jwt.hex').read_text().strip()))
        for index in [1,2]:
            endpoint=f'http://127.0.0.1:{50002+self.value["port_offset"]+(index-1)*10}'
            response=verify.rpc(endpoint,'engine_getPayloadBodiesByHashV3',[[row['block_hash']]],token)
            if len(response)!=1 or not response[0]:
                raise ValueError('actual retained Engine body unavailable')
            bodies.append(response[0])
        if any(body['transactions']!=bodies[0]['transactions'] or body['dependencyProof']!=bodies[0]['dependencyProof'] for body in bodies[1:]):
            raise ValueError('retained canonical body/proof differs between ELs')
        wires=bodies[0]['transactions']
        verify.check_transactions_root(block['transactionsRoot'],wires)
        statements=[audit.transaction_statement(verify.data(raw)) for raw in wires]
        identities=[statement['id'] if statement else '0x'+verify.digest(verify.data(raw)).hex() for statement,raw in zip(statements,wires)]
        if identities!=block['transactions'] or signed['transaction'] not in wires:
            raise ValueError('retained original native wire or witness-bound identities differ')
        result=None
        if any(statement and statement['claims'] for statement in statements):
            result=audit.audit(self.root,row['block_hash'])
        else:
            empty='0x'+verify.digest(b'').hex()
            if bodies[0]['dependencyProof']!='0x' or block['dependencyProofHash']!=empty or block['blockDepsHash']!=empty:
                raise ValueError('inline-only block has unneeded dependency proof/commitments')
            result={'execution_block':row['block_hash'],'independent_header_and_mpt':True,
                    'both_execution_clients_retain_exact_body':True,'dependency_proof':'empty, inline verification retained',
                    'consensus':audit.verify_beacon_proposer(self.root,self.value,row['slot'])}
        if row['kind']=='proof':
            # Check the actual retained inline bytes, not just the offline signing receipt.
            raw=signed['transaction'];statement=audit.transaction_statement(verify.data(raw))
            frames=rlp.decode(verify.data(raw)[1:])[4]
            signatures=[]
            for frame in frames:
                if frame[0]!=b'\x03': continue
                data=frame[5]
                if frame[2]!=bytes.fromhex('00000000000000000000000000000000000081a3') or len(data)!=64+7740:
                    raise ValueError('workload inline proof verifier/shape differs')
                message=verify.data(statement['signature_hash']) if data[32:64]==bytes(32) else data[32:64]
                signatures.append({'Claim':{'Key':list(data[:32]),'Message':list(message)},'Signature':base64.b64encode(data[64:]).decode()})
            if not signatures: raise ValueError('actual inline proof missing')
            job={'Version':3,'Action':'verify_direct','Signatures':signatures}
            audit.worker(self.value,job,'valid')
            changed=copy.deepcopy(job);changed['Signatures'][0]['Claim']['Message'][0]^=1
            audit.worker(self.value,changed,'invalid')
            changed=copy.deepcopy(job)
            signature=bytearray(base64.b64decode(changed['Signatures'][0]['Signature'],validate=True));signature[-1]^=1
            changed['Signatures'][0]['Signature']=base64.b64encode(signature).decode()
            audit.worker(self.value,changed,'invalid')
            result['actual_inline_sdk_verified']=True
            result['corrupt_inline_witness_and_message_rejected']=True
        return result

    def run_case(self, name, *, kind='dependency', keyed=None, single_use=False, mode=0,
                 conditions=None, assertions=None, value=7, rollback=False, calls=None,
                 expect_rejection=False, reference=False):
        print(json.dumps({'case': name, 'phase': 'starting'}), flush=True)
        wallet = self.value['wallets'][0 if kind == 'dependency' else 1]
        recipient = '0x'+verify.digest(verify.data(self.value['genesis_validators_root'])+name.encode())[-20:].hex()
        path = self.directory/(name+'-input.json')
        state_path = self.directory/(name+'-before.json')
        if not path.exists() and state_path.exists():
            retained = json.loads(state_path.read_text())
            if 'prepared_spec' not in retained:
                raise ValueError('incomplete input journal lacks the prepared specification')
            new_json(path, retained['prepared_spec'])
        if not path.exists():
            nonce = self.integer(1, 'eth_getTransactionCount', [wallet['address'], 'latest'])
            if keyed:
                values = [self.integer(1, 'eth_getStorageAt', [NONCE_MANAGER, '0x'+verify.digest(verify.data(wallet['address']).rjust(32,b'\x00')+int(k,0).to_bytes(32,'big')).hex(), 'latest']) for k in keyed]
                if len(set(values)) != 1 or single_use and values[0] != 0 and not expect_rejection:
                    raise ValueError('selected nonce domains do not share an available sequence')
                sequence = MAX_SEQUENCE if single_use else values[0]
            else:
                sequence = nonce
            if self.rpc(1, 'eth_getCode', [recipient, 'latest']) != '0x':
                raise ValueError('workload recipient unexpectedly has code')
            before = {'account_nonce': nonce, 'keyed_values': values if keyed else [], 'recipient': recipient,
                      'recipient_balance': self.integer(1, 'eth_getBalance', [recipient, 'latest'])}
            spec = {'kind': kind, 'sender': wallet['address'], 'nonce_seq': sequence, 'nonce_keys': keyed or [],
                    'conditions': conditions or [], 'assertions': assertions or [],
                    'calls': calls if calls is not None else [call(2, recipient, value=value)]}
            before['prepared_spec'] = spec
            new_json(state_path, before)
            new_json(path, spec)
        else:
            spec = json.loads(path.read_text())
            before = json.loads(state_path.read_text())
        signed = self.signed(name, spec)
        artifact = self.artifact(name+'-aggregate', signatures=[signed['signature']]) if kind == 'dependency' and mode == 1 else None
        if name in ['mode0-transfer', 'mode1-transfer']:
            self.wrapper_negatives(name, signed, artifact)
        transaction = signed['transaction']
        if kind == 'dependency':
            transaction = wrapper(signed, None if artifact is None else base64.b64decode(artifact['Proof'], validate=True))
        method = 'eth_sendDependencyWrapper8288' if kind == 'dependency' else 'eth_sendRawTransaction'
        if expect_rejection:
            result = self.reject(name, method, [transaction])
            for index in [1,2]:
                if self.integer(index,'eth_getTransactionCount',[wallet['address'],'latest']) != before['account_nonce']:
                    raise ValueError('rejected transaction consumed account nonce')
                if self.integer(index,'eth_getBalance',[before['recipient'],'latest']) != before['recipient_balance']:
                    raise ValueError('rejected transaction retained body effects')
                for key, expected in zip(spec['nonce_keys'],before['keyed_values']):
                    storage=verify.digest(verify.data(wallet['address']).rjust(32,b'\x00')+int(key,0).to_bytes(32,'big'))
                    if self.integer(index,'eth_getStorageAt',[NONCE_MANAGER,'0x'+storage.hex(),'latest']) != expected:
                        raise ValueError('rejected transaction consumed selected nonce key')
            print(json.dumps(result),flush=True)
            return result, signed
        reference_path = self.directory/(name+'-reference-admitted.json')
        existing_receipt = self.rpc(1, 'eth_getTransactionReceipt', [signed['id']])
        if reference and reference_path.exists():
            expected={'id':signed['id'],'mode':1,'reference':signed['id'],
                      'request_hash':'0x'+verify.digest(verify.data(wrapper(signed,base64.b64decode(artifact['Proof'],validate=True),reference=True))).hex()}
            if json.loads(reference_path.read_text())!=expected:
                raise ValueError('retained reference admission does not match the exact artifact')
        if reference and existing_receipt and not reference_path.exists():
            raise ValueError('consumed transaction has no retained reference admission evidence: '+name)
        if not existing_receipt:
            if reference:
                if artifact is None:
                    raise ValueError('reference workload requires a real mode1 artifact')
                # Timing only, never a substitute for SLOTNUM in consensus/state checks.
                # Keep the authenticated reference upgrade away from an ordinary slot boundary.
                genesis=int(native.rest(self.value,1,'/eth/v1/beacon/genesis')['data']['genesis_time'])
                deadline=time.monotonic()+self.timeout
                while not 5 <= (time.time()-genesis)%native.SLOT_SECONDS <= 20:
                    if time.monotonic() >= deadline:
                        raise ValueError('pending-reference submission interval unavailable')
                    time.sleep(1)
                seeded=self.rpc(1,method,[wrapper(signed)])
                if seeded != [signed['id']]:
                    raise ValueError('complete original did not seed the actual reference resolver')
                transaction=wrapper(signed,base64.b64decode(artifact['Proof'],validate=True),reference=True)
            result = self.rpc(1, method, [transaction])
            if result != ([signed['id']] if kind == 'dependency' else signed['id']):
                raise ValueError('actual admission ID differs')
            if reference:
                admission={'id':signed['id'],'mode':1,'reference':signed['id'],
                           'request_hash':'0x'+verify.digest(verify.data(transaction)).hex()}
                if reference_path.exists():
                    if json.loads(reference_path.read_text()) != admission:
                        raise ValueError('retained reference admission changed')
                else:
                    new_json(reference_path,admission)
        receipt, block = self.receipt(signed['id'])
        expected_status = '0x0' if rollback else '0x1'
        if receipt['status'] != expected_status:
            raise ValueError('unexpected actual execution outcome: '+name)
        frames = validate_signed(signed, kind)
        results = receipt.get('frameResults')
        if not results or len(results) != len(frames) or results[0]['status'] != '0x1' or int(results[0]['stateGasUsed'],16) != 0:
            raise ValueError('actual frame receipts differ')
        if kind == 'dependency' and int(results[0]['gasUsed'],16) != 3000:
            raise ValueError('mode5 declaration did not charge its exact execution limit')
        if rollback and (results[-2]['status'] != '0x0' or results[-1]['status'] != '0x2' or results[-3]['status'] != '0x1' or int(results[-3]['stateGasUsed'],16) != 0 or results[-3].get('logs') or receipt.get('logs')):
            raise ValueError('ASSERT failure/remaining suffix skip differs')
        for index in [1, 2]:
            tag = receipt['blockNumber']
            nonce = self.integer(index, 'eth_getTransactionCount', [wallet['address'], tag])
            if nonce != before['account_nonce']+(0 if spec['nonce_keys'] else 1):
                raise ValueError('account nonce consumption differs')
            if calls is None:
                actual = self.integer(index, 'eth_getBalance', [before['recipient'], tag])
                if actual != before['recipient_balance']+(0 if rollback else value):
                    raise ValueError('body transfer/ASSERT rollback differs')
            for key in spec['nonce_keys']:
                slot = verify.digest(verify.data(wallet['address']).rjust(32,b'\x00')+int(key,0).to_bytes(32,'big'))
                actual = self.integer(index, 'eth_getStorageAt', [NONCE_MANAGER, '0x'+slot.hex(), tag])
                if actual != (MAX_SEQUENCE if single_use else spec['nonce_seq']+1):
                    raise ValueError('keyed nonce consumption differs')
        result = {'case': name, 'id': signed['id'], 'block_hash': receipt['blockHash'], 'block_number': int(receipt['blockNumber'],16),
                  'slot': int(block['slotNumber'],16), 'kind': kind, 'wrapper_mode': mode if kind == 'dependency' else None,
                  'wrapper_reference': reference,
                  'receipt': receipt, 'both_el_canonical_and_state_checked': True, 'signed_input_retained': True}
        output = self.directory/(name+'-result.json')
        if output.exists():
            if json.loads(output.read_text()) != result:
                raise ValueError('retained result changed: '+name)
        else:
            new_json(output, result)
        print(json.dumps({k:v for k,v in result.items() if k != 'receipt'}), flush=True)
        return result, signed


def call(mode, target, *, data='0x', value=0, execution=30000, state=200000):
    return {'mode': mode, 'target': target, 'value': str(value), 'data': data,
            'execution_gas': execution, 'state_gas': state}


def run(root, timeout, run_id=None):
    c = Campaign(root, timeout, run_id)
    rows = []
    for name, options in [
        ('mode0-transfer', {}), ('mode1-transfer', {'mode':1}),
        ('mode1-reference-transfer', {'mode':1,'reference':True}),
        ('proof-hasclaim-transfer', {'kind':'proof'}),
        ('mode5-keyed-transfer', {'keyed':[run_nonce_key(run_id,'0x82880001')]}),
        ('proof-keyed-transfer', {'kind':'proof','keyed':[run_nonce_key(run_id,'0x82880002')]}),
        ('mode5-single-use-transfer', {'keyed':[run_nonce_key(run_id,'0x82880003')],'single_use':True}),
    ]:
        result, signed = c.run_case(name, **options)
        rows.append(result)
    salt, root_hash = verify.digest(b'our-native-workload-salt'), verify.digest(b'our-native-workload-root')
    result, _ = c.run_case('recent-root-write', calls=[call(2,RECENT_ROOT,data='0x'+(salt+root_hash).hex())])
    rows.append(result)
    source = verify.digest(verify.data(c.value['wallets'][0]['address'])+salt)
    slot = result['slot']
    storage = verify.digest(verify.digest(b'RECENT_ROOT_STORAGE')+source+(slot%8192).to_bytes(8,'big'))
    entry = verify.digest(verify.digest(b'RECENT_ROOT_ENTRY')+source+slot.to_bytes(8,'big')+root_hash)
    for index in [1,2]:
        if c.rpc(index,'eth_getStorageAt',[RECENT_ROOT,'0x'+storage.hex(),hex(result['block_number'])]) != '0x'+entry.hex():
            raise ValueError('actual recent-root commitment differs from normative domain/consensus slot')
    reference = '0x'+(source+slot.to_bytes(8,'big')+root_hash).hex()
    conditions = [call(1,RECENT_ROOT,data=reference,execution=12000,state=0)]
    result,_ = c.run_case('mode5-recent-root-verify',conditions=conditions)
    rows.append(result)
    result,_ = c.run_case('proof-keyed-root-assert',kind='proof',keyed=[run_nonce_key(run_id,'0x82880004')],conditions=conditions,
                         assertions=[call(4,RECENT_ROOT,data=reference,execution=12000,state=0)])
    rows.append(result)
    result,_ = c.run_case('mode5-assert-body-rollback',assertions=[call(4,NONCE_MANAGER,state=0),call(4,RECENT_ROOT,data=reference,state=0)],rollback=True)
    rows.append(result)
    wrong_root=bytearray(root_hash);wrong_root[-1]^=1
    c.run_case('bad-recent-root-rejected',kind='proof',expect_rejection=True,
               conditions=[call(1,RECENT_ROOT,data='0x'+(source+slot.to_bytes(8,'big')+wrong_root).hex(),execution=12000,state=0)])
    c.run_case('expired-proof-rejected',kind='proof',expect_rejection=True,
               conditions=[call(1,EXPIRY,data='0x'+(1).to_bytes(8,'big').hex(),execution=1000,state=0)])
    c.run_case('consumed-single-use-rejected',keyed=[run_nonce_key(run_id,'0x82880003')],single_use=True,expect_rejection=True)
    # Merge and prune real previously proved statements; these proofs do not
    # authorize re-execution of already consumed transaction nonces.
    first = json.loads((c.directory/'mode0-transfer-signed.json').read_text())
    second = json.loads((c.directory/'mode1-transfer-signed.json').read_text())
    children = []
    for name, signed in [('recursive-child-a', first), ('recursive-child-b', second)]:
        children.append(c.artifact(name,signatures=[signed['signature']]))
    for name, keep in [('recursive-union',None),('recursive-prune',[first['signature']['Claim']])]:
        c.artifact(name,children=children,keep=keep)
    for row in rows:
        path=c.directory/(row['case']+'-block-audit.json')
        signed=json.loads((c.directory/(row['case']+'-signed.json')).read_text())
        if not path.exists(): new_json(path,c.audit_block(row,signed))
        previous=json.loads(path.read_text())
        if previous['execution_block']!=row['block_hash']:
            raise ValueError('retained block audit identity differs')
    report={'profile':native.PROFILE,'sdk':native.SDK,'cases':rows,
            'rejection_controls':[json.loads(p.read_text()) for p in sorted(c.directory.glob('*-rejected.json'))],
            'recursive_service_union_and_prune_verified':True,'native_transaction_workload_passed':True,
            'prover_performance_target':'deferred by user','whole_network_and_ci_accepted':False}
    path=c.directory/'workload-report.json'
    if not path.exists(): new_json(path,report)
    return report


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',type=Path,required=True)
    parser.add_argument('--timeout',type=int,default=600)
    parser.add_argument('--run-id',help='independent evidence and nonce-key namespace for a retained-genesis rerun')
    args=parser.parse_args()
    if not 60 <= args.timeout <= 3600:
        parser.error('timeout must be60..3600 seconds per genuine inclusion')
    report=run(args.root.resolve(),args.timeout,args.run_id)
    print(json.dumps({'cases':len(report['cases']),'native_transaction_workload_passed':True}))


if __name__=='__main__':
    main()
