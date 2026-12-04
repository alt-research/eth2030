#!/usr/bin/env python3
"""Reproduce the pinned proposal with explicit local immutable assignments."""
import argparse,hashlib,json,os,shlex,subprocess
from pathlib import Path
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[4]
SOURCE=ROOT/'specs/hegota/experiments/proof-hasclaim-native'
parser=argparse.ArgumentParser();parser.add_argument('--check',action='store_true');args=parser.parse_args()
compiler=shlex.split(os.environ.get('SOLC','solc'))
version=subprocess.check_output(compiler+['--version'],text=True).strip()
if '0.8.38+commit.1835d247' not in version:raise ValueError('compiler must be solc 0.8.38+commit.1835d247')
def emit(name,value):
    path=HERE/name
    if args.check:
        if path.read_text()!=value:raise ValueError('artifact differs: '+name)
    else:path.write_text(value)
settings={'optimizer':{'enabled':True,'runs':200},'evmVersion':'osaka','outputSelection':{'*':{'*':['evm.bytecode.object','evm.deployedBytecode.object','evm.deployedBytecode.immutableReferences']}}}
records={}
for language,name,immutables,outname in [
 ('Yul','CanonicalPaymasterPay.yul',{'self':0x7411},'helper'),
 ('Solidity','CanonicalPaymaster.sol',{'7':0x7411,'9':0x81a1},'paymaster')]:
    source=(SOURCE/name).read_text()
    active_settings=dict(settings)
    if language=='Solidity':active_settings['metadata']={'bytecodeHash':'none','appendCBOR':False}
    request={'language':language,'sources':{name:{'content':source}},'settings':active_settings}
    result=subprocess.run(compiler+['--standard-json'],input=json.dumps(request),text=True,capture_output=True,check=True)
    output=json.loads(result.stdout[result.stdout.index('{'):])
    errors=[e['formattedMessage'] for e in output.get('errors',[]) if e['severity']=='error']
    if errors:raise ValueError('\n'.join(errors))
    evm=next(iter(output['contracts'][name].values()))['evm'];runtime=bytearray.fromhex(evm['deployedBytecode']['object'])
    refs=evm['deployedBytecode']['immutableReferences']
    if set(refs)!=set(immutables):raise ValueError('immutable identity changed')
    for key,positions in refs.items():
        for pos in positions:
            if pos['length']!=32:raise ValueError('immutable width changed')
            runtime[pos['start']:pos['start']+32]=immutables[key].to_bytes(32,'big')
    emit(outname+'.hex',runtime.hex()+'\n')
    emit(outname+'-init.hex',evm['bytecode']['object']+'\n')
    records[name]={'compiler_settings':active_settings,'source_sha256':hashlib.sha256(source.encode()).hexdigest(),'immutable_references':refs,'local_values':immutables,'runtime_sha256':hashlib.sha256(runtime).hexdigest(),'runtime_bytes':len(runtime)}
emit('build.json',json.dumps({'revision':'c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a','compiler':'0.8.38+commit.1835d247','settings':settings,'artifacts':records,'qualification':'explicit local helper/verifier assignments; no official canonical address selected'},indent=2)+'\n')
