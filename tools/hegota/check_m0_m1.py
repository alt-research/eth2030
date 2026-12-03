#!/usr/bin/env python3
"""Verify the M0 launch baseline and scoped M1 primitive results, fail closed."""
import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path
from proof12714_cases import check_or_write
from proof12714_goldens import vectors

ROOT=Path(__file__).resolve().parents[2]
BASE=Path('specs/hegota/experiments/m0-m1')
PROFILE='proof-12714-9c7074e0'
REVISION='9c7074e01b8698e057aa46363761a902f4e3edd8'

def need(condition,message):
    if not condition:raise ValueError(message)

def unique(pairs):
    out={}
    for k,v in pairs:
        need(k not in out,'duplicate JSON key: '+k);out[k]=v
    return out

def read_json(path):return json.loads(path.read_text(),object_pairs_hook=unique)
def sha(raw):return hashlib.sha256(raw).hexdigest()

def validate_isolation(root=ROOT):
    for path in (root/'pkg').rglob('*.go'):
        relative=path.relative_to(root/'pkg').as_posix()
        if relative.startswith(('research/','cmd/hegota-lab/')) or relative.endswith('_test.go'):continue
        need(re.search(r'"github\.com/eth2030/eth2030/research/',path.read_text()) is None,'research package imported by native path: '+relative)

def validate_manifest(root=ROOT,manifest=None):
    manifest=manifest if manifest is not None else read_json(root/BASE/'manifest.json')
    need(manifest.get('schema_version')==1,'unsupported source manifest')
    need(manifest.get('public_activation') is False,'experiment cannot select public activation')
    profiles=manifest['profiles'];need(len(profiles)==3,'missing or duplicate profile')
    by={p['id']:p for p in profiles};need(set(by)=={'merged-pr173-native',PROFILE,'adoption-12716-761fc8a1'},'profile inventory drift')
    proof=by[PROFILE];need(proof['revision']==REVISION and proof['envelope_fields']==6 and proof['proof_placement']=='inline','wrong PROOF revision/schema')
    need('account authorization' in proof['not_qualified'] and 'multi-client devnet' in proof['not_qualified'],'qualification exclusions lost')
    references=manifest['reference_dependencies']
    need({x['path'] for x in references}=={f'refs/EIPs/EIPS/eip-{n}.md' for n in (7594,7825,7976)},'primitive dependency inventory differs')
    need(all(x['revision']=='ade9e9cab7e148bba4cd293f916a4a189cd7a8aa' and re.fullmatch('[0-9a-f]{64}',x['sha256']) for x in references),'mutable reference dependency')
    for dependency in references:
        path=root/dependency['path']
        need(path.is_file(),'required read-only reference is not initialized: '+dependency['path'])
        need(sha(path.read_bytes())==dependency['sha256'],'reference source changed')
    sources=manifest['sources'];paths=[x['path'] for x in sources];need(len(set(paths))==len(paths),'duplicate source path')
    for source in sources+manifest['preserved_baselines']:
        path=root/source['path'];need(path.resolve().is_relative_to(root.resolve()),'source path escaped repository')
        raw=path.read_bytes();need(sha(raw)==source['sha256'],'source/baseline digest mismatch: '+source['path'])
        if 'git_blob' in source:
            need(hashlib.sha1(b'blob '+str(len(raw)).encode()+b'\0'+raw).hexdigest()==source['git_blob'],'Git blob mismatch')
            need(re.fullmatch('[0-9a-f]{40}',source['revision']) is not None,'mutable source revision')
            need('/blob/'+source['revision']+'/' in source['url'],'source URL is not immutable')
    needed={'upstream/eip-8141-proof.md','upstream/eip-8298-deferred.md','upstream/CanonicalPaymaster.sol','upstream/CanonicalPaymasterPay.yul','upstream/ethlib/LICENSE','upstream/ethlib/verify_valid_known_answer.yaml',
            'observations/proof-pr.json','observations/adoption-pr.json','observations/devnet3.json'}
    needed.update('upstream/ethlib/'+x+'.lean' for x in ('Address','Constants','Digest','Encoding','Errors','Fors','Ots','Serialization','Tree','TweakableHash','Types','Verify'))
    need({str(BASE/x) for x in needed}==set(paths),'required normative source/observation inventory differs')
    comparison=read_json(root/BASE/'ethlib-comparison.json')
    trees=comparison['verification_vectors'];need(len(trees)==27 and all(x['selected_tree']==x['prior_tree'] for x in trees),'EthLib verification corpus changed')
    modules={x['path']:x for x in comparison['modules']}
    for x in sources:
        if x.get('upstream_path') in modules:need(x['git_blob']==modules[x['upstream_path']]['selected_blob'],'EthLib module snapshot differs')
    kat=root/BASE/'upstream/ethlib/verify_valid_known_answer.yaml'
    mirror=read_json(root/'pkg/crypto/leansphincs/testdata/ethlib-verify.json')
    match=next(x for x in mirror['cases'] if x['name']=='verify_valid_known_answer')
    need(sha(kat.read_bytes())==match['source_sha256'],'new normative KAT differs from reused mirror')
    decisions=read_json(root/BASE/'decisions.json')['decisions'];need({x['id'] for x in decisions}=={f'R{i:02}' for i in range(1,11)} and len(decisions)==10,'decision register incomplete')
    need(all(x.get('public_activation') is False for x in decisions),'decision silently activates a proposal')
    return manifest

def validate_result(result,expected,request_raw):
    required={'schema_version','case_id','profile','source_revision','scope','request_sha256','transaction_hash','signing_hash','budget','builtin_verification','proofs','transaction_validity','account_authorization','public_activation','outcome'}
    need(required <= set(result) and set(result) <= required|{'error'},'result fields missing or unknown')
    need(type(result.get('schema_version')) is int and result['schema_version']==1 and result.get('case_id')==expected['case_id'],'result schema/case mismatch')
    need(result.get('profile')==PROFILE and result.get('source_revision')==REVISION,'result profile/revision mismatch')
    need(result.get('scope')=='offline-proof-primitives','unexpected scope')
    need(result.get('request_sha256')==sha(request_raw)==expected['request_sha256'],'request identity mismatch')
    for field in ('transaction_hash','signing_hash','budget','outcome','builtin_verification'):
        need(result.get(field)==expected[field],'result mismatch: '+field)
    need(all(type(v) is int and 0<=v<2**64 for v in result['budget'].values()),'gas budget values must be uint64 integers')
    need(result.get('transaction_validity')=='not_evaluated' and result.get('account_authorization')=='not_evaluated' and result.get('public_activation') is False,'primitive result overclaims qualification')
    proofs=result.get('proofs');need(isinstance(proofs,list) and len(proofs)==expected['proof_count'],'missing/extra proof results')
    if proofs:
        need(proofs==[{'index':0,'scheme':'leansphincs','precompile_gas_used':13200}],'wrong KAT verifier/gas result')
        need(type(proofs[0]['index']) is int and type(proofs[0]['precompile_gas_used']) is int,'proof result integers required')
    need(bool(result.get('error'))==(expected['outcome']=='rejected'),'missing or unexpected failure reason')

def check(binary=None):
    validate_manifest()
    validate_isolation()
    need(read_json(ROOT/BASE/'proof-goldens.json')==vectors(),'independent wire/hash/pricing drift')
    expected=check_or_write()
    if binary is not None:
        for case in expected['cases']:
            raw=(ROOT/BASE/case['path']).read_bytes()
            process=subprocess.run([str(binary)],input=raw,capture_output=True,timeout=30)
            need(process.returncode==(0 if case['outcome']=='completed' else 1),'wrong CLI exit: '+case['case_id'])
            result=json.loads(process.stdout,object_pairs_hook=unique);validate_result(result,case,raw)
    return {'m0_source_contract':'pass','profile':PROFILE,'independent_goldens':14,'portable_cases':4,'runner_checked':binary is not None,'m1_complete':False,'public_activation':False}

if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--binary',type=Path);args=parser.parse_args()
    print(json.dumps(check(args.binary.resolve() if args.binary else None),indent=2))
