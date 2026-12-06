#!/usr/bin/env python3
"""Resume an existing, locally owned six-process campaign without resetting state.

Consumes the explicit process receipt described in README.md. It deliberately
does not generate keys, initialize signing history, delete data or kill forcibly.
"""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import time
import urllib.request


NAMES = ['el-1', 'el-2', 'cl-1', 'cl-2', 'vc-1', 'vc-2']


def command(pid):
    result = subprocess.run(['ps', '-p', str(pid), '-o', 'command='], capture_output=True, text=True, check=False)
    return result.stdout.strip()


def resume_arguments(arguments, transport):
    # A missing history after first use is a hard error in the validator client.
    # These first-use flags must never be resurrected by a restart helper.
    forbidden = {'--init-slashing-protection', '--initialize-unused-pq-keys'}
    if forbidden.intersection(arguments):
        raise ValueError('restart receipt contains a first-use signing-history initializer')
    result = list(arguments)
    if '--pq-aggregate-transport' in result:
        result[result.index('--pq-aggregate-transport') + 1] = transport
    return result


def wait_http(url):
    deadline = time.monotonic() + 60
    while time.monotonic() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=2) as response:
                return json.load(response)
        except (OSError, ValueError):
            time.sleep(.25)
    raise TimeoutError('node HTTP readiness: ' + url)


def restart(root, transport, el_binary=None):
    receipt = root / 'processes.json'
    records = json.loads(receipt.read_text())
    if set(records) != set(NAMES):
        raise ValueError('expected exactly two EL/CL/VC process receipts')
    # Validate the entire stop/start plan before signaling anything.
    for name in NAMES:
        record = records[name]
        argv = resume_arguments(record['argv'], transport)
        observed = command(record['pid'])
        if observed != ' '.join(record['argv']):
            raise ValueError('process identity changed: ' + name)
        if Path(record['log']).parent.resolve() != root:
            raise ValueError('log is outside the owned campaign directory')
        if name.startswith('el-') and el_binary is not None:
            argv[0] = str(el_binary.resolve(strict=True))
        record['argv'] = argv
    # Stop signers before beacon nodes, and beacon nodes before execution nodes.
    for group in [['vc-1', 'vc-2'], ['cl-1', 'cl-2'], ['el-1', 'el-2']]:
        for name in group:
            os.kill(records[name]['pid'], signal.SIGINT)
        deadline = time.monotonic() + 45
        while time.monotonic() < deadline:
            alive = [name for name in group if command(records[name]['pid'])]
            if not alive:
                break
            time.sleep(.2)
        else:
            raise TimeoutError('clean shutdown incomplete; no force/reset: ' + ','.join(alive))
    # Retain the old receipt even if a subsequent start fails.
    (root / f'processes-before-{transport}-{int(time.time())}.json').write_text(json.dumps(records, indent=2) + '\n')
    for name in NAMES:
        record = records[name]
        if name == 'cl-2':
            identity = wait_http('http://127.0.0.1:39152/eth/v1/node/identity')
            argv = record['argv']
            if '--boot-nodes' in argv:
                argv[argv.index('--boot-nodes') + 1] = identity['data']['enr']
            else:
                argv += ['--boot-nodes', identity['data']['enr']]
        if name.startswith('vc-'):
            port = 39152 if name == 'vc-1' else 39252
            wait_http(f'http://127.0.0.1:{port}/eth/v1/node/identity')
        with open(record['log'], 'ab', buffering=0) as log:
            log.write(f'\nCAMPAIGN RESUME {transport} {int(time.time())}\n'.encode())
            child = subprocess.Popen(record['argv'], stdout=log, stderr=log, start_new_session=True)
        record['recovered_from_pid'] = record['pid']
        record['pid'] = child.pid
        record['started_at'] = int(time.time())
        receipt.write_text(json.dumps(records, indent=2) + '\n')
        print(name, child.pid, flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=lambda value: Path(value).resolve(strict=True), required=True)
    parser.add_argument('--transport', choices=['gossipsub', 'waggle', 'announce-pull'], required=True)
    parser.add_argument('--el-binary', type=Path)
    args = parser.parse_args()
    restart(args.root, args.transport, args.el_binary)
