#!/usr/bin/env python3
"""Require source-bound latest adoption consumers without promoting a release."""
import argparse
import hashlib
import json
from pathlib import Path

from check_b import need, read_events

ROOT = Path(__file__).resolve().parents[2]
MANIFEST = ROOT/'specs/hegota/experiments/proof-adoption-latest/manifest.json'
REVISION = '8e888ebe08b05a45f217ab066331962cc1104a34'
PROOF = 'c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a'
MODULE = 'github.com/eth2030/eth2030/'
REQUIRED = {
    'core/config': ['TestLatestAdoptionRevisionAuthorityAndCompatibility'],
    'core/vm': ['TestLatestAdoptionBALUsesLastActualWrite'],
    'core/execution': ['TestLatestAdoptionProtocolCallsShareCreationAndDeletionScope',
                       'TestLatestAdoptionProtocolCallsPreserveTransactionGasState',
                       'TestLatestAdoptionClaimsMigrationP256RecoveryAndAuthority',
                       'TestLatestAdoptionAssertionCreationAndRollback'],
    'node': ['TestLatestAdoptionRPCP2PEngineBALAndRestart'],
    'sync/statesync': ['TestLatestAdoptionSnapRebaseRequiresRetainedBytecode'],
    'txpool': ['TestLatestAdoptionPoolRetirementAndReorg',
               'TestLatestAdoptionPoolMutableHelpersAndImmutableProxies'],
}
PQ = MODULE+'pqlab/integration::TestLatestAdoptionPQNodeHTTPBuildImportRestart'
PQ_REQUIRED = {PQ, *(PQ+'/'+s for s in ('mutated-signature', 'valid-foreign-key',
                'invalid-proof-import', 'adopted-wallet-authorizes-after-restart'))}
FILES = {
    'pkg/core/config/adoption_8298.go', 'pkg/core/config/adoption_8298_test.go',
    'pkg/core/config/chain_config.go', 'pkg/core/config/chain_config_ext.go',
    'pkg/core/config/chain_config_forks.go', 'pkg/node/genesis_loader.go',
    'pkg/core/vm/setcodefrom_8298.go', 'pkg/core/vm/interpreter.go',
    'pkg/core/vm/adoption_8298_latest_test.go',
    'pkg/core/execution/processor.go', 'pkg/core/execution/system_calls.go',
    'pkg/core/execution/requests.go', 'pkg/core/execution/adoption_8298_latest_test.go',
    'pkg/core/execution/proof12714_lifecycle_test.go',
    'pkg/core/execution/assertion_adoption_7906_test.go',
    'pkg/node/frame_8141_integration_test.go', 'pkg/bal/code_adoption.go',
    'pkg/bal/tracker.go', 'pkg/sync/statesync/pivot_rebase.go',
    'pkg/sync/statesync/state_sync.go', 'pkg/sync/statesync/snapshot_writer.go',
    'pkg/sync/statesync/adoption_rebase_test.go',
    'pkg/txpool/migration_8298.go', 'pkg/txpool/migration_8298_test.go',
    'pkg/txpool/frame_8141.go', 'pkg/txpool/adoption_8298_latest_test.go',
    'pkg/research/pq8288/integration/node_fixture_test.go',
    'pkg/research/pq8288/integration/node_e2e_test.go',
    'pkg/research/pq8288/integration/proof_claims_test.go',
    'tools/hegota/check_adoption_8298.py', 'tools/hegota/test_adoption_8298.py',
    'tools/hegota/check_pq_8288.py', '.github/workflows/ci.yml',
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def required():
    return {MODULE+p+'::'+t for p, names in REQUIRED.items() for t in names}


def sources():
    manifest = json.loads(MANIFEST.read_text())
    need(manifest['revision'] == REVISION and manifest['proof_revision'] == PROOF,
         'adoption source selection changed')
    paths = FILES | {str(MANIFEST.relative_to(ROOT))}
    for row in manifest['sources']:
        need(sha(ROOT/row['path']) == row['sha256'], 'normative adoption source changed')
        paths.add(row['path'])
    return {p: sha(ROOT/p) for p in sorted(paths)}


def verify(report):
    need(report['revision'] == REVISION and report['proof_revision'] == PROOF,
         'adoption revision changed')
    need(report['public_activation'] is False and report['independent_client_devnet'] is False,
         'unqualified adoption release scope')
    need(report['source_files'] == sources(), 'stale or incomplete adoption source evidence')
    current = json.loads((ROOT/'evidence/hegota-a/runtime.json').read_text())
    need(report['main_source_fingerprint'] == current['source_fingerprint_sha256'],
         'adoption runtime evidence differs')
    need(len(report['runs']) == 3, 'missing adoption execution mode')
    for i, run in enumerate(report['runs']):
        tests = required() if i < 2 else PQ_REQUIRED
        need(run['required_passes'] == {t: 'pass' for t in tests}, 'adoption consumers omitted or failed')
        need(run['named'].get('fail', 0) == 0 and run['packages'].get('fail', 0) == 0
             and run['named'].get('pass', 0) >= len(tests)
             and run['completed_packages'] > 0
             and run['completed_packages'] == sum(run['packages'].values()),
             'incomplete or failed adoption run')


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--write', action='store_true')
    for name in ('full', 'race', 'pq'):
        p.add_argument('--'+name, type=Path)
    args = p.parse_args()
    review = ROOT/json.loads(MANIFEST.read_text())['review']
    path = review/'QUALIFICATION.json'
    if args.write:
        need(args.full and args.race and args.pq, 'actual full/race/native-PQ logs required')
        runs = []
        for i, log in enumerate((args.full, args.race, args.pq)):
            passed, run = read_events(log)
            tests = required() if i < 2 else PQ_REQUIRED
            need(tests <= passed, 'required adoption consumers not executed')
            run['required_passes'] = {t: 'pass' for t in sorted(tests)}
            runs.append(run)
        runtime = json.loads((ROOT/'evidence/hegota-a/runtime.json').read_text())
        report = {'date': '2026-12-04', 'timezone': 'Asia/Shanghai',
                  'revision': REVISION, 'proof_revision': PROOF, 'source_files': sources(),
                  'main_source_fingerprint': runtime['source_fingerprint_sha256'],
                  'runs': runs, 'public_activation': False, 'independent_client_devnet': False}
        path.write_text(json.dumps(report, indent=2)+'\n')
    verify(json.loads(path.read_text()))
    print(json.dumps({'latest_adoption': 'pass', 'main_consumers': len(required()),
                      'real_pq_consumers': len(PQ_REQUIRED), 'public_activation': False}))


if __name__ == '__main__':
    main()
