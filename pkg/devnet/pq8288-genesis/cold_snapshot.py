#!/usr/bin/env python3
"""Verified cold snapshots preserve every current file and FileDB guard symlink."""
import argparse
from contextlib import closing
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import stat
import time

import full_network as network
import execution_storage as storage


def stopped_processes(root, signers_only=False):
    value = network.metadata(root)
    required = {'el-1', 'el-2', 'cl-1', 'cl-2', 'vc-1', 'vc-2', 'dora', 'collector'}
    if value.get('observer'):
        required.update(['el-3', 'cl-3'])
    if network.proving.record(value) is not None:
        required.add('pq-aggregator')
    if signers_only:
        required = {'vc-1', 'vc-2'}
    ids = network.docker('ps', '-a', '--filter', 'label=com.docker.compose.project='+value['project'], '--format', '{{.ID}}').split()
    if not ids:
        raise ValueError('owned service identities are missing; cannot certify a stopped snapshot')
    processes = {}
    for info in json.loads(network.docker('inspect', *ids)):
        labels = info['Config']['Labels']
        role = labels.get('com.docker.compose.service')
        if signers_only and role not in required:
            continue
        if labels.get('com.docker.compose.project') != value['project'] or role not in required or role in processes:
            raise ValueError('ambiguous or unexpected owned service identity')
        state = info['State']
        if (state['Running'] or state['OOMKilled'] or state['ExitCode'] != 0 or state.get('Status') != 'exited'
                or not state.get('StartedAt') or not state.get('FinishedAt')
                or state['StartedAt'].startswith('0001-') or state['FinishedAt'].startswith('0001-')):
            raise ValueError('all owned services must be cleanly stopped before snapshot: '+role)
        processes[role] = {'id': info['Id'], 'image': info['Image'],
                           'started_at': state['StartedAt'], 'finished_at': state['FinishedAt']}
    if set(processes) != required:
        raise ValueError('not every required owned service has a clean stop receipt')
    return processes


def signing_history(path):
    # Only inspect a cold database. Host and VM kernels do not share SQLite's
    # advisory locks, including rollback-journal locks (not just WAL locks).
    with closing(sqlite3.connect(path.resolve().as_uri()+'?mode=ro', uri=True)) as db:
        db.execute('BEGIN')
        if db.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
            raise ValueError('signing history failed SQLite integrity')
        leaves = set(db.execute('SELECT validator_id,leaf_index,signing_root FROM signed_leaves'))
        bindings = db.execute('SELECT validator_id,genesis_validators_root FROM xmss_signing_history ORDER BY validator_id').fetchall()
    if not leaves or not bindings:
        raise ValueError('expected complete already-used PQ signing history')
    return leaves, bindings


def explorer_integrity(root):
    path = root/'dora/explorer.sqlite'
    with closing(sqlite3.connect(path.resolve().as_uri()+'?mode=ro', uri=True)) as db:
        if db.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
            raise ValueError('explorer database failed SQLite integrity')


def history_check(baseline_keys, current_keys):
    observations = []
    for index in (1, 2):
        relative = f'vc-{index}/slashing_protection.sqlite'
        before, bindings_before = signing_history(baseline_keys/relative)
        after, bindings_after = signing_history(current_keys/relative)
        if not before <= after or bindings_before != bindings_after:
            raise ValueError('signing leaf/root reservation or genesis binding was lost or replaced')
        observations.append({'vc': index, 'previous_reservations': len(before), 'current_reservations': len(after),
                             'unchanged_genesis_bindings': len(bindings_before), 'all_prior_reservations_preserved': True})
    return observations


def stopped_history_check(root, baseline_keys, current_keys=None):
    root = root.resolve(strict=True)
    if current_keys is not None and current_keys.resolve(strict=True) != root/'keys':
        raise ValueError('current keys must belong to the selected campaign')
    before = stopped_processes(root, signers_only=True)
    result = history_check(baseline_keys, root/'keys')
    if stopped_processes(root, signers_only=True) != before:
        raise ValueError('signer identity changed during history inspection')
    return result


def inventory(root):
    result = {'.': {'kind': 'directory', 'mode': stat.S_IMODE(root.stat().st_mode)}}
    for directory, dirs, files in os.walk(root, followlinks=False):
        base = Path(directory)
        if base == root:
            dirs[:] = [name for name in dirs if name != 'backups']
        for name in sorted(dirs+files):
            path = base/name
            relative = str(path.relative_to(root))
            mode = path.lstat().st_mode
            if stat.S_ISLNK(mode):
                target = os.readlink(path)
                if Path(target).is_absolute() or not path.resolve().is_relative_to(root.resolve()):
                    raise ValueError('snapshot refuses external filesystem aliases: '+relative)
                result[relative] = {'kind': 'symlink', 'target': target}
            elif stat.S_ISREG(mode):
                digest = hashlib.sha256()
                with path.open('rb') as source:
                    for chunk in iter(lambda: source.read(1 << 20), b''):
                        digest.update(chunk)
                result[relative] = {'kind': 'file', 'sha256': digest.hexdigest(), 'mode': stat.S_IMODE(mode)}
            elif stat.S_ISDIR(mode):
                result[relative] = {'kind': 'directory', 'mode': stat.S_IMODE(mode)}
            else:
                raise ValueError('snapshot refuses a live socket or unsupported file: '+relative)
    return result


def receipt_path(output):
    return output.with_name(output.name+'.receipt.json')


def snapshot(root, output):
    root, output = root.resolve(strict=True), output.resolve()
    receipt = receipt_path(output)
    if output.exists() or receipt.exists() or output.is_relative_to(root) or root.is_relative_to(output):
        raise ValueError('snapshot and receipt must be new siblings outside the source tree')
    before = stopped_processes(root)
    for index in (1, 2):
        signing_history(root/f'keys/vc-{index}/slashing_protection.sqlite')
    explorer_integrity(root)
    original = inventory(root)
    metadata = {'complete': False, 'source': str(root), 'snapshot': str(output), 'time': int(time.time()),
                'excluded_root_directory': 'backups', 'processes': before}
    network.write_json(receipt, metadata, exclusive=True)
    # Retain exact guard-link text; following wal -> data-v2 would destroy the
    # old-reader guard and duplicate a whole database in the restored layout.
    shutil.copytree(root, output, symlinks=True,
                    ignore=lambda directory, names: ['backups'] if Path(directory) == root and 'backups' in names else [])
    if inventory(output) != original or inventory(root) != original or stopped_processes(root) != before:
        raise ValueError('source changed or snapshot files/links differ; incomplete snapshot retained')
    value = network.metadata(root)
    exports = storage.export(root, output, value, before, network.docker)
    if inventory(root) != original or stopped_processes(root) != before:
        raise ValueError('source or stopped processes changed during volume export')
    metadata.update({'complete': True, 'inventory': inventory(output), 'execution_volumes': exports,
                     'signing_histories': history_check(root/'keys', output/'keys')})
    network.write_json(receipt, metadata)
    return {'snapshot': str(output), 'receipt': str(receipt), 'complete': True, 'entries': len(original)}


def verify(output):
    metadata = json.loads(receipt_path(output).read_text())
    if metadata.get('complete') is not True or metadata.get('snapshot') != str(output.resolve()):
        raise ValueError('snapshot has no matching complete receipt')
    if inventory(output) != metadata.get('inventory'):
        raise ValueError('snapshot file, permission or symlink receipt differs')
    for index in (1, 2):
        signing_history(output/f'keys/vc-{index}/slashing_protection.sqlite')
    explorer_integrity(output)
    storage.verify_exports(output, json.loads((output/'campaign.json').read_text()), metadata.get('execution_volumes', {}))
    return {'snapshot': str(output), 'complete': True, 'entries': len(metadata['inventory'])}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['snapshot', 'verify', 'history-check'])
    parser.add_argument('--root', type=Path)
    parser.add_argument('--out', type=Path)
    parser.add_argument('--baseline-keys', type=Path)
    parser.add_argument('--current-keys', type=Path)
    args = parser.parse_args()
    os.umask(0o077)
    if args.action == 'snapshot' and args.root and args.out:
        result = snapshot(args.root, args.out)
    elif args.action == 'verify' and args.out:
        result = verify(args.out)
    elif args.action == 'history-check' and args.root and args.baseline_keys:
        result = stopped_history_check(args.root, args.baseline_keys, args.current_keys)
    else:
        parser.error('supply root/out for snapshot, out for verify, or root/baseline-keys for stopped history-check')
    print(json.dumps(result), flush=True)
