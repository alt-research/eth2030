#!/usr/bin/env python3
"""Freeze real private request runtimes using the pinned Solidity compiler."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shlex
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parent
COMPILER = '0.8.38+commit.1835d247'
# Keccak-256 of the documented domain; independently checked by Go tests.
DOMAIN = 'a5c13b333ec71f7ef83b77cb73f0fe733006e6cdfd5514aa9b1526a62c2d5afd'


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--output', type=Path, default=ROOT / 'runtimes022.json')
    args = parser.parse_args()
    compiler = shlex.split(os.environ.get('SOLC', 'solc'))
    version = subprocess.check_output(compiler + ['--version'], text=True).strip()
    if COMPILER not in version:
        raise ValueError('unexpected compiler: ' + version)
    source = (ROOT / 'RequestQueue022.yul').read_bytes()
    domain = DOMAIN
    settings = {'optimizer': {'enabled': True, 'runs': 200}, 'evmVersion': 'osaka',
                'outputSelection': {'*': {'*': ['evm.bytecode.object']}}}
    contracts = {}
    for role, size, limit, target in [('validator', 96, 64, 16), ('builder', 64, 4, 1), ('exit', 32, 16, 4)]:
        text = source.decode()
        for name, value in {'RECORD_BYTES': size, 'MAX_DRAIN': limit, 'TARGET': target,
                            'OWNERSHIP_DOMAIN': '0x' + domain}.items():
            text = text.replace(name, str(value))
        request = {'language': 'Yul', 'sources': {'RequestQueue022.yul': {'content': text}}, 'settings': settings}
        with tempfile.TemporaryFile() as inp, tempfile.TemporaryFile() as out:
            inp.write(json.dumps(request).encode()); inp.seek(0)
            subprocess.run(compiler + ['--standard-json'], stdin=inp, stdout=out, check=True, timeout=120)
            out.seek(0); raw = out.read().decode()
        result = json.loads(raw[raw.index('{'):])
        errors = [e for e in result.get('errors', []) if e['severity'] == 'error']
        if errors: raise ValueError(errors)
        contracts[role] = {'record_bytes': size, 'max_drain': limit, 'target': target,
                           'runtime': result['contracts']['RequestQueue022.yul']['RequestQueue']['evm']['bytecode']['object']}
    artifact = {'compiler': COMPILER, 'source_sha256': hashlib.sha256(source).hexdigest(),
                'settings': settings, 'ownership_domain': domain, 'contracts': contracts}
    encoded = json.dumps(artifact, indent=2, sort_keys=True) + '\n'
    if args.output.exists() and args.output.read_text() != encoded:
        raise ValueError('refusing to rewrite a different frozen artifact')
    args.output.write_text(encoded)


if __name__ == '__main__': main()
