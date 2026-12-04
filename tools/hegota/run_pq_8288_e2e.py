#!/usr/bin/env python3
"""Real subprocess PQ component lifecycle; no node/fork/devnet activation.

The separate native Go integration suite exercises historical-profile HTTP,
pool, builder, importer and durable restart. This runner tests the shipped lab
command, filesystem artifacts, independent oracle and failure/disabled paths.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import tempfile

import check_pq_8288 as check


# True means the independent encoding/hash oracle must still accept the probe:
# native rejection must then reach beyond metadata, hashes and RLP encodings.
NEGATIVES = {
    'signature-mutation': True, 'signature-swap': True, 'unsigned-fee-change': True,
    'aggregate-mutation': True, 'aggregate-subset': True, 'pruned-superset': True,
    'prefixed-proof': True, 'dropped-case': True,
    'duplicate-case': False, 'inflated-scope': False, 'unpaired-unicode': False,
    'duplicate-json-key': False, 'missing-proof': False, 'oversized-proof': False,
}


def write_manifest(directory, value):
    (directory/'bundle.json').write_text(json.dumps(value, ensure_ascii=True)+'\n')


def rewrite_case(row, payload):
    raw = check.encode(payload)
    stripped = copy.deepcopy(payload)
    for frame in stripped[3]:
        if check.number(frame[0]) == 4:
            data = check.unhex(frame[5])
            frame[5] = ['0x'+data[:64].hex(), len(data)-64]
    row.update(Raw='0x'+raw.hex(), Stripped='0x'+check.encode(stripped).hex(),
               SigningHash='0x'+check.signing(payload).hex(),
               Complete040ID='0x'+check.identity(payload).hex())


def mutate(directory, name):
    r = check.read_json(directory/'bundle.json')
    if name in ('signature-mutation', 'signature-swap', 'unsigned-fee-change'):
        p = check.decode(check.unhex(r['Cases'][0]['Raw'])[1:])
        if name == 'unsigned-fee-change':
            n = check.number(p[4][0])+1
            p[4][0] = '0x'+n.to_bytes((n.bit_length()+7)//8, 'big').hex()
        else:
            data = bytearray(check.unhex(p[3][0][5]))
            if name == 'signature-mutation':
                data[700] ^= 1
            else:
                other = check.decode(check.unhex(r['Cases'][1]['Raw'])[1:])
                data[64:] = check.unhex(other[3][0][5])[64:]
            p[3][0][5] = '0x'+data.hex()
        rewrite_case(r['Cases'][0], p)
    elif name in ('aggregate-mutation', 'aggregate-subset', 'pruned-superset', 'prefixed-proof', 'oversized-proof'):
        filename, field = ('pruned.proof', 'PrunedSHA256') if name == 'pruned-superset' else ('aggregate.proof', 'ProofSHA256')
        if name == 'aggregate-subset':
            data = (directory/'pruned.proof').read_bytes()
        elif name == 'pruned-superset':
            data = (directory/'aggregate.proof').read_bytes()
        elif name == 'oversized-proof':
            data = bytes((1 << 20)+1)
        else:
            data = bytearray((directory/filename).read_bytes())
            if name == 'prefixed-proof':
                data = b'\x01'+data
            else:
                data[len(data)//2] ^= 1
        (directory/filename).write_bytes(data)
        r[field] = check.digest(directory/filename)
    elif name == 'dropped-case':
        r['Cases'] = r['Cases'][:1]
    elif name == 'duplicate-case':
        r['Cases'][1] = r['Cases'][0]
    elif name == 'inflated-scope':
        r['Scope'] = 'devnet-qualified'
    elif name == 'unpaired-unicode':
        r['DurationsNS'] = {'\ud800': 1}
    elif name == 'duplicate-json-key':
        path = directory/'bundle.json'
        path.write_text('{"Scope":"devnet-qualified",'+path.read_text()[1:])
        return
    elif name == 'missing-proof':
        (directory/'aggregate.proof').unlink()
    else:
        raise ValueError('unknown end-to-end control: '+name)
    write_manifest(directory, r)


def execute(binary, *args):
    # Signals, panics and timeouts are test failures, not validation rejections.
    return subprocess.run([str(binary), *map(str, args)], capture_output=True,
                          text=True, timeout=180)


def run(binary, disabled_binary, output):
    binary, disabled_binary, output = binary.resolve(), disabled_binary.resolve(), output.resolve()
    lock = check.sources()
    output.mkdir()  # Never overwrite a previous run's evidence.
    bundle = output/'random-two-case'
    generated = execute(binary, '-out', bundle, '-claims', '2')
    check.require(generated.returncode == 0 and generated.stdout.startswith('Generated and re-admitted 2 '), 'fresh real PQ generation failed: '+generated.stderr)
    check.require(check.oracle(bundle)['cases'] == 2, 'fresh two-case oracle')
    admitted = execute(binary, '-verify', bundle)
    check.require(admitted.returncode == 0 and admitted.stdout.startswith('Verified 2 '), 'subprocess readmission')
    identity = check.qualify_binary(binary, bundle)
    single = output/'public-one-case'
    generated_single = execute(binary, '-out', single, '-public-fixture', '-claims', '1')
    check.require(generated_single.returncode == 0 and check.oracle(single)['cases'] == 1, 'single-case real generation')
    admitted_single = execute(binary, '-verify', single)
    check.require(admitted_single.returncode == 0 and admitted_single.stdout.startswith('Verified 1 '), 'single-case subprocess readmission')
    disabled = execute(disabled_binary, '-verify', bundle)
    check.require_rejection(disabled, 'disabled native backend')
    check.require('leanVM backend unavailable' in disabled.stderr, 'wrong disabled-backend failure')
    original = {name: check.digest(bundle/name) for name in ('bundle.json', 'aggregate.proof', 'pruned.proof')}
    results = {}
    with tempfile.TemporaryDirectory(prefix='controls-', dir=output) as temporary:
        for name, oracle_accepts in NEGATIVES.items():
            probe = Path(temporary)/name
            shutil.copytree(bundle, probe)
            mutate(probe, name)
            try:
                check.oracle(probe)
                oracle_ok = True
            except (ValueError, OSError):
                oracle_ok = False
            check.require(oracle_ok == oracle_accepts, 'wrong independent-oracle depth for '+name)
            rejected = execute(binary, '-verify', probe)
            check.require_rejection(rejected, name)
            results[name] = {'native_exit': rejected.returncode, 'oracle_accepts': oracle_ok,
                             'stderr_sha256': hashlib.sha256(rejected.stderr.encode()).hexdigest()}
    for name, args in {
        'existing-output': ['-out', bundle],
        'ambiguous-mode': ['-out', bundle, '-verify', bundle],
        'zero-claims': ['-out', output/'zero-claims', '-claims', '0'],
        'excess-claims': ['-out', output/'excess-claims', '-claims', '257'],
    }.items():
        rejected = execute(binary, *args)
        check.require_rejection(rejected, name)
        results[name] = {'native_exit': rejected.returncode}
    check.require(original == {name: check.digest(bundle/name) for name in original}, 'controls changed valid evidence')
    return {'schema': 1, 'scope': 'PQ-component-subprocess-e2e', 'activation_enabled': False,
            'new_8288_devnet_qualified': False, 'fresh_random_cases': 2, 'public_fixture_cases': 1,
            'negative_controls': results, 'disabled_backend_rejected': True, **identity,
            'binary_sha256': check.digest(binary), 'disabled_binary_sha256': check.digest(disabled_binary),
            'spec_lock_sha256': check.digest(check.ROOT/check.SPEC/'source-lock.json'),
            'tool_sha256': check.digest(Path(__file__)), 'candidate_revisions': {str(n): rev for n, rev in check.PINS.items()},
            'artifacts': original, 'archived_sources': len(lock['archived_file_sha256'])}


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--binary', required=True, type=Path)
    parser.add_argument('--disabled-binary', required=True, type=Path)
    parser.add_argument('--out', required=True, type=Path)
    args = parser.parse_args()
    print(json.dumps(run(args.binary, args.disabled_binary, args.out), indent=2))
