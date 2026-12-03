#!/usr/bin/env python3
"""Bind actual native M1 tests to source; never promote them to a public release."""
import argparse,hashlib,json,subprocess
from datetime import datetime
from pathlib import Path
from zoneinfo import ZoneInfo
from check_b import read_events,need
from check_m0_m1 import validate_manifest,validate_isolation
ROOT=Path(__file__).resolve().parents[2]
REPORT=ROOT/'docs/reviews/pr-175/NATIVE_QUALIFICATION.json'
REQUIRED={
 'core/config':['TestProof12714ConfigurationIsolationAndCompatibility'],
 'core/execution':['TestProof12714NativeDefaultPrefixReplayAndSelection','TestProof12714NativeInvalidClaimsRollback','TestProof12714NativePureContextAndColdEntry','TestProof12714NativeSponsorshipPaidBodyFailure','TestProof12714CanonicalPaymasterAndHelperIdentity','TestProof12714PaymasterWithdrawalDelayAndDirectHelper','TestProof12714NativeIntrospectionAndDataVisibility','TestProof12714AccountMigrationP256RecoveryAndAuthority','TestProof12714RecentRootBodyDoesNotAcquirePrefixException'],
 'core/vm':['TestProof12714PureCallsAndAccessIsolation','TestDeferred8298VisibilityOwnCodeAndRollback','TestDeferred8298CreationReturnAndPendingJournal','TestDeferred8298PendingGasCaptureAndCancellation'],
 'node':['TestProof12714ThroughEngineAndRestart'],
 'txpool':['TestProof12714PoolHelperReservationAndRevalidation'],
 'cmd/hegota-feature-fixture':['TestProofDevnetStimuliNativeExecution'],
 'research/hegota/proof12714':['TestIndependentWireHashPricing','TestSecpVerifierBindsKeyMessageAndCanonicalEncoding','TestP256VerifierBindsKeyMessageAndLowS','TestLeanSPHINCSIndependentEthLibCases']}
def required():return {'github.com/eth2030/eth2030/'+package+'::'+test for package,tests in REQUIRED.items() for test in tests}
def sha(raw):return hashlib.sha256(raw).hexdigest()
def verify(report):
    validate_manifest();validate_isolation()
    need(report['schema_version']==1 and report['public_activation'] is False and report['m1_complete'] is False,'qualification crossed unresolved release/independent-EL gates')
    need(set(report['passed_tests'])==required() and all(x=='pass' for x in report['passed_tests'].values()),'native criterion omitted or failed')
    need(report['source_files'],'source evidence empty')
    for p,digest in report['source_files'].items():need(sha((ROOT/p).read_bytes())==digest,'stale M1 source: '+p)
    need(report['source_fingerprint']==sha(json.dumps(report['source_files'],sort_keys=True).encode()),'M1 fingerprint differs')
    need(report['native_selected_profile_passed'] is True and report['run']['named'].get('fail',0)==0 and report['run']['completed_packages']==sum(report['run']['packages'].values()),'incomplete native run')
    need(report['open_gates'] and report['independent_el_qualified'] is False,'unqualified independent-client claim')
def main():
    p=argparse.ArgumentParser();p.add_argument('--log',type=Path,action='append');p.add_argument('--write',action='store_true');args=p.parse_args()
    if args.write:
        need(args.log,'write requires actual Go JSON logs');passed=set();runs=[]
        for path in args.log:
            tests,summary=read_events(path);passed.update(tests);runs.append(summary)
        need(required()<=passed,'missing native tests: '+str(sorted(required()-passed)))
        run={'named':{},'packages':{},'completed_packages':sum(r['completed_packages'] for r in runs),'logs':[r['log_sha256'] for r in runs]}
        for r in runs:
            for kind in ('named','packages'):
                for k,v in r[kind].items():run[kind][k]=run[kind].get(k,0)+v
        # The owned campaign sources are a fixed auditable set in the report,
        # independent of checkout depth in hosted CI.
        paths=set(json.loads((ROOT/'evidence/hegota-a/runtime.json').read_text())['source_file_sha256'])
        paths.update(str(x.relative_to(ROOT)) for pattern in ('pkg/core/proof12714/*.go','pkg/core/*/proof12714*.go','pkg/core/types/frame_proof12714*.go','pkg/core/vm/setcodefrom_8298_deferred_test.go','pkg/core/framepay/paymaster_proof12714.go','pkg/core/framepay/contracts/proof12714/*','pkg/research/hegota/proof12714/*.go','pkg/cmd/hegota-feature-fixture/proof12714*.go','tools/hegota/*m1*.py','tools/hegota/*proof12714*.py','pkg/devnet/kurtosis/scripts/hegota_proof_genesis.py','pkg/devnet/kurtosis/qualification/Dockerfile.hegota-proof','pkg/txpool/proof12714_test.go','.github/workflows/hegota-m0-m1.yml','.github/workflows/hegota-m1-devnet.yml') for x in ROOT.glob(pattern) if x.is_file())
        files={p:sha((ROOT/p).read_bytes()) for p in sorted(paths)}
        report={'schema_version':1,'date':datetime.now(ZoneInfo('Asia/Shanghai')).date().isoformat(),'timezone':'Asia/Shanghai','tested_worktree_base':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),'scope':'selected native PROOF and separate adoption candidates; no official release or independent EL qualification','native_selected_profile_passed':True,'passed_tests':{x:'pass' for x in sorted(required())},'run':run,'runs':runs,'source_files':files,'source_fingerprint':sha(json.dumps(files,sort_keys=True).encode()),'public_activation':False,'m1_complete':False,'independent_el_qualified':False,'open_gates':['official verifier/helper addresses and devnet release pin','unselected companion and FOCIL/witness compositions','independent EL network qualification; the two-pair control uses two ETH2030 ELs','general production PQ wallet/key-management qualification is separate from protocol/account-fixture tests']}
        REPORT.write_text(json.dumps(report,indent=2)+'\n')
    verify(json.loads(REPORT.read_text()))
    if args.log:
        current=set()
        for path in args.log:
            tests,_=read_events(path);current.update(tests)
        need(required()<=current,'current native execution omitted required tests')
    print(json.dumps({'native_selected_profile':'pass','required_tests':len(required()),'m1_complete':False,'public_activation':False}))
if __name__=='__main__':main()
