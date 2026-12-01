#!/usr/bin/env python3
"""Re-admit preserved native devnet observations and execute falsification controls."""
import argparse,copy,hashlib,json,subprocess,sys
from pathlib import Path
HERE=Path(__file__).resolve().parent;ROOT=HERE.parents[2]
sys.path.insert(0,str(ROOT/'tools/hegota'))
import run_proof12714_devnet as suite

def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--fixture-tool',type=Path,required=True);args=p.parse_args();report=json.loads((HERE/'DEVNET_QUALIFICATION.json').read_text())
 suite.need(report['verified_checkout']=='19e7327f34fb8057dc33732cf8332900ea21ac8f' and report['checkout_parents']==['28506ab19e61f33198d24028a54c53060f9c3269','a71f8fa44308c235295f50cc07ee396d9ef60872'],'wrong tested merge/PR baseline')
 suite.need(report['independent_el_qualified'] is False and report['public_release_qualified'] is False,'private observation promoted to public/independent-EL result')
 suite.need(report['verifier_sha256']==sha(Path(__file__)),'verification tool changed')
 checked=0
 for profile in ('proof-immediate','proof-deferred'):
  meta=report['profiles'][profile];path=HERE/meta['archive'];suite.need(sha(path)==meta['archive_sha256'],'archive changed');bundle=json.loads(path.read_text())
  manifest=json.loads(subprocess.check_output([str(args.fixture_tool.resolve()),'--profile',profile,'--manifest'],text=True))
  def admit(x):
   e=x['evidence'];suite.need(e['profile']==profile and x['details']['manifest']['profile']==profile,'profile labels disagree')
   suite.need(e['public_complete'] is False and e['independent_el'] is False,'private evidence scope promoted')
   els=[v for k,v in e['nodes'].items() if k.startswith('el-')]
   suite.need(len(els)==2 and all(v['image']=='eth2030:feature-'+profile and v['image_id'] for v in els),'wrong native profile image')
   return suite.admit(e,x['details'],x['engine_events'],report['verified_checkout'],manifest)
  result=admit(bundle);suite.need(result==meta['admission'],'admission changed')
  mutations=[
   lambda x:x['details']['positive_cases'].pop(),
   lambda x:x['details']['negative_cases'].pop(),
   lambda x:x['details']['positive_cases'][0]['readback']['receipt']['frameResults'][0].update(gasUsed='0x1'),
   lambda x:x['details']['positive_cases'][0]['readback'].update(nonces=[0,0]),
   lambda x:x['details']['positive_cases'][0]['readback'].update(balances=[1,1]),
   lambda x:x['details']['positive_cases'][0]['readback'].update(storage=[0,0]),
   lambda x:x['engine_events'][0].pop(),
   lambda x:x['details']['finality']['cases'][0]['beacon_blocks'][0].update(finalized=False),
   lambda x:x['details']['restart']['retained_cases'].pop(),
   lambda x:x['evidence'].update(source='0'*40),
   lambda x:x['evidence'].update(enclave_removed=False),
   lambda x:x['details']['negative_cases'][0].update(errors=[{},{}]),
   lambda x:x['evidence'].update(profile='proof-deferred' if profile=='proof-immediate' else 'proof-immediate'),
   lambda x:x['evidence'].update(public_complete=True),
   lambda x:x['evidence'].update(independent_el=True),
   lambda x:x['evidence']['nodes']['el-1-geth-lighthouse'].update(image='foreign'),
  ]
  for mutation in mutations:
   altered=copy.deepcopy(bundle);mutation(altered)
   try:admit(altered)
   except (ValueError,KeyError,TypeError,IndexError):checked+=1
   else:raise ValueError('false-positive archive admission')
 print(json.dumps({'result':'pass','profiles':2,'positive_cases':20,'negative_cases':18,'rejected_archive_mutations':checked,'independent_el':False,'official_release':False}))
if __name__=='__main__':main()
