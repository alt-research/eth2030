#!/usr/bin/env python3
"""Build portable offline cases from fixed Python goldens and an upstream KAT."""
import hashlib
import json
from pathlib import Path
from codec_goldens import encode, keccak
from proof12714_goldens import budget, signing_hash

ROOT=Path(__file__).resolve().parents[2]
BASE=ROOT/'specs/hegota/experiments/m0-m1'
PROFILE='proof-12714-9c7074e0'

def artifacts():
    text=(BASE/'upstream/ethlib/verify_valid_known_answer.yaml').read_text()
    # This exact upstream fixture uses a deliberately restricted scalar YAML
    # format. Reject format drift instead of evaluating arbitrary YAML tags.
    lines=text.splitlines()
    if lines[0]!='input:' or lines[-1]!='output: true': raise ValueError('KAT format drift')
    fields={}
    for line in lines[1:-1]:
        key,value=line.strip().split(': ',1)
        if key not in ('public_key','message','signature') or key in fields or not value.startswith("'0x") or not value.endswith("'"): raise ValueError('KAT scalar format drift')
        fields[key]=bytes.fromhex(value[3:-1])
    if set(fields)!={'public_key','message','signature'}:raise ValueError('incomplete KAT')
    addresses=dict(secp256k1='0x'+'00'*18+'1001',p256='0x'+'00'*18+'1002',leansphincs='0x'+'00'*18+'1003')
    claim=fields['public_key']+fields['message']+fields['signature']
    payload=[1337,0,'0x'+'11'*20,[[4,0,addresses['leansphincs'],[20000,0],0,'0x'+claim.hex()],[1,3,'0x',[20000,0],0,'0x00']],[10**18,1],[]]
    requests={};expectations=[]
    for case_id,mutation,verify,outcome in [
        ('lean-kat',None,True,'completed'),
        ('lean-invalid', 'signature',True,'rejected'),
        ('unknown-verifier','target',True,'rejected'),
        ('inspection-only',None,False,'completed'),
    ]:
        import copy
        p=copy.deepcopy(payload)
        if mutation=='signature':
            changed=bytearray(claim);changed[-1]^=1;p[3][0][5]='0x'+changed.hex()
        if mutation=='target':p[3][0][2]='0x'+'00'*18+'2000'
        raw=encode(p)
        request=dict(schema_version=1,case_id=case_id,profile=PROFILE,transaction='0x'+raw.hex(),verify_builtins=verify,verifiers=addresses)
        serialized=json.dumps(request,indent=2)+'\n'
        requests[f'cases/{case_id}.json']=serialized
        expectations.append(dict(case_id=case_id,path=f'cases/{case_id}.json',request_sha256=hashlib.sha256(serialized.encode()).hexdigest(),outcome=outcome,
            transaction_hash='0x'+keccak(raw).hex(),signing_hash='0x'+signing_hash(p),budget=budget(p),
            builtin_verification=('not_requested' if not verify else 'passed' if outcome=='completed' else 'failed'),
            proof_count=1 if verify and outcome=='completed' else 0))
    return requests,dict(schema_version=1,profile=PROFILE,scope='offline-proof-primitives',cases=expectations)

def check_or_write(write=False):
    files,expected=artifacts();files['expected.json']=json.dumps(expected,indent=2)+'\n'
    for path,content in files.items():
        dest=BASE/path
        if write:dest.parent.mkdir(parents=True,exist_ok=True);dest.write_text(content)
        elif dest.read_text()!=content:raise ValueError('portable case/oracle drift: '+path)
    return expected

if __name__=='__main__':
    import argparse
    parser=argparse.ArgumentParser();parser.add_argument('--write',action='store_true');args=parser.parse_args()
    j=check_or_write(args.write);print(f'Verified {len(j["cases"])} portable offline cases')
