#!/usr/bin/env python3
"""Admit the pinned native PQ wallet consumer without certifying a network."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

from check_b import need, read_events

ROOT = Path(__file__).resolve().parents[2]
REVIEW = ROOT / 'docs/reviews/pq-lifecycle-completion'
REPORT = REVIEW / 'QUALIFICATION.json'
PROOF = 'c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a'
ADOPTION = '8e888ebe08b05a45f217ab066331962cc1104a34'
UNIT = {'github.com/eth2030/eth2030/core/framewallet::' + n for n in (
    'TestMigrationRetiresECDSAAndPreservesAssets', 'TestWalletRejectsUnusablePrimaryAndTemplate')}
PARENT = 'github.com/eth2030/eth2030/pqlab/integration::TestPQWalletMigrationAssetsRotationRecoveryAndSponsorship'
STAGES = ('legacy-assets-before-migration', 'same-address-migration', 'pq-payment-and-business-fees',
          'approve-spend-and-revoke', 'atomic-business-failure-charges-once',
          'rotate-primary-and-reject-retired-key', 'restart-and-pq-recovery',
          'zero-primary-fails-with-fee', 'sponsored-token-payment-with-zero-eth',
          'reorg-restores-assets-and-authority')
NATIVE = {PARENT, *(PARENT+'/'+stage for stage in STAGES)}


def sources():
    paths = set(ROOT.glob('pkg/core/framewallet/**/*.go'))
    paths.update(ROOT.glob('pkg/core/framewallet/contracts/*'))
    paths.update(ROOT/p for p in (
        'pkg/research/pq8288/integration/wallet_lifecycle_test.go',
        'pkg/research/pq8288/integration/node_fixture_test.go',
        'tools/hegota/check_frame_wallet.py', 'tools/hegota/test_frame_wallet.py',
        'tools/hegota/build_frame_wallet_fixtures.py',
        'tools/hegota/check_pq_8288.py', '.github/workflows/ci.yml',
        'specs/hegota/experiments/proof-hasclaim-native/eip-8141.md',
        'specs/hegota/experiments/pq-8288-i0-i2/eip-8298-8e888ebe.md'))
    contract = ROOT/'pkg/core/framewallet/contracts/DemoAssets.sol'
    artifact = json.loads((contract.parent/'demo-assets.json').read_text())
    need(artifact['compiler'] == '0.8.38+commit.1835d247' and
         artifact['source_sha256'] == hashlib.sha256(contract.read_bytes()).hexdigest(),
         'demo contract source/compiler mismatch')
    return {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest()
            for p in sorted(paths)}


def verify(report):
    need(report['proof_revision'] == PROOF and report['adoption_revision'] == ADOPTION,
         'wallet revision mismatch')
    need(report['public_activation'] is False and report['independent_cl_finality'] is False
         and report['ecosystem_qualified'] is False, 'inflated wallet qualification')
    need(report['source_files'] == sources(), 'stale wallet source evidence')
    need(len(report['runs']) == 3, 'missing wallet execution mode')
    for i, run in enumerate(report['runs']):
        required = NATIVE if i == 2 else UNIT
        need(run['required_passes'] == {t:'pass' for t in required},
             'wallet stage missing, failed or skipped')
        need(run['named'].get('fail', 0) == 0 and run['packages'].get('fail', 0) == 0
             and run['completed_packages'] > 0
             and run['completed_packages'] == sum(run['packages'].values()),
             'incomplete wallet execution')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--write', action='store_true')
    for name in ('full','race','pq'):
        parser.add_argument('--'+name, type=Path)
    args = parser.parse_args()
    if args.write:
        need(args.full and args.race and args.pq, 'full/race/native logs required')
        runs = []
        for i, log in enumerate((args.full,args.race,args.pq)):
            passed, run = read_events(log)
            required = NATIVE if i == 2 else UNIT
            need(required <= passed, 'wallet consumer not executed')
            run['required_passes'] = {t:'pass' for t in sorted(required)}
            runs.append(run)
        report = {'date':'2026-12-04', 'timezone':'Asia/Shanghai',
                  'implementation_commit':subprocess.check_output(
                      ['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(), 'proof_revision':PROOF,
                  'adoption_revision':ADOPTION, 'source_files':sources(), 'runs':runs,
                  'public_activation':False, 'independent_cl_finality':False,
                  'ecosystem_qualified':False}
        REPORT.write_text(json.dumps(report, indent=2)+'\n')
    verify(json.loads(REPORT.read_text()))
    print(json.dumps({'native_wallet':'pass', 'unit_consumers':len(UNIT),
                      'real_pq_stages':len(STAGES), 'independent_cl_finality':False}))


if __name__ == '__main__':
    main()
