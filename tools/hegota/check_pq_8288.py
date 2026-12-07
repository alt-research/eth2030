#!/usr/bin/env python3
"""Offline source lock and independent RLP/Keccak oracle for I0-I2.

Full qualification additionally requires real native tests and the compiled
artifact re-admitter. Source-only checks never establish crypto qualification.
"""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

from codec_goldens import encode, keccak, rlp

ROOT = Path(__file__).resolve().parents[2]
SPEC = Path('specs/hegota/experiments/pq-8288-i0-i2')
PINS = {8141: '040e94a488a536414436b5a574ccca9355f088ce',
        8288: '87000095e49d539ea818daadcfaacc42fdb8df6e',
        8437: 'acf1d0bd530e2cc5fe88c0aa231677e357fbb778',
        8298: '8e888ebe08b05a45f217ab066331962cc1104a34'}
BACKEND = '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b'
ENGINE = 'd2a7534cdd4a3e64487dc30a68f9dc4d6261c700'
ETHLIB = 'f0e41b61ed6349f7ae35e8a4528c7da847bf27a8'
MODULE_SUM = 'h1:e62ov4IW8cRUP5cCsr4arR9S2X3e3zCdj3jZ/7Ff720='
MODULE = 'github.com/eth2030/eth2030/'
REQUIRED_BY_PACKAGE = {
    MODULE+'pqlab/crypto': {'TestCanonicalClaimStatement', 'TestRealSignAggregatePrune', 'TestProvePreflightBudget', 'TestRealSignAggregatePrune/concurrent-pruning'} | {
        'TestRealSignAggregatePrune/'+n for n in ('wrong-set-and-artifact', 'invalid-inputs-and-prune', 'merge-tree', 'union-with-new-signature', 'XMSS-claim-is-not-SPHINCS')},
    MODULE+'pqlab/draft': {'TestDecodeAllocationBounds', 'TestDecodeAllocationBounds/blob-hashes', 'TestBlobCountAndHashBoundaries', 'TestPublicMempoolDependencyLimitIsNotBlockValidity', 'TestFreshPQHasClaimAuthorization', 'TestFreshPQStrippingExactAggregateAndSharedPrune',
        'TestUpstream040HashVectors', 'TestStrippedFormsAndIdentityConflict', 'TestStrippedNegativeBoundaries',
        'TestLatestDefaultAuthorizationUsesEmptyDataAndResolvedClaim'} | {
        'TestFreshPQHasClaimAuthorization/'+n for n in ('signature', 'message', 'key', 'body', 'chain', 'nonce', 'fee', 'gas', 'verifier', 'unverified-extra')},
    MODULE+'pqlab/integration': {'TestProof12714FreshPQPrimaryExecution', 'TestProofClaimsFreshPQPrimaryExecution', 'TestProofClaimsFreshPQPrimaryExecution/valid-foreign-key', 'TestProofClaimsPQNodeHTTPBuildImportRestart',
        'TestProofClaimsPQNodeHTTPBuildImportRestart/mutated-signature', 'TestProofClaimsPQNodeHTTPBuildImportRestart/valid-foreign-key', 'TestProofClaimsPQNodeHTTPBuildImportRestart/invalid-proof-import',
        'TestLatestAdoptionPQNodeHTTPBuildImportRestart', 'TestLatestAdoptionPQNodeHTTPBuildImportRestart/mutated-signature',
        'TestLatestAdoptionPQNodeHTTPBuildImportRestart/valid-foreign-key', 'TestLatestAdoptionPQNodeHTTPBuildImportRestart/invalid-proof-import',
        'TestLatestAdoptionPQNodeHTTPBuildImportRestart/adopted-wallet-authorizes-after-restart',
        'TestPQWalletMigrationAssetsRotationRecoveryAndSponsorship',
        *('TestPQWalletMigrationAssetsRotationRecoveryAndSponsorship/'+stage for stage in (
            'legacy-assets-before-migration', 'same-address-migration', 'pq-payment-and-business-fees',
            'approve-spend-and-revoke', 'atomic-business-failure-charges-once',
            'rotate-primary-and-reject-retired-key', 'restart-and-pq-recovery',
            'zero-primary-fails-with-fee', 'sponsored-token-payment-with-zero-eth',
            'reorg-restores-assets-and-authority')),
        'TestPQExecutionAuthorizationFailuresAreAtomic', 'TestPQExecutionBodyRevertChargesAndNextNonce',
        'TestPQHistoricalNodeHTTPBuildImportRestart', 'TestPQDraftAggregateLifecycleIntegration',
        'TestPQHTTPReorgRollbackAndExactReinclusion'} | {
        'TestPQHTTPReorgRollbackAndExactReinclusion/'+name for name in ('rollback-both-native-states',
        'same-witness-after-resubmission', 'invalid-witness-still-rejected-after-reorg')} | {
        'TestPQExecutionAuthorizationFailuresAreAtomic/'+name for name in ('signature', 'wrong-authority',
        'explicit-unrelated-message', 'unsigned-body-change', 'wrong-chain', 'future-nonce',
        'insufficient-proof-gas', 'missing-approval', 'inactive-profile', 'block-capacity',
        'state-capacity', 'insufficient-escrow')} | {
        'TestPQHistoricalNodeHTTPBuildImportRestart/'+name for name in ('mutated-signature', 'valid-foreign-key', 'invalid-proof-import')} | {
        'TestPQDraftAggregateLifecycleIntegration/'+name for name in ('reserved-scheme', 'duplicate', 'unsorted',
        'exact-set-and-shared-pruning', 'exact-set-and-shared-pruning/inline-obligations-remain-separate',
        'invalid-coverage-and-availability')},
    MODULE+'pqlab/cmd/pq-8288-lab': {'TestPQBundleReadmissionControls', 'TestPQBundleJSONStrict', 'TestPQBundleJSONUnicodeScalars', 'TestPQBundleReadmissionControls/duplicate-case'} | {
        'TestPQBundleReadmissionControls/'+n for n in ('inflated-scope', 'activation', 'dropped-case', 'aggregate-valid-digest-bad-proof', 'pruned-valid-digest-bad-proof')},
    MODULE+'pqlab/cmd/pq8288-worker': {
        'TestLocalNativeFailuresNeverBecomeProofRejection',
        'TestXMSSNativeStatusRetainsCompletedRejectionAndLocalFailure'},
    MODULE+'pqlab/cmd/pq-genesis-keys': {
        'TestERC8517PublishedValidatorDerivation',
        'TestERC8519GeneratedCipherAndExclusivePrivateWrites',
        'TestFreshSDKKeysEncryptedIdentityAndRealVRFArtifact'},
    MODULE+'pqlab/cmd/pq-devnet-genesis': {
        'TestFreshPublicBootstrapMatchesActualNodeGenesisAndExecutesPQRequests'},
    MODULE+'pqlab/cmd/bogota3-workload': {
        'TestBogota3ActualSDKAllSchemesAndStatefulComposition'} | {
        'TestBogota3ActualSDKAllSchemesAndStatefulComposition/'+name for name in (
            'secp-legacy', 'keyed-store', 'keyed-next', 'single-use',
            'assert-revert', 'assert-exception', 'publish-root', 'recent-root',
            'expiry-root', 'p256', 'final-keyed', 'bad-proof', 'wrong-key',
            'underfunded-proof', 'proof-budget', 'expired', 'wrong-root',
            'non-suffix', 'six-field-envelope')},
    MODULE+'core/vm': {'TestResearchHasClaim8141GasStackAndSelectors'},
    MODULE+'core/types': {'TestProof12714DecodeBounds', 'TestProof12714DecodeBounds/frames', 'TestProof12714DecodeBounds/blob-hashes'},
    MODULE+'crypto': {'TestSignatureCache_ConcurrentAccess', 'TestSignatureCache_ConcurrentChurnPreservesEntriesAndLRU'},
    MODULE+'trie/announce': {'TestAnnounceBinaryTrie_ThreadSafety', 'TestAnnounceBinaryTrie_ConcurrentReadersHashCaching'},
}
REQUIRED_BY_PACKAGE[MODULE+'pqlab/integration'].update({
    'TestPrivatePQ8288GenesisTwoNodeEngineHTTPAggregationAndRestart',
    'TestPrivatePQ8288GenesisRequestsEngineHTTPAggregationAndRestart',
    'TestPrivatePQGenesisGenuineRequestOwnershipAndIndependentEVM',
    'TestRealXMSSOwnershipWorkerAcceptsNonzeroLeafAndRejectsCorruption',
    'TestRealPQ8288DisposableWorkerProveVerifyPruneAndReject',
    'TestRealPQ8288TransactionDerivedBlockProofAuthorization',
    'TestRealPQ8288IndependentProverLocalVerificationAndRecovery',
    'TestRealPQ8288IndependentProverLocalVerificationAndRecovery/corrupted_proof',
    'TestRealPQ8288IndependentProverLocalVerificationAndRecovery/subset_proof_claiming_full_statement',
})
REQUIRED = {p+'::'+t for p, names in REQUIRED_BY_PACKAGE.items() for t in names}

def require(condition, message):
    if not condition:
        raise ValueError(message)

def require_rejection(process, label):
    # The CLI reports validation errors with exit 1 and a diagnostic. Crashes,
    # panics, signals or unrelated command failures do not prove rejection.
    require(process.returncode == 1 and bool(process.stderr.strip()) and
            not process.stdout.startswith(('Verified ', 'Generated ')),
            'expected clean validation rejection: '+label)

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def unique(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, 'duplicate JSON key: '+key)
        result[key] = value
    return result

def read_json(path):
    with path.open('rb') as stream:
        data = stream.read((16 << 20)+1)
    require(len(data) <= 16 << 20, 'JSON size budget')
    result = json.loads(data.decode('utf-8'), object_pairs_hook=unique)
    def scalars(value):
        if isinstance(value, str):
            require(not any(0xd800 <= ord(c) <= 0xdfff for c in value), 'unpaired JSON surrogate')
        elif isinstance(value, dict):
            for key, item in value.items():
                scalars(key)
                scalars(item)
        elif isinstance(value, list):
            for item in value:
                scalars(item)
    scalars(result)
    return result

def sources(root=ROOT):
    directory = root / SPEC
    lock = read_json(directory / 'source-lock.json')
    entries = [r for r in lock['candidates'] if 'eip' in r]
    candidates = {r['eip']: r['revision'] for r in entries}
    require(len(entries) == len(candidates) == len(PINS), 'candidate inventory')
    require(all(candidates.get(n) == rev for n, rev in PINS.items()), 'candidate pin')
    api_entries = [r for r in lock['candidates'] if 'api' in r]
    require(len(lock['candidates']) == 5 and len(api_entries) == 1 and api_entries[0]['api'] == 'engine-8288' and api_entries[0]['revision'] == ENGINE, 'Engine candidate pin/inventory')
    require(lock['crypto']['leanvm_revision'] == BACKEND, 'backend pin')
    require(lock['crypto']['ethlib_target'] == ETHLIB, 'EthLib target pin')
    require(lock['crypto']['bindings'] == 'bindings-v0.19.2' and lock['crypto']['go_module'] == 'leanvm.org/go@v0.19.2', 'SDK identity pin')
    require(lock['crypto']['aggregation_protocol_version'] == 1, 'protocol pin')
    require(lock['crypto']['go_module_sum'] == MODULE_SUM, 'module digest pin')
    require(lock['activation']['enabled'] is False and sorted(lock['blockers']) == [f'B{i:02}' for i in range(1, 9)], 'activation gate')
    inventory = {str(p.relative_to(directory)) for p in directory.rglob('*') if p.is_file() and p.name != 'source-lock.json'}
    require(set(lock['archived_file_sha256']) == inventory and len(inventory) == 42, 'archived source inventory')
    provenance = lock['upstream_file_provenance']
    require(set(provenance) == inventory-{'ethlib-comparison.json'}, 'upstream provenance inventory')
    for entry in lock['candidates']:
        require(entry['sha256'] == lock['archived_file_sha256'].get(entry['file']), 'candidate archive binding')
        require(provenance[entry['file']]['revision'] == entry['revision'], 'candidate source revision binding')
    for rel, expected in lock['archived_file_sha256'].items():
        path = directory / rel
        require(path.is_file() and digest(path) == expected, f'archived source digest: {rel}')
        if rel in provenance:
            data = path.read_bytes()
            git_blob = hashlib.sha1(b'blob '+str(len(data)).encode()+b'\0'+data).hexdigest()
            require(len(data) == provenance[rel]['bytes'] and git_blob == provenance[rel]['git_blob'], 'upstream Git blob mismatch: '+rel)
    require(re.search(r'^\s*leanvm\.org/go v0\.19\.2\s*$', (root/'pkg/research/pq8288/go.mod').read_text(), re.M), 'Go module version')
    require(f'leanvm.org/go v0.19.2 {MODULE_SUM}' in (root/'pkg/research/pq8288/go.sum').read_text().splitlines(), 'Go module checksum')
    return lock

def unhex(value):
    require(isinstance(value, str) and re.fullmatch(r'0x(?:[0-9a-fA-F]{2})*', value) is not None, 'hex DATA')
    return bytes.fromhex(value[2:])

def decode(data):
    def item(at, depth=0):
        require(depth <= 64 and at < len(data), 'RLP nesting/truncation')
        tag = data[at]
        if tag < 0x80:
            return '0x'+bytes([tag]).hex(), at+1
        is_list = tag >= 0xc0
        offset = 0xc0 if is_list else 0x80
        length = tag-offset
        start = at+1
        if length > 55:
            count = length-55
            require(start+count <= len(data) and data[start] != 0, 'RLP length')
            length = int.from_bytes(data[start:start+count], 'big')
            start += count
            require(length >= 56, 'RLP nonminimal long form')
        end = start+length
        require(end <= len(data), 'RLP bounds')
        if not is_list:
            require(not (length == 1 and data[start] < 0x80), 'RLP nonminimal string')
            return '0x'+data[start:end].hex(), end
        values = []
        while start < end:
            value, start = item(start, depth+1)
            values.append(value)
        require(start == end, 'RLP child boundary')
        return values, end
    value, end = item(0)
    require(end == len(data), 'RLP trailing bytes')
    return value

def number(value):
    b = unhex(value)
    require(not b or b[0] != 0, 'noncanonical integer')
    return int.from_bytes(b, 'big')

def signing(payload):
    elided = copy.deepcopy(payload)
    for frame in elided[3]:
        if number(frame[0]) == 4:
            data = unhex(frame[5])
            frame[5] = ['0x'+data[:64].hex(), len(data)-64]
            if number(frame[1]) & 8:
                frame[5].append('0x'+keccak(data[64:]).hex())
    return keccak(encode(elided))

def identity(payload):
    hashes = b''.join(keccak(unhex(f[5])[64:]) for f in payload[3] if number(f[0]) == 4)
    return keccak(b'\x06'+rlp(['0x'+signing(payload).hex(), '0x'+keccak(hashes).hex()]))

def oracle(directory):
    r = read_json(directory/'bundle.json')
    require(set(r) == {'Schema', 'Scope', 'ProofRevision', 'AggregationRevision', 'BackendRevision', 'Bindings', 'Protocol', 'GOOS', 'GOARCH', 'ActivationBlocked', 'Cases', 'ProofSHA256', 'PrunedSHA256', 'DurationsNS'}, 'bundle fields')
    require(type(r['Schema']) is int and r['Schema'] == 1, 'schema')
    require(type(r['Protocol']) is int, 'protocol type')
    require(isinstance(r['GOOS'], str) and isinstance(r['GOARCH'], str), 'platform metadata')
    require(isinstance(r['DurationsNS'], dict) and len(r['DurationsNS']) <= 64 and all(type(v) is int and -(1 << 63) <= v < 1 << 63 for v in r['DurationsNS'].values()), 'timing metadata')
    require(r['Scope'] == 'I0-I2-components-only' and r['ActivationBlocked'] is True, 'scope')
    require(r['BackendRevision'] == BACKEND and r['Protocol'] == 1 and r['Bindings'] == '0.19.2', 'backend identity')
    require(r['ProofRevision'] == '8141-'+PINS[8141] and r['AggregationRevision'] == '8288-'+PINS[8288], 'core identity')
    require(1 <= len(r['Cases']) <= 256, 'case count')
    for name in ('aggregate.proof', 'pruned.proof'):
        require(0 < (directory/name).stat().st_size <= 1 << 20, 'proof size budget')
    require(digest(directory/'aggregate.proof') == r['ProofSHA256'], 'aggregate digest')
    require(digest(directory/'pruned.proof') == r['PrunedSHA256'], 'pruned digest')
    deps = set()
    for row in r['Cases']:
        require(set(row) == {'Raw', 'Stripped', 'Key', 'SigningHash', 'Complete040ID'}, 'case fields')
        raw = unhex(row['Raw'])
        require(0 < len(raw) <= 8 << 20 and raw[0] == 6, 'type byte/size')
        p = decode(raw[1:])
        require(len(p) == 6 and encode(p) == raw, 'shared canonical envelope')
        sig = signing(p)
        require('0x'+sig.hex() == row['SigningHash'], 'independent signing hash')
        require('0x'+identity(p).hex() == row['Complete040ID'], 'independent identifying hash')
        require(len(p[3]) == 2 and all(len(f) == 6 for f in p[3]), 'schema 1 frame count')
        f, v = p[3]
        require(number(f[0]) == 4 and number(v[0]) == 1 and number(v[1]) == 3 and v[2] == '0x' and v[5] == '0x', 'schema 1 frame shape')
        stripped = copy.deepcopy(p)
        for frame in stripped[3]:
            if number(frame[0]) == 4:
                data = unhex(frame[5])
                require(number(frame[1]) == 0 and number(frame[3][0]) >= 13300, 'eligible frame')
                require(frame[2] == '0x'+'00'*18+'1003' and len(data) == 7804, 'designated verifier')
                require(data[:32] == unhex(row['Key']) and data[32:64] == bytes(32), 'fresh transaction-bound claim')
                frame[5] = ['0x'+data[:64].hex(), 7740]
                dependency = (sig, data[:32])
                require(dependency not in deps, 'duplicate fresh PQ case')
                deps.add(dependency)
        require(encode(stripped) == unhex(row['Stripped']), 'independent stripped encoding')
        require(len(raw) > len(encode(stripped)), 'no stripping observed')
    canonical = sorted(deps)
    header = keccak(b''.join(msg+key for msg, key in canonical))
    wire = keccak(b''.join(bytes(31)+b'\x10'+msg+key for msg, key in canonical))
    return {'cases': len(r['Cases']), 'distinct_dependencies': len(canonical),
            'block_deps_hash': '0x'+header.hex(), 'wire_coverage_digest': '0x'+wire.hex()}

def qualify_binary(binary, directory, root=ROOT):
    """Bind the runner to this source build and challenge actual proof checking.

    This is reproducible local evidence, not protection against a malicious Go
    toolchain, forged test log or compromised host.
    """
    binary, directory = binary.resolve(), directory.resolve()
    env = dict(os.environ, GOWORK='off')
    for name in ('GOROOT', 'GOFLAGS'):
        env.pop(name, None)
    def go(*args, cwd=None):
        return subprocess.run(['go', *args], cwd=cwd, env=env, check=True, capture_output=True, text=True, timeout=180).stdout
    info = json.loads(go('version', '-m', '-json', str(binary)), object_pairs_hook=unique)
    require(info.get('Path') == MODULE+'pqlab/cmd/pq-8288-lab', 'verifier executable identity')
    sdk = [d for d in info.get('Deps', []) if d['Path'] == 'leanvm.org/go']
    require(len(sdk) == 1 and sdk[0].get('Version') == 'v0.19.2' and sdk[0].get('Sum') == MODULE_SUM and 'Replace' not in sdk[0], 'verifier SDK identity')
    settings = {s['Key']: s.get('Value', '') for s in info.get('Settings', [])}
    require(settings.get('CGO_ENABLED') == '1' and settings.get('-tags') == 'leanvm', 'native verifier build settings')
    go('mod', 'verify', cwd=root/'pkg/research/pq8288')
    with tempfile.TemporaryDirectory(prefix='pq-8288-qualification-') as tmp:
        rebuilt = Path(tmp)/'pq-8288-lab'
        go('build', '-buildvcs=false', '-tags', 'leanvm', '-o', str(rebuilt), './cmd/pq-8288-lab', cwd=root/'pkg/research/pq8288')
        require(digest(binary) == digest(rebuilt), 'verifier differs from current source build')
        def run(path):
            return subprocess.run([str(binary), '-verify', str(path)], capture_output=True, text=True, timeout=120)
        accepted = run(directory)
        require(accepted.returncode == 0 and accepted.stdout.startswith('Verified '), 'native bundle readmission')
        for name, field in (('aggregate.proof', 'ProofSHA256'), ('pruned.proof', 'PrunedSHA256')):
            probe = Path(tmp)/field
            probe.mkdir()
            for filename in ('bundle.json', 'aggregate.proof', 'pruned.proof'):
                shutil.copyfile(directory/filename, probe/filename)
            # The digest is updated: rejection must go beyond checksum checking.
            (probe/name).write_bytes(b'\x00')
            report = read_json(probe/'bundle.json')
            report[field] = digest(probe/name)
            (probe/'bundle.json').write_text(json.dumps(report))
            require_rejection(run(probe), 'invalid '+name)
    return {'binary_matches_current_build': True, 'native_negative_probes': 2}

def tests(path):
    # One complete `go test -json` execution of each selected package. Counting
    # pass lines alone admits replayed runs and incomplete package executions.
    with path.open('rb') as stream:
        data = stream.read((16 << 20)+1)
    require(len(data) <= 16 << 20, 'native log size budget')
    passed = set()
    packages = {}
    for line in data.decode('utf-8').splitlines():
        r = json.loads(line, object_pairs_hook=unique)
        require(isinstance(r, dict), 'native log record must be an object')
        action, package, test = r.get('Action'), r.get('Package'), r.get('Test')
        require(isinstance(package, str) and package in REQUIRED_BY_PACKAGE, 'unexpected native package')
        require(action in ('start', 'run', 'pause', 'cont', 'output', 'pass'), 'failed, skipped or unknown native event')
        require('Test' not in r or isinstance(test, str) and bool(test), 'invalid native test name')
        if action == 'start':
            require(test is None and package not in packages, 'duplicate or invalid native package start')
            packages[package] = {'complete': False, 'tests': {}}
            continue
        state = packages.get(package)
        require(state is not None and not state['complete'], 'native event outside active package')
        names = state['tests']
        if test is None:
            require(action in ('output', 'pass'), 'invalid native package event')
            if action == 'pass':
                require(names and all(s == 'pass' for s in names.values()), 'native package has unfinished tests')
                state['complete'] = True
        elif action == 'run':
            require(test not in names, 'duplicate native test run')
            names[test] = 'run'
        else:
            status = names.get(test)
            if action == 'output':
                require(status in ('run', 'pause'), 'native output outside active test')
            elif action == 'pause':
                require(status == 'run', 'native pause without running test')
                names[test] = 'pause'
            elif action == 'cont':
                require(status == 'pause', 'native continue without paused test')
                names[test] = 'run'
            elif action == 'pass':
                require(status == 'run', 'native pass without running test')
                names[test] = 'pass'
                passed.add(package+'::'+test)
    require(REQUIRED <= passed, 'missing required native tests: '+str(sorted(REQUIRED-passed)))
    require(set(packages) == set(REQUIRED_BY_PACKAGE) and all(s['complete'] for s in packages.values()), 'required native package did not finish')
    return len(passed)

def main():
    p = argparse.ArgumentParser()
    p.add_argument('--bundle', type=Path)
    p.add_argument('--binary', type=Path)
    p.add_argument('--log', type=Path)
    args = p.parse_args()
    lock = sources()
    result = {'scope': 'source-lock-only', 'crypto_qualified': False, 'activation_enabled': False,
              'archived_sources': len(lock['archived_file_sha256'])}
    if any((args.bundle, args.binary, args.log)):
        require(all((args.bundle, args.binary, args.log)), 'bundle, binary and native test log are all required')
        result.update(oracle(args.bundle))
        result['passed_test_events'] = tests(args.log)
        result.update(qualify_binary(args.binary, args.bundle))
        result.update(scope='I0-I2-component-qualification', crypto_qualified=True,
                      binary_sha256=digest(args.binary), native_log_sha256=digest(args.log),
                      bundle_manifest_sha256=digest(args.bundle/'bundle.json'))
    paths = [*ROOT.glob('pkg/research/pq8288/**/*.go'),
             *ROOT.glob('pkg/core/vm/claim_policy_8141_research*.go'),
             ROOT/'pkg/research/pq8288/go.mod', ROOT/'pkg/research/pq8288/go.sum',
	         ROOT/'pkg/go.mod', ROOT/'pkg/go.sum',
             ROOT/'pkg/crypto/leansphincs/verify.go', *ROOT.glob('pkg/core/types/frame_proof12714*.go'),
             *ROOT.glob('pkg/core/types/proof_claims*.go'),
             ROOT/'pkg/crypto/signature_cache.go', ROOT/'pkg/crypto/signature_cache_test.go',
             ROOT/'pkg/trie/announce/binary_announce.go', ROOT/'pkg/trie/announce/binary_announce_test.go',
             ROOT/'pkg/core/proof12714/verifier.go', ROOT/'tools/hegota/run_pq_8288_e2e.py',
             ROOT/'tools/hegota/test_pq_8288_e2e.py', ROOT/'tools/hegota/transaction_confirmation.py',
             ROOT/'tools/hegota/test_transaction_confirmation.py', ROOT/'tools/hegota/pq_reorg_driver.py',
             ROOT/'.github/workflows/pq-8288-i012.yml']
    result['source_sha256'] = {str(path.relative_to(ROOT)): digest(path) for path in sorted(paths)}
    result['spec_lock_sha256'] = digest(ROOT/SPEC/'source-lock.json')
    result['generator_sha256'] = digest(Path(__file__))
    print(json.dumps(result, indent=2))

if __name__ == '__main__':
    main()
