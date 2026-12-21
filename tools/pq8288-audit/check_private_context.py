#!/usr/bin/env python3
"""Bind retained private-genesis transactions/headers to official proof results.

Private Frame decoding reuses the existing independent Python audit. Signature
and aggregate proof verdicts remain the official SDK's, outside this script.
"""
import argparse
import base64
import hashlib
import json
from pathlib import Path
import sys


def need(ok,message):
    if not ok:raise ValueError(message)


def check_commitments(proof,claims,block,keccak):
    ordered=sorted(set(claims))
    proof_keccak=keccak(proof).hex()
    dependencies=keccak(b''.join(key+message for key,message in ordered)).hex()
    need('0x'+proof_keccak==block['proof_hash'],'Keccak proof commitment differs from the recorded header')
    need('0x'+dependencies==block['dependencies_hash'],'exact dependency union differs from the recorded header')
    return {'proof_sha256':hashlib.sha256(proof).hexdigest(),'proof_keccak256':proof_keccak,
            'dependencies_keccak256':dependencies,'claims':len(ordered)}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--el-source',type=Path,required=True);p.add_argument('--context',type=Path,required=True)
    p.add_argument('--response',type=Path,required=True);p.add_argument('--native-report',type=Path,required=True)
    p.add_argument('--output',type=Path,required=True);a=p.parse_args()
    source=a.el_source/'pkg/devnet/pq8288-genesis';sys.path.insert(0,str(source))
    import native_audit as audit
    import verify
    import rlp
    context=json.loads(a.context.read_text());response=json.loads(a.response.read_text());native=json.loads(a.native_report.read_text())
    claims=[];inline=[];records=[]
    for row in context['transactions']:
        raw=verify.data(row['transaction']);statement=audit.transaction_statement(raw)
        need(statement['id']==row['id'],'retained transaction identity differs')
        claims.extend(statement['claims'])
        for frame in rlp.decode(raw[1:])[4]:
            if frame[0]==b'\x03':
                data=frame[5];key=data[:32];message=data[32:64]
                if message==bytes(32):message=verify.data(statement['signature_hash'])
                need(len(data[64:])==7740,'expected current inline leanSPHINCS witness')
                inline.append({'Claim':{'Key':list(key),'Message':list(message)},'Signature':base64.b64encode(data[64:]).decode()})
        records.append({'id':row['id'],'signing_hash':statement['signature_hash'],'mode5_claims':len(statement['claims'])})
    actual=[(bytes(c['Key']),bytes(c['Message'])) for c in response['Claims']]
    need(sorted(set(claims))==actual,'proof statement differs from the actual transaction declarations')
    need(len(context['blocks'])==1,'this retained canonical campaign must have one actual execution block')
    block=context['blocks'][0]
    need(sorted(block['transactions'])==sorted(r['id'] for r in records),'canonical transaction list differs')
    need(all(r['blockHash']==block['execution_block'] for r in context['receipts']),'recorded receipt block differs')
    proof=base64.b64decode(response['Proof'],validate=True);checks=check_commitments(proof,claims,block,verify.digest)
    need(checks['proof_keccak256']==native['actual_proof_keccak256']
         and checks['dependencies_keccak256']==native['private_profile_dependencies_hash'], 'official Rust and independent Python statement/header hashes differ')
    report={'execution_block':block['execution_block'],'number':block['number'],'transactions':records,
        'commitments':checks,'inline_proof_witnesses':len(inline),
        'inline_claims_in_dependency_aggregate':[ (bytes(s['Claim']['Key']),bytes(s['Claim']['Message'])) in actual for s in inline],
        'private_decoder_source_sha256':hashlib.sha256((source/'native_audit.py').read_bytes()).hexdigest(),
        'scope':'Historical canonical association from retained evidence, not a new live devnet/interop run.'}
    with a.output.open('x') as f:json.dump(report,f,indent=2);f.write('\n')
    with a.output.with_suffix('.inline-signatures.json').open('x') as f:json.dump(inline,f,indent=2);f.write('\n')
    print(json.dumps(report),flush=True)


if __name__=='__main__':main()
