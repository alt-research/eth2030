#!/usr/bin/env python3
"""Real multi-key mode5 aggregation, preserving the completed baseline workload.

No prover tuning, fresh genesis, state injection or XMSS signing is involved.
The immutable offline helper receives stateless seeds only through private stdin.
"""
import argparse
import base64
import copy
import json
import os
from pathlib import Path
import stat
import subprocess

import rlp
import native_audit as audit
import native_network as native
import native_workload as workload
import verify


def add_dependency(raw, extra_key):
    fields = rlp.decode(raw[1:]) if raw and raw[0] == 6 else []
    if (len(fields) != 7 or not fields[4] or len(fields[4][0]) != 6
            or fields[4][0][0] != b'\x05' or len(fields[4][0][5]) != 96
            or len(extra_key) != 32 or not any(extra_key)):
        raise ValueError('bounded current single-declaration template required')
    first = fields[4][0]
    # EIP8141: [mode, flags, target, limits, value, data]. A malformed
    # template must never be signed, and extending gas must not replace value.
    if (first[1:3] != [b'', b''] or first[3] != [b'\x0b\xb8', b''] or first[4] != b''
            or first[5][:64] != bytes(31)+b'\x10'+bytes(32) or first[5][64:] == extra_key):
        raise ValueError('two distinct wildcard leanSPHINCS keys required')
    keys = sorted([first[5][64:], extra_key])
    first[5] = b''.join(bytes(31)+b'\x10'+bytes(32)+key for key in keys)
    first[3] = [(6000).to_bytes(2, 'big'), b'']
    wire = b'\x06'+rlp.encode(fields)
    statement = audit.transaction_statement(wire)
    if len(statement['claims']) != 2 or {x[0] for x in statement['claims']} != set(keys):
        raise ValueError('independent two-claim statement differs')
    return wire, statement


def multi_wrapper(wires, signatures, proof=None):
    claims = sorted({claim for raw in wires for claim in audit.transaction_statement(raw)['claims']},
                    key=lambda item: (item[1], item[0]))
    witnesses = {workload.claim_key(s['Claim']): base64.b64decode(s['Signature'], validate=True) for s in signatures}
    if len(claims) != 2 or len(signatures) != len(witnesses) or set(claims) != set(witnesses):
        raise ValueError('exact two-dependency signature set required')
    dependencies = [[0x10, message, key] for key, message in claims]
    evidence = [witnesses[claim] for claim in claims] if proof is None else proof
    return '0x'+rlp.encode([wires, 0 if proof is None else 1, [dependencies, evidence]]).hex()


def offline_signature(campaign, index, message):
    if index not in [0, 1] or len(message) != 32:
        raise ValueError('existing stateless wallet and exact message required')
    expected = campaign.value['offline_signer_sha256']
    actual = native.docker('run', '--rm', '--network', 'none', '--entrypoint', 'sha256sum',
                           campaign.value['el']['id'], '/usr/local/bin/dependency8288-offline-signer').split()[0]
    if actual != expected:
        raise ValueError('immutable offline helper digest differs')
    path = campaign.root/f'keys/wallet-{index}/wallet.seed'
    if any(p.is_symlink() for p in [campaign.root/'keys', path.parent, path]):
        raise ValueError('owned regular stateless material required')
    descriptor = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
    request = bytearray()
    try:
        info = os.fstat(descriptor)
        if not stat.S_ISREG(info.st_mode) or info.st_size != 32 or info.st_mode & 0o077:
            raise ValueError('stateless seed permissions/length differ')
        request.extend(os.read(descriptor, 33))
        if len(request) != 32:
            raise ValueError('stateless seed length changed')
        request.extend(message)
        process = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '--read-only', '-i',
                                  '--entrypoint', '/usr/local/bin/dependency8288-offline-signer',
                                  campaign.value['el']['id'], 'sign'], input=request,
                                 capture_output=True, timeout=35)
    finally:
        os.close(descriptor)
        request[:] = bytes(len(request))
    if process.returncode or len(process.stdout) > 32768:
        raise ValueError('offline stateless signing failed; no private input is logged')
    signed = json.loads(process.stdout)
    key, actual_message = workload.claim_key(signed['Claim'])
    if key != verify.data(campaign.value['wallets'][index]['public_key']) or actual_message != message:
        raise ValueError('actual offline key/message differs')
    if len(base64.b64decode(signed['Signature'], validate=True)) != 7740:
        raise ValueError('actual stateless signature size differs')
    audit.worker(campaign.value, {'Version': 3, 'Action': 'verify_direct', 'Signatures': [signed]}, 'valid')
    return signed


def retained(path, value):
    if path.exists():
        if json.loads(path.read_text()) != value:
            raise ValueError('retained public multi-dependency input changed: '+path.name)
    else:
        workload.new_json(path, value)
    return value


def run_case(c, name, mode, mixed=False):
    print(json.dumps({'case': name, 'phase': 'starting'}), flush=True)
    sender = c.value['wallets'][0]['address']
    recipient = '0x'+verify.digest(verify.data(c.value['genesis_validators_root'])+name.encode())[-20:].hex()
    path = c.directory/(name+'-prepared.json')
    if not path.exists():
        before = {'nonce': c.integer(1, 'eth_getTransactionCount', [sender, 'latest']),
                  'balance': c.integer(1, 'eth_getBalance', [recipient, 'latest'])}
        spec = {'kind': 'dependency', 'sender': sender, 'nonce_seq': before['nonce'],
                'calls': [workload.call(2, recipient, value=7)]}
        workload.new_json(path, {'spec': spec, 'before': before})
    prepared = json.loads(path.read_text())
    retained(c.directory/(name+'-template-input.json'), prepared['spec'])
    template = c.signed(name+'-template', prepared['spec'])
    raw, statement = add_dependency(verify.data(template['transaction']), verify.data(c.value['wallets'][1]['public_key']))
    witness_path = c.directory/(name+'-witnesses.json')
    if not witness_path.exists():
        signatures = [offline_signature(c, i, verify.data(statement['signature_hash'])) for i in [0, 1]]
        workload.new_json(witness_path, signatures)
    signatures = json.loads(witness_path.read_text())
    if {workload.claim_key(x['Claim']) for x in signatures} != set(statement['claims']):
        raise ValueError('retained witness statement differs')
    for signature in signatures:
        audit.worker(c.value, {'Version': 3, 'Action': 'verify_direct', 'Signatures': [signature]}, 'valid')
    wires, ids = [raw], [statement['id']]
    inline = None
    if mixed:
        wallet = c.value['wallets'][1]
        inline_path = c.directory/(name+'-inline-input.json')
        if not inline_path.exists():
            workload.new_json(inline_path, {'kind':'proof', 'sender':wallet['address'],
                'nonce_seq':c.integer(1,'eth_getTransactionCount',[wallet['address'],'latest']),
                'calls':[workload.call(2,recipient,value=11)]})
        inline = c.signed(name+'-inline', json.loads(inline_path.read_text()))
        wires.append(verify.data(inline['transaction']));ids.append(inline['id'])
    artifact = c.artifact(name+'-aggregate', signatures=signatures) if mode == 1 else None
    proof = None if artifact is None else base64.b64decode(artifact['Proof'], validate=True)
    wrapper = multi_wrapper(wires, signatures, proof)
    retained(c.directory/(name+'-submission.json'), {'wrapper':wrapper,'ids':ids,'signature_hash':statement['signature_hash']})
    if mode == 1:
        incomplete = c.artifact(name+'-incomplete-aggregate', signatures=[signatures[0]])
        bad = multi_wrapper(wires, signatures, base64.b64decode(incomplete['Proof'],validate=True))
        rejection = c.reject(name+'-missing-claim', 'eth_sendDependencyWrapper8288', [bad])
        if any('cryptographic verification rejected' not in error.get('message','') for error in rejection['errors']):
            raise ValueError('incomplete proof was not independently rejected by the cryptographic verifier')
    if c.rpc(1,'eth_getTransactionReceipt',[ids[0]]) is None:
        accepted = c.rpc(1,'eth_sendDependencyWrapper8288',[wrapper])
        if accepted != ids:
            raise ValueError('actual multi-transaction wrapper admission identity/order differs')
        retained(c.directory/(name+'-admitted.json'), {'ids':accepted,'wrapper_hash':'0x'+verify.digest(verify.data(wrapper)).hex()})
    receipts, blocks, audits = [], [], {}
    for identity in ids:
        receipt,block = c.receipt(identity)
        if receipt['status'] != '0x1':
            raise ValueError('actual multi-dependency transaction reverted')
        receipts.append(receipt);blocks.append(block)
        if receipt['blockHash'] not in audits:
            audits[receipt['blockHash']] = audit.audit(c.root,receipt['blockHash'])
    frame = receipts[0]['frameResults'][0]
    if frame['status'] != '0x1' or int(frame['gasUsed'],16) != 6000 or int(frame['stateGasUsed'],16) != 0 or frame.get('logs'):
        raise ValueError('two-dependency frame receipt differs from exact normative gas/status/log rules')
    first_audit = audits[receipts[0]['blockHash']]
    if first_audit['claim_count'] < 2:
        raise ValueError('actual canonical block did not aggregate both key/message claims')
    for index in [1,2]:
        tag = receipts[0]['blockNumber']
        if c.integer(index,'eth_getTransactionCount',[sender,tag]) != prepared['before']['nonce']+1:
            raise ValueError('multi-dependency sender nonce consumption differs')
        if inline is not None:
            inline_spec = json.loads(inline_path.read_text())
            if c.integer(index,'eth_getTransactionCount',[inline_spec['sender'],receipts[1]['blockNumber']]) != inline_spec['nonce_seq']+1:
                raise ValueError('mixed inline PROOF nonce consumption differs')
        # For a mixed wrapper, both transfers are checked at the later canonical
        # block; the draft requires atomic admission, not atomic block inclusion.
        tag = max(receipts,key=lambda item:int(item['blockNumber'],16))['blockNumber']
        if c.integer(index,'eth_getBalance',[recipient,tag]) != prepared['before']['balance']+(18 if mixed else 7):
            raise ValueError('actual wrapper transfers differ on an EL')
    result = {'case':name,'mode':mode,'ids':ids,'receipts':receipts,'blocks':list(audits.values()),
              'two_distinct_key_claims_proved_in_canonical_block':True,'mixed_inline_proof':mixed,
              'both_el_canonical_receipts_and_state_verified':True}
    retained(c.directory/(name+'-result.json'), result)
    print(json.dumps({'case':name,'passed':True,'transactions':len(ids),'aggregate_claims':first_audit['claim_count']}),flush=True)
    return result


def run(root,timeout,run_id=None):
    c=workload.Campaign(root,timeout,run_id)
    report={'profile':native.PROFILE,'sdk':native.SDK,'cases':[
        run_case(c,'multi-mode0-two-claim',0),run_case(c,'multi-mode1-two-claim',1),
        run_case(c,'multi-mode1-two-claim-inline',1,True)],
        'multi_dependency_functional_gate_passed':True,'prover_optimization':'deferred by user',
        'whole_network_and_ci_accepted':False}
    retained(c.directory/'multi-dependency-report.json',report)
    return report


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',type=Path,required=True)
    parser.add_argument('--timeout',type=int,default=600)
    parser.add_argument('--run-id',help='independent evidence namespace shared with the corresponding workload run')
    args=parser.parse_args()
    if not 60 <= args.timeout <= 3600:parser.error('timeout must be60..3600 seconds')
    result=run(args.root.resolve(),args.timeout,args.run_id)
    print(json.dumps({'cases':len(result['cases']),'multi_dependency_functional_gate_passed':True}))


if __name__=='__main__':main()
