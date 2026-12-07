"""Owned native EL volumes; complete stopped exports and empty-volume recovery."""
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import subprocess
import tarfile
import time


RESTORE_SCRIPT = ('contents=$(find "$1" -mindepth 1 -maxdepth 1 -print -quit) || exit 1; '
                  'test -z "$contents" || exit 1; tar -xf "$2" -C "$1"')


def definitions(value):
    mode = value.get('execution_storage', 'bind')
    if mode == 'bind':
        return {}
    if mode != 'docker-volume' or not re.fullmatch(r'eth2030-pq-[0-9a-f]{10}', value['project']):
        raise ValueError('invalid owned execution storage profile')
    return {f'el-{i}-data': {'name': f'{value["project"]}-el-{i}-data',
            'labels': {'org.eth2030.campaign': value['project'], 'org.eth2030.role': f'el-{i}',
                       'org.eth2030.profile': value['profile']}}
            for i in (1, 2, 3)}


def selected(value):
    entries = definitions(value)
    return {f'el-{i}': entries[f'el-{i}-data'] for i in range(1, 4 if value.get('observer') else 3)} if entries else {}


def assert_new(value, docker):
    entries = definitions(value)
    names = set(docker('volume', 'ls', '--format', '{{.Name}}').split()) if entries else set()
    if names & {v['name'] for v in entries.values()}:
        raise ValueError('fresh campaign would reuse existing execution storage')


def inspect(value, docker):
    receipts = {}
    for role, entry in selected(value).items():
        info = json.loads(docker('volume', 'inspect', entry['name']))[0]
        labels = info.get('Labels') or {}
        if (info['Name'] != entry['name'] or info['Driver'] != 'local' or info.get('Options')
                or any(labels.get(k) != v for k, v in entry['labels'].items())):
            raise ValueError('execution volume identity/native storage differs: '+role)
        receipts[role] = {'name': info['Name'], 'created_at': info['CreatedAt']}
    return receipts


def archive_info(path):
    count, size, guard, values = 0, 0, False, False
    seen = set()
    with tarfile.open(path, 'r:') as archive:
        for member in archive:
            name = PurePosixPath(member.name)
            if name.is_absolute() or '..' in name.parts or str(name) in seen:
                raise ValueError('unsafe or duplicate execution archive path')
            seen.add(str(name))
            if member.issym():
                if str(name) != 'chaindata/wal' or member.linkname != 'data-v2':
                    raise ValueError('unexpected execution filesystem alias')
                guard = True
            elif member.isfile():
                size += member.size
                values |= str(name).startswith('chaindata/data-v2/')
            elif not member.isdir():
                raise ValueError('execution archive contains unsupported live/special file')
            count += 1
    if not guard or not values or 'chaindata/wal-v2' not in seen or 'chaindata/LOCK' not in seen:
        raise ValueError('execution archive is missing the complete retained FileDB layout')
    digest = hashlib.sha256()
    with path.open('rb') as source:
        for chunk in iter(lambda: source.read(1 << 20), b''):
            digest.update(chunk)
    return {'sha256': digest.hexdigest(), 'entries': count, 'file_bytes': size, 'guard': 'data-v2'}


def export(root, output, value, processes, docker):
    entries = selected(value)
    if not entries:
        return {}
    inspect(value, docker)
    directory = output/('execution-volumes-'+str(time.time_ns()))
    directory.mkdir(mode=0o700)
    result = {}
    for role, entry in entries.items():
        info = json.loads(docker('inspect', processes[role]['id']))[0]
        mounts = [m for m in info['Mounts'] if m['Destination'] == '/data']
        if (info['State']['Running'] or len(mounts) != 1 or mounts[0]['Type'] != 'volume'
                or mounts[0]['Name'] != entry['name'] or docker('ps', '-q', '--filter', 'volume='+entry['name']).strip()):
            raise ValueError('execution volume is live or differs from stopped node mount')
        path = directory/(role+'.tar')
        with path.open('xb') as stream:
            os.chmod(path, 0o600)
            run = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '--mount',
                   'type=volume,source='+entry['name']+',target=/data,readonly,volume-nocopy',
                   '--entrypoint', 'tar', value['el']['id'], '-cf', '-', '-C', '/data', '.'],
                   stdout=stream, stderr=subprocess.PIPE, timeout=600)
            stream.flush()
            os.fsync(stream.fileno())
        if run.returncode:
            raise RuntimeError('complete execution export failed; incomplete output retained')
        result[role] = {'volume': entry['name'], 'archive': str(path.relative_to(output)), **archive_info(path)}
    return result


def verify_exports(output, value, exports):
    entries = selected(value)
    if set(exports) != set(entries):
        raise ValueError('execution volume archive omitted or duplicated')
    for role, entry in entries.items():
        record = exports[role]
        relative = record.get('archive', '')
        if (record.get('volume') != entry['name']
                or not re.fullmatch(r'execution-volumes-[0-9]+/'+role+r'\.tar', relative)):
            raise ValueError('execution archive belongs to a different campaign/role')
        observed = archive_info(output/relative)
        if any(record.get(k) != v for k, v in observed.items()):
            raise ValueError('execution archive digest or complete layout differs')
    return True


def restore(root, snapshot, network):
    # This operation restores only EL data. It never writes a validator key,
    # signature/leaf history, genesis, or an existing nonempty execution volume.
    import cold_snapshot
    cold_snapshot.verify(snapshot)
    value = network.metadata(root)
    previous = json.loads((snapshot/'campaign.json').read_text())
    receipt = json.loads(cold_snapshot.receipt_path(snapshot).read_text())
    if (selected(value) != selected(previous) or value['root'] != previous['root']
            or (root/'bootstrap/el-genesis.json').read_bytes() != (snapshot/'bootstrap/el-genesis.json').read_bytes()):
        raise ValueError('execution restore campaign/genesis binding differs')
    ids = network.docker('ps', '-a', '-q', '--filter', 'label=com.docker.compose.project='+value['project']).split()
    if ids:
        for info in json.loads(network.docker('inspect', *ids)):
            state = info['State']
            if state['Running'] or state['OOMKilled'] or state['ExitCode'] != 0:
                raise ValueError('execution recovery requires all existing owned services cleanly stopped')
    exports = receipt.get('execution_volumes', {})
    verify_exports(snapshot, value, exports)
    if not exports:
        raise ValueError('snapshot has no native execution volumes to restore')
    for role, entry in selected(value).items():
        name = entry['name']
        existing = set(network.docker('volume', 'ls', '--format', '{{.Name}}').split())
        if name not in existing:
            args = ['volume', 'create']
            for k, v in entry['labels'].items():
                args += ['--label', k+'='+v]
            network.docker(*args, name)
        # Check just-created and retained targets alike before accessing contents.
        info = json.loads(network.docker('volume', 'inspect', name))[0]
        if info['Driver'] != 'local' or info.get('Options') or any((info.get('Labels') or {}).get(k) != v for k, v in entry['labels'].items()):
            raise ValueError('restore target is not an owned native execution volume')
        if network.docker('ps', '-q', '--filter', 'volume='+name).strip():
            raise ValueError('restore target is attached to a running container')
        # test is executed in the same short-lived container as extraction, so
        # a nonempty volume is never overwritten, even after a partial failure.
        run = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '--mount',
               'type=volume,source='+name+',target=/data,volume-nocopy', '--mount',
               'type=bind,source='+str(snapshot.resolve())+',target=/snapshot,readonly',
               '--entrypoint', 'sh', value['el']['id'], '-c',
               RESTORE_SCRIPT, 'restore', '/data', '/snapshot/'+exports[role]['archive']],
               capture_output=True, timeout=600)
        if run.returncode:
            raise ValueError('restore target is nonempty or extraction failed; partial data retained: '+role)
    return {'restored_execution_volumes': list(exports), 'signer_material_written': False}


if __name__ == '__main__':
    import argparse
    import full_network as network
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['check', 'restore'])
    parser.add_argument('--root', type=lambda p: Path(p).resolve(strict=True), required=True)
    parser.add_argument('--snapshot', type=lambda p: Path(p).resolve(strict=True))
    args = parser.parse_args()
    os.umask(0o077)
    if args.action == 'restore':
        if args.snapshot is None:
            parser.error('restore requires a verified complete snapshot')
        result = restore(args.root, args.snapshot, network)
    else:
        result = inspect(network.metadata(args.root), network.docker)
    print(json.dumps(result))
