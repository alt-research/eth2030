#!/usr/bin/env python3
"""Provision and operate our independent SDK022/mode5/complete-IL genesis."""
import argparse
import hashlib
import ipaddress
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tarfile
import time
import urllib.error

import full_network as legacy
import verify

PROFILE = 'eip8288-7188434f-pq780d3d1f-il-v1'
SDK = '9d84a9bf3f07f812c6ad7b7126787defa8db61f4'
EL_PROFILE = 'eip8288-7188434f-leanvm022-v1'
HERE = Path(__file__).resolve().parent
CHAIN_ID = 8288
VALIDATORS = 16
SLOT_SECONDS = 60
write_json = legacy.write_json
docker = legacy.docker
wait_for = legacy.wait_for


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def project(root):
    return 'eth2030-native-' + hashlib.sha256(str(root).encode()).hexdigest()[:10]


def image(name, role):
    value = json.loads(docker('image', 'inspect', name))[0]
    labels = value['Config'].get('Labels') or {}
    revision = labels.get('org.opencontainers.image.revision', '')
    if len(revision) != 40 or any(c not in '0123456789abcdef' for c in revision):
        raise ValueError(role + ' requires a source-bound image')
    if role in ['el', 'dora'] and labels.get('org.eth2030.pq.profile') != PROFILE:
        raise ValueError(role + ' requires the complete native profile image')
    if role == 'el' and labels.get('org.eth2030.pq.sdk') != SDK:
        raise ValueError('EL image SDK differs')
    return {'id': value['Id'], 'source': revision}


def metadata(root):
    if root.is_symlink() or root.resolve() != root:
        raise ValueError('canonical owned campaign path required')
    value = json.loads((root/'native-campaign.json').read_text())
    if (value.get('root') != str(root) or value.get('project') != project(root)
            or value.get('profile') != PROFILE or value.get('sdk') != SDK
            or value.get('chain_id') != CHAIN_ID):
        raise ValueError('native campaign identity mismatch')
    for name, expected in value.get('public_file_hashes', {}).items():
        if Path(name).is_absolute() or '..' in Path(name).parts or sha(root/name) != expected:
            raise ValueError('immutable public genesis/config changed: '+name)
    actual = json.loads(docker('info', '--format', '{{json .}}'))
    if actual['ID'] != value['docker_id']:
        raise ValueError('select the same owned Docker daemon')
    return value


def rpc(value, index, method, params):
    return verify.rpc(f'http://127.0.0.1:{50001+value["port_offset"]+(index-1)*10}', method, params)


def rest(value, index, path):
    return verify.request(f'http://127.0.0.1:{50152+value["port_offset"]+(index-1)*100}'+path)


def specification(root, value):
    if (value.get('profile') != PROFILE or value.get('sdk') != SDK
            or value.get('aggregation_service_required') is not True):
        raise ValueError('complete native profile and independent aggregator are mandatory')
    offset = value['port_offset']
    if type(offset) is not int or not 0 <= offset <= 5000 or offset % 1000:
        raise ValueError('invalid native isolated port range')
    network = ipaddress.ip_network(value['subnet'])
    if network.version != 4 or network.prefixlen != 24 or not network.is_private:
        raise ValueError('private owned IPv4 /24 required')
    digest = value['worker_sha256']
    if len(digest) != 64 or any(c not in '0123456789abcdef' for c in digest):
        raise ValueError('native worker SHA256 required')
    ip = lambda n: str(network.network_address+n)
    mount = lambda relative, target, readonly=False: f'{root/relative}:{target}' + (':ro' if readonly else '')
    common = {'restart': 'no', 'pull_policy': 'never', 'stop_signal': 'SIGINT',
              'stop_grace_period': '120s',
              'logging': {'options': {'max-size': '30m', 'max-file': '3'}}}
    services = {'8288-aggregator': {
        **common, 'image': value['el']['id'], 'entrypoint': ['/usr/local/bin/dependency8288-aggregator'],
        'environment': {'GOMAXPROCS': '2', 'GOMEMLIMIT': '768MiB', 'RAYON_NUM_THREADS': '2'},
        'command': ['--listen', '0.0.0.0:8390', '--worker', '/usr/local/bin/eth2030-dependency8288-worker',
                    '--worker-sha256', digest, '--worker-transport', 'framed-v1',
                    '--token-file', '/aggregator.token', '--jobs', '1'],
        'volumes': [mount('aggregator.token', '/aggregator.token', True)],
        'ports': [f'127.0.0.1:{50488+offset}:8390'],
        'healthcheck': {'test': ['CMD', '/usr/local/bin/dependency8288-aggregator', 'health',
                               '--url', 'http://127.0.0.1:8390', '--worker-sha256', digest,
                               '--token-file', '/aggregator.token'],
                        'interval': '30s', 'timeout': '10s', 'start_period': '30s', 'retries': 3}}}
    for index in [1, 2]:
        services[f'el-{index}'] = {
            **common, 'image': value['el']['id'],
            'networks': {'default': {'ipv4_address': ip(10+index)}},
            'environment': {'GOMAXPROCS': '2', 'GOMEMLIMIT': '768MiB', 'RAYON_NUM_THREADS': '2'},
            'volumes': [mount(f'el-{index}', '/data'), mount('bootstrap/el-genesis.json', '/genesis.json', True),
                        mount('jwt.hex', '/jwt.hex', True), mount('aggregator.token', '/aggregator.token', True)],
            'ports': [f'127.0.0.1:{50001+offset+(index-1)*10}:8545', f'127.0.0.1:{50002+offset+(index-1)*10}:8551'],
            'command': ['--datadir', '/data', '--override.genesis', '/genesis.json', '--networkid', str(CHAIN_ID),
                        '--syncmode', 'full', '--maxpeers', '8', '--nat', f'extip:{ip(10+index)}', '--port', '30303',
                        '--http', '--http.addr', '0.0.0.0', '--http.port', '8545', '--http.vhosts', '*',
                        '--http.api', 'eth,net,web3,txpool,admin', '--rpc.allow-insecure', '--rpc.rate_limit', '0',
                        '--authrpc.addr', '0.0.0.0', '--authrpc.port', '8551', '--authrpc.vhosts', '*',
                        '--authrpc.jwtsecret', '/jwt.hex', '--engine.timeout', '120s', '--engine.max_request_size', '67108864',
                        '--dependency8288.worker', '/usr/local/bin/eth2030-dependency8288-worker',
                        '--dependency8288.worker-sha256', digest, '--dependency8288.worker-transport', 'framed-v1',
                        '--dependency8288.worker-jobs', '1', '--dependency8288.prover-url', 'http://8288-aggregator:8390',
                        '--dependency8288.prover-token', '/aggregator.token']}
        cl_args = ['--testnet-dir', '/network', 'bn', '--datadir', '/data', '--http', '--http-address', '0.0.0.0',
                   '--http-port', '5052', '--listen-address', '0.0.0.0', '--enr-address', ip(20+index),
                   '--port', '9000', '--disable-upnp', '--enable-private-discovery', '--target-peers', '1',
                   '--supernode', '--allow-insecure-genesis-sync', '--archive',
                   '--execution-endpoint', f'http://el-{index}:8551', '--execution-jwt', '/jwt.hex',
                   '--execution-timeout-multiplier', '10', '--pq-prover-threads', '1', '--pq-aggregate-transport', 'gossipsub']
        if index != 1 and value.get('boot_enr'):
            cl_args += ['--boot-nodes', value['boot_enr']]
        services[f'cl-{index}'] = {
            **common, 'image': value['cl']['id'], 'entrypoint': ['/usr/local/bin/lighthouse'], 'command': cl_args,
            'environment': {'RAYON_NUM_THREADS': '2'},
            'networks': {'default': {'ipv4_address': ip(20+index)}},
            'volumes': [mount(f'cl-{index}', '/data'), mount('network', '/network', True), mount('jwt.hex', '/jwt.hex', True)],
            'ports': [f'127.0.0.1:{50152+offset+(index-1)*100}:5052']}
        services[f'vc-{index}'] = {
            **common, 'image': value['cl']['id'], 'entrypoint': ['/usr/local/bin/lighthouse'], 'environment': {'RAYON_NUM_THREADS': '2'},
            'volumes': [mount(f'vc-{index}', '/validators'), mount(f'material/vc-{index}', '/material'),
                        mount(f'fences/vc-{index}', '/fences'), mount('keys/password.txt', '/password.txt', True),
                        mount('validators.vrf', '/validators.vrf', True), mount('network', '/network', True)],
            'command': ['--testnet-dir', '/network', 'vc', '--validators-dir', '/validators',
                        '--beacon-nodes', f'http://cl-{index}:5052', '--pq022-material-dir', '/material',
                        '--pq022-fence-dir', '/fences', '--vrf-state-url', '/validators.vrf', '--pq022-private-vrf-prefix',
                        '--suggested-fee-recipient', value['wallets'][0]['address'], '--pq-aggregate-transport', 'gossipsub']}
    services['builder'] = {
        **common, 'image': value['cl']['id'], 'entrypoint': ['/usr/local/bin/lcli'],
        'environment': {'RAYON_NUM_THREADS': '2'},
        'volumes': [mount('material/builder', '/material'), mount('builder-history', '/history'),
                    mount('fences/builder', '/fences'), mount('builder-journal', '/journal'),
                    mount('keys/password.txt', '/password.txt', True), mount('network', '/network', True), mount('jwt.hex', '/jwt.hex', True)],
        'command': ['--spec', 'minimal', '--testnet-dir', '/network', 'pq022-builder', '--beacon-node', 'http://cl-1:5052',
                    '--execution-endpoint', 'http://el-1:8551', '--execution-jwt', '/jwt.hex',
                    '--builder-index', str(value.get('builder_index', 0)), '--bid-value-gwei', '1',
                    '--keystore', '/material/keystore.json', '--password-file', '/password.txt', '--material-dir', '/material',
                    '--slashing-protection-db', '/history/history.sqlite', '--fence-root', '/fences', '--journal-dir', '/journal']}
    services['dora'] = {**common, 'image': value['dora']['id'], 'command': ['-config', '/config.yaml'],
                        'volumes': [mount('dora.yaml', '/config.yaml', True), mount('dora', '/data'),
                                    mount('aggregator.token', '/aggregator.token', True)],
                        'ports': [f'127.0.0.1:{50080+offset}:8080']}
    return {'name': value['project'], 'services': services,
            'networks': {'default': {'ipam': {'config': [{'subnet': value['subnet']}]}}}}


def compose(root, *args):
    value = metadata(root)
    write_json(root/'native-compose.json', specification(root, value))
    return docker('compose', '--project-name', value['project'], '-f', root/'native-compose.json', *args)


def tool(root, value, role, executable, *args, timeout=180):
    return docker('run', '--rm', '--network', 'none', '--entrypoint', executable,
                  '-v', f'{root}:/campaign', value[role]['id'], *args, timeout=timeout)



def wallet_address(kind, public_key):
    if kind not in ['dependency', 'proof']:
        raise ValueError('unsupported native wallet role')
    raw = verify.data(public_key)
    if len(raw) != 32 or not any(raw):
        raise ValueError('native wallet requires a nonzero32-byte public key')
    return '0x'+verify.digest(('eth2030-native-'+kind).encode()+raw)[-20:].hex()


def create(root, el_image, cl_image, dora_image, delay=900, port_offset=0):
    if root.is_symlink() or root.resolve() != root or delay < 300:
        raise ValueError('new canonical root and sufficient genesis initialization time required')
    # Refuse an existing directory before any key or history initialization.
    root.mkdir(mode=0o700)
    daemon = json.loads(docker('info', '--format', '{{json .}}'))
    value = {'root': str(root), 'project': project(root), 'profile': PROFILE, 'sdk': SDK, 'chain_id': CHAIN_ID,
             'phase': 'provisioning', 'docker_id': daemon['ID'], 'created_at': int(time.time()),
             'el': image(el_image, 'el'), 'cl': image(cl_image, 'cl'), 'dora': image(dora_image, 'dora'),
             'port_offset': port_offset, 'subnet': legacy.choose_subnet(), 'aggregation_service_required': True}
    value['worker_sha256'] = docker('run', '--rm', '--network', 'none', '--entrypoint', 'sha256sum', value['el']['id'],
                                    '/usr/local/bin/eth2030-dependency8288-worker').split()[0]
    value['offline_signer_sha256'] = docker('run', '--rm', '--network', 'none', '--entrypoint', 'sha256sum', value['el']['id'],
                                            '/usr/local/bin/dependency8288-offline-signer').split()[0]
    # Validate all command/identity/resource choices before generating secrets.
    value['wallets'] = [{'address': '0x'+'55'*20}]
    specification(root, value)
    write_json(root/'native-campaign.json', value, True)
    for directory in ['keys', 'network', 'material', 'material/vc-1', 'material/vc-2', 'vc-1', 'vc-2',
                      'fences', 'fences/vc-1', 'fences/vc-2', 'fences/builder', 'builder-history', 'builder-journal',
                      'el-1', 'el-2', 'cl-1', 'cl-2', 'dora', 'captures', 'backups']:
        (root/directory).mkdir(mode=0o700)
    for name, raw in [('keys/master.seed', os.urandom(64)), ('keys/password.txt', (os.urandom(32).hex()+'\n').encode()),
                      ('jwt.hex', (os.urandom(32).hex()+'\n').encode()), ('aggregator.token', (os.urandom(32).hex()+'\n').encode())]:
        descriptor = os.open(root/name, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
        with os.fdopen(descriptor, 'wb') as output:
            output.write(raw)
            output.flush()
            os.fsync(output.fileno())
    wallets = []
    for index, kind in enumerate(['dependency', 'proof']):
        directory = f'keys/wallet-{index}'
        tool(root, value, 'el', '/usr/local/bin/dependency8288-devnet', 'keygen', '--signer', '/usr/local/bin/dependency8288-offline-signer',
             '--signer-sha256', value['offline_signer_sha256'], '--out', '/campaign/'+directory)
        public = json.loads((root/directory/'public.json').read_text())
        # Stable public address derived from a fresh random key, not a test seed.
        address = wallet_address(kind, public['public_key'])
        wallets.append({'address': address, 'public_key': public['public_key'], 'recovery_key': '0x'+'00'*32, 'kind': kind})
    value['wallets'] = wallets
    definitions = {1: [], 2: []}
    validators, vrf = [], bytearray()
    for account in range(VALIDATORS):
        vc = 1+account//(VALIDATORS//2)
        relative = f'material/vc-{vc}/validator-{account}'
        tool(root, value, 'cl', '/usr/local/bin/lcli', 'pq022-keygen', '--master-seed-file', '/campaign/keys/master.seed',
             '--password-file', '/campaign/keys/password.txt', '--chain-id', str(CHAIN_ID), '--role', 'validator',
             '--account', str(account), '--first-leaf', '0', '--last-leaf', '65535', '--private-pruned-keys', '--private-vrf-prefix',
             '--output-dir', '/campaign/'+relative, timeout=600)
        public = json.loads((root/relative/'public.json').read_text())
        for path in (root/relative).glob('*.sdk022'):
            shutil.copyfile(path, root/f'material/vc-{vc}'/path.name)
        vrf.extend((root/relative/'private-prefix.vrf').read_bytes())
        credentials = '0x01'+'00'*11+wallets[0]['address'][2:]
        validators.append({'pubkey': public['public_key'], 'vrf_root': public['vrf_root'],
                           'withdrawal_credentials': credentials, 'balance': 32_000_000_000})
        definitions[vc].append({'enabled': True, 'xmss_public_key': public['public_key'],
                                'voting_keystore_path': f'/material/validator-{account}/keystore.json',
                                'voting_keystore_password_path': '/password.txt'})
    (root/'validators.vrf').write_bytes(vrf)
    for vc in [1, 2]:
        # JSON is a strict YAML subset; no optional YAML serializer is needed.
        write_json(root/f'vc-{vc}/pq_validator_definitions.yml', definitions[vc], True)
    tool(root, value, 'cl', '/usr/local/bin/lcli', 'pq022-keygen', '--master-seed-file', '/campaign/keys/master.seed',
         '--password-file', '/campaign/keys/password.txt', '--chain-id', str(CHAIN_ID), '--role', 'builder', '--account', '0',
         '--first-leaf', '0', '--last-leaf', '65535', '--private-pruned-keys', '--output-dir', '/campaign/material/builder', timeout=600)
    public = {'profile': PROFILE, 'sdk_revision': SDK, 'chain_id': CHAIN_ID, 'validators': validators, 'wallets': wallets}
    write_json(root/'public-input.json', public, True)
    tool(root, value, 'el', '/usr/local/bin/dependency8288-devnet', 'genesis', '--input', '/campaign/public-input.json',
         '--out', '/campaign/bootstrap', '--genesis-time', str(int(time.time())+delay))
    value['verifying_key'] = json.loads((root/'bootstrap/el-genesis.json').read_text())['config']['dependency8288']['verifyingKey']
    shutil.copyfile(HERE/'native-minimal-config.yaml', root/'network/config.yaml')
    (root/'network/deposit_contract_block.txt').write_text('0\n')
    (root/'network/boot_enr.yaml').write_text('[]\n')
    tool(root, value, 'cl', '/usr/local/bin/lcli', '--spec', 'minimal', '--testnet-dir', '/campaign/network', 'pq-genesis',
         '--input', '/campaign/bootstrap/cl-input.json', '--output', '/campaign/network/genesis.ssz')
    value['genesis_validators_root'] = '0x'+(root/'network/genesis.ssz').read_bytes()[8:40].hex()
    for account in range(VALIDATORS+1):
        builder = account == VALIDATORS
        vc = 1+account//(VALIDATORS//2) if not builder else None
        material = 'material/builder' if builder else f'material/vc-{vc}/validator-{account}'
        history = 'builder-history/history.sqlite' if builder else f'vc-{vc}/slashing_protection.sqlite'
        fence = 'fences/builder' if builder else f'fences/vc-{vc}'
        tool(root, value, 'cl', '/usr/local/bin/lcli', '--spec', 'minimal', '--testnet-dir', '/campaign/network', 'pq022-init-signer',
             '--keystore', '/campaign/'+material+'/keystore.json', '--password-file', '/campaign/keys/password.txt',
             '--material-dir', '/campaign/'+material, '--slashing-protection-db', '/campaign/'+history,
             '--fence-root', '/campaign/'+fence, '--genesis-validators-root', value['genesis_validators_root'], '--confirm-unused')
    write_dora(root, value)
    value['public_file_hashes'] = {name: sha(root/name) for name in ['public-input.json', 'bootstrap/el-genesis.json',
                                       'bootstrap/cl-input.json', 'bootstrap/receipt.json', 'network/config.yaml', 'network/genesis.ssz', 'validators.vrf']}
    value['phase'] = 'prepared'
    write_json(root/'native-campaign.json', value)
    write_json(root/'native-compose.json', specification(root, value))
    return {'prepared': str(root), 'genesis_validators_root': value['genesis_validators_root'], 'profile': PROFILE}


def write_dora(root, value):
    # Credentials are server-side file paths; no token enters the HTML/config URL.
    text = '''server:
  host: 0.0.0.0
  port: "8080"
logging:
  outputLevel: info
chain:
  displayName: ETH2030 PQC / EIP-8288
beaconapi:
  endpoints:
    - name: cl-1
      url: http://cl-1:5052
    - name: cl-2
      url: http://cl-2:5052
executionapi:
  endpoints:
    - name: el-1
      url: http://el-1:8545
    - name: el-2
      url: http://el-2:8545
database:
  engine: sqlite
  sqlite:
    file: /data/explorer.sqlite
executionIndexer:
  enabled: true
  parallelBlocks: 2
  detailsEnabled: true
  tracesEnabled: false
blockDb:
  engine: pebble
  pebble:
    path: /data/blocks.peb
    cacheSize: 32
frontend:
  enabled: true
api:
  enabled: true
pqc:
  aggregatorURL: http://8288-aggregator:8390
  tokenFile: /aggregator.token
'''
    (root/'dora.yaml').write_text(text+f'  workerSHA256: "{value["worker_sha256"]}"\n')


def aggregator_status(root, value):
    result = verify.request(f'http://127.0.0.1:{50488+value["port_offset"]}/readyz', token=(root/'aggregator.token').read_text().strip())
    if (result.get('version') != 3 or result.get('proofProtocol') != 5 or result.get('profile') != EL_PROFILE
            or result.get('verifyingKey') != list(verify.data(value['verifying_key'])) or result.get('leanVMRevision') != SDK
            or result.get('workerSHA256') != value['worker_sha256'] or result.get('status') != 'ready'):
        raise ValueError('native independent proving service identity/readiness differs')
    return result


def builder_deposit(public_key, credentials, amount_gwei):
    key, withdrawal = verify.data(public_key), verify.data(credentials)
    if (len(key) != 32 or not any(key) or len(withdrawal) != 32 or withdrawal[0] != 0xb0
            or type(amount_gwei) is not int or not 1_000_000_000 <= amount_gwei < 2**64):
        raise ValueError('native builder key, B0 credentials and positive minimum stake required')
    # EIP8282 has no Solidity ABI: exactly48+32+8+96 bytes. PQ780d3d1f
    # names XMSS with16 zero bytes and ignores the old96-byte signature.
    return bytes(16)+key+withdrawal+amount_gwei.to_bytes(8, 'big')+bytes(96)


def owned_transaction(root, value, name, nonce, call):
    relative = f'bootstrap/{name}-signed.json'
    existing = value.get('builder_transactions', {}).get(name)
    if existing:
        if existing['file'] != relative or sha(root/relative) != existing['sha256']:
            raise ValueError('retained signed builder transaction changed')
        return json.loads((root/relative).read_text())
    if rpc(value, 1, 'eth_getTransactionCount', [value['wallets'][0]['address'], 'latest']) != hex(nonce):
        raise ValueError('builder bootstrap wallet nonce differs; inspect existing chain before signing')
    input_name = f'bootstrap/{name}-input.json'
    planned = {'kind': 'dependency', 'sender': value['wallets'][0]['address'],
               'nonce_seq': nonce, 'nonce_keys': [], 'calls': [call]}
    if (root/input_name).exists():
        if json.loads((root/input_name).read_text()) != planned:
            raise ValueError('retained builder transaction specification differs')
    else:
        write_json(root/input_name, planned, True)
    tool(root, value, 'el', '/usr/local/bin/dependency8288-devnet', 'sign',
         '--signer', '/usr/local/bin/dependency8288-offline-signer', '--signer-sha256', value['offline_signer_sha256'],
         '--wallet', '/campaign/keys/wallet-0', '--genesis', '/campaign/bootstrap/el-genesis.json',
         '--input', '/campaign/'+input_name, '--out', '/campaign/'+relative)
    signed = json.loads((root/relative).read_text())
    value.setdefault('builder_transactions', {})[name] = {'file': relative, 'sha256': sha(root/relative), 'id': signed['id']}
    write_json(root/'native-campaign.json', value)
    return signed


def submit_and_confirm(root, value, signed):
    identity = signed['id']
    receipt = rpc(value, 1, 'eth_getTransactionReceipt', [identity])
    if receipt is None:
        try:
            accepted = rpc(value, 1, 'eth_sendDependencyWrapper8288', [signed['wrapper']])
            if accepted != [identity]:
                raise ValueError('different wrapper identity admitted')
        except ValueError:
            if rpc(value, 1, 'eth_getTransactionByHash', [identity]) is None:
                raise
        receipt = wait_for('actual native builder transaction inclusion',
                           lambda: rpc(value, 1, 'eth_getTransactionReceipt', [identity]), timeout=900)
    if receipt['status'] != '0x1' or receipt['transactionHash'] != identity:
        raise ValueError('native builder transaction failed')
    peer = wait_for('native builder transaction on EL2',
                    lambda: rpc(value, 2, 'eth_getTransactionReceipt', [identity]), timeout=300)
    if peer['blockHash'] != receipt['blockHash'] or peer['status'] != '0x1':
        raise ValueError('native execution peers disagree')
    for index in [1, 2]:
        block = rpc(value, index, 'eth_getBlockByNumber', [receipt['blockNumber'], False])
        if not block or block['hash'] != receipt['blockHash'] or identity not in block['transactions']:
            raise ValueError('native builder transaction is no longer canonical')
    write_json(root/'captures'/f'builder-receipt-{identity[2:]}.json', receipt)
    return receipt


def state_reader(value):
    cached_root, cached = None, None

    def read():
        nonlocal cached_root, cached
        header = rest(value, 1, '/eth/v1/beacon/headers/head')
        if header.get('execution_optimistic') is True:
            return None
        root = header['data']['header']['message']['state_root']
        if root != cached_root:
            response = rest(value, 1, '/eth/v2/debug/beacon/states/'+root)
            if response.get('execution_optimistic') is True:
                return None
            cached_root, cached = root, response['data']
        return cached
    return read


def bootstrap_builder(root):
    value = metadata(root)
    if value['phase'] != 'running':
        raise ValueError('start and verify the native backbone before builder registration')
    if value.get('builder_index') is not None:
        compose(root, 'up', '-d', '--no-deps', 'builder')
        return {'builder_index': value['builder_index'], 'activation': 'checked by the retained builder against actual finalized state'}
    public = json.loads((root/'material/builder/public.json').read_text())
    credentials = '0xb0'+'00'*11+value['wallets'][0]['address'][2:]
    request_path = root/'bootstrap/builder-preregistration.json'
    if not request_path.exists():
        tool(root, value, 'cl', '/usr/local/bin/lcli', '--spec', 'minimal', '--testnet-dir', '/campaign/network',
             'pq022-sign-request', '--kind', 'builder-preregistration', '--keystore', '/campaign/material/builder/keystore.json',
             '--password-file', '/campaign/keys/password.txt', '--material-dir', '/campaign/material/builder',
             '--slashing-protection-db', '/campaign/builder-history/history.sqlite', '--fence-root', '/campaign/fences/builder',
             '--withdrawal-credentials', credentials, '--output', '/campaign/bootstrap/builder-preregistration.json')
    request = json.loads(request_path.read_text())
    if (request['public_key'] != public['public_key'] or request['genesis_validators_root'] != value['genesis_validators_root']
            or request['sdk_revision'] != SDK or request['request_tag'] != 8):
        raise ValueError('existing fenced builder preregistration identity differs')
    call = {'mode': 2, 'target': request['to'], 'value': '1', 'data': request['calldata'],
            'execution_gas': 500000, 'state_gas': 1000000}
    signed = owned_transaction(root, value, 'builder-preregistration', 1, call)
    submit_and_confirm(root, value, signed)
    read_state = state_reader(value)

    def preregistered():
        state = read_state()
        return state and any(record['pubkey'] == public['public_key'] and record['withdrawal_credentials'] == credentials
                             for record in state['builder_preregistrations'])
    if not value.get('builder_preregistration_observed'):
        wait_for('actual CL native builder preregistration binding', preregistered, timeout=900)
        state = read_state()
        observation = {'slot': int(state['slot']), 'pubkey': public['public_key'], 'withdrawal_credentials': credentials}
        value['builder_preregistration_observed'] = observation
        write_json(root/'captures/builder-preregistration-observed.json', state, True)
        write_json(root/'native-campaign.json', value)
    amount = 4_000_000_000  #4 ETH of credited collateral, plus the current initial1-wei request fee.
    deposit = builder_deposit(public['public_key'], credentials, amount)
    signed = owned_transaction(root, value, 'builder-deposit', 2,
                               {'mode': 2, 'target': '0x0000bFF46984e3725691FA540a8C7589300D8282',
                                'value': str(amount*10**9+1), 'data': '0x'+deposit.hex(),
                                'execution_gas': 500000, 'state_gas': 1000000})
    submit_and_confirm(root, value, signed)

    def registered():
        state = read_state()
        if not state:
            return None
        for index, builder in enumerate(state['builders']):
            if builder['pubkey'] == public['public_key']:
                if builder['execution_address'] != value['wallets'][0]['address'] or int(builder['balance']) < amount:
                    raise ValueError('actual builder registry address/collateral differs')
                return {'index': index, 'slot': int(state['slot']), 'deposit_epoch': int(builder['deposit_epoch'])}
        return None
    actual = wait_for('actual CL builder deposit/index', registered, timeout=900)
    value['builder_index'], value['builder_registration'] = actual['index'], actual
    write_json(root/'native-campaign.json', value)
    compose(root, 'up', '-d', '--no-deps', 'builder')
    return {'builder_index': actual['index'], 'registration': actual,
            'activation': 'builder waits for real finalization, collateral and current preferences; no finalized-state override'}


def start(root):
    value = metadata(root)
    if value['phase'] not in ['prepared', 'stopped', 'starting']:
        raise ValueError('only a complete prepared/stopped campaign or interrupted owned start can resume')
    value['phase'] = 'starting'
    write_json(root/'native-campaign.json', value)
    compose(root, 'up', '-d', '--no-deps', '8288-aggregator')
    wait_for('native aggregation service', lambda: aggregator_status(root, value))
    compose(root, 'up', '-d', '--no-deps', 'el-1', 'el-2', 'cl-1')
    for index in [1, 2]:
        wait_for(f'native EL{index}', lambda index=index: rpc(value, index, 'eth_chainId', []) == hex(CHAIN_ID))
    identity = wait_for('native CL1 genesis and identity', lambda: rest(value, 1, '/eth/v1/node/identity')['data'])
    value['boot_enr'] = identity['enr']
    write_json(root/'native-campaign.json', value)
    infos = [rpc(value, i, 'admin_nodeInfo', []) for i in [1, 2]]
    for index in [1, 2]:
        if not rpc(value, index, 'admin_addPeer', [infos[2-index]['enode']]):
            raise ValueError('native EL peer not accepted')
    compose(root, 'up', '-d', '--no-deps', 'cl-2')
    for index in [1, 2]:
        genesis = wait_for(f'native CL{index} genesis', lambda index=index: rest(value, index, '/eth/v1/beacon/genesis')['data'])
        if genesis['genesis_validators_root'] != value['genesis_validators_root']:
            raise ValueError('CL genesis validators root differs')
    # Histories and independent fences already exist. Never use either legacy
    # initialization flag in an online signer or during resume.
    compose(root, 'up', '-d', '--no-deps', 'vc-1', 'vc-2', 'dora')
    if value.get('builder_index') is not None:
        compose(root, 'up', '-d', '--no-deps', 'builder')
    value['phase'], value['started_at'] = 'running', int(time.time())
    write_json(root/'native-campaign.json', value)
    return status(root)


def status(root):
    value = metadata(root)
    try:
        aggregator = aggregator_status(root, value)
    except urllib.error.HTTPError as error:
        if error.code != 503:
            raise
        error.close()
        # Readiness shares bounded admission with proof work. An unavailable
        # probe must remain unavailable, while EL/CL progress is still visible.
        # Startup and workload admission continue using strict aggregator_status.
        aggregator = {'status': 'unavailable', 'ready': False, 'http_status': 503,
                      'identity_verified': False,
                      'reason': 'aggregation readiness or admission unavailable'}
    return {'profile': PROFILE, 'phase': value['phase'], 'time': int(time.time()),
            'aggregator': aggregator,
            'execution_heads': [rpc(value, i, 'eth_getBlockByNumber', ['latest', False]) for i in [1, 2]],
            'consensus_heads': [rest(value, i, '/eth/v1/beacon/headers/head') for i in [1, 2]],
            'finality': [rest(value, i, '/eth/v1/beacon/states/head/finality_checkpoints') for i in [1, 2]]}


def stop(root):
    value = metadata(root)
    if value['phase'] not in ['running', 'starting']:
        raise ValueError('native campaign is not running/starting')
    compose(root, 'stop', 'vc-1', 'vc-2', 'builder')
    for service in ['vc-1', 'vc-2', 'builder']:
        identity = compose(root, 'ps', '-a', '-q', service).strip()
        if identity:
            state = json.loads(docker('inspect', identity))[0]['State']
            if state['Running'] or state['ExitCode'] != 0 or state['OOMKilled']:
                raise ValueError('signer did not exit cleanly; preserve all histories: '+service)
    for name in ['vc-1/slashing_protection.sqlite', 'vc-2/slashing_protection.sqlite', 'builder-history/history.sqlite']:
        with sqlite3.connect((root/name).resolve().as_uri()+'?mode=ro', uri=True) as database:
            if database.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
                raise ValueError('native complete signer DB integrity failed')
    compose(root, 'stop', 'dora', 'cl-1', 'cl-2', 'el-1', 'el-2', '8288-aggregator')
    for service in ['dora', 'cl-1', 'cl-2', 'el-1', 'el-2', '8288-aggregator']:
        identity = compose(root, 'ps', '-a', '-q', service).strip()
        if identity:
            state = json.loads(docker('inspect', identity))[0]['State']
            if state['Running'] or state['ExitCode'] != 0 or state['OOMKilled']:
                raise ValueError('service did not exit cleanly; preserve data and logs: '+service)
    value['phase'], value['stopped_at'] = 'stopped', int(time.time())
    write_json(root/'native-campaign.json', value)
    return {'stopped': value['project'], 'retained': 'all keys, complete histories, independent fences, builder journal and node/explorer databases'}


def upgrade_cl(root, cl_image):
    """Replace only the stopped campaign's CL binaries, never its signing identity."""
    value = metadata(root)
    if value['phase'] != 'stopped':
        raise ValueError('CL upgrade requires a cleanly stopped native campaign')
    identifiers = compose(root, 'ps', '-a', '-q').split()
    if not identifiers:
        raise ValueError('stopped owned services are required before CL replacement')
    states = json.loads(docker('inspect', *identifiers))
    if any(item['State']['Running'] or item['State']['ExitCode'] != 0
           or item['State']['OOMKilled'] for item in states):
        raise ValueError('all owned services must have exited cleanly before CL replacement')
    histories = ['vc-1/slashing_protection.sqlite', 'vc-2/slashing_protection.sqlite',
                 'builder-history/history.sqlite']
    for name in histories:
        path = root/name
        if path.is_symlink() or not path.is_file():
            raise ValueError('complete original signer histories required: '+name)
        with sqlite3.connect(path.resolve().as_uri()+'?mode=ro', uri=True) as database:
            if database.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
                raise ValueError('signer history integrity failed: '+name)
    replacement = image(cl_image, 'cl')
    for filename, expected in [('source-revision', replacement['source']), ('leanvm-revision-v022', SDK)]:
        actual = docker('run', '--rm', '--network', 'none', '--entrypoint', 'cat', replacement['id'],
                        '/usr/local/share/lighthouse/'+filename).strip()
        if actual != expected:
            raise ValueError('CL replacement binary source/SDK differs: '+filename)
    if replacement == value['cl']:
        return {'changed': False, 'cl': replacement}
    # Do not run keygen, genesis, signer initialization, or any signing command.
    # The next start opens the existing histories and checks their fences normally.
    value.setdefault('cl_upgrades', []).append({'at': int(time.time()), 'previous': value['cl'],
                                               'replacement': replacement,
                                               'signer_history_sha256': {name: sha(root/name) for name in histories}})
    value['cl'] = replacement
    specification(root, value)
    write_json(root/'native-campaign.json', value)
    write_json(root/'native-compose.json', specification(root, value))
    return {'changed': True, 'cl': replacement, 'preserved': 'genesis, keys, histories, fences and all service data'}


def upgrade_el(root, el_image, snapshot):
    """Replace read/RPC binaries only with an exact stopped snapshot and SDK bytes."""
    import native_recovery as recovery
    value = metadata(root)
    if value['phase'] != 'stopped':
        raise ValueError('EL upgrade requires a cleanly stopped native campaign')
    record = recovery.verify_snapshot(snapshot)
    if (record['source'] != str(root) or record['processes'] != recovery.stopped(root)
            or record['inventory'] != recovery.inventory(root)):
        raise ValueError('EL upgrade requires the exact current stopped snapshot')
    replacement = image(el_image, 'el')
    actual = docker('run', '--rm', '--network', 'none', '--entrypoint', 'cat', replacement['id'],
                    '/usr/local/bin/source-revision').strip()
    if actual != replacement['source']:
        raise ValueError('EL replacement source file differs')
    for executable in ['eth2030', 'dependency8288-aggregator', 'dependency8288-devnet']:
        version = docker('run', '--rm', '--network', 'none', '--entrypoint', '/usr/local/bin/'+executable,
                         replacement['id'], '--version')
        if replacement['source'] not in version:
            raise ValueError('EL replacement executable source differs: '+executable)
    for executable, field in [('eth2030-dependency8288-worker', 'worker_sha256'),
                              ('dependency8288-offline-signer', 'offline_signer_sha256')]:
        digest = docker('run', '--rm', '--network', 'none', '--entrypoint', 'sha256sum', replacement['id'],
                        '/usr/local/bin/'+executable).split()[0]
        if digest != value[field]:
            raise ValueError('EL replacement must preserve exact SDK executable: '+executable)
    if replacement == value['el']:
        return {'changed': False, 'el': replacement}
    candidate = json.loads(json.dumps(value))
    candidate.setdefault('el_upgrades', []).append({'at': int(time.time()), 'previous': value['el'],
        'replacement': replacement, 'snapshot': str(snapshot),
        'snapshot_inventory_entries': len(record['inventory']), 'sdk_executables_unchanged': True})
    candidate['el'] = replacement
    compose_spec = specification(root, candidate)
    write_json(root/'native-campaign.json', candidate)
    write_json(root/'native-compose.json', compose_spec)
    return {'changed': True, 'el': replacement, 'services_started': False,
            'preserved': 'same genesis, SDK binaries, keys, histories, fences, journal and all service data'}


def upgrade_dora(root, dora_image):
    """Upgrade only the owned explorer after retaining its complete stopped data."""
    value = metadata(root)
    if value['phase'] not in ['running', 'stopped']:
        raise ValueError('Dora upgrade requires a running or cleanly stopped native campaign')
    replacement = image(dora_image, 'dora')
    if replacement == value['dora']:
        return {'changed': False, 'dora': replacement}
    candidate = json.loads(json.dumps(value))
    candidate['dora'] = replacement
    specification(root, candidate)
    data = root/'dora'
    database = data/'explorer.sqlite'
    if (data.is_symlink() or not data.is_dir() or database.is_symlink() or not database.is_file()
            or any(path.is_symlink() for path in data.rglob('*'))):
        raise ValueError('complete owned explorer data without symlinks is required')
    identifier = compose(root, 'ps', '-a', '-q', 'dora').strip()
    if not identifier:
        raise ValueError('owned Dora container is required before replacement')
    state = json.loads(docker('inspect', identifier))[0]['State']
    if value['phase'] == 'stopped' and state['Running']:
        raise ValueError('stopped campaign has a running explorer')
    if state['Running']:
        compose(root, 'stop', 'dora')
        state = json.loads(docker('inspect', identifier))[0]['State']
    if state['Running'] or state['ExitCode'] != 0 or state['OOMKilled']:
        raise ValueError('Dora must exit cleanly; preserve original data and logs')
    with sqlite3.connect(database.resolve().as_uri()+'?mode=ro', uri=True) as connection:
        if connection.execute('PRAGMA quick_check').fetchall() != [('ok',)]:
            raise ValueError('explorer database integrity failed; leave original data intact')
    backups = root/'backups'
    if backups.is_symlink() or backups.exists() and not backups.is_dir():
        raise ValueError('owned regular explorer backup directory required')
    backups.mkdir(mode=0o700, exist_ok=True)
    backup = backups/('dora-upgrade-'+str(time.time_ns()))
    backup.mkdir(mode=0o700)
    archive = backup/'complete-explorer.tar'
    with tarfile.open(archive, mode='x') as stream:
        stream.add(data, arcname='dora', recursive=True)
    archive.chmod(0o600)
    report = {'at': int(time.time()), 'previous': value['dora'], 'replacement': replacement,
              'backup': str(archive.relative_to(root)), 'backup_sha256': sha(archive),
              'database_sha256_before': sha(database), 'sqlite_quick_check': 'ok',
              'preserved': 'all EL/CL/VC/builder identities, genesis, histories, fences and signed inputs'}
    value.setdefault('dora_upgrades', []).append(report)
    value['dora'] = replacement
    write_json(root/'native-campaign.json', value)
    write_json(root/'native-compose.json', specification(root, value))
    if value['phase'] == 'running':
        compose(root, 'up', '-d', '--no-deps', 'dora')
    return {'changed': True, 'dora': replacement, 'report': report,
            'verification': 'verify actual HTTP pages and retained data; replacement does not imply acceptance'}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['create', 'start', 'builder', 'status', 'stop', 'upgrade-cl', 'upgrade-el', 'upgrade-dora'])
    parser.add_argument('--root', required=True, type=Path)
    parser.add_argument('--el-image')
    parser.add_argument('--cl-image')
    parser.add_argument('--dora-image')
    parser.add_argument('--snapshot', type=Path)
    parser.add_argument('--genesis-delay', type=int, default=900)
    parser.add_argument('--port-offset', type=int, default=0)
    args = parser.parse_args()
    root = args.root.absolute()
    if args.action == 'create':
        if not all([args.el_image, args.cl_image, args.dora_image]):
            parser.error('create requires all three source-bound native image names')
        result = create(root, args.el_image, args.cl_image, args.dora_image, args.genesis_delay, args.port_offset)
    elif args.action == 'upgrade-el':
        if not args.el_image or not args.snapshot:
            parser.error('upgrade-el requires --el-image and --snapshot')
        result = upgrade_el(root, args.el_image, args.snapshot.resolve())
    elif args.action == 'upgrade-dora':
        if not args.dora_image:
            parser.error('upgrade-dora requires --dora-image')
        result = upgrade_dora(root, args.dora_image)
    elif args.action == 'upgrade-cl':
        if not args.cl_image:
            parser.error('upgrade-cl requires --cl-image')
        result = upgrade_cl(root, args.cl_image)
    else:
        result = {'start': start, 'builder': bootstrap_builder, 'status': status, 'stop': stop}[args.action](root)
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
