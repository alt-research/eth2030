#!/usr/bin/env python3
"""Execute signed six-field PROOF transactions with two native EL/independent CL pairs.
This is private-profile interoperability, not independent-EL or official devnet qualification.
"""
import argparse,hashlib,importlib.util,json,os,signal,time
from pathlib import Path
from uuid import uuid4
ROOT=Path(__file__).resolve().parents[2]
def load(name,path):
    spec=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
feature=load('proof_feature_helpers',ROOT/'pkg/devnet/kurtosis/scripts/run-hegota-features.py')
external,base,network=feature.external,feature.base,feature.network
PROFILES=('proof-immediate','proof-deferred')
POSITIVE=('store','sponsored-store','canonical-paymaster','paid-revert','atomic-revert','expiry','pure-valid','p256','lean-kat','adopt')
NEGATIVE=('bad-signature','wrong-chain','insufficient-fee','no-payment','expired','pure-forbidden','lean-invalid')
need=feature.need

def validate(read,signed,manifest):
    receipt,block=read['receipt'],read['block'];case=signed['case']
    need(receipt['transactionHash']==signed['transaction'] and receipt['blockHash']==block['hash'],'unbound transaction/receipt')
    need(block['transactions']==[signed['transaction']],'fee/state comparison needs one transaction per block')
    proof_count=2 if case in ('sponsored-store','canonical-paymaster','paid-revert','pure-valid','p256','lean-kat') else 1
    expected=[1]*(proof_count+2+(case in ('sponsored-store','canonical-paymaster','paid-revert','expiry'))+(2 if case=='atomic-revert' else 0))
    if case=='paid-revert':expected[-1]=0
    if case=='atomic-revert':expected[-2:]=[0,2]
    frames=receipt['frameResults'];need([int(f['status'],16) for f in frames]==expected,'incorrect frame results')
    for i in range(proof_count):need(int(frames[i]['gasUsed'],16)==(6000 if case=='pure-valid' and i==0 else 7000 if case=='p256' and i==0 else 13300 if case=='lean-kat' and i==0 else 3100),'proof budget refunded or mischarged')
    need(receipt['type']=='0x6' and receipt['payer'].lower()==read['payer'].lower(),'wrong typed receipt/payer')
    need(receipt['status']==('0x0' if 0 in expected else '0x1'),'aggregate receipt hid body failure')
    need(read['nonces'][1]==read['nonces'][0]+1,'sender nonce not consumed exactly once')
    charge=int(receipt['gasUsed'],16)*(int(block['baseFeePerGas'],16)+1000000000)
    need(read['balances'][0]-read['balances'][1]==charge,'payer fee does not match actual receipt')
    stores=case in ('store','sponsored-store','canonical-paymaster','expiry','pure-valid','p256','lean-kat')
    need(read['storage'][1]==(signed['value'] if stores else read['storage'][0]),'wrong application storage/rollback')
    need(len(receipt['logs'])==(1 if stores else 0),'missing or reverted logs')
    if case in ('paid-revert','atomic-revert'):need(read['reverter']==[7,7],'body failure leaked state')
    if case=='adopt':need(read['codes'][0]!=read['codes'][1] and read['codes'][1]==manifest['adopted_code'],'adopted code did not persist')

def readback(rpc,signed,profile,manifest):
    receipt=network.rpc(rpc,'eth_getTransactionReceipt',signed['transaction'])
    if not receipt:return None
    at=receipt['blockNumber'];parent=hex(int(at,16)-1);case=signed['case']
    payer=manifest['paymaster'] if case=='canonical-paymaster' else manifest['sponsor'] if case in ('sponsored-store','paid-revert') else manifest['sender']
    block=network.rpc(rpc,'eth_getBlockByNumber',at,False)
    result={'receipt':receipt,'block':block,'timestamp':block['timestamp'],'payer':payer,
      'nonces':[int(network.rpc(rpc,'eth_getTransactionCount',manifest['sender'],h),16) for h in (parent,at)],
      'balances':[int(network.rpc(rpc,'eth_getBalance',payer,h),16) for h in (parent,at)],
      'storage':[int(network.rpc(rpc,'eth_getStorageAt',manifest['store'],'0x0',h),16) for h in (parent,at)]}
    if case in ('paid-revert','atomic-revert'):result['reverter']=[int(network.rpc(rpc,'eth_getStorageAt',manifest['reverter'],'0x0',h),16) for h in (parent,at)]
    if case=='adopt':result['codes']=[network.rpc(rpc,'eth_getCode',manifest['adopter'],h) for h in (parent,at)]
    validate(result,signed,manifest);return result

def admit(evidence,details,events,source,manifest):
    need(evidence['result']=='pass' and evidence['enclave_removed'] is True,'incomplete campaign/cleanup')
    need(evidence['source']==source and evidence['consensus_source']==external.CL_REVISION and evidence['package_source']==base.PACKAGE_REV,'wrong source identities')
    need(evidence['profile'] in PROFILES and details['manifest']==manifest,'wrong experiment profile or allocations')
    records=details['positive_cases'];need([r['signed']['case'] for r in records]==list(POSITIVE),'missing/duplicate native case')
    need([r['case'] for r in details['negative_cases']]==list(NEGATIVE)+['replay','legacy-schema'],'missing/duplicate negative control')
    for n in details['negative_cases']:
        need(len(n['errors'])==2 and all(isinstance(e,dict) and type(e.get('code')) is int and e.get('message') for e in n['errors']),'rejection missing on one EL')
        need(n['nonce_before']==n['nonce_after'] and len(n['nonce_before'])==2,'rejection changed nonce')
        if n['case']!='replay':need(n['peer_absence']==[{'transaction':None,'receipt':None}]*2,'rejected transaction entered pool or chain')
    for record in records:
        validate(record['readback'],record['signed'],manifest)
        need(record['peer_readbacks']==[record['readback']]*2,'peers disagree')
        block=record['readback']['receipt']['blockHash']
        for peer in events:need(any(e.get('method')=='engine_newPayloadV6' and e.get('block_hash')==block and isinstance(e.get('result'),dict) and e['result'].get('status')=='VALID' and e['result'].get('inclusionListSatisfied') is True for e in peer),'missing native Engine acceptance')
    need(details['restart']['all_tested_receipts_and_state_retained'] is True,'restart qualification missing')
    hashes={r['signed']['transaction'] for r in records};need(len(hashes)==len(records),'duplicate inclusion')
    finality=details['finality'];bindings=finality['cases'];need(len(bindings)==len(records) and {x['transaction'] for x in bindings}==hashes,'incomplete finalized beacon bindings')
    max_slot=max((int(r['readback']['timestamp'],16)-details['genesis_time'])//details['seconds_per_slot'] for r in records)
    need(len(finality['checkpoints'])==2 and all(x.get('execution_optimistic') is False and x.get('finalized') is True and int(x['data']['message']['slot'])>=max_slot for x in finality['checkpoints']),'stale or optimistic finality')
    need(len(finality['execution_finalized_heads'])==2 and all(int(x['number'],16)>=max(int(r['readback']['receipt']['blockNumber'],16) for r in records) for x in finality['execution_finalized_heads']),'execution finality omitted tested blocks')
    by_hash={r['signed']['transaction']:r for r in records}
    for item in bindings:
        record=by_hash[item['transaction']];slot=(int(record['readback']['timestamp'],16)-details['genesis_time'])//details['seconds_per_slot'];proposals=item['beacon_blocks']
        need(item['slot']==slot and len(proposals)==2 and all(p.get('execution_optimistic') is False and p.get('finalized') is True and int(p['data']['message']['slot'])==slot and p['data']['message']['body']['signed_execution_payload_bid']['message']['block_hash']==record['readback']['receipt']['blockHash'] for p in proposals),'incorrect finalized payload bid binding')
    restart=details['restart'];need(restart['before'] and restart['before']==restart['after'] and restart['live_chain_catchup_qualified'] is False,'invalid restart boundary')
    retained=restart['retained_cases'];need(len(retained)==len(records) and {x['transaction'] for x in retained}==hashes and all(x['readback']==by_hash[x['transaction']]['readback'] for x in retained),'incomplete retained historical state')
    return {'result':'pass','positive_cases':len(records),'negative_cases':len(details['negative_cases']),'independent_el':False,'official_release':False}

def native_ready(heads):
    return len(heads)==2 and all(h.get('version')=='heze' and h.get('execution_optimistic') is False for h in heads)

def run_cases(enclave,fixture,profile,manifest,output):
    rpcs=[base.endpoint(enclave,s,'rpc') for s in base.EL];beacons=[base.endpoint(enclave,s,'http') for s in base.CL]
    def ready():return native_ready([network.fetch(cl+'/eth/v2/beacon/blocks/head') for cl in beacons])
    base.wait_for(ready,420,'independent CLs did not verify execution')
    need(all(int(network.rpc(r,'eth_chainId'),16)==3151908 for r in rpcs),'wrong chain')
    spec=network.fetch(beacons[0]+'/eth/v1/config/spec')['data'];seconds=int(spec['SECONDS_PER_SLOT']);genesis_time=int(network.fetch(beacons[0]+'/eth/v1/beacon/genesis')['data']['genesis_time'])
    def signed(case,selected=None,value=42):
        nonce=int(network.rpc(rpcs[0],'eth_getTransactionCount',manifest['sender'],'latest'),16)
        result=json.loads(base.run(str(fixture),'--profile',selected or profile,'--case',case,'--nonce',str(nonce),'--value',str(value),'--expiry',str(1 if case=='expired' else int(time.time())+300)));result['value']=value;return result
    records=[];negative=[]
    for i,case in enumerate(POSITIVE):
        value=signed(case,value=100+i)
        for rpc in rpcs:need(network.rpc(rpc,'eth_sendRawTransaction',value['raw'])==value['transaction'],'submission hash changed')
        def observed():
            reads=[readback(rpc,value,profile,manifest) for rpc in rpcs]
            if not all(reads):return None
            need(reads[0]==reads[1],'peers disagree');return reads
        reads=base.wait_for(observed,120,'signed PROOF transaction not imported on both ELs')
        records.append({'signed':value,'readback':reads[0],'peer_readbacks':reads});(output/('case-'+case+'.json')).write_text(json.dumps(records[-1],indent=2)+'\n')
        print(profile,case,'actual native execution passed',flush=True)
    def reject(case,value):
        before=[network.rpc(rpc,'eth_getTransactionCount',manifest['sender'],'pending') for rpc in rpcs];errors=[];absence=[]
        for rpc in rpcs:
            response=network.fetch(rpc,{'jsonrpc':'2.0','id':1,'method':'eth_sendRawTransaction','params':[value['raw']]});error=response.get('error')
            need(isinstance(error,dict) and type(error.get('code')) is int and error.get('message'),'negative accepted or no typed RPC error: '+case);errors.append(error)
            absence.append({'transaction':network.rpc(rpc,'eth_getTransactionByHash',value['transaction']),'receipt':network.rpc(rpc,'eth_getTransactionReceipt',value['transaction'])})
        after=[network.rpc(rpc,'eth_getTransactionCount',manifest['sender'],'pending') for rpc in rpcs];need(before==after,'rejected transaction changed pending nonce')
        if case!='replay':need(absence==[{'transaction':None,'receipt':None}]*2,'rejected transaction persisted')
        negative.append({'case':case,'signed':value,'errors':errors,'nonce_before':before,'nonce_after':after,'peer_absence':absence})

    for case in NEGATIVE:reject(case,signed(case))
    reject('replay',records[0]['signed']);reject('legacy-schema',signed('store',selected='base'))
    finality=feature.finalized(beacons,rpcs,records,genesis_time,seconds)
    # The shared restart helper takes an explicit readback function below.
    restart=feature.restart(enclave,beacons,rpcs,records,profile,manifest,seconds)
    result={'manifest':manifest,'positive_cases':records,'negative_cases':negative,'finality':finality,'restart':restart,'genesis_time':genesis_time,'seconds_per_slot':seconds}
    (output/'features.json').write_text(json.dumps(result,indent=2)+'\n');return result

def main():
    parser=argparse.ArgumentParser();parser.add_argument('--profile',choices=PROFILES,required=True);parser.add_argument('--package',type=Path,required=True);parser.add_argument('--fixture-tool',type=Path,required=True);parser.add_argument('--output',type=Path,required=True);args=parser.parse_args()
    package,output=args.package.resolve(),args.output.resolve();need(base.run('git','-C',str(package),'rev-parse','HEAD')==base.PACKAGE_REV,'wrong network package');base.run('git','-C',str(package),'diff','--quiet','HEAD');need(not base.enclave_networks(),'another enclave active')
    output.mkdir(parents=True,exist_ok=False);fixture=args.fixture_tool.resolve();manifest=json.loads(base.run(str(fixture),'--profile',args.profile,'--manifest'))
    text=external.private_profile().replace('eth2030:frame-control','eth2030:feature-'+args.profile);lines=text.splitlines();indices=[i for i,l in enumerate(lines) if 'additional_preloaded_contracts:' in l];need(len(indices)==1,'ambiguous fixture allocations');i=indices[0];prefix,allocation=lines[i].split('additional_preloaded_contracts:',1);accounts=json.loads(allocation);accounts.update(manifest['accounts']);lines[i]=prefix+'additional_preloaded_contracts: '+json.dumps(accounts);profile=output/'private-profile.yaml';profile.write_text('\n'.join(lines)+'\n')
    source=base.run('git','-C',str(ROOT),'rev-parse','HEAD');enclave='hegota-proof-'+uuid4().hex[:8];was_running=base.engine_running();signal.signal(signal.SIGTERM,base.interrupt)
    evidence={'source':source,'profile':args.profile,'consensus_source':external.CL_REVISION,'package_source':base.PACKAGE_REV,'profile_sha256':hashlib.sha256(profile.read_bytes()).hexdigest(),'enclave':enclave,'public_complete':False,'independent_el':False}
    # Inject only the readback callback used by the common stop/restart helper.
    feature.readback=readback
    try:
        for image,field,expected in [('eth2030:feature-'+args.profile,'commit',source),('eth2030cl:frame-control','source_commit',external.CL_REVISION)]:need(base.run('docker','image','inspect',image,'--format','{{index .Config.Labels "'+field+'"}}')==expected,'wrong binary image identity')
        with (output/'launch.log').open('w') as log:base.run_job(['kurtosis','run',str(package),'--args-file',str(profile),'--enclave',enclave],log,600,env=dict(os.environ))
        evidence['enclave_id']=base.enclave_id('kt-'+enclave);evidence['nodes']=base.collect_images(enclave)
        details=run_cases(enclave,fixture,args.profile,manifest,output);evidence['result']='pass'
    except BaseException as error:evidence.update(result='fail',error=type(error).__name__+': '+str(error));raise
    finally:
        try:
            evidence['service_log_errors']=external.retain_service_logs(enclave,evidence.get('nodes',{}),output)
            if 'enclave_id' in evidence:
                for i,events in enumerate(external.journals(external.containers(enclave))):(output/f'engine-{i}.json').write_text(json.dumps(events)+'\n')
        finally:
            try:base.cleanup(enclave,evidence,was_running)
            finally:(output/'evidence.json').write_text(json.dumps(evidence,indent=2)+'\n')
    result=admit(evidence,details,[json.loads((output/f'engine-{i}.json').read_text()) for i in range(2)],source,manifest);(output/'admission.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result))
if __name__=='__main__':main()
