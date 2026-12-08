#!/usr/bin/env python3
"""Owned Docker full-service campaign for the explicit private PQ/8288 profile."""
import argparse
import hashlib
import ipaddress
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time
import urllib.error

import verify
import aggregation_service as proving
import execution_storage as storage


PROFILE = 'pq8288-87000095-sighash-v1'
HERE = Path(__file__).resolve().parent
MODES = ['gossipsub', 'waggle', 'announce-pull']
PORT_OFFSET = 0


def write_json(path, value, exclusive=False):
    if exclusive:
        with path.open('x') as f:
            json.dump(value, f, indent=2)
            f.write('\n')
            f.flush()
            os.fsync(f.fileno())
    else:
        temp = path.with_suffix(path.suffix + '.new')
        write_json(temp, value, True)
        temp.replace(path)


def docker(*args, timeout=180):
    result = subprocess.run(['docker', *map(str, args)], text=True, capture_output=True, timeout=timeout)
    if result.returncode:
        raise RuntimeError('docker command failed: ' + ' '.join(map(str, args[:4])) + '\n' + result.stderr[-5000:])
    return result.stdout


def rpc(index, method, params):
    return verify.rpc(f'http://127.0.0.1:{49001 + PORT_OFFSET + (index-1)*10}', method, params)


def rest(index, path):
    return verify.request(f'http://127.0.0.1:{49152 + PORT_OFFSET + (index-1)*100}' + path)


def wait_for(description, action, timeout=180):
    deadline = time.monotonic() + timeout
    last = None
    while time.monotonic() < deadline:
        try:
            result = action()
            if result:
                return result
        except (OSError, ValueError, RuntimeError, urllib.error.URLError) as error:
            last = str(error)
        time.sleep(1)
    raise TimeoutError(description + ': ' + str(last))


def metadata(root):
    global PORT_OFFSET
    value = json.loads((root / 'campaign.json').read_text())
    project = 'eth2030-pq-' + hashlib.sha256(str(root).encode()).hexdigest()[:10]
    if value['profile'] != PROFILE or value['root'] != str(root) or root.is_symlink() or value['project'] != project:
        raise ValueError('campaign identity/path mismatch')
    offset = value.get('port_offset', 0)
    if type(offset) is not int or not 0 <= offset <= 10000 or offset % 1000:
        raise ValueError('invalid isolated campaign port range')
    PORT_OFFSET = offset
    return value


def fresh_keys(root):
    if root.is_symlink() or set(p.name for p in root.iterdir()) != {'keys'}:
        raise ValueError('preparation requires an owned directory containing only fresh keys')
    if any(root.rglob('*.sqlite*')) or any(root.rglob('*.xmss')):
        raise ValueError('existing signer history/cache cannot be initialized as unused')
    public = json.loads((root / 'keys/public.json').read_text())
    if not public.get('never_signed') or public['chain_id'] != 1337 or len(public['validators']) != 128:
        raise ValueError('expected 128 newly generated, never-signed protected accounts')
    for index in [1, 2]:
        if not (root / f'keys/vc-{index}/pq_validator_definitions.yml').is_file():
            raise ValueError('fresh validator definitions missing')


def image(name):
    info = json.loads(docker('image', 'inspect', name))[0]
    if info['Config'].get('Labels', {}).get('org.eth2030.pq.profile') != PROFILE:
        raise ValueError('image lacks the explicit private profile receipt')
    return {'id': info['Id'], 'architecture': info['Architecture'],
            'source': info['Config']['Labels']['org.opencontainers.image.revision']}


def choose_subnet():
    ids = docker('network', 'ls', '-q').split()
    used = []
    if ids:
        for network in json.loads(docker('network', 'inspect', *ids)):
            for entry in network.get('IPAM', {}).get('Config') or []:
                if entry.get('Subnet'):
                    used.append(ipaddress.ip_network(entry['Subnet']))
    for subnet in ['172.30.188.0/24', '172.29.188.0/24', '172.28.188.0/24']:
        candidate = ipaddress.ip_network(subnet)
        if not any(candidate.overlaps(item) for item in used if item.version == 4):
            return subnet
    raise ValueError('private campaign subnet candidates are already occupied')


def retained_observer(value, initial=False):
    """Render explicit cold-observer records without replaying arbitrary Compose files."""
    records = {name: value.get(name) for name in
               ['observer_execution_override', 'observer_consensus_override']}
    if all(record is None for record in records.values()):
        return {}
    if initial or value.get('observer') is not True:
        raise ValueError('retained observer settings require a resumed observer campaign')
    result = {}
    for name, record in records.items():
        if record is None:
            continue
        image = record.get('image') if isinstance(record, dict) else None
        identity = image.get('id') if isinstance(image, dict) else None
        if (not isinstance(identity, str) or not identity.startswith('sha256:')
                or len(identity) != 71 or any(c not in '0123456789abcdef' for c in identity[7:])):
            raise ValueError('invalid retained observer image: ' + name)
        result['el_image' if name == 'observer_execution_override' else 'cl_image'] = identity
    consensus = records['observer_consensus_override']
    if consensus is not None:
        checkpoint = consensus.get('trusted_checkpoint')
        if not isinstance(checkpoint, dict):
            raise ValueError('missing independently trusted observer checkpoint')
        root, epoch = checkpoint.get('root'), checkpoint.get('epoch')
        if (not isinstance(root, str) or not root.startswith('0x') or len(root) != 66
                or any(c not in '0123456789abcdef' for c in root[2:]) or int(root[2:], 16) == 0):
            raise ValueError('invalid retained observer checkpoint root')
        if (type(epoch) not in [str, int] or not str(epoch)
                or any(c not in '0123456789' for c in str(epoch))
                or not 0 <= int(epoch) < 2**64):
            raise ValueError('invalid retained observer checkpoint epoch')
        result['checkpoint'] = root + ':' + str(int(epoch))
    return result


def specification(root, value, initial=False):
    offset = value.get('port_offset', 0)
    execution_multiplier = value.get('execution_timeout_multiplier', 1)
    if type(execution_multiplier) is not int or not 1 <= execution_multiplier <= 10:
        raise ValueError('invalid local Engine HTTP timeout multiplier')
    retained = retained_observer(value, initial)
    mode = value['transport']
    if mode not in MODES:
        raise ValueError('unsupported transport')
    network = ipaddress.ip_network(value['subnet'])
    ip = lambda number: str(network.network_address + number)
    volume = lambda relative, target, readonly=False: f'{root / relative}:{target}' + (':ro' if readonly else '')
    services = {}
    prover = proving.service(root, value)
    if prover is not None:
        services['pq-aggregator'] = prover
    for index in [1, 2, 3]:
        observer = {'profiles': ['observer']} if index == 3 else {}
        common = {'restart': 'no', 'stop_signal': 'SIGINT', 'stop_grace_period': '60s',
                  'pull_policy': 'never', 'logging': {'options': {'max-size': '30m', 'max-file': '3'}}}
        services[f'el-{index}'] = {
            **common, **observer, 'image': retained.get('el_image', value['el']['id']) if index == 3 else value['el']['id'],
            'networks': {'default': {'ipv4_address': ip(10 + index)}},
            'environment': {'GOMAXPROCS': '2', 'RAYON_NUM_THREADS': '2'},
            'volumes': [(f'el-{index}-data:/data' if storage.definitions(value) else volume(f'el-{index}', '/data')), volume('bootstrap', '/bootstrap', True), volume('jwt.hex', '/jwt.hex', True)],
            'ports': [f'127.0.0.1:{49001+offset+(index-1)*10}:8545', f'127.0.0.1:{49002+offset+(index-1)*10}:8551', f'127.0.0.1:{49004+offset+(index-1)*10}:9001'],
            'command': ['--datadir', '/data', '--override.genesis', '/bootstrap/el-genesis.json',
                        '--networkid', '1337', '--syncmode', 'full', '--maxpeers', '8', '--nat', f'extip:{ip(10 + index)}',
                        '--http', '--http.addr', '0.0.0.0', '--http.port', '8545', '--http.vhosts', '*',
                        '--http.api', 'eth,net,web3,txpool,admin', '--rpc.allow-insecure', '--rpc.rate_limit', '0',
                        '--authrpc.addr', '0.0.0.0', '--authrpc.port', '8551', '--authrpc.vhosts', '*', '--authrpc.jwtsecret', '/jwt.hex',
                        '--port', '30303', '--pq8288.worker', '/usr/local/bin/pq8288-worker',
                        '--pq8288.worker-sha256', value['worker_sha256'], '--pq8288.worker-jobs', '2',
                        '--engine.timeout', '60s', '--engine.max_request_size', '67108864',
                        '--metrics', '--metrics.addr', '0.0.0.0', '--metrics.port', '9001']}
        if prover is not None:
            services[f'el-{index}']['command'] += ['--pq8288.prover-url', 'http://pq-aggregator:8388',
                                                 '--pq8288.prover-token', '/aggregator.token']
            services[f'el-{index}']['volumes'].append(volume('aggregator.token', '/aggregator.token', True))
        cl_args = ['--testnet-dir', '/network', 'bn', '--datadir', '/data', '--http', '--http-address', '0.0.0.0',
                   '--http-port', '5052', '--listen-address', '0.0.0.0', '--enr-address', ip(20 + index),
                   '--port', '9000', '--disable-upnp', '--enable-private-discovery', '--target-peers', '2', '--supernode', '--allow-insecure-genesis-sync',
                   '--execution-endpoint', f'http://el-{index}:8551', '--execution-jwt', '/jwt.hex',
                   '--execution-timeout-multiplier', str(execution_multiplier),
                   '--pq-prover-threads', '2', '--pq-aggregate-transport', mode, '--telemetry-events', 'pq,cl']
        if index != 1 and value.get('boot_enr'):
            cl_args += ['--boot-nodes', value['boot_enr']]
        if value.get('archive_states', False):
            cl_args += ['--archive']
        if index == 3 and 'checkpoint' in retained:
            cl_args.remove('--allow-insecure-genesis-sync')
            cl_args += ['--checkpoint-sync-url', 'http://cl-1:5052',
                        '--wss-checkpoint', retained['checkpoint'], '--genesis-backfill']
        telemetry = {'OTEL_EXPORTER_OTLP_LOGS_ENDPOINT': 'http://collector:4317',
                     'OTEL_EXPORTER_OTLP_LOGS_PROTOCOL': 'grpc', 'RAYON_NUM_THREADS': '2',
                     'OTEL_SERVICE_NAME': f'cl-{index}', 'OTEL_RESOURCE_ATTRIBUTES': f'eth.node.id=cl-{index}'}
        if value.get('hardware_ref'):
            telemetry['PQ_MEASUREMENT_HARDWARE_REF'] = value['hardware_ref']
        services[f'cl-{index}'] = {
            **common, **observer, 'image': retained.get('cl_image', value['cl']['id']) if index == 3 else value['cl']['id'], 'command': cl_args,
            'networks': {'default': {'ipv4_address': ip(20 + index)}}, 'environment': telemetry,
            'volumes': [volume(f'cl-{index}', '/data'), volume('network', '/network', True), volume('jwt.hex', '/jwt.hex', True)],
            'ports': [f'127.0.0.1:{49152+offset+(index-1)*100}:5052']}
        if index <= 2:
            vc_args = ['--testnet-dir', '/network', 'vc', '--validators-dir', f'/campaign/keys/vc-{index}',
                       '--beacon-nodes', f'http://cl-{index}:5052', '--vrf-state-url', '/campaign/keys/validators.vrf',
                       '--suggested-fee-recipient', '0x00000000000000000000000000000000000000ee',
                       '--beacon-nodes-sync-tolerances', '128,16,32', '--pq-aggregate-transport', mode, '--telemetry-events', 'pq']
            if initial:
                vc_args += ['--init-slashing-protection', '--initialize-unused-pq-keys']
            services[f'vc-{index}'] = {
                **common, 'image': value['cl']['id'], 'command': vc_args,
                'environment': {**telemetry, 'OTEL_SERVICE_NAME': f'vc-{index}', 'OTEL_RESOURCE_ATTRIBUTES': f'eth.node.id=vc-{index}'},
                'volumes': [volume(f'keys/vc-{index}', f'/campaign/keys/vc-{index}'), volume('keys/password.txt', '/campaign/keys/password.txt', True),
                            volume('keys/validators.vrf', '/campaign/keys/validators.vrf', True), volume('network', '/network', True)]}
    services['collector'] = {'image': 'otel/opentelemetry-collector-contrib:0.117.0', 'pull_policy': 'never',
                             'command': ['--config=/config.yaml'], 'volumes': [volume('collector.yaml', '/config.yaml', True), volume('telemetry', '/data')],
                             'ports': [f'127.0.0.1:{49418+offset}:4318']}
    services['dora'] = {'image': value.get('dora', {}).get('id', 'ethpandaops/dora@sha256:991e73c22299b70c5d6292d1c04c26cc088e0d05a3e72d4edc0bb9ff1a767ade'),
                        'pull_policy': 'never', 'stop_signal': 'SIGINT', 'stop_grace_period': '60s',
                        'command': ['-config', '/config.yaml'],
                        'volumes': [volume('dora.yaml', '/config.yaml', True), volume('dora', '/data')],
                        'ports': [f'127.0.0.1:{49080+offset}:8080']}
    if proving.record(value) is not None:
        services['dora']['volumes'].append(volume('aggregator.token', '/aggregator.token', True))
    result = {'name': value['project'], 'services': services,
              'networks': {'default': {'ipam': {'config': [{'subnet': value['subnet']}]}}}}
    if storage.definitions(value):
        result['volumes'] = storage.definitions(value)
    return result


def save_spec(root, value, initial=False):
    name = 'compose-initial.json' if initial else 'compose.json'
    write_json(root / name, specification(root, value, initial))
    return root / name


def compose(root, *args, initial=False, timeout=180):
    value = metadata(root)
    config = save_spec(root, value, initial)
    return docker('compose', '--project-name', value['project'], '-f', config, '--profile', 'observer', *args, timeout=timeout)


def prepare(root, el_image, cl_image, transactions, wallets=1, genesis_delay=600, port_offset=0, eligible_exit=True,
            dora_image=None, execution_timeout_multiplier=3, execution_storage='bind'):
    if type(port_offset) is not int or not 0 <= port_offset <= 10000 or port_offset % 1000:
        raise ValueError('invalid isolated campaign port range')
    if not 2 <= transactions <= 256 or not 1 <= wallets <= min(16, transactions) or genesis_delay < 300:
        raise ValueError('invalid workload size/wallet count or insufficient cold-start budget')
    if not dora_image or type(execution_timeout_multiplier) is not int or not 1 <= execution_timeout_multiplier <= 10:
        raise ValueError('a qualified current-profile Dora image and execution timeout multiplier 1..10 are required')
    fresh_keys(root)
    value = {'profile': PROFILE, 'root': str(root), 'project': 'eth2030-pq-' + hashlib.sha256(str(root).encode()).hexdigest()[:10],
             'el': image(el_image), 'cl': image(cl_image), 'dora': image(dora_image),
             'archive_states': True, 'execution_storage': execution_storage,
             'execution_timeout_multiplier': execution_timeout_multiplier, 'transport': 'gossipsub', 'subnet': choose_subnet(),
             'phase': 'preparing', 'created_at': int(time.time()), 'transactions': transactions, 'wallets': wallets,
             'port_offset': port_offset, 'eligible_exit_workload': eligible_exit, 'observer': False}
    storage.assert_new(value, docker)
    worker = docker('run', '--rm', '--entrypoint', 'sha256sum', value['el']['id'], '/usr/local/bin/pq8288-worker').split()[0]
    value['worker_sha256'] = worker
    version = docker('run', '--rm', '--network', 'none', '--entrypoint', 'pq8288-aggregator', value['el']['id'], '--version')
    if f'source={value["el"]["source"]} sdk={proving.SDK} protocol={proving.PROTOCOL}' not in version:
        raise ValueError('source-built independent aggregation service is missing or has a different SDK')
    value['aggregation_service_required'] = True
    value['prover'] = {'image': value['el'], 'worker_sha256': worker, 'jobs': 2, 'protocol': proving.PROTOCOL, 'sdk': proving.SDK}
    value['hardware_ref'] = f'deployment:{value["project"]}:hardware.json'
    write_json(root / 'campaign.json', value, True)
    proving.create_token(root)
    for directory in ['network', 'el-1', 'el-2', 'el-3', 'cl-1', 'cl-2', 'cl-3', 'dora', 'telemetry', 'captures', 'backups']:
        (root / directory).mkdir(mode=0o700)
    daemon = json.loads(docker('info', '--format', '{{json .}}'))
    write_json(root/'captures/hardware.json', {key: daemon[key] for key in
               ['Architecture', 'NCPU', 'MemTotal', 'KernelVersion', 'OperatingSystem', 'OSType']}, True)
    (root / 'jwt.hex').write_text(os.urandom(32).hex())
    (root / 'jwt.hex').chmod(0o600)
    docker('run', '--rm', '--entrypoint', 'pq-devnet-genesis', '-v', f'{root}:/campaign', value['el']['id'],
           '-out', '/campaign/bootstrap', '-keys-public', '/campaign/keys/public.json', '-genesis-time', str(int(time.time())+genesis_delay),
           '-transactions', str(transactions), '-wallets', str(wallets), *(['-eligible-exit-workload'] if eligible_exit else []), timeout=180)
    shutil.copyfile(HERE / 'minimal-config.yaml', root / 'network/config.yaml')
    (root / 'network/deposit_contract_block.txt').write_text('0\n')
    (root / 'network/boot_enr.yaml').write_text('[]\n')
    docker('run', '--rm', '--entrypoint', 'lcli', '-v', f'{root}:/campaign', value['cl']['id'], '--spec', 'minimal',
           '--testnet-dir', '/campaign/network', 'pq-genesis', '--input', '/campaign/bootstrap/cl-input.json',
           '--output', '/campaign/network/genesis.ssz', timeout=120)
    (root / 'collector.yaml').write_text('receivers:\n  otlp:\n    protocols:\n      grpc:\n        endpoint: 0.0.0.0:4317\n      http:\n        endpoint: 0.0.0.0:4318\nexporters:\n  file:\n    path: /data/events.jsonl\nservice:\n  pipelines:\n    logs:\n      receivers: [otlp]\n      exporters: [file]\n')
    (root / 'dora.yaml').write_text('server:\n  host: 0.0.0.0\n  port: "8080"\nlogging:\n  outputLevel: info\nchain:\n  displayName: ETH2030 private PQ8288 full acceptance\nbeaconapi:\n  endpoints:\n    - name: cl-1\n      url: http://cl-1:5052\n    - name: cl-2\n      url: http://cl-2:5052\nexecutionapi:\n  endpoints:\n    - name: el-1\n      url: http://el-1:8545\n    - name: el-2\n      url: http://el-2:8545\ndatabase:\n  engine: sqlite\n  sqlite:\n    file: /data/explorer.sqlite\nexecutionIndexer:\n  enabled: true\n  parallelBlocks: 2\n  detailsEnabled: true\n  tracesEnabled: false\nblockDb:\n  engine: pebble\n  pebble:\n    path: /data/blocks.peb\n    cacheSize: 32\nfrontend:\n  enabled: true\napi:\n  enabled: true\n')
    with (root/'dora.yaml').open('a') as config:
        config.write(proving.dora_configuration(value))
    value['phase'] = 'prepared'
    write_json(root / 'campaign.json', value)
    save_spec(root, value)
    print(json.dumps({'prepared': str(root), 'project': value['project'], 'genesis': json.loads((root/'bootstrap/receipt.json').read_text())}), flush=True)


def peer_els(count):
    infos = [rpc(index, 'admin_nodeInfo', []) for index in range(1, count+1)]
    for index in range(1, count+1):
        for other, info in enumerate(infos, 1):
            if index != other:
                if not rpc(index, 'admin_addPeer', [info['enode']]):
                    raise ValueError('native EL peer was not accepted')


def start(root):
    value = metadata(root)
    if value['phase'] not in ['prepared', 'first-start-claimed'] or any(root.rglob('slashing_protection.sqlite*')):
        raise ValueError('first start is allowed once, before any signing history exists')
    if compose(root, 'ps', '-a', '-q', 'vc-1', 'vc-2').strip():
        raise ValueError('a signer container already exists; never repeat first-use initialization')
    if proving.record(value) is not None:
        proving.token(root)
    value['phase'] = 'first-start-claimed'
    write_json(root/'campaign.json', value)
    start_prover(root)
    compose(root, 'up', '-d', '--no-deps', 'collector', 'el-1', 'el-2', 'cl-1')
    for index in [1, 2]:
        wait_for(f'EL{index} startup', lambda: rpc(index, 'eth_chainId', []) == '0x539')
    identity = wait_for('CL1 identity', lambda: rest(1, '/eth/v1/node/identity')['data'])
    value['boot_enr'] = identity['enr']
    write_json(root/'campaign.json', value)
    peer_els(2)
    compose(root, 'up', '-d', '--no-deps', 'cl-2')
    wait_for('CL2 identity', lambda: rest(2, '/eth/v1/node/identity')['data'])
    value['phase'] = 'signers-initialization-claimed'
    write_json(root/'campaign.json', value)
    compose(root, 'up', '-d', '--no-deps', 'vc-1', 'vc-2', initial=True)
    compose(root, 'up', '-d', '--no-deps', 'dora')
    value['phase'], value['started_at'] = 'running-initial', int(time.time())
    write_json(root/'campaign.json', value)
    print(json.dumps({'started': value['project'], 'transport': value['transport']}), flush=True)


def status(root):
    value = metadata(root)
    count = 3 if value['observer'] else 2
    data = {'time': int(time.time()), 'transport': value['transport'], 'nodes': []}
    for index in range(1, count+1):
        data['nodes'].append({'index': index, 'el_head': rpc(index, 'eth_blockNumber', []),
                              'el_peers': rpc(index, 'net_peerCount', []), 'syncing': rest(index, '/eth/v1/node/syncing')['data'],
                              'finality': rest(index, '/eth/v1/beacon/states/head/finality_checkpoints')['data']})
    if proving.record(value) is not None:
        try:
            data['prover'] = proving.status(root, value)
        except (OSError, ValueError, urllib.error.URLError) as error:
            data['prover'] = {'status': 'unavailable', 'error': str(error)}
    return data


def start_prover(root):
    value = metadata(root)
    if proving.record(value) is None:
        return
    proving.token(root)
    compose(root, 'up', '-d', '--no-deps', 'pq-aggregator')
    wait_for('independent native aggregation service readiness', lambda: proving.status(root, value))


def observer(root):
    storage.inspect(metadata(root), docker)
    compose(root, 'up', '-d', '--no-deps', 'el-3')
    wait_for('observer EL startup', lambda: rpc(3, 'eth_chainId', []) == '0x539')
    peer_els(3)
    baseline = rpc(1, 'eth_getBlockByNumber', ['finalized', False])
    # Post-merge EL history retrieval is driven by CL forkchoice. A connected
    # EL alone must not adopt an arbitrary peer's head before CL validation.
    compose(root, 'up', '-d', '--no-deps', 'cl-3')
    wait_for('fresh CL startup', lambda: rest(3, '/eth/v1/node/identity')['data'])
    value = metadata(root)
    value['observer'] = True
    write_json(root/'campaign.json', value)
    wait_for('fresh CL-driven EL peer catch-up', lambda: rpc(3, 'eth_getBlockByHash', [baseline['hash'], False]), timeout=600)
    print(json.dumps({'observer_started': True, 'el_caught_up_to': baseline['hash']}), flush=True)


def restart_baseline(root):
    value = metadata(root)
    ids = docker('ps', '-a', '--filter', 'label=com.docker.compose.project='+value['project'],
                 '--format', '{{.ID}}').split()
    if not ids:
        raise ValueError('owned services are missing; refusing to initialize a recovery')
    processes = json.loads(docker('inspect', *ids))
    if all(not info['State']['Running'] for info in processes):
        # A cold recovery has no RPC server. Require every actual owned service
        # to have exited cleanly, rather than swallowing a live RPC failure.
        import cold_snapshot
        return {'cold_resume': True, 'processes': cold_snapshot.stopped_processes(root)}
    return status(root)


def restart(root, transport, cl_image=None):
    value = metadata(root)
    if value['phase'] not in ['running', 'running-initial'] or transport not in MODES:
        raise ValueError('not a resumable active campaign')
    if proving.record(value) is not None:
        proving.token(root)
    for index in [1, 2]:
        if not (root/f'keys/vc-{index}/slashing_protection.sqlite').is_file():
            raise ValueError('missing complete signing history; refusing initialization')
    storage.inspect(value, docker)
    before = restart_baseline(root)
    cold_resume = before.get('cold_resume') is True
    upgrade = image(cl_image) if cl_image else None
    write_json(root/'captures'/f'before-{transport}-{int(time.time())}.json', before, True)
    compose(root, 'stop', 'vc-1', 'vc-2')
    for index in [1, 2]:
        container = compose(root, 'ps', '-a', '-q', f'vc-{index}').strip()
        state = json.loads(docker('inspect', container))[0]['State']
        if state['Running'] or state['ExitCode'] != 0 or state['OOMKilled']:
            raise ValueError('signer did not stop cleanly; preserve history and investigate')
        path = root/f'keys/vc-{index}/slashing_protection.sqlite'
        with sqlite3.connect(path.resolve().as_uri()+'?mode=ro', uri=True) as history:
            if history.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
                raise ValueError('complete signer database failed integrity checking')
    backup = root/'backups'/f'before-{transport}-{int(time.time())}'
    backup.mkdir(mode=0o700)
    for index in [1, 2]:
        shutil.copytree(root/f'keys/vc-{index}', backup/f'vc-{index}')
    backup_hashes = {str(path.relative_to(backup)): hashlib.sha256(path.read_bytes()).hexdigest()
                     for path in backup.rglob('*') if path.is_file()}
    write_json(backup/'file-hashes.json', backup_hashes, True)
    count = 3 if value['observer'] else 2
    compose(root, 'stop', *[f'cl-{i}' for i in range(1, count+1)])
    compose(root, 'stop', *[f'el-{i}' for i in range(1, count+1)])
    if proving.record(value) is not None:
        compose(root, 'stop', 'pq-aggregator')
        container = compose(root, 'ps', '-a', '-q', 'pq-aggregator').strip()
        service_state = json.loads(docker('inspect', container))[0]['State']
        if service_state['Running'] or service_state['ExitCode'] != 0 or service_state['OOMKilled']:
            raise ValueError('aggregation service did not stop cleanly; preserve the failed maintenance record')
    if upgrade:
        value.setdefault('cl_upgrade_history', []).append({'previous': value['cl'], 'next': upgrade, 'time': int(time.time())})
        value['cl'] = upgrade
    value['transport'], value['phase'], value['restarted_at'] = transport, 'running', int(time.time())
    write_json(root/'campaign.json', value)
    start_prover(root)
    if cold_resume:
        compose(root, 'up', '-d', '--no-deps', 'collector')
    compose(root, 'up', '-d', '--no-deps', *[f'el-{i}' for i in range(1, count+1)])
    for index in range(1, count+1):
        wait_for('EL retained-history restart', lambda: rpc(index, 'eth_chainId', []) == '0x539', timeout=300)
    peer_els(count)
    compose(root, 'up', '-d', '--no-deps', 'cl-1')
    identity = wait_for('CL1 retained-history restart', lambda: rest(1, '/eth/v1/node/identity')['data'])
    value['boot_enr'] = identity['enr']
    write_json(root/'campaign.json', value)
    compose(root, 'up', '-d', '--no-deps', *[f'cl-{i}' for i in range(2, count+1)])
    for index in range(2, count+1):
        wait_for('CL retained-history restart', lambda: rest(index, '/eth/v1/node/identity')['data'])
    compose(root, 'up', '-d', '--no-deps', 'vc-1', 'vc-2')
    if cold_resume:
        compose(root, 'up', '-d', '--no-deps', 'dora')
    print(json.dumps({'restarted': transport, 'backups': str(backup), 'cold_resume': cold_resume}), flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['prepare', 'start', 'status', 'observer', 'restart'])
    parser.add_argument('--root', type=lambda p: Path(p).resolve(strict=True), required=True)
    parser.add_argument('--el-image', default='eth2030:pq-full-f43b4aed')
    parser.add_argument('--cl-image', default='lighthouse:pq-full-a3cf5f2f8')
    parser.add_argument('--dora-image')
    parser.add_argument('--execution-storage', choices=['bind', 'docker-volume'], default='bind')
    parser.add_argument('--execution-timeout-multiplier', type=int, default=3)
    parser.add_argument('--transactions', type=int, default=128)
    parser.add_argument('--wallets', type=int, default=1)
    parser.add_argument('--genesis-delay', type=int, default=600)
    parser.add_argument('--port-offset', type=int, default=0)
    parser.add_argument('--without-exit-validator', action='store_true')
    parser.add_argument('--transport', choices=MODES)
    parser.add_argument('--upgrade-cl-image')
    args = parser.parse_args()
    os.umask(0o077)
    if args.action == 'prepare':
        prepare(args.root, args.el_image, args.cl_image, args.transactions, args.wallets, args.genesis_delay,
                args.port_offset, not args.without_exit_validator, args.dora_image, args.execution_timeout_multiplier, args.execution_storage)
    elif args.action == 'start':
        start(args.root)
    elif args.action == 'status':
        print(json.dumps(status(args.root)), flush=True)
    elif args.action == 'observer':
        observer(args.root)
    else:
        restart(args.root, args.transport, args.upgrade_cl_image)
