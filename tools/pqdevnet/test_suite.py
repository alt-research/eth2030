"""Synthetic orchestration tests, never PQ cryptographic/devnet qualification."""
import copy
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import unittest
from unittest import mock

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('suite', HERE / 'suite.py')
suite = importlib.util.module_from_spec(spec); spec.loader.exec_module(suite)
H = '0x' + '12' * 32
GENESIS = '0x' + '34' * 32
OTHER = '0x' + '56' * 32
ADDRESS = '0x' + '78' * 20


def block(n, h=H):
    return dict(number=hex(n), hash=h, parentHash=OTHER, stateRoot=H, receiptsRoot=OTHER)


def fixture_manifest():
    return dict(schema_version=1, network_id='synthetic-unit-test', profile='combined', consensus='gasper',
     chain_id=2030, genesis_hash=GENESIS, beacon_genesis_validators_root=OTHER, beacon_genesis_time=1700000000,
     source_pins={'synthetic_fixture': 'a' * 40}, el=[{'env': 'PQ_EL_ONE'}, {'env': 'PQ_EL_TWO'}],
     cl=[{'env': 'PQ_CL_ONE', 'execution_binding': 'execution_payload'},
         {'env': 'PQ_CL_TWO', 'execution_binding': 'signed_execution_payload_bid'}],
     contracts=[{'address': ADDRESS, 'runtime_sha256': suite.sha(bytes.fromhex('6000')),
                 'calls': [{'data': '0x12345678', 'expected': '0x' + '00' * 31 + '01'}]}])


def go_events():
    events = [{'Action': 'start', 'Package': suite.PACKAGE}]
    def visit(name):
        events.append(dict(Action='run', Package=suite.PACKAGE, Test=name))
        for child in sorted(n for n in suite.REQUIRED if '/' in n and n.rsplit('/', 1)[0] == name):
            visit(child)
        events.append(dict(Action='pass', Package=suite.PACKAGE, Test=name))
    for name in sorted(suite.PARENTS):
        visit(name)
    events += [{'Action': 'pass', 'Package': suite.PACKAGE}]
    return events


def log(events):
    return b''.join(json.dumps(e).encode() + b'\n' for e in events)


class RPCFixture:
    """An intentionally synthetic server; only exercises capture/admission semantics."""
    def __init__(self):
        self.mode = None
        outer = self
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass
            def send(self, value):
                body = json.dumps(value).encode()
                self.send_response(200); self.send_header('Content-Length', str(len(body)))
                self.end_headers(); self.wfile.write(body)
            def do_GET(self):
                if self.path.endswith('/genesis'):
                    value = {'data': {'genesis_validators_root': OTHER, 'genesis_time': '1700000000'}}
                    if outer.mode == 'cl-genesis':
                        value['data']['genesis_validators_root'] = H
                else:
                    binding = 'execution_payload' if self.path.startswith('/cl1/') else 'signed_execution_payload_bid'
                    payload = {'block_hash': H}
                    value = {'finalized': True, 'execution_optimistic': False,
                             'data': {'message': {'slot': '8', 'body': {binding: payload if binding == 'execution_payload' else {'message': payload}}}}}
                    if outer.mode == 'optimistic': value['execution_optimistic'] = True
                    if outer.mode == 'unfinalized': value['finalized'] = False
                    if outer.mode == 'cl-empty': value['data']['message']['slot'] = '0'
                    if outer.mode == 'binding': value['data']['message']['body'] = {}
                self.send(value)
            def do_POST(self):
                req = json.loads(self.rfile.read(int(self.headers['Content-Length'])))
                method, params = req['method'], req['params']
                if method == 'eth_chainId': result = hex(2030)
                elif method == 'eth_getBlockByNumber': result = block(0, GENESIS) if params[0] == '0x0' else block(8)
                elif method == 'eth_getBlockByHash': result = block(8)
                elif method == 'eth_getCode': result = '0x6000'
                elif method == 'eth_call': result = '0x' + '00' * 31 + '01'
                else: result = None
                if outer.mode == 'chain' and method == 'eth_chainId': result = '0x1'
                if outer.mode == 'bool-chain' and method == 'eth_chainId': result = True
                if outer.mode == 'genesis' and method == 'eth_getBlockByNumber' and params[0] == '0x0': result = block(0, OTHER)
                if outer.mode == 'no-finality' and method == 'eth_getBlockByNumber' and params[0] == 'finalized': result = block(0, GENESIS)
                if outer.mode == 'root-disagree' and method == 'eth_getBlockByNumber' and self.path == '/el2' and params[0] != '0x0': result['stateRoot'] = OTHER
                if outer.mode == 'hash-disagree' and method == 'eth_getBlockByNumber' and self.path == '/el2' and params[0] != '0x0': result['hash'] = OTHER
                if outer.mode == 'noncanonical' and method == 'eth_getBlockByHash': result = block(7)
                if outer.mode == 'empty-code' and method == 'eth_getCode': result = '0x'
                if outer.mode == 'wrong-code' and method == 'eth_getCode': result = '0x6001'
                if outer.mode == 'wrong-call' and method == 'eth_call': result = '0x'
                value = {'jsonrpc': '2.0', 'id': req['id'], 'result': result}
                if outer.mode == 'id': value['id'] = True
                if outer.mode == 'error': value['error'] = {'code': -1, 'message': 'synthetic'}
                self.send(value)
        self.server = ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
    def __enter__(self):
        self.thread.start()
        base = 'http://127.0.0.1:' + str(self.server.server_port)
        self.env = dict(zip(['PQ_EL_ONE', 'PQ_EL_TWO', 'PQ_CL_ONE', 'PQ_CL_TWO'], [base + '/' + p for p in ('el1', 'el2', 'cl1', 'cl2')]))
        self.patch = mock.patch.dict(os.environ, self.env); self.patch.start()
        return self
    def __exit__(self, *_):
        self.patch.stop(); self.server.shutdown(); self.server.server_close(); self.thread.join()


class CatalogTests(unittest.TestCase):
    def test_catalog_and_markdown(self):
        cases, extra = suite.load_catalog()
        self.assertEqual(len(cases), 366); self.assertEqual(len(extra['cases']), 126)
        self.assertEqual((suite.DOCS / 'ECOSYSTEM_CATALOG.md').read_text(), suite.render_ecosystem(extra))
        self.assertTrue(all(c['test_result'] == 'not_run' for c in cases))
        self.assertTrue(all(c['negative_control'] for c in extra['cases']))
    def test_duplicate_and_undefined_cases_rejected(self):
        original = suite.read
        for change in ('duplicate', 'source', 'gate', 'group', 'pass', 'driver', 'profile', 'count'):
            with self.subTest(change=change):
                def altered(path):
                    value = original(path)
                    if Path(path).name == 'ecosystem-catalog.json':
                        c = value['cases'][0]
                        if change == 'duplicate': value['cases'][1]['id'] = c['id']
                        if change == 'source': c['source_ids'] = ['UNDEFINED']
                        if change == 'gate': c['gates'] = ['G99']
                        if change == 'group': c['group'] = 'other'
                        if change == 'pass': c['test_result'] = 'passed'
                        if change == 'driver': c['driver_status'] = 'implemented'
                        if change == 'profile': c['profiles'] = []
                        if change == 'count': value['case_count'] = True
                    return value
                with mock.patch.object(suite, 'read', side_effect=altered), self.assertRaises(ValueError):
                    suite.load_catalog()
    def test_strict_json_and_quantities(self):
        for value in (b'{"a":1,"a":2}', b'{"a":NaN}', b'"\\ud800"'):
            with self.assertRaises(ValueError): suite.decode(value)
        for value in (True, 1, '0x00', '0X1', '0x-1'):
            with self.assertRaises(ValueError): suite.quantity(value)
        with self.assertRaises(ValueError): suite.integer(True)
    def test_example_manifest_is_intentionally_unready(self):
        with self.assertRaises(ValueError):
            suite.manifest(suite.read(suite.DOCS / 'network-manifest.example.json'))
    def test_selection_is_not_empty_or_qualification(self):
        with self.assertRaises(ValueError): suite.selected([], 'pq-el')
        with self.assertRaises(ValueError): suite.selected([], 'unselected')
    def test_manifest_rejects_ambiguous_or_unpinned_values(self):
        for field, value in [('chain_id', True), ('consensus', 'both'), ('source_pins', {}), ('schema_version', True),
                             ('profile', 'latest'), ('contracts', [{'address': ADDRESS}])]:
            m = fixture_manifest(); m[field] = value
            with self.subTest(field=field), self.assertRaises((ValueError, KeyError)):
                suite.manifest(m)
        m = fixture_manifest(); m['el'][1] = m['el'][0]
        with self.assertRaises(ValueError): suite.manifest(m)


class NativeTests(unittest.TestCase):
    def test_actual_lifecycle_requirements(self):
        result = suite.check_go_log(log(go_events()))
        self.assertEqual(result['required_tests_passed'], len(suite.REQUIRED))
    def test_native_false_positive_controls(self):
        events = go_events()
        controls = [[], [events[0]] + [e for n in sorted(suite.REQUIRED) for e in (dict(Action='run', Package=suite.PACKAGE, Test=n), dict(Action='pass', Package=suite.PACKAGE, Test=n))] + [events[-1]], events[:-1], [e for e in events if e.get('Test') != sorted(suite.REQUIRED)[-1]],
                    events + [events[-1]], [events[0]] + events,
                    [dict(Action='pass', Package=suite.PACKAGE)],
                    [e for e in events if e.get('Action') != 'run'],
                    [dict(e, Action='skip') if e.get('Test') == sorted(suite.REQUIRED)[0] else e for e in events],
                    [dict(e, Package='fake/package') for e in events],
                    [dict(e, Action='fail') if e is events[-1] else e for e in events]]
        for index, value in enumerate(controls):
            with self.subTest(index=index), self.assertRaises(ValueError): suite.check_go_log(log(value))
    def test_fingerprint_pins_reviewed_code_and_rejects_local_changes(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            def git(*args):
                return subprocess.check_output(['git', '-c', 'user.name=PQ tooling test',
                    '-c', 'user.email=pq-test@example.invalid'] + list(args), cwd=repo).decode().strip()
            git('init', '-q')
            module = repo / 'pkg/research/pq8288/go.mod'; module.parent.mkdir(parents=True)
            module.write_text('module synthetic\n')
            profile = repo / 'pkg/core/types/frame_proof12714.go'; profile.parent.mkdir(parents=True)
            profile.write_text('FrameProof12714Revision       = "' + suite.HISTORICAL_REVISION + '"')
            git('add', '.'); git('commit', '-qm', 'Synthetic source-lock fixture')
            head = git('rev-parse', 'HEAD')
            with mock.patch.object(suite, 'NATIVE_COMMIT', head):
                original = suite.fingerprint(repo)
                module.write_text('module changed\n')
                with self.assertRaises(ValueError): suite.fingerprint(repo)
                git('checkout', '--', str(module.relative_to(repo)))
                self.assertEqual(original, suite.fingerprint(repo))
                (module.parent / 'unreviewed.go').write_text('package injected\n')
                with self.assertRaises(ValueError): suite.fingerprint(repo)
                (module.parent / 'unreviewed.go').unlink()
            with self.assertRaises(ValueError): suite.fingerprint(repo)

    def test_native_admission_rechecks_logs_and_current_sources(self):
        with tempfile.TemporaryDirectory() as tmp:
            d = Path(tmp); repo = d / 'repo'; repo.mkdir()
            record = dict(baseline_commit=suite.NATIVE_COMMIT, toolchain={'CGO_ENABLED':'1'}, profile=suite.HISTORICAL_REVISION,
                          command=['go', 'test', '-mod=readonly', '-p=1', '-race', '-tags', 'leanvm', '-json', '-count=1', './integration'],
                          returncode=0, sources_before={'source': 'abc'}, sources_after={'source': 'abc'})
            suite.write(d / 'native.json', record); (d / 'stdout.jsonl').write_bytes(log(go_events())); (d / 'stderr.log').write_text('')
            suite.seal(d, 'native', ['native.json', 'stdout.jsonl', 'stderr.log'])
            with mock.patch.object(suite, 'fingerprint', return_value={'source': 'abc'}):
                r = suite.admit(d, repo)
                self.assertFalse(r['full_pq_qualified']); self.assertEqual(r['ecosystem_cases_passed'], 0)
                (d / 'stdout.jsonl').write_bytes(log(go_events()[:-1]))
                # Even refreshing checksums must not make incomplete execution pass.
                suite.seal(d, 'native', ['native.json', 'stdout.jsonl', 'stderr.log'])
                with self.assertRaises(ValueError): suite.admit(d, repo)
            (d / 'stdout.jsonl').write_bytes(log(go_events())); suite.seal(d, 'native', ['native.json', 'stdout.jsonl', 'stderr.log'])
            with mock.patch.object(suite, 'fingerprint', return_value={'source': 'changed'}), self.assertRaises(ValueError): suite.admit(d, repo)


class PreflightTests(unittest.TestCase):
    def test_two_el_two_cl_capture_and_admission(self):
        with RPCFixture():
            m = suite.manifest(fixture_manifest()); obs = suite.observe(m)
            result = suite.check_observations(m, obs)
            self.assertEqual(result['common_finalized_el_height'], 8)
            for node in obs['el']:
                for entry in node:
                    if entry['method'] in ('eth_getCode', 'eth_call'):
                        self.assertEqual(entry['params'][1], {'blockHash': H, 'requireCanonical': True})
            with tempfile.TemporaryDirectory() as tmp:
                d = Path(tmp); suite.write(d / 'manifest.json', m); suite.write(d / 'observations.json', obs)
                suite.seal(d, 'preflight', ['manifest.json', 'observations.json'])
                r = suite.admit(d); self.assertFalse(r['full_pq_qualified']); self.assertEqual(r['ecosystem_cases_passed'], 0)
                (d / 'summary.json').write_text('{"full_pq_qualified":true}')
                self.assertFalse(suite.admit(d)['full_pq_qualified'])
                obs['el'][0][0]['response']['result'] = '0x1'
                suite.write(d / 'observations.json', obs)
                with self.assertRaises(ValueError): suite.admit(d)
                suite.seal(d, 'preflight', ['manifest.json', 'observations.json'])
                with self.assertRaises(ValueError): suite.admit(d)
    def test_live_negative_controls_no_retry_masking(self):
        with RPCFixture() as server:
            m = fixture_manifest()
            for mode in ['chain', 'bool-chain', 'genesis', 'no-finality', 'root-disagree', 'hash-disagree',
                         'noncanonical', 'empty-code', 'wrong-code', 'wrong-call', 'id', 'error', 'optimistic',
                         'unfinalized', 'cl-genesis', 'cl-empty', 'binding']:
                server.mode = mode
                with self.subTest(mode=mode), self.assertRaises((ValueError, KeyError)):
                    suite.check_observations(m, suite.observe(m))
    def test_endpoint_identity_and_credential_redaction(self):
        with RPCFixture() as server:
            with mock.patch.dict(os.environ, {'PQ_EL_TWO': server.env['PQ_EL_ONE']}), self.assertRaises(ValueError):
                suite.observe(fixture_manifest())
        with mock.patch.dict(os.environ, {'PQ_EL_ONE': 'https://user:password@example.com'}), self.assertRaises(ValueError) as exc:
            suite.endpoint('PQ_EL_ONE')
        self.assertNotIn('password', str(exc.exception))
        with mock.patch.dict(os.environ, {'PQ_EL_ONE': ''}), self.assertRaises(ValueError): suite.endpoint('PQ_EL_ONE')
        with mock.patch.dict(os.environ, {'PQ_EL_ONE': 'https://sensitive-token\uff0f@example.invalid'}), self.assertRaises(ValueError) as exc:
            suite.endpoint('PQ_EL_ONE')
        self.assertNotIn('sensitive-token', str(exc.exception))
    def test_artifact_path_and_controller_controls(self):
        with RPCFixture():
            m = fixture_manifest(); obs = suite.observe(m)
        with tempfile.TemporaryDirectory() as tmp:
            d = Path(tmp); suite.write(d / 'manifest.json', m); suite.write(d / 'observations.json', obs)
            suite.seal(d, 'preflight', ['manifest.json', 'observations.json'])
            index = suite.read(d / 'index.json'); index['artifacts']['../outside'] = 'abc'; suite.write(d / 'index.json', index)
            with self.assertRaises(ValueError): suite.admit(d)
            suite.seal(d, 'preflight', ['manifest.json', 'observations.json'])
            index = suite.read(d / 'index.json'); index['controls'] = {}; suite.write(d / 'index.json', index)
            with self.assertRaises(ValueError): suite.admit(d)
            suite.seal(d, 'preflight', ['manifest.json', 'observations.json'])
            (d / 'observations.json').unlink(); (d / 'observations.json').symlink_to(d / 'manifest.json')
            with self.assertRaises(ValueError): suite.admit(d)


class CLITests(unittest.TestCase):
    def cli(self, *args, env=None):
        return subprocess.run([sys.executable, str(HERE / 'suite.py')] + list(args), capture_output=True, text=True, env=env)
    def test_validate_plan_unsupported_and_no_overwrite(self):
        r = self.cli('validate'); self.assertEqual(r.returncode, 0, r.stderr)
        with tempfile.TemporaryDirectory() as tmp:
            d = Path(tmp)
            r = self.cli('plan', '--profile', 'combined', '--out', str(d / 'plan'))
            self.assertEqual(r.returncode, 0, r.stderr); result = json.loads(r.stdout)
            self.assertFalse(result['full_pq_qualified']); self.assertTrue(all(c['test_result'] == 'not_run' for c in result['cases']))
            self.assertNotEqual(self.cli('plan', '--profile', 'combined', '--out', str(d / 'plan')).returncode, 0)
            r = self.cli('native', '--repo', str(d), '--out', str(d / 'unsupported'))
            self.assertNotEqual(r.returncode, 0)
            self.assertFalse(suite.read(d / 'unsupported/failure.json')['full_pq_qualified'])
            self.assertNotEqual(self.cli('admit', '--run', str(d / 'unsupported')).returncode, 0)
    def test_preflight_and_independent_admit_subprocess(self):
        with RPCFixture(), tempfile.TemporaryDirectory() as tmp:
            d = Path(tmp); suite.write(d / 'input.json', fixture_manifest())
            r = self.cli('preflight', '--manifest', str(d / 'input.json'), '--out', str(d / 'run'))
            self.assertEqual(r.returncode, 0, r.stderr)
            self.assertFalse(json.loads(r.stdout)['full_pq_qualified'])
            r = self.cli('admit', '--run', str(d / 'run'))
            self.assertEqual(r.returncode, 0, r.stderr)
            self.assertEqual(json.loads(r.stdout)['ecosystem_cases_passed'], 0)


if __name__ == '__main__':
    unittest.main()
