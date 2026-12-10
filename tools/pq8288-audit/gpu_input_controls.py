#!/usr/bin/env python3
"""Exercise the retained GPU worker's input/cache checks on public fixtures only.

HTTP refusal is recorded as producer input-policy evidence, not as a standalone
cryptographic proof. Successful controls are verified by official py-lean-pq.
"""
import argparse
import base64
import copy
import hashlib
import json
import time
from pathlib import Path
import urllib.error
import urllib.request

import py_lean_pq as lpq


def need(ok,message):
    if not ok:raise ValueError(message)


def wait_ready(url, token, expected_worker, timeout=30):
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        req=urllib.request.Request(url+'/readyz',headers={'Authorization':'Bearer '+token})
        try:
            with urllib.request.urlopen(req,timeout=5) as response:status=json.load(response)
        except (urllib.error.URLError, TimeoutError):
            time.sleep(.1)
            continue
        need(status.get('status')=='ready' and status.get('backend')=='cuda'
             and status.get('proofProtocol')==5 and status.get('workerSHA256')==expected_worker,
             'ready response does not identify the pinned CUDA prover')
        return status
    raise TimeoutError('owned GPU service did not become ready before testing')


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--url',required=True);p.add_argument('--token-file',type=Path,required=True)
    p.add_argument('--request',type=Path,required=True);p.add_argument('--output',type=Path,required=True)
    p.add_argument('--worker-sha256',default='b2d689686d8a1fb9e5498d2cd62089118d81d5128377ec479d54642583dc2f3c')
    a=p.parse_args();need(a.url.startswith('http://127.0.0.1:'),'this regression uses an owned loopback service')
    token=a.token_file.read_text().strip();request=json.loads(a.request.read_text());rows=[]
    need(lpq.__version__=='0.22.0' and lpq.PROTOCOL_VERSION==5,'official verifier version differs')
    lpq.setup(2)
    ready=wait_ready(a.url,token,a.worker_sha256)
    a.output.mkdir(exist_ok=False)

    def send(job):
        raw=json.dumps(job).encode()
        req=urllib.request.Request(a.url+'/v4/proofs',data=raw,headers={'Authorization':'Bearer '+token,'Content-Type':'application/json'})
        try:
            with urllib.request.urlopen(req,timeout=125) as r:return r.status,json.load(r),dict(r.headers)
        except urllib.error.HTTPError as e:return e.code,json.load(e),dict(e.headers)

    def positive(name):
        status,result,headers=send(request)
        need(status==200 and result.get('Status')=='proved','healthy GPU positive failed')
        proof=base64.b64decode(result['Proof'],validate=True)
        expected=sorted({(bytes(s['Claim']['Key']),bytes(s['Claim']['Message'])) for s in request['Signatures']})
        actual=[(bytes(c['Key']),bytes(c['Message'])) for c in result['Claims']]
        need(actual==expected,'GPU positive returned a different claim set')
        lpq.Aggregate.from_bytes(proof,[],expected)
        trees=int(next(v for k,v in headers.items() if k.lower()=='x-eth2030-gpu-trees'))
        (a.output/(name+'.json')).write_text(json.dumps(result,indent=2)+'\n')
        return result,{'http_status':status,'claims':len(expected),'confirmed_gpu_trees':trees,'official_verified':True,'proof_sha256':hashlib.sha256(proof).hexdigest()}

    original,before=positive('positive-before')
    for i in range(len(request['Signatures'])):
        bad=copy.deepcopy(request);raw=bytearray(base64.b64decode(bad['Signatures'][i]['Signature'],validate=True));raw[-1]^=1
        bad['Signatures'][i]['Signature']=base64.b64encode(raw).decode()
        status,result,_=send(bad)
        need(status==503 and 'Proof' not in result and result.get('error')=='prover unavailable','GPU raw signature/cache refusal differs')
        rows.append({'kind':'corrupt-signature-before-cached-result','index':i,'http_status':status,'body':result})
    for part in ['Key','Message']:
        bad=copy.deepcopy(request);bad['Signatures'][0]['Claim'][part][0]^=1
        status,result,_=send(bad)
        need(status==503 and 'Proof' not in result,'GPU accepted a raw signature under a changed claim')
        rows.append({'kind':'changed-'+part.lower(),'http_status':status,'body':result})
    sig=copy.deepcopy(request['Signatures'][0]);raw=bytearray(base64.b64decode(sig['Signature']));raw[-1]^=1;sig['Signature']=base64.b64encode(raw).decode()
    duplicate={'Version':4,'Action':'prove','Children':[{k:original[k] for k in ['Proof','Claims']}],'Signatures':[sig]}
    status,result,_=send(duplicate)
    need(status==503 and 'Proof' not in result,'valid child hid a corrupt raw duplicate signature')
    rows.append({'kind':'valid-child-plus-invalid-duplicate','http_status':status,'body':result})
    _,after=positive('positive-after')
    report={'schema':1,'pinned_ready':ready,'positive_before':before,'negative_cases':rows,'positive_after':after,
        'all_producer_input_controls_passed':True,
        'scope':'Producer input/cache refusal plus independent verification of healthy outputs; HTTP failure alone is not cryptographic invalidity.'}
    (a.output/'report.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps({'negative_cases':len(rows),'positive_before':before,'positive_after':after}),flush=True)


if __name__=='__main__':main()
