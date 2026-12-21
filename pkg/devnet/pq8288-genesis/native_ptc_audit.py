#!/usr/bin/env python3
"""Read-only genuine SDK audit of retained native PTC observations on our devnet."""
import argparse
import base64
import copy
import hashlib
import json
from pathlib import Path
import urllib.request

import native_audit as audit
import native_network as native
import verify


def message_root(data):
    if (type(data['payload_present']) is not bool or type(data['blob_data_available']) is not bool
            or not 0 <= int(data['slot']) < 1 << 64):
        raise ValueError('exact PTC slot/Boolean values required')
    root = verify.data(data['beacon_block_root'])
    if len(root) != 32:
        raise ValueError('PTC beacon root must be32 bytes')
    chunks = [root, int(data['slot']).to_bytes(8, 'little')+bytes(24)]
    chunks += [bytes([data[key]])+bytes(31) for key in ['payload_present', 'blob_data_available']]
    return audit.merkleize(chunks)


def check_authentication(summary, signature):
    if len(signature) != 1556 or not any(signature):
        raise ValueError('nonempty original native XMSS signature required')
    leaf = int.from_bytes(signature[:4], 'little')
    if (summary.get('family') != 'leanXMSS SDK0.22' or summary.get('bytes') != 1556
            or summary.get('hash') != '0x'+verify.digest(signature).hex()
            or summary.get('leaf') != leaf or summary.get('empty') is not False):
        raise ValueError('displayed PTC authentication facts differ')
    return leaf


def run(root, dora, slot, output, require_present_majority=False):
    value = native.metadata(root)
    headers = [native.rest(value, i, '/eth/v1/beacon/headers/'+str(slot)) for i in [1, 2]]
    if (headers[0]['data'] != headers[1]['data'] or not headers[0]['data']['canonical']
            or any(header.get('execution_optimistic') for header in headers)):
        raise ValueError('both CLs must retain the same nonoptimistic canonical PTC target')
    header = headers[0]['data'];beacon_root = header['root']
    if int(header['header']['message']['slot']) != slot:
        raise ValueError('PTC target is not at requested slot')
    state_root = header['header']['message']['state_root']
    specs = [native.rest(value, i, '/eth/v1/config/spec')['data'] for i in [1, 2]]
    for spec in specs:
        if spec.get('CONSENSUS_PROFILE') != native.PROFILE:
            raise ValueError('explicit native material profile required')
    committees = [native.rest(value, i, '/eth/v1/beacon/states/'+state_root+'/ptc?slot='+str(slot)) for i in [1, 2]]
    if committees[0]['data'] != committees[1]['data'] or any(item.get('execution_optimistic') for item in committees):
        raise ValueError('both actual PTC committees must agree')
    committee = [int(index) for index in committees[0]['data']['validators']]
    if (int(committees[0]['data']['slot']) != slot or len(committee) != int(specs[0]['PTC_SIZE_PQ'])
            or not committee):
        raise ValueError('actual native PTC preset/slot differs')
    states = [native.rest(value, i, '/eth/v2/debug/beacon/states/'+state_root)['data'] for i in [1, 2]]
    keys = []
    for state, spec in zip(states, specs):
        if state['genesis_validators_root'] != value['genesis_validators_root']:
            raise ValueError('retained PTC state genesis differs')
        version = verify.data(state['fork']['current_version'])
        genesis = verify.data(value['genesis_validators_root'])
        domain_type = verify.data(spec['DOMAIN_PTC_ATTESTER'])
        if len(version) != 4 or len(domain_type) != 4:
            raise ValueError('actual PTC domain/fork width differs')
        fork_root = hashlib.sha256(version+bytes(28)+genesis).digest()
        keys.append((state['validators'], domain_type+fork_root[:28]))
    output.mkdir(parents=True, exist_ok=False)
    offset = 0;observations = [];verified = {};flags = {};observers = set()
    for _ in range(8):
        path = '/api/v1/slot/'+beacon_root+'/ptc_votes?offset='+str(offset)
        with urllib.request.urlopen(dora.rstrip('/')+path, timeout=30) as response:
            raw = response.read((2 << 20)+1)
        if len(raw) > 2 << 20:
            raise ValueError('bounded native PTC page required')
        (output/f'page-{offset}.json').write_bytes(raw)
        envelope = json.loads(raw);page = envelope['data']
        if (envelope.get('status') != 'OK' or page.get('native') is not True or page['slot'] != slot
                or page['block_root'] != beacon_root or page['committee_size'] != len(committee)
                or page['offset'] != offset or page['next_offset'] != offset+len(page['observations'])
                or page['observation_status'] not in ['observed', 'partial']):
            raise ValueError('native PTC page scope/status differs')
        for row in page['observations']:
            message = row['signed_message'];data = message['data']
            validator = int(message['validator_index'])
            positions = [i for i, member in enumerate(committee) if member == validator]
            if (int(data['slot']) != slot or data['beacon_block_root'] != beacon_root
                    or row['validator_index'] != validator or not positions
                    or row['payload_present'] != data['payload_present']
                    or row['blob_data_available'] != data['blob_data_available']):
                raise ValueError('actual native PTC member/message scope differs')
            if page['committee_available']:
                if row['membership'] != 'member' or row['positions'] != positions:
                    raise ValueError('displayed exact-fork PTC positions differ')
            elif row['membership'] != 'unavailable' or row['positions']:
                raise ValueError('unavailable committee was presented as known')
            signature = verify.data(message['signature'])
            leaf = check_authentication(row['authentication'], signature)
            wire = row['wire_id']
            # The native producer emits these fixed ASCII fields. The retained
            # public object is compacted before storage, preserving field order.
            compact = json.dumps(message, separators=(',', ':'), ensure_ascii=False).encode()
            if wire != '0x'+hashlib.sha256(compact).hexdigest():
                raise ValueError('displayed original PTC wire identity differs')
            observers.add(row['observer'])
            if wire not in verified:
                statements = []
                for validators, domain in keys:
                    key = verify.data(validators[validator]['pubkey'])
                    if len(key) == 48 and key[:16] == bytes(16): key = key[16:]
                    if len(key) != 32: raise ValueError('native PTC validator key required')
                    signing = hashlib.sha256(message_root(data)+domain).digest()
                    statements.append((key, signing))
                if statements[0] != statements[1]:
                    raise ValueError('both retained native PTC keys/domains must agree')
                key, signing = statements[0]
                job = {'Version':3, 'Action':'verify_xmss', 'Xmss':{'Key':list(key), 'Message':list(signing),
                    'Signature':base64.b64encode(signature).decode(), 'ExpectedLeaf':leaf}}
                audit.worker(value, job, 'valid')
                changed = copy.deepcopy(job);changed['Xmss']['Message'][0] ^= 1
                audit.worker(value, changed, 'invalid')
                changed = copy.deepcopy(job);changed['Xmss']['ExpectedLeaf'] ^= 1
                audit.worker(value, changed, 'invalid')
                changed = copy.deepcopy(job);damaged = bytearray(signature);damaged[-1] ^= 1
                changed['Xmss']['Signature'] = base64.b64encode(damaged).decode()
                audit.worker(value, changed, 'invalid')
                verified[wire] = {'validator':validator, 'leaf':leaf, 'positions':positions,
                                  'real_sdk_verified':True, 'changed_message_leaf_and_signature_rejected':True}
            vote = (data['payload_present'], data['blob_data_available'])
            if validator in flags and flags[validator] != vote:
                raise ValueError('genuine conflicting native PTC votes observed')
            flags[validator] = vote
            observations.append({'wire_id':wire, 'observer':row['observer'], 'validator':validator})
        if not page['has_more']: break
        offset = page['next_offset']
    else:
        raise ValueError('native PTC pages exceed audit budget; not complete')
    if not verified or not {'cl-1', 'cl-2'} <= observers:
        raise ValueError('original signed PTC observations from both configured clients required')
    present = sum(member in flags and flags[member][0] for member in committee)
    if require_present_majority and present <= len(committee)//2:
        raise ValueError('actual SDK-qualified payload-present majority required')
    report = {'profile':native.PROFILE, 'sdk':native.SDK, 'slot':slot, 'beacon_root':beacon_root,
              'committee':committee, 'observations':observations, 'verified_messages':verified,
              'payload_present_positions':present, 'payload_present_majority':present > len(committee)//2,
              'native_ptc_material_gate_passed':True, 'whole_network_and_ci_accepted':False,
              'proving_or_signing_jobs':0}
    native.write_json(output/'report.json', report, True)
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--dora', required=True)
    parser.add_argument('--slot', type=int, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--require-present-majority', action='store_true')
    args = parser.parse_args()
    print(json.dumps(run(args.root.resolve(), args.dora, args.slot, args.output, args.require_present_majority)))


if __name__ == '__main__':
    main()
