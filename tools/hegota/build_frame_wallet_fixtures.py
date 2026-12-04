#!/usr/bin/env python3
"""Rebuild the explicitly experimental ERC-20 business fixtures."""
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
DEST = ROOT / 'pkg/core/framewallet/contracts'
COMPILER = '0.8.38+commit.1835d247'


def main():
    command = ['npm', 'exec', '--yes', '--package', 'solc@0.8.38', '--', 'solcjs']
    version = subprocess.check_output(command + ['--version'], text=True, timeout=120).strip()
    if version != COMPILER + '.Emscripten.clang':
        raise ValueError('unexpected Solidity compiler: ' + version)
    source = (DEST / 'DemoAssets.sol').read_bytes()
    settings = {'optimizer': {'enabled': True, 'runs': 200}, 'evmVersion': 'osaka',
                'metadata': {'bytecodeHash': 'none', 'appendCBOR': False},
                'outputSelection': {'*': {'*': ['abi', 'evm.bytecode.object', 'evm.deployedBytecode.object']}}}
    request = {'language': 'Solidity', 'sources': {'DemoAssets.sol': {'content': source.decode()}},
               'settings': settings}
    # Real files avoid Node's truncated asynchronous stdout on pipe exit.
    with tempfile.TemporaryFile() as inp, tempfile.TemporaryFile() as out:
        inp.write(json.dumps(request).encode()); inp.seek(0)
        subprocess.run(command + ['--standard-json'], stdin=inp, stdout=out,
                       check=True, timeout=120)
        out.seek(0); raw = out.read().decode()
    result = json.loads(raw[raw.index('{'):])
    errors = [e for e in result.get('errors', []) if e['severity'] == 'error']
    if errors:
        raise ValueError(errors)
    artifact = {'compiler': COMPILER, 'settings': settings,
                'source_sha256': hashlib.sha256(source).hexdigest(),
                'contracts': result['contracts']['DemoAssets.sol']}
    (DEST / 'demo-assets.json').write_text(json.dumps(artifact, indent=2, sort_keys=True) + '\n')


if __name__ == '__main__':
    main()
