#!/usr/bin/env python3
"""Source-bound latest native PROOF qualification; no devnet/public promotion."""
import argparse
import hashlib
import json
from pathlib import Path

from check_b import need, read_events

ROOT = Path(__file__).resolve().parents[2]
MANIFEST = ROOT / 'specs/hegota/experiments/proof-hasclaim-native/manifest.json'
REVIEW = ROOT / json.loads(MANIFEST.read_text())['review']
REVISION = 'c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a'
MODE3_REVISION = '75fa26cc90d42dbb34e34fa69e7363ae7cc4c7e0'
MODULE = 'github.com/eth2030/eth2030/'
REQUIRED = {
    'core/types': ['TestProofClaimsOfficialIdentifyingHashVectors',
                   'TestProofClaimsRejectReadWithoutChangingHistoricalProfile'],
    'core/config': ['TestProofClaimsRevisionIsExplicitPersistedAndIncompatible'],
    'core/vm': ['TestProofClaimsMembershipFullWordsStackGasAndVisibility',
                'TestProofClaimsClaimOnlyCallsAndStatefulPurePrecompile',
                'TestProofClaimsCallsContinueAndDelegationResolvesEmpty'],
    'core/execution': ['TestProofClaimsNativeAuthorizationIdentityAndRollback',
                      'TestProofClaimsNativeTrustedWalletAndBAL',
                      'TestProofClaimsSelfdestructBeneficiaryIsTransferNotClaim',
                      'TestProofClaimsNonProofEntryPreservesAccessBoundary',
                      'TestProofClaimsDelegationAndOrdinarySettlement',
                      'TestProofClaimsAccountMigrationP256RecoveryAndAuthority'],
    'txpool': ['TestProofClaimsPoolHelperReservationAndRevalidation',
                'TestProofClaimsInvalidProtocolProofRejectsBeforeSenderState'],
    'node': ['TestProofClaimsThroughRPCP2PEngineReorgAndRestart'],
}
REQUIRED['core/types'] += ['TestProofClaimsMode3OfficialVectors', 'TestProofClaimsRevisionRejectsWrongModeAndProofReads']
REQUIRED['core/config'] += ['TestProofClaimsMode3AuthorityAndHistoryRemainSeparate']
REQUIRED['core/execution'] += ['TestProofClaimsNativeAuthorizationIdentityAndRollbackMode3', 'TestProofClaimsNativeTrustedWalletAndBALMode3']
REQUIRED['txpool'] += ['TestProofClaimsPoolHelperReservationAndRevalidationMode3', 'TestProofClaimsInvalidProtocolProofRejectsBeforeSenderStateMode3']
REQUIRED['node'] += ['TestProofClaimsMode3ThroughRPCP2PEngineReorgAndRestart', 'TestProofClaimsMode3AdoptionThroughRPCP2PEngineReorgAndRestart']
PQ_TEST = MODULE + 'pqlab/integration::TestProofClaimsFreshPQPrimaryExecution'
PQ_NODE_TEST = MODULE + 'pqlab/integration::TestProofClaimsPQNodeHTTPBuildImportRestart'
PQ_MODE3 = {MODULE + 'pqlab/integration::' + name for name in (
    'TestProofClaimsMode3FreshPQPrimaryExecution',
    'TestProofClaimsMode3PQNodeHTTPBuildImportRestart',
    'TestProofClaimsMode3AdoptionPQNodeHTTPBuildImportRestart')}
FILES = {
    'pkg/core/types/transaction.go', 'pkg/core/types/frame_8141.go',
    'pkg/core/types/frame_extensions_d.go', 'pkg/core/config/chain_config.go',
    'pkg/core/config/chain_config_forks.go', 'pkg/core/config/proof12714.go',
    'pkg/core/execution/frame_8141.go', 'pkg/core/execution/processor.go',
    'pkg/core/execution/proof12714_lifecycle_test.go',
    'pkg/core/vm/amsterdam_gas_table.go', 'pkg/core/vm/delegation_gas.go',
    'pkg/core/execution/amsterdam_message.go', 'pkg/core/vm/frame_8141.go', 'pkg/core/vm/instructions.go',
    'pkg/core/vm/interpreter.go', 'pkg/core/vm/proof12714.go',
    'pkg/core/chain/blockchain.go', 'pkg/core/framepay/paymaster_12041.go',
    'pkg/research/pq8288/integration/node_e2e_test.go',
    'pkg/research/pq8288/integration/node_fixture_test.go',
    'pkg/research/pq8288/integration/execution_controls_test.go',
    'pkg/core/framepay/paymaster_proof_claims.go', 'pkg/node/genesis_loader.go',
    'pkg/node/backend/engine_backend.go', 'pkg/node/backend/engine_bogota.go',
    'pkg/node/frame_8141_integration_test.go', 'pkg/eth/handler.go',
    'pkg/eth/protocol_handler.go', 'pkg/eth/sparse_relay.go',
    'pkg/txpool/frame_8141.go', 'pkg/txpool/txpool.go',
    'tools/hegota/check_proof_claims.py', 'tools/hegota/test_proof_claims.py',
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def sources():
    paths = set(FILES)
    for pattern in ('pkg/**/proof_claims*.go',
                    'pkg/core/framepay/contracts/proof-claims/*',
                    'specs/hegota/experiments/proof-hasclaim-native/*',
                    'specs/hegota/experiments/proof-claims-75fa26cc/*'):
        paths.update(str(p.relative_to(ROOT)) for p in ROOT.glob(pattern) if p.is_file())
    return {p: sha(ROOT / p) for p in sorted(paths)}


def required():
    return {MODULE + p + '::' + t for p, names in REQUIRED.items() for t in names}


def verify(report):
    need(report['mode3_revision'] == MODE3_REVISION and set(report['required_mode3_pq_tests']) == PQ_MODE3, 'mode-3 qualification missing')
    need(report['revision'] == REVISION and report['public_activation'] is False
         and report['independent_client_devnet'] is False, 'profile/scope changed')
    need(report['source_files'] == sources(), 'latest PROOF source evidence is stale or incomplete')
    current = json.loads((ROOT / 'evidence/hegota-a/runtime.json').read_text())
    need(report['main_source_fingerprint'] == current['source_fingerprint_sha256'],
         'shared runtime evidence differs')
    need(set(report['required_main_tests']) == required()
         and report['required_pq_test'] == PQ_TEST and report['required_pq_node_test'] == PQ_NODE_TEST, 'native consumers missing')
    for run in report['runs']:
        need(run['named'].get('fail', 0) == 0
             and run['completed_packages'] == sum(run['packages'].values()),
             'incomplete or failed run')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--write', action='store_true')
    parser.add_argument('--full', type=Path)
    parser.add_argument('--race', type=Path)
    parser.add_argument('--pq', type=Path)
    args = parser.parse_args()
    path = REVIEW / 'QUALIFICATION.json'
    if args.write:
        need(args.full and args.race and args.pq, 'actual full/race/PQ logs required')
        full, a = read_events(args.full)
        race, b = read_events(args.race)
        pq, c = read_events(args.pq)
        need(required() <= full and required() <= race, 'latest native tests not executed in both modes')
        need({PQ_TEST, PQ_NODE_TEST} | PQ_MODE3 <= pq, 'real leanSPHINCS latest native/node execution missing')
        current = json.loads((ROOT / 'evidence/hegota-a/runtime.json').read_text())
        report = {'date': '2026-12-05', 'timezone': 'Asia/Shanghai', 'revision': REVISION,
                  'mode3_revision': MODE3_REVISION, 'required_mode3_pq_tests': sorted(PQ_MODE3),
                  'source_files': sources(), 'main_source_fingerprint': current['source_fingerprint_sha256'],
                  'required_main_tests': sorted(required()), 'required_pq_test': PQ_TEST, 'required_pq_node_test': PQ_NODE_TEST,
                  'runs': [a, b, c], 'public_activation': False, 'independent_client_devnet': False,
                  'scope': 'Explicit latest native PROOF/HASCLAIM, real signatures and node RPC/P2P/Engine/reorg/disk restart; not aggregation or official devnet acceptance.'}
        path.write_text(json.dumps(report, indent=2) + '\n')
    verify(json.loads(path.read_text()))
    print(json.dumps({'latest_native_proof': 'pass', 'main_required': len(required()),
                      'real_pq_required': 2 + len(PQ_MODE3), 'public_activation': False}))


if __name__ == '__main__':
    main()
