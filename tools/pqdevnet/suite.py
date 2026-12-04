#!/usr/bin/env python3
"""Fail-closed PQ test planning and scoped evidence tools; Python 3.9+, stdlib only.

No command activates a fork, deploys a protocol, signs a transaction, or qualifies
an ecosystem case. Read RUN_SCRIPTS.md before interpreting results.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import signal
import subprocess
import sys
import urllib.request
import urllib.parse
import uuid

ROOT = Path(__file__).resolve().parents[2]
DOCS = ROOT / 'docs/plans/pq-devnet-2026-12-04'
BUDGET = 32 << 20
PROFILES = {'pq-el', 'pq-agg', 'pq-cl', 'pq-dc', 'pq-da', 'combined', 'algorithm-lab'}
PACKAGE = 'github.com/eth2030/eth2030/pqlab/integration'
NATIVE_COMMIT = '8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a'
HISTORICAL_REVISION = '9c7074e01b8698e057aa46363761a902f4e3edd8'
PARENTS = {'TestProof12714FreshPQPrimaryExecution', 'TestPQExecutionAuthorizationFailuresAreAtomic',
           'TestPQExecutionBodyRevertChargesAndNextNonce', 'TestPQHistoricalNodeHTTPBuildImportRestart',
           'TestPQDraftAggregateLifecycleIntegration', 'TestPQHTTPReorgRollbackAndExactReinclusion'}
REQUIRED = set(PARENTS)
for parent, children in {
 'TestPQExecutionAuthorizationFailuresAreAtomic': ['signature', 'wrong-authority', 'explicit-unrelated-message',
  'unsigned-body-change', 'wrong-chain', 'future-nonce', 'insufficient-proof-gas', 'missing-approval',
  'inactive-profile', 'block-capacity', 'state-capacity', 'insufficient-escrow'],
 'TestPQHistoricalNodeHTTPBuildImportRestart': ['mutated-signature', 'valid-foreign-key', 'invalid-proof-import'],
 'TestPQDraftAggregateLifecycleIntegration': ['reserved-scheme', 'duplicate', 'unsorted',
  'exact-set-and-shared-pruning', 'exact-set-and-shared-pruning/inline-obligations-remain-separate',
  'invalid-coverage-and-availability'],
 'TestPQHTTPReorgRollbackAndExactReinclusion': ['rollback-both-native-states', 'same-witness-after-resubmission',
  'invalid-witness-still-rejected-after-reorg']}.items():
    REQUIRED.update(parent + '/' + name for name in children)


def require(ok, message):
    if not ok:
        raise ValueError(message)


def unique(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, 'duplicate JSON key: ' + key)
        result[key] = value
    return result


def decode(data):
    require(len(data) <= BUDGET, 'JSON exceeds size budget')
    value = json.loads(data, object_pairs_hook=unique,
                       parse_constant=lambda _: (_ for _ in ()).throw(ValueError('nonfinite JSON number')))
    # Surrogates are not valid Unicode scalar values and cannot enter evidence.
    def check(item):
        if isinstance(item, str):
            require(not any(0xd800 <= ord(c) <= 0xdfff for c in item), 'unpaired surrogate')
        elif isinstance(item, dict):
            for k, v in item.items():
                check(k); check(v)
        elif isinstance(item, list):
            for v in item:
                check(v)
    check(value)
    return value


def read(path):
    with Path(path).open('rb') as stream:
        return decode(stream.read(BUDGET + 1))


def encoded(value):
    return (json.dumps(value, indent=2, sort_keys=True, ensure_ascii=True) + '\n').encode()


def write(path, value):
    Path(path).write_bytes(encoded(value))


def sha(data):
    return hashlib.sha256(data).hexdigest()


def integer(value, minimum=0):
    require(type(value) is int and value >= minimum, 'invalid integer')
    return value


def hexdata(value, length=None):
    require(isinstance(value, str) and re.fullmatch(r'0x(?:[0-9a-fA-F]{2})*', value) is not None,
            'invalid byte string')
    require(length is None or len(value) == 2 + 2 * length, 'wrong byte length')
    return value.lower()


def quantity(value):
    require(isinstance(value, str) and re.fullmatch(r'0x(?:0|[1-9a-f][0-9a-f]*)', value) is not None,
            'invalid RPC quantity')
    return int(value, 16)


def load_catalog():
    baseline, extra = read(DOCS / 'test-catalog.json'), read(DOCS / 'ecosystem-catalog.json')
    all_cases = []
    gates = {g['id'] for g in baseline['gates']}
    for data in (baseline, extra):
        rows = data['cases']; ids = [c['id'] for c in rows]
        require(integer(data['case_count'], 1) == len(rows) == len(set(ids)), 'case count/duplicate ID')
        sources = {s['id'] for s in data['source_inventory']} if isinstance(data['source_inventory'], list) else set()
        # The baseline carries its source inventory in the separate locked file.
        if data is baseline:
            source_data = read(DOCS / 'sources.json')
            sources = {s['id'] for s in source_data['sources']}
        referenced = [i for group in data['groups'] for i in group['case_ids']]
        require(len(referenced) == len(set(referenced)) and set(referenced) == set(ids), 'group coverage mismatch')
        group_ids = [g['id'] for g in data['groups']]
        require(len(group_ids) == len(set(group_ids)), 'duplicate group')
        for c in rows:
            require(c['test_result'] == 'not_run', 'catalog is planning, not execution evidence')
            require(set(c['profiles']) <= PROFILES and bool(c['profiles']), 'unknown/empty profiles')
            require(set(c['gates']) <= gates and set(c['source_ids']) <= sources, 'unknown source/gate')
            for field in ('id', 'title', 'action', 'expected', 'setup'):
                require(isinstance(c[field], str) and bool(c[field].strip()), 'empty case field: ' + field)
            if data is extra:
                require(c['driver_status'] == 'not_implemented' and bool(c['negative_control']), 'unsupported case driver claim')
                require(c['group'] in group_ids, 'unknown case group')
                group = next(g for g in data['groups'] if g['id'] == c['group'])
                require(c['id'] in group['case_ids'], 'case group mismatch')
        if data is extra:
            baseline_ids = {c['id'] for c in baseline['cases']}
            require(all(c['extends_baseline_cases'] and set(c['extends_baseline_cases']) <= baseline_ids for c in rows), 'undefined baseline extension')
        all_cases.extend(rows)
    require(len({c['id'] for c in all_cases}) == len(all_cases), 'cross-catalog duplicate ID')
    return all_cases, extra


def render_ecosystem(extra):
    lines = ['# Ethereum ecosystem extension', '',
      'Authoritative data: [ecosystem-catalog.json](ecosystem-catalog.json). All cases are `not_run`; all ecosystem transaction drivers remain `not_implemented`. Names identify version-pinned recipes, not compatibility certifications.', '',
      'These are acceptance obligations, not a count of independent transactions or protocol certifications. `extends_baseline_cases` maps related existing assertions for reuse; one run may cover several assertions only if each oracle is evaluated explicitly.', '',
      'Each case additionally requires the shared deployment pins, evidence and cryptographic dependency graph recorded in JSON. Execute with a real PQ wallet and a classical control, then repeat the relevant reorg/restart and revocation paths. Protocol-specific drivers must add exact ABI calls and independent integer-math/state oracles; preflight and native integration cannot qualify these cases.', '']
    for group in extra['groups']:
        lines += ['## ' + group['title'], '', '| ID / behavior | User or contract action | Required outcome | Negative control |', '| --- | --- | --- | --- |']
        for c in extra['cases']:
            if c['id'] in group['case_ids']:
                lines.append('| ' + ' | '.join([c['id'] + ': ' + c['title'], c['action'], c['expected'], c['negative_control']]) + ' |')
        lines += ['', 'References: ' + ', '.join('[' + s['id'] + '](' + s['url'] + ')' for s in extra['source_inventory'] if s['id'] in group['source_ids']) + '.', '']
    return '\n'.join(lines).rstrip() + '\n'


def selected(cases, profile):
    require(profile in PROFILES, 'unknown profile')
    rows = [c for c in cases if profile in c['profiles']]
    require(bool(rows), 'empty selection')
    return rows


def manifest(value):
    require(isinstance(value, dict), 'manifest must be object')
    expected = {'schema_version', 'network_id', 'profile', 'consensus', 'chain_id', 'genesis_hash',
                'beacon_genesis_validators_root', 'beacon_genesis_time', 'el', 'cl', 'contracts', 'source_pins'}
    require(set(value) == expected and type(value['schema_version']) is int and value['schema_version'] == 1,
            'manifest keys/version')
    require(isinstance(value['network_id'], str) and re.fullmatch(r'[a-zA-Z0-9_-]{1,80}', value['network_id']), 'network ID')
    require(value['profile'] in PROFILES, 'unknown profile')
    require(value['consensus'] in ('gasper', 'pq-dc'), 'explicit consensus selection required')
    integer(value['chain_id'], 1); integer(value['beacon_genesis_time'], 1)
    hexdata(value['genesis_hash'], 32); hexdata(value['beacon_genesis_validators_root'], 32)
    require(value['source_pins'] and isinstance(value['source_pins'], dict), 'missing declared source pins')
    for name, pin in value['source_pins'].items():
        require(isinstance(name, str) and re.fullmatch(r'[a-zA-Z0-9_-]+', name), 'invalid source pin name')
        require(isinstance(pin, str) and re.fullmatch(r'[0-9a-f]{40}|[0-9a-f]{64}', pin), 'source revision/digest required')
    envs = []
    for layer in ('el', 'cl'):
        require(type(value[layer]) is list and len(value[layer]) == 2, 'two nodes per layer required')
        for node in value[layer]:
            keys = {'env'} if layer == 'el' else {'env', 'execution_binding'}
            require(isinstance(node, dict) and set(node) == keys, 'node keys')
            require(isinstance(node['env'], str) and re.fullmatch(r'[A-Z][A-Z0-9_]*', node['env']), 'endpoint env name')
            envs.append(node['env'])
            if layer == 'cl':
                require(node['execution_binding'] in ('execution_payload', 'signed_execution_payload_bid'), 'unknown CL payload binding')
    require(len(set(envs)) == 4, 'distinct node environment names required')
    require(type(value['contracts']) is list, 'contract list required')
    addresses = []
    for c in value['contracts']:
        require(isinstance(c, dict) and set(c) == {'address', 'runtime_sha256', 'calls'}, 'contract keys')
        addresses.append(hexdata(c['address'], 20))
        require(re.fullmatch('[0-9a-f]{64}', c['runtime_sha256']) is not None, 'code SHA-256 required')
        require(type(c['calls']) is list, 'call list required')
        for call in c['calls']:
            require(isinstance(call, dict) and set(call) == {'data', 'expected'}, 'call keys')
            hexdata(call['data']); hexdata(call['expected'])
    require(len(addresses) == len(set(addresses)), 'duplicate contract')
    return value


def endpoint(env):
    value = os.environ.get(env, '')
    try:
        p = urllib.parse.urlsplit(value)
        hostname = p.hostname
    except ValueError:
        raise ValueError('invalid endpoint environment: ' + env) from None
    require(p.scheme in ('http', 'https') and hostname and not p.fragment and not p.username and not p.password,
            'missing or invalid endpoint environment: ' + env)
    return value.rstrip('/')


def request(url, payload=None):
    body = None if payload is None else json.dumps(payload).encode()
    req = urllib.request.Request(url, data=body, headers={'Content-Type': 'application/json'})
    # No redirects: endpoints must not silently switch networks or leak query credentials.
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, *args, **kwargs):
            return None
    try:
        with urllib.request.build_opener(NoRedirect).open(req, timeout=10) as response:
            return decode(response.read(BUDGET + 1))
    except Exception:
        # URLs may contain credentials in path/query; retain no exception text.
        raise ValueError('network request failed or returned invalid JSON') from None


def header(value):
    require(isinstance(value, dict), 'missing EL block')
    number = quantity(value['number'])
    for field in ('hash', 'parentHash', 'stateRoot', 'receiptsRoot'):
        hexdata(value[field], 32)
    return number


def observe(m):
    urls = [endpoint(n['env']) for n in m['el'] + m['cl']]
    require(len(set(urls)) == 4, 'distinct endpoint URLs required; independence still requires operator attestation')
    nodes = []
    for url in urls[:2]:
        replies = []
        def rpc(method, params):
            value = request(url, {'jsonrpc': '2.0', 'id': len(replies)+1, 'method': method, 'params': params})
            replies.append({'method': method, 'params': params, 'response': value})
            return value.get('result') if isinstance(value, dict) else None
        rpc('eth_chainId', [])
        rpc('eth_getBlockByNumber', ['0x0', False])
        rpc('eth_getBlockByNumber', ['finalized', False])
        nodes.append(replies)
    # Validation below checks the entire capture, including early malformed replies.
    heights = [header(n[2]['response'].get('result')) for n in nodes]
    height = hex(min(heights))
    for url, replies in zip(urls[:2], nodes):
        def rpc(method, params):
            value = request(url, {'jsonrpc': '2.0', 'id': len(replies)+1, 'method': method, 'params': params})
            replies.append({'method': method, 'params': params, 'response': value})
        rpc('eth_getBlockByNumber', [height, False])
        block_ref = {'blockHash': hexdata(replies[3]['response']['result']['hash'], 32), 'requireCanonical': True}
        for c in m['contracts']:
            rpc('eth_getCode', [c['address'], block_ref])
            for call in c['calls']:
                rpc('eth_call', [{'to': c['address'], 'data': call['data']}, block_ref])
    cls = []
    for url in urls[2:]:
        cls.append({'genesis': request(url + '/eth/v1/beacon/genesis'),
                    'finalized': request(url + '/eth/v2/beacon/blocks/finalized')})
    # Resolve each CL finalized execution hash on both ELs and verify it is covered by finality.
    for cl, node in zip(cls, m['cl']):
        h = cl_hash(cl, node['execution_binding'])
        for url, replies in zip(urls[:2], nodes):
            r = request(url, {'jsonrpc': '2.0', 'id': len(replies)+1,
                             'method': 'eth_getBlockByHash', 'params': [h, False]})
            replies.append({'method': 'eth_getBlockByHash', 'params': [h, False], 'response': r})
            result = r.get('result') if isinstance(r, dict) else None
            number = header(result)
            r = request(url, {'jsonrpc': '2.0', 'id': len(replies)+1,
                             'method': 'eth_getBlockByNumber', 'params': [hex(number), False]})
            replies.append({'method': 'eth_getBlockByNumber', 'params': [hex(number), False], 'response': r})
    return {'el': nodes, 'cl': cls}


def cl_hash(cl, binding):
    final = cl['finalized']
    require(final.get('finalized') is True and final.get('execution_optimistic') is False, 'CL not finalized/nonoptimistic')
    message = final['data']['message']
    require(isinstance(message['slot'], str) and re.fullmatch(r'[1-9][0-9]*', message['slot']) is not None, 'non-genesis CL finality required')
    payload = message['body'][binding]
    if binding == 'signed_execution_payload_bid':
        payload = payload['message']
    return hexdata(payload['block_hash'], 32)


def check_observations(m, obs):
    require(set(obs) == {'el', 'cl'} and len(obs['el']) == len(obs['cl']) == 2, 'observation cardinality')
    rows = []
    for replies in obs['el']:
        require(type(replies) is list, 'EL observations')
        values = []
        for i, r in enumerate(replies, 1):
            require(set(r) == {'method', 'params', 'response'}, 'RPC record keys')
            v = r['response']
            require(isinstance(v, dict) and v.get('jsonrpc') == '2.0' and type(v.get('id')) is int and v['id'] == i
                    and set(v) == {'jsonrpc', 'id', 'result'}, 'RPC result/error/id mismatch')
            values.append(v['result'])
        rows.append(values)
    heights = [header(v[2]) for v in rows]
    require(min(heights) > 0, 'non-genesis EL finality required')
    common_height = min(heights)
    expected_prefix = [('eth_chainId', []), ('eth_getBlockByNumber', ['0x0', False]),
                       ('eth_getBlockByNumber', ['finalized', False]),
                       ('eth_getBlockByNumber', [hex(common_height), False])]
    hashes = [cl_hash(c, n['execution_binding']) for c, n in zip(obs['cl'], m['cl'])]
    common = None
    for replies, values, height in zip(obs['el'], rows, heights):
        require(quantity(values[0]) == m['chain_id'], 'chain ID mismatch')
        require(header(values[1]) == 0 and hexdata(values[1]['hash'], 32) == m['genesis_hash'].lower(), 'EL genesis mismatch')
        require(header(values[3]) == common_height, 'common block height mismatch')
        fields = {k: values[3][k].lower() if isinstance(values[3][k], str) else values[3][k]
                  for k in ('number', 'hash', 'parentHash', 'stateRoot', 'receiptsRoot')}
        require(common is None or common == fields, 'EL canonical roots/hash disagree')
        common = fields
        block_ref = {'blockHash': hexdata(values[3]['hash'], 32), 'requireCanonical': True}
        expected = list(expected_prefix)
        for c in m['contracts']:
            expected.append(('eth_getCode', [c['address'], block_ref]))
            expected += [('eth_call', [{'to': c['address'], 'data': call['data']}, block_ref]) for call in c['calls']]
        index = 4
        for c in m['contracts']:
            code = hexdata(values[index]); index += 1
            require(code != '0x' and sha(bytes.fromhex(code[2:])) == c['runtime_sha256'], 'runtime code mismatch')
            for call in c['calls']:
                require(hexdata(values[index]) == call['expected'].lower(), 'static call mismatch'); index += 1
        require(len(values) == index + 4, 'missing/extra EL observations')
        for h in hashes:
            by_hash, by_number = values[index:index+2]; index += 2
            n = header(by_hash)
            require(0 < n <= height and hexdata(by_hash['hash'], 32) == h, 'CL execution hash not covered by EL finality')
            require(header(by_number) == n and by_number == by_hash, 'CL execution block is not canonical on EL')
            expected += [('eth_getBlockByHash', [h, False]), ('eth_getBlockByNumber', [hex(n), False])]
        require([(r['method'], r['params']) for r in replies] == expected, 'unexpected RPC transcript')
    for cl in obs['cl']:
        genesis = cl['genesis']['data']
        require(hexdata(genesis['genesis_validators_root'], 32) == m['beacon_genesis_validators_root'].lower(), 'CL genesis root mismatch')
        require(type(genesis['genesis_time']) is str and genesis['genesis_time'] == str(m['beacon_genesis_time']), 'CL genesis time mismatch')
    return {'common_finalized_el_height': common_height, 'common_el_hash': common['hash'],
            'cl_execution_hashes': hashes, 'readiness': 'observations_consistent'}


def check_go_log(data):
    active = set(); passed = set(); started = False; finished = False
    for line in data.splitlines():
        event = decode(line)
        require(event.get('Package') == PACKAGE, 'unexpected Go package')
        action, name = event.get('Action'), event.get('Test')
        require(not finished, 'events after package termination')
        if not name:
            if action == 'start':
                require(not started, 'duplicate package start'); started = True
            elif action == 'pass':
                require(started and not active and REQUIRED <= passed, 'incomplete required native tests'); finished = True
            else:
                require(started and action == 'output', 'package failure/skip/unknown event')
            continue
        require(started, 'test before package start')
        if action == 'run':
            require(name not in active and name not in passed, 'duplicate test')
            require('/' not in name or name.rsplit('/', 1)[0] in active, 'subtest without active parent')
            active.add(name)
        elif action == 'pass':
            require(name in active, 'test pass without run')
            require(not any(n.startswith(name + '/') for n in active), 'parent pass before child completion')
            active.remove(name); passed.add(name)
        elif action in ('output', 'pause', 'cont'):
            require(name in active, 'event for inactive test')
        else:
            raise ValueError('native test failed/skipped/unknown event')
    require(started and finished and not active and REQUIRED <= passed, 'missing native test/package lifecycle')
    return {'required_tests_passed': len(REQUIRED), 'observed_tests_passed': len(passed)}


def fingerprint(repo):
    head = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, timeout=30).decode().strip()
    require(head == NATIVE_COMMIT, 'unsupported native checkout revision; adapter review required')
    dirty = subprocess.run(['git', 'diff', '--quiet', 'HEAD', '--'], cwd=repo, timeout=30).returncode
    require(dirty == 0, 'native checkout has tracked modifications')
    untracked = subprocess.check_output(['git', 'ls-files', '-o', '--exclude-standard', '--', 'pkg', 'tools/hegota',
                                        'specs/hegota/experiments/pq-8288-i0-i2'], cwd=repo, timeout=30)
    require(not untracked, 'unreviewed native source files')
    paths = subprocess.check_output(['git', 'ls-files', '-z', '-c', '-o', '--exclude-standard', '--',
                                    'pkg', 'tools/hegota', 'specs/hegota/experiments/pq-8288-i0-i2'], cwd=repo, timeout=30).split(b'\0')
    hashes = {}
    for item in sorted(set(paths)):
        if not item:
            continue
        rel = item.decode(); p = repo / rel
        if p.is_symlink():
            target = p.resolve()
            require(repo in target.parents, 'source symlink escapes checkout: ' + rel)
            # Historical precompile fixture links may target an uninitialized refs
            # submodule. Record absence explicitly; integration does not use them.
            hashes[rel] = {'symlink': os.readlink(p), 'target_sha256': sha(target.read_bytes()) if target.is_file() else None}
        else:
            require(p.is_file(), 'missing source: ' + rel)
            hashes[rel] = sha(p.read_bytes())
    require(hashes and 'pkg/research/pq8288/go.mod' in hashes, 'native module unavailable in selected checkout')
    profile = (repo / 'pkg/core/types/frame_proof12714.go').read_text()
    require('FrameProof12714Revision       = "' + HISTORICAL_REVISION + '"' in profile, 'unsupported historical native profile')
    return hashes


def controls():
    return {str(p.relative_to(ROOT)): sha(p.read_bytes()) for p in [Path(__file__).resolve(),
            DOCS / 'test-catalog.json', DOCS / 'ecosystem-catalog.json', DOCS / 'sources.json']}


def seal(directory, kind, artifacts):
    # Integrity detects accidental/tampered artifacts; a trusted local runner and
    # toolchain are required. This is not a cryptographic attestation of execution.
    index = {'schema_version': 1, 'run_id': uuid.uuid4().hex, 'kind': kind,
             'controls': controls(), 'artifacts': {name: sha((directory / name).read_bytes()) for name in artifacts}}
    write(directory / 'index.json', index)


def admit(directory, repo=None):
    require(directory.is_dir() and not directory.is_symlink(), 'run directory required')
    require((directory / 'index.json').is_file() and not (directory / 'index.json').is_symlink(), 'regular run index required')
    index = read(directory / 'index.json')
    require(set(index) == {'schema_version', 'run_id', 'kind', 'controls', 'artifacts'} and
            type(index['schema_version']) is int and index['schema_version'] == 1 and
            isinstance(index['run_id'], str) and re.fullmatch('[0-9a-f]{32}', index['run_id']), 'invalid run index')
    require(index['controls'] == controls(), 'stale controller/catalog')
    expected = {'preflight': {'manifest.json', 'observations.json'},
                'native': {'native.json', 'stdout.jsonl', 'stderr.log'}}
    require(index['kind'] in expected and set(index['artifacts']) == expected[index['kind']], 'artifact inventory mismatch')
    for name, digest in index['artifacts'].items():
        path = directory / name
        require(path.is_file() and not path.is_symlink() and path.parent == directory, 'invalid artifact path')
        require(sha(path.read_bytes()) == digest, 'artifact digest mismatch: ' + name)
    if index['kind'] == 'preflight':
        result = check_observations(manifest(read(directory / 'manifest.json')), read(directory / 'observations.json'))
        result.update(scope='network_readiness_only', source_pins='declared_not_runtime_attested')
    else:
        require(repo is not None, '--repo required for source-bound native admission')
        record = read(directory / 'native.json')
        require(record['baseline_commit'] == NATIVE_COMMIT and record['profile'] == HISTORICAL_REVISION and type(record['returncode']) is int and record['returncode'] == 0,
                'native execution failed/wrong profile')
        require(record['command'] == ['go', 'test', '-mod=readonly', '-p=1', '-race', '-tags', 'leanvm', '-json', '-count=1', './integration'], 'native command mismatch')
        require(record['sources_before'] == record['sources_after'] == fingerprint(repo), 'native sources changed/stale')
        require(record['toolchain'].get('CGO_ENABLED') == '1', 'native cgo backend required')
        result = check_go_log((directory / 'stdout.jsonl').read_bytes())
        result.update(scope='historical_native_el_integration_only', profile=HISTORICAL_REVISION)
    result.update(ecosystem_cases_passed=0, full_pq_qualified=False, run_id=index['run_id'])
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    commands.add_parser('validate')
    c = commands.add_parser('catalog'); c.add_argument('--profile', choices=sorted(PROFILES)); c.add_argument('--markdown', action='store_true')
    p = commands.add_parser('plan'); p.add_argument('--profile', required=True, choices=sorted(PROFILES)); p.add_argument('--out', type=Path, required=True)
    p = commands.add_parser('preflight'); p.add_argument('--manifest', type=Path, required=True); p.add_argument('--out', type=Path, required=True)
    p = commands.add_parser('native'); p.add_argument('--repo', type=Path, required=True); p.add_argument('--out', type=Path, required=True); p.add_argument('--timeout', type=int, default=600)
    p = commands.add_parser('admit'); p.add_argument('--run', type=Path, required=True); p.add_argument('--repo', type=Path)
    args = parser.parse_args(argv)
    try:
        cases, extra = load_catalog()
        if args.command == 'validate':
            require((DOCS / 'ECOSYSTEM_CATALOG.md').read_text() == render_ecosystem(extra), 'Markdown/catalog drift')
            result = {'cases': len(cases), 'ecosystem_cases': len(extra['cases']), 'case_results': 'not_run', 'full_pq_qualified': False}
        elif args.command == 'catalog':
            if args.markdown:
                require(args.profile is None, '--markdown renders the complete ecosystem extension only')
                print(render_ecosystem(extra), end=''); return 0
            result = selected(cases, args.profile) if args.profile else cases
        elif args.command == 'admit':
            result = admit(args.run.absolute(), args.repo.resolve() if args.repo else None)
        else:
            # Never overwrite previous evidence; failure leaves an explicit record.
            args.out.mkdir(parents=True, exist_ok=False)
            try:
                if args.command == 'plan':
                    rows = selected(cases, args.profile)
                    result = {'scope': 'plan_only', 'profile': args.profile, 'case_count': len(rows),
                              'full_pq_qualified': False, 'cases': [{'id': c['id'], 'gates': c['gates'],
                              'readiness': c['readiness'], 'test_result': 'not_run',
                              'transaction_driver': c.get('driver_status', 'no_driver_in_this_tool')} for c in rows]}
                    write(args.out / 'plan.json', result)
                elif args.command == 'preflight':
                    m = manifest(read(args.manifest)); write(args.out / 'manifest.json', m)
                    obs = observe(m); write(args.out / 'observations.json', obs)
                    check_observations(m, obs)
                    seal(args.out, 'preflight', ['manifest.json', 'observations.json'])
                    result = admit(args.out)
                else:
                    require(1 <= args.timeout <= 3600, 'timeout must be 1..3600 seconds')
                    repo = args.repo.resolve(); before = fingerprint(repo); controller_before = controls()
                    cmd = ['go', 'test', '-mod=readonly', '-p=1', '-race', '-tags', 'leanvm', '-json', '-count=1', './integration']
                    env = os.environ.copy()
                    for key in ('GOROOT', 'GOOS', 'GOARCH', 'GOFLAGS'):
                        env.pop(key, None)
                    env.update(GOWORK='off', GOENV='off')
                    toolchain = subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOOS', 'GOARCH', 'CGO_ENABLED'],
                        cwd=repo / 'pkg/research/pq8288', env=env, timeout=30)
                    toolchain = decode(toolchain)
                    require(toolchain.get('CGO_ENABLED') == '1', 'native cgo backend required')
                    with (args.out / 'stdout.jsonl').open('wb') as stdout, (args.out / 'stderr.log').open('wb') as stderr:
                        process = subprocess.Popen(cmd, cwd=repo / 'pkg/research/pq8288', env=env, stdout=stdout, stderr=stderr, start_new_session=True)
                        try:
                            code = process.wait(timeout=args.timeout)
                        except subprocess.TimeoutExpired:
                            os.killpg(process.pid, signal.SIGKILL); process.wait(); raise ValueError('native test timeout; logs retained')
                    record = dict(baseline_commit=NATIVE_COMMIT, toolchain=toolchain, profile=HISTORICAL_REVISION, command=cmd, returncode=code, sources_before=before, sources_after=fingerprint(repo))
                    write(args.out / 'native.json', record)
                    require(controls() == controller_before, 'controller changed during native run')
                    seal(args.out, 'native', ['native.json', 'stdout.jsonl', 'stderr.log'])
                    result = admit(args.out, repo)
                write(args.out / 'summary.json', result)
            except Exception:
                write(args.out / 'failure.json', {'status': 'failed_or_unsupported', 'full_pq_qualified': False, 'ecosystem_cases_passed': 0})
                raise
        print(json.dumps(result, indent=2)); return 0
    except (ValueError, OSError, KeyError, TypeError, IndexError, subprocess.SubprocessError) as error:
        # Do not expose endpoint contents or native environment in diagnostics.
        print('ERROR: ' + (str(error) if isinstance(error, ValueError) else type(error).__name__), file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())
