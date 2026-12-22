#!/usr/bin/env python3
"""Rebuild source receipts from complete executions, preserving prior evidence."""
import argparse
import collections
from datetime import datetime
import hashlib
import json
import os
import platform
from pathlib import Path
import re
import subprocess
import sys
from zoneinfo import ZoneInfo

from acceptance import validate_baseline
from check_b import need, read_events

ROOT = Path(__file__).resolve().parents[2]
RUNTIME_FIXTURES = ('docs/reviews/pr-104/ORIGINAL_WIRE.json',
                    'docs/reviews/builder-authority/QUALIFIED_ENGINE_METHODS.json',
                    'evidence/hegota-b/deployments.json')


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load(path):
    return json.loads(path.read_text())


def write(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + '.tmp')
    temporary.write_text(json.dumps(value, indent=2) + '\n')
    os.replace(temporary, path)


def execution(path, expected_packages=None):
    passed, summary = read_events(path)
    counters = collections.Counter()
    outputs, skips, started = {}, [], set()
    with path.open() as events:
        for line in events:
            event = json.loads(line)
            package, test = event.get('Package', ''), event.get('Test', '')
            if event['Action'] == 'start':
                started.add(package)
            if test and event['Action'] == 'output':
                outputs.setdefault((package, test), []).append(event['Output'])
            if event['Action'] in ('pass', 'fail', 'skip'):
                counters['named' if test else 'packages', event['Action']] += 1
                if test:
                    output = ''.join(outputs.pop((package, test), []))
                    if event['Action'] == 'skip':
                        need(bool(output.strip()), 'skipped test lacks its actual explanation')
                        skips.append({'package': package, 'test': test, 'reason': output})
    need(passed and summary['named'].get('pass', 0), 'empty test execution')
    if expected_packages is not None:
        need(started == set(expected_packages), 'complete package coverage differs from tested inputs')
    return passed, {
        'log_sha256': sha(path), 'exit_code': 0,
        'named_test_or_subtest_events': {x: counters['named', x] for x in ('pass', 'fail', 'skip')},
        'package_events': {x: counters['packages', x] for x in ('pass', 'fail', 'skip')},
        'started_packages': summary['completed_packages'],
        'completed_packages': summary['completed_packages'],
    }, skips


def go_host(version):
    target = re.fullmatch(r'go version .+ ([a-z0-9]+)/([a-z0-9]+)', version)
    need(target is not None, 'invalid Go version platform')
    return {'os': target[1], 'architecture': target[2], 'go': version}


def verify_inputs(root, manifest):
    need(manifest.get('files'), 'missing tested source inputs')
    paths = set(manifest['files'])
    tracked = subprocess.check_output(['git', 'ls-files', '-z', 'pkg'], cwd=root).decode().split('\0')
    required = {p for p in tracked if p and (root/p).is_file()}
    # Workflow/checker code is qualified by the fresh Python and hosted CI
    # gates. Do not claim that executing Go tested those different inputs.
    required.update(RUNTIME_FIXTURES)
    need(required <= paths, 'tested input manifest omits tracked package files')
    for name, digest in manifest['files'].items():
        path = root/name
        need(path.resolve().is_relative_to(root.resolve()), 'tested input escaped repository')
        need(path.is_file() and sha(path) == digest, 'tested source changed: '+name)


def archive_reports(history, reports, revision):
    digests = {name: hashlib.sha256(raw).hexdigest() for name, raw in reports.items()}
    if history.exists():
        need(load(history/'receipt.json')['reports'] == digests, 'historical receipt differs; use a new archive')
        for name, raw in reports.items():
            need((history/name).read_bytes() == raw, 'historical report changed: '+name)
        return
    for name, raw in reports.items():
        path = history/name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(raw)
    write(history/'receipt.json', {'archived_from': revision,
          'scope': 'Original reports retained byte for byte; their dates, executions and historical network claims are not current-source acceptance.',
          'reports': digests})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--evidence', type=Path, required=True)
    parser.add_argument('--history', type=Path, required=True)
    args = parser.parse_args()
    directory = args.evidence.resolve()
    history = (ROOT/args.history).resolve()
    need(history.is_relative_to(ROOT), 'history must remain inside the repository')
    inputs = load(directory/'tested-inputs.json')
    verify_inputs(ROOT, inputs)
    host = go_host(inputs['go_version'])
    need(inputs.get('packages') and len(set(inputs['packages'])) == len(inputs['packages']), 'complete package inventory missing')
    full, full_run, full_skips = execution(directory/'full.jsonl', inputs['packages'])
    race, race_run, race_skips = execution(directory/'race.jsonl', inputs['packages'])
    full_run['command'] = 'go test -json -count=1 -timeout=15m ./...'
    race_run['command'] = 'go test -race -json -count=1 -timeout=15m ./...'
    read_events(directory/'pq.jsonl')
    need((directory/'go-campaign-passed').is_file(), 'complete Go campaign receipt missing')
    baseline = load(directory/'baseline.json')
    validate_baseline(ROOT, baseline)
    need(baseline == load(ROOT/'evidence/hegota-a/baseline.json'), 'baseline differs; do not rewrite expected roots')
    matrix = load(ROOT/'specs/hegota/acceptance.json')
    required = {test for task in matrix['tasks'] for criterion in task['criteria'] for test in criterion.get('tests', [])}
    for row in load(ROOT/'specs/hegota/conformance.json')['requirements']:
        if row['requirement_id'].startswith('PRE-'):
            required.update(row['current_assessment']['tests'])
    need(required <= full and required <= race, 'Group A criterion missing in full/race executions')

    reports = ['evidence/hegota-a/runtime.json', 'evidence/hegota-a/verification.json',
               'evidence/hegota-a/skipped-tests.json', 'docs/reviews/pr-175/NATIVE_QUALIFICATION.json']
    reports += [f'evidence/hegota-{group}/verification.json' for group in 'bcde']
    for name in ('proof-hasclaim-native', 'proof-adoption-latest'):
        reports.append(load(ROOT/f'specs/hegota/experiments/{name}/manifest.json')['review']+'/QUALIFICATION.json')
    import check_frame_wallet
    reports.append(str(check_frame_wallet.REPORT.relative_to(ROOT)))
    old = {name: (ROOT/name).read_bytes() for name in reports}
    archive_reports(history, old, subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip())

    runtime = load(ROOT/reports[0])
    verification = load(ROOT/reports[1])
    stamp = datetime.now(ZoneInfo('Asia/Shanghai')).date().isoformat()
    source_paths = set(runtime['source_file_sha256']) | {'tools/hegota/requalify.py', 'tools/hegota/test_requalify.py'}
    source_paths.update(name for name in inputs['files'] if name.endswith(('.go', '.mod', '.sum')))
    sources = {name: sha(ROOT/name) for name in sorted(source_paths)}
    fingerprint = hashlib.sha256(json.dumps(sources, sort_keys=True).encode()).hexdigest()
    binaries = []
    for name, role, entrypoint, output in [('eth2030', 'native', 'pkg/cmd/eth2030', 'native-version.txt'),
                                          ('eth2030-geth', 'upstream_geth_wrapper', 'pkg/cmd/eth2030-geth', 'wrapper-version.txt')]:
        need((directory/name).is_file() and (directory/output).read_text().strip(), 'binary build/version receipt missing')
        binaries.append({'path_role': role, 'entrypoint': entrypoint, 'sha256': sha(directory/name),
                         'version_output': (directory/output).read_text().strip(),
                         'run': f"Actual {host['os']}/{host['architecture']} build and version invocation with separately recorded source inputs."})
    write(ROOT/reports[0], {'date': stamp, 'source_base_commit': inputs['revision'],
          'source_file_sha256': sources, 'source_fingerprint_sha256': fingerprint, 'binaries': binaries,
          'native_runtime_identity': 'Source-built native node and distinct upstream Geth wrapper; no devnet execution is inferred.',
          'previous_qualification': {'archive': str(history.relative_to(ROOT)), 'scope': 'Unmodified prior reports, including all earlier network evidence.'},
          'tested_inputs': {'revision': inputs['revision'], 'go_version': inputs['go_version'],
                            'files': len(inputs['files']), 'sha256': sha(directory/'tested-inputs.json')}})
    write(ROOT/reports[2], {'note': 'Actual default/race skip explanations. Optional exclusions are not conformance passes; required native campaigns remain separate.',
                          'full_suite': full_skips, 'race_suite': race_skips})
    try:
        def run(name, *arguments):
            subprocess.run([sys.executable, str(ROOT/'tools/hegota'/name), *map(str, arguments)], check=True)
        for group in 'bcde':
            run(f'check_{group}.py', '--write', '--log', directory/'full.jsonl')
        run('check_native_m1.py', '--write', '--log', directory/'full.jsonl', '--log', directory/'race.jsonl')
        for name in ('check_proof_claims.py', 'check_adoption_8298.py', 'check_frame_wallet.py'):
            run(name, '--write', '--full', directory/'full.jsonl', '--race', directory/'race.jsonl', '--pq', directory/'pq.jsonl')
        for name in reports[3:]:
            report = load(ROOT/name)
            report['date'] = stamp
            write(ROOT/name, report)
        python_checks = {}
        for optimized, label in [(False, 'normal'), (True, 'optimized')]:
            path = directory/f'python-{label}.log'
            with path.open('wb') as output:
                subprocess.run([sys.executable, *(['-O'] if optimized else []), '-m', 'unittest', 'discover',
                                '-s', str(ROOT/'tools/hegota'), '-p', 'test_*.py'], stdout=output, stderr=subprocess.STDOUT, check=True)
            match = re.search(r'Ran (\d+) tests?', path.read_text())
            need(match and int(match[1]) >= 12, 'Python regression count missing')
            python_checks[label] = {'checker_regressions': int(match[1]), 'log_sha256': sha(path)}
        artifacts = {name: sha(ROOT/name) for name in verification['artifacts']}
        artifacts.update(sources)
        write(ROOT/reports[1], {'date': stamp, 'timezone': 'Asia/Shanghai', 'source_base_commit': inputs['revision'],
              'source_fingerprint_sha256': fingerprint,
              'host': host,
              'build': {'command': 'go build -trimpath -ldflags "-X main.commit='+inputs['revision']+'" (native and upstream wrapper), actual --version', 'exit_code': 0},
              'vet': {'command': 'go vet ./...', 'exit_code': 0, 'log_sha256': sha(directory/'vet.log')},
              'full_suite': full_run, 'race_suite': race_run,
              'baseline': {k: v for k, v in baseline.items() if k != 'results'},
              'python_checks': {**python_checks['normal'], 'optimized_mode': python_checks['optimized'],
                                'runtime': {'python': sys.version, 'os': platform.system(), 'architecture': platform.machine()}},
              'acceptance': {**{k: v for k, v in verification['acceptance'].items() if k not in ('negative_controls', 'test_log_sha256', 'source_fingerprint_sha256', 'passed_tests')},
                             'source_fingerprint_sha256': fingerprint, 'test_log_sha256': sha(directory/'full.jsonl'),
                             'passed_tests': {name: 'pass' for name in sorted(required)},
                             'negative_controls': 'Current Python tamper controls; prior compiled mutation campaigns remain archived historical evidence.'},
              'artifacts': artifacts,
              'previous_qualification': {'archive': str(history.relative_to(ROOT))},
              'qualification_scope': 'Fresh complete default/race/PQ executions, source builds, vet and unchanged native/upstream baseline. Whole-devnet acceptance follows hosted CI.',
              'not_claimed': ['No new full-devnet, T4 or independent-client acceptance is inferred from source receipt regeneration.']})
        run('check.py')
    except BaseException:
        for name, raw in old.items():
            (ROOT/name).write_bytes(raw)
        raise
    print(json.dumps({'result': 'pass', 'date': stamp, 'history': str(history.relative_to(ROOT)), 'sources': len(sources)}))


if __name__ == '__main__':
    main()
