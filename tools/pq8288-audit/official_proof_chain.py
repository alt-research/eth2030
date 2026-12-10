#!/usr/bin/env python3
"""Audit retained GPU artifacts using the unmodified official leanVM Python API.

No signing, node access, ETH2030 worker or producer verdict is used. Public inputs
are key/message claims. A proof does not authenticate an attached signature's bytes.
"""
import argparse
import base64
import hashlib
import importlib
import json
from pathlib import Path
import sys
import time

SDK_REVISION = '9d84a9bf3f07f812c6ad7b7126787defa8db61f4'
VK = 'bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246'
MAX_PROOF = 1 << 20


def need(condition, message):
    if not condition:
        raise ValueError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def unique_pairs(pairs):
    result = {}
    for key, value in pairs:
        need(key not in result, 'duplicate JSON field: '+key)
        result[key] = value
    return result


def read(path):
    raw = path.read_bytes()
    need(len(raw) <= 32 << 20, 'audit JSON exceeds budget')
    return json.loads(raw, object_pairs_hook=unique_pairs)


def write(path, value):
    with path.open('x') as target:
        json.dump(value, target, indent=2)
        target.write('\n')


def octets(value, size):
    need(isinstance(value, list) and len(value) == size
         and all(type(x) is int and 0 <= x <= 255 for x in value), 'invalid octet array')
    return bytes(value)


def claim(value):
    need(isinstance(value, dict) and set(value) == {'Key', 'Message'}, 'invalid claim fields')
    return octets(value['Key'], 32), octets(value['Message'], 32)


def claims(values):
    need(isinstance(values, list) and 0 < len(values) <= 87381, 'invalid claim count')
    result = [claim(v) for v in values]
    need(result == sorted(set(result)), 'claims must be strictly sorted and unique')
    return result


def wire_claims(values):
    return [{'Key': list(k), 'Message': list(m)} for k, m in values]


def signature(value):
    need(isinstance(value, dict) and set(value) == {'Claim', 'Signature'}, 'invalid signature fields')
    key, message = claim(value['Claim'])
    raw = base64.b64decode(value['Signature'], validate=True)
    need(len(raw) == 7740, 'invalid leanSPHINCS signature length')
    return key, message, raw


def artifact(value):
    proof = base64.b64decode(value['Proof'], validate=True)
    need(0 < len(proof) <= MAX_PROOF, 'invalid proof length')
    return proof, claims(value['Claims'])


def expected_claims(request):
    need(request.get('Version') in (3, 4) and request.get('Action') == 'prove', 'not a retained proving request')
    children = request.get('Children') or []
    raw = request.get('Signatures') or []
    need(isinstance(children, list) and len(children) <= 16 and isinstance(raw, list)
         and len(raw) <= 256 and (children or raw), 'input budgets')
    union = {signature(s)[:2] for s in raw}
    for child in children:
        union.update(artifact(child)[1])
    keep = request.get('Keep')
    result = sorted(union) if keep is None else claims(keep)
    need(result and set(result) <= union, 'output contains an uncovered claim')
    return result


def changed(values, index, part):
    result = list(values)
    key, message = result[index]
    raw = bytearray((key, message)[part]); raw[0] ^= 1
    result[index] = (bytes(raw), message) if part == 0 else (key, bytes(raw))
    need(len(set(result)) == len(result) and result[index] not in values, 'mutation collided with a real claim')
    return sorted(result)


def rejection(lpq, call):
    """An unrelated exception or unavailable process must not count as rejection."""
    try:
        call()
    except lpq.LeanPqError as error:
        return {'rejected': True, 'kind': type(error).__name__, 'reason': str(error)}
    raise ValueError('negative cryptographic control unexpectedly accepted')


def official():
    lpq = importlib.import_module('py_lean_pq')
    need(lpq.__version__ == '0.22.0' and lpq.PROTOCOL_VERSION == 5, 'official tool/protocol version mismatch')
    lpq.setup(2)
    return lpq


def checked(lpq, proof, expected):
    value = lpq.Aggregate.from_bytes(proof, [], expected)
    need(not value.xmss_claims and value.sphincs_claims == expected, 'official decoded statement differs')
    return value


def node_material(directory, node):
    path = directory/node['proof_file']
    need(path.resolve().is_relative_to(directory.resolve()) and not path.is_symlink(), 'proof escaped bundle')
    raw = path.read_bytes()
    need(0 < len(raw) <= MAX_PROOF and sha(raw) == node['proof_sha256'], 'proof digest/size differs')
    return raw, claims(node['claims'])


def check_dag(nodes, source_id, final_id):
    known = {}
    for node in nodes:
        name = node['id']; values = claims(node['claims'])
        need(name not in known, 'duplicate DAG node')
        parents = node['parents']
        need(all(parent in known for parent in parents), 'missing/cyclic DAG parent')
        if parents:
            union = set().union(*(known[p] for p in parents))
            need(set(values) <= union, 'DAG node invents a claim')
            if node['operation'] == 'union':
                need(set(values) == union, 'DAG union dropped a claim')
        known[name] = set(values)
    need(source_id in known and final_id in known and known[source_id] == known[final_id], 'final statement differs')


def run(args):
    lpq = official()
    request, response = read(args.request), read(args.response)
    if 'ProofProtocol' in response:
        need(response['ProofProtocol'] == 5 and bytes(response['VerifyingKey']).hex() == VK,
             'retained response profile does not match genesis verifier')
    proof, root_claims = artifact(response)
    need(root_claims == expected_claims(request), 'retained request/output claim sets differ')
    if args.expected_source_proof_sha256:
        need(sha(proof) == args.expected_source_proof_sha256, 'trusted source proof digest differs')
    extra = [] if args.additional_signatures is None else read(args.additional_signatures)
    need(isinstance(extra, list) and len(extra) <= 512, 'additional witnesses exceed budget')
    supplied = (request.get('Signatures') or []) + extra
    witnesses = [signature(s) for s in supplied]
    indexed = {}
    for key, message, sig in witnesses:
        lpq.sphincs_verify(key, message, sig)
        indexed.setdefault((key, message), (key, message, sig))
    need(set(root_claims) <= set(indexed), 'missing original raw witness for an output claim')
    directory = args.output
    directory.mkdir(parents=True, exist_ok=False)
    (directory/'nodes').mkdir(); (directory/'inputs').mkdir()
    source_inputs = {}
    for label, path in [('request', args.request), ('response', args.response),
                        ('additional-signatures', args.additional_signatures)]:
        if path is not None:
            raw = path.read_bytes(); name='inputs/'+label+'.json'
            (directory/name).write_bytes(raw)
            source_inputs[label] = {'file':name, 'sha256':sha(raw)}
    nodes = []

    def retain(name, raw, values, parents, operation):
        checked(lpq, raw, values)
        filename='nodes/'+name+'.proof'; (directory/filename).write_bytes(raw)
        node={'id':name,'operation':operation,'parents':parents,'proof_file':filename,
              'proof_sha256':sha(raw),'proof_bytes':len(raw),'claims':wire_claims(values)}
        nodes.append(node)
        return checked(lpq, raw, values)

    parents = []
    for index, child in enumerate(request.get('Children') or []):
        raw, values = artifact(child); name='retained-child-'+str(index)
        retain(name, raw, values, [], 'external'); parents.append(name)
    original = retain('actual-gpu', proof, root_claims, [], 'external')
    controls = []; singles = []
    for i, original_claim in enumerate(root_claims):
        key, message, raw_sig = indexed[original_claim]
        row={'index':i,'key':key.hex(),'message':message.hex(),'signature_sha256':sha(raw_sig),
             'original_signature_verified':True,'whole_proof_changed_key':rejection(lpq, lambda:checked(lpq,proof,changed(root_claims,i,0))),
             'whole_proof_changed_message':rejection(lpq,lambda:checked(lpq,proof,changed(root_claims,i,1)))}
        if len(root_claims)>1:
            row['whole_proof_missing_claim']=rejection(lpq,lambda:checked(lpq,proof,root_claims[:i]+root_claims[i+1:]))
            row['whole_proof_is_not_a_single_claim_proof']=rejection(lpq,lambda:checked(lpq,proof,[original_claim]))
        bad_signatures=[]
        for offset in [0,len(raw_sig)//2,len(raw_sig)-1]:
            bad=bytearray(raw_sig);bad[offset]^=1;bad=bytes(bad)
            bad_signatures.append({'offset':offset,'sha256':sha(bad),'verdict':rejection(lpq,lambda:lpq.sphincs_verify(key,message,bad))})
        row['signature_byte_mutations']=bad_signatures
        bad=bytearray(raw_sig);bad[-1]^=1;bad=bytes(bad)
        row['invalid_raw_witness_aggregation']=rejection(lpq,lambda:lpq.aggregate(sphincs=[(key,message,bad)]))
        row['valid_child_plus_invalid_duplicate_witness']=rejection(lpq,lambda:lpq.aggregate(children=[original],sphincs=[(key,message,bad)]))
        checked(lpq,proof,root_claims)
        row['same_statement_proof_still_valid_signature_bytes_are_not_a_public_input']=True
        derived=lpq.aggregate(children=[original],sphincs_claims=[original_claim])
        name=f'claim-{i:02d}'
        single=retain(name,derived.to_bytes(),[original_claim],['actual-gpu'],'project');singles.append(single)
        row['single_proof_changed_message']=rejection(lpq,lambda:checked(lpq,derived.to_bytes(),changed([original_claim],0,1)))
        row['single_proof_changed_key']=rejection(lpq,lambda:checked(lpq,derived.to_bytes(),changed([original_claim],0,0)))
        row['uncovered_projection']=rejection(lpq,lambda:lpq.aggregate(children=[original],sphincs_claims=changed([original_claim],0,1)))
        controls.append(row)
        print(json.dumps({'claim':i,'original_signature':True,'projection':True,'negative_controls':True}),flush=True)
    recombined=lpq.aggregate(children=singles)
    retain('recombined',recombined.to_bytes(),root_claims,[f'claim-{i:02d}' for i in range(len(singles))],'union')
    # Use the actual changed member, regardless of its sorted position.
    unknown=next(c for c in changed(root_claims,0,1) if c not in root_claims)
    global_controls={'extra_claim':rejection(lpq,lambda:checked(lpq,proof,sorted(root_claims+[unknown]))),
        'wrong_signature_scheme':rejection(lpq,lambda:lpq.Aggregate.from_bytes(proof,root_claims,[]))}
    for label,index in [('deferred-bytecode',0),('vm-proof',len(proof)//2),('proof-tail',len(proof)-1)]:
        bad=bytearray(proof);bad[index]^=1
        global_controls[label]=rejection(lpq,lambda:checked(lpq,bytes(bad),root_claims))
    check_dag(nodes,'actual-gpu','recombined')
    report={'schema':1,'tool':'official py-lean-pq','version':lpq.__version__,'proof_protocol':lpq.PROTOCOL_VERSION,
        'reference_sdk_revision':SDK_REVISION,'genesis_verification_key':VK,'source_proof_sha256':sha(proof),
        'source_inputs':source_inputs,'nodes':nodes,'source_id':'actual-gpu','final_id':'recombined',
        'original_raw_signatures_verified':len(witnesses),'distinct_raw_claims':len(indexed),
        'root_claim_count':len(root_claims),'raw_witness_claims_not_in_root':wire_claims(sorted(set(indexed)-set(root_claims))),'actual_request_child_ids':parents,'per_claim':controls,
        'global_negative_controls':global_controls,'all_checks_passed':True,
        'limits':['Finite regression evidence is not a universal mathematical soundness proof.',
                  'Proof public statements bind keys/messages, not particular signature byte strings.',
                  'DAG edges record reproducible operation inputs; proof verification does not attest GPU execution or unique provenance.']}
    write(directory/'proof-chain.json',report)
    verify_bundle(directory,sha(proof),lpq)
    print(json.dumps({'proof_chain_passed':True,'claims':len(root_claims),'nodes':len(nodes),'source_proof_sha256':sha(proof)}),flush=True)


def verify_bundle(directory, expected_source, lpq=None):
    lpq=official() if lpq is None else lpq
    manifest=read(directory/'proof-chain.json')
    need(manifest['schema']==1 and manifest['source_proof_sha256']==expected_source,'source anchor mismatch')
    for entry in manifest['source_inputs'].values():
        path=directory/entry['file']
        need(path.resolve().is_relative_to(directory.resolve()) and not path.is_symlink(),'input escaped bundle')
        need(sha(path.read_bytes())==entry['sha256'],'retained source input changed')
    request=read(directory/manifest['source_inputs']['request']['file'])
    response=read(directory/manifest['source_inputs']['response']['file'])
    raw,values=artifact(response)
    need(sha(raw)==expected_source and values==expected_claims(request),'anchored request/response differ')
    original=manifest['source_id'];final=manifest['final_id'];nodes=manifest['nodes']
    need(original=='actual-gpu' and final=='recombined','unexpected chain endpoints')
    check_dag(nodes,original,final)
    indexed={n['id']:n for n in nodes}
    need(indexed[original]['proof_sha256']==expected_source,'source node differs')
    projections=[n for n in nodes if n['operation']=='project']
    need(len(projections)==len(values) and sorted(claims(n['claims'])[0] for n in projections)==values
         and all(len(claims(n['claims']))==1 and n['parents']==[original] for n in projections), 'single-claim coverage differs')
    need(indexed[final]['operation']=='union' and set(indexed[final]['parents'])=={n['id'] for n in projections},'final merge inputs differ')
    for i,child in enumerate(request.get('Children') or []):
        child_raw,child_claims=artifact(child);node=indexed.get('retained-child-'+str(i))
        need(node is not None and node['proof_sha256']==sha(child_raw) and claims(node['claims'])==child_claims,'actual input child identity differs')
    for node in nodes:
        proof,statement=node_material(directory,node);checked(lpq,proof,statement)
    raw_signatures=list(request.get('Signatures') or [])
    if 'additional-signatures' in manifest['source_inputs']:
        raw_signatures+=read(directory/manifest['source_inputs']['additional-signatures']['file'])
    covered=set()
    for signed in raw_signatures:
        key,message,sig=signature(signed);lpq.sphincs_verify(key,message,sig);covered.add((key,message))
    need(set(values)<=covered,'original raw witness coverage differs')
    return {'independently_reverified_nodes':len(nodes),'original_raw_signatures':len(raw_signatures),'root_claims':len(values)}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--request',type=Path);parser.add_argument('--response',type=Path)
    parser.add_argument('--additional-signatures',type=Path);parser.add_argument('--output',type=Path)
    parser.add_argument('--expected-source-proof-sha256')
    parser.add_argument('--verify-only',type=Path)
    args=parser.parse_args()
    if args.verify_only:
        if not args.expected_source_proof_sha256:parser.error('verify-only requires a trusted source proof digest')
        print(json.dumps(verify_bundle(args.verify_only,args.expected_source_proof_sha256)),flush=True)
    else:
        if not all([args.request,args.response,args.output]):parser.error('request, response and output are required')
        run(args)


if __name__=='__main__':main()
