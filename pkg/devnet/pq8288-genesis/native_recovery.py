#!/usr/bin/env python3
"""Complete stopped native campaign recovery, never a signer-counter rollback.

Snapshots and receipts contain private material and must stay local. Restoration
requires an exact match with the still-stopped current tree, preserves that tree
under a new path, and restores into an empty path before normal native startup.
"""
import argparse
from contextlib import closing
import json
import os
from pathlib import Path
import shutil
import sqlite3
import stat
import tempfile

from cold_snapshot import inventory
import native_network as native

SERVICES = {'8288-aggregator', 'el-1', 'el-2', 'cl-1', 'cl-2', 'vc-1', 'vc-2', 'dora', 'builder'}
DATABASES = ['vc-1/slashing_protection.sqlite', 'vc-2/slashing_protection.sqlite',
             'builder-history/history.sqlite', 'dora/explorer.sqlite']


def stopped(root):
    value = native.metadata(root)
    if value['phase'] != 'stopped':
        raise ValueError('complete native recovery requires a stopped campaign')
    identities = native.compose(root, 'ps', '-a', '-q').split()
    if not identities:
        raise ValueError('all owned stopped service identities are required')
    result = {}
    for item in json.loads(native.docker('inspect', *identities)):
        labels, state = item['Config']['Labels'], item['State']
        role = labels.get('com.docker.compose.service')
        image_role = 'el' if role in ['8288-aggregator', 'el-1', 'el-2'] else 'dora' if role == 'dora' else 'cl'
        if (labels.get('com.docker.compose.project') != value['project'] or role not in SERVICES
                or role in result or item['Image'] != value[image_role]['id']):
            raise ValueError('unexpected, duplicate or differently bound native service')
        if (state['Running'] or state['OOMKilled'] or state['ExitCode'] != 0
                or state.get('Status') != 'exited'
                or not state.get('StartedAt') or state['StartedAt'].startswith('0001-')
                or not state.get('FinishedAt') or state['FinishedAt'].startswith('0001-')):
            raise ValueError('every owned service must have a clean stop: '+role)
        result[role] = {'id': item['Id'], 'image': item['Image'],
                        'finished_at': state['FinishedAt']}
    if set(result) != SERVICES:
        raise ValueError('complete native service set is required')
    return result


def integrity(root):
    for name in DATABASES:
        path = root/name
        if path.is_symlink() or not path.is_file():
            raise ValueError('complete original database required: '+name)
        with closing(sqlite3.connect(path.resolve().as_uri()+'?mode=ro', uri=True)) as db:
            if db.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
                raise ValueError('native database integrity failed: '+name)
    for name in ['fences/vc-1', 'fences/vc-2', 'fences/builder', 'builder-journal']:
        path = root/name
        if path.is_symlink() or not path.is_dir() or not any(path.iterdir()):
            raise ValueError('complete used independent fences/journal required: '+name)


def external_new(root, path):
    if (path.is_symlink() or path.exists() or path.parent.resolve() != path.parent
            or path.is_relative_to(root) or root.is_relative_to(path)):
        raise ValueError('new canonical external path required')


def receipt_path(snapshot):
    return snapshot.with_name(snapshot.name+'.receipt.json')


def private_json(path, value, exclusive=False):
    flags = os.O_WRONLY | os.O_CREAT | os.O_NOFOLLOW | (os.O_EXCL if exclusive else os.O_TRUNC)
    descriptor = os.open(path, flags, 0o600)
    with os.fdopen(descriptor, 'w') as target:
        if not stat.S_ISREG(os.fstat(target.fileno()).st_mode):
            raise ValueError('private regular receipt required')
        os.fchmod(target.fileno(), 0o600)
        json.dump(value, target, indent=2)
        target.write('\n')
        target.flush()
        os.fsync(target.fileno())


def copy_complete(source, destination):
    shutil.copytree(source, destination, symlinks=True,
                    ignore=lambda directory, names: ['backups'] if Path(directory) == source else [])


def snapshot(root, output):
    external_new(root, output)
    receipt = receipt_path(output)
    external_new(root, receipt)
    processes = stopped(root)
    integrity(root)
    original = inventory(root)
    value = native.metadata(root)
    record = {'complete': False, 'source': str(root), 'snapshot': str(output),
              'profile': native.PROFILE, 'project': value['project'],
              'genesis_validators_root': value['genesis_validators_root'],
              'excluded_root_directory': 'backups', 'processes': processes}
    private_json(receipt, record, True)
    copy_complete(root, output)
    integrity(output)
    if inventory(output) != original or inventory(root) != original or stopped(root) != processes:
        raise ValueError('source changed or complete snapshot differs; incomplete copy retained')
    record.update(complete=True, inventory=original)
    private_json(receipt, record)
    return {'complete': True, 'snapshot': str(output), 'entries': len(original),
            'private_material': 'local only; do not commit or upload', 'whole_network_accepted': False}


def verify_snapshot(output):
    receipt = receipt_path(output)
    if output.is_symlink() or receipt.is_symlink():
        raise ValueError('canonical private snapshot and receipt required')
    record = json.loads(receipt.read_text())
    if (record.get('complete') is not True or record.get('snapshot') != str(output)
            or record.get('profile') != native.PROFILE or inventory(output) != record.get('inventory')):
        raise ValueError('complete snapshot identity or file/permission/link inventory differs')
    integrity(output)
    return record


def restore(root, output, preserve):
    external_new(root, preserve)
    if preserve.is_relative_to(output) or output.is_relative_to(preserve):
        raise ValueError('preserved tree must be separate from the snapshot')
    record = verify_snapshot(output)
    processes = stopped(root)
    integrity(root)
    if (record['source'] != str(root) or record['processes'] != processes
            or inventory(root) != record['inventory']):
        raise ValueError('refusing stale snapshot: current files, histories or fences have advanced')
    # Prepare and verify the complete replacement before either rename. The old
    # tree remains intact, and its metadata cannot start it from the new path.
    with tempfile.TemporaryDirectory(prefix='.native-recovery-', dir=root.parent) as temporary:
        prepared = Path(temporary)/'restored'
        copy_complete(output, prepared)
        integrity(prepared)
        if (inventory(prepared) != record['inventory'] or inventory(root) != record['inventory']
                or stopped(root) != processes):
            raise ValueError('recovery inputs changed before empty-path restoration')
        root.rename(preserve)
        prepared.rename(root)
    if inventory(root) != record['inventory'] or stopped(root) != processes:
        raise ValueError('restored complete tree differs; retain original and snapshot')
    return {'restored_into_empty_path': True, 'preserved_current_tree': str(preserve),
            'exact_files_permissions_links': len(record['inventory']),
            'histories_fences_journal_preserved': True, 'services_started': False,
            'whole_network_accepted': False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['snapshot', 'verify', 'restore'])
    parser.add_argument('--root', type=Path)
    parser.add_argument('--snapshot', type=Path, required=True)
    parser.add_argument('--preserve', type=Path)
    args = parser.parse_args()
    os.umask(0o077)
    if not args.snapshot.is_absolute() or (args.root and not args.root.is_absolute()):
        parser.error('use absolute canonical owned paths')
    if args.action == 'snapshot' and args.root:
        result = snapshot(args.root, args.snapshot)
    elif args.action == 'verify':
        record = verify_snapshot(args.snapshot)
        result = {'complete': True, 'entries': len(record['inventory']), 'services_started': False}
    elif args.action == 'restore' and args.root and args.preserve:
        result = restore(args.root, args.snapshot, args.preserve)
    else:
        parser.error('snapshot needs root; restore needs root and preserve')
    print(json.dumps(result), flush=True)


if __name__ == '__main__':
    main()
