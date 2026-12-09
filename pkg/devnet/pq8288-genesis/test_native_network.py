import copy
import io
import json
from pathlib import Path
import tempfile
import unittest
import urllib.error
from unittest.mock import patch

import native_network as native


class NativeNetworkTests(unittest.TestCase):
    def value(self):
        return {'project': 'owned-native-test', 'profile': native.PROFILE, 'sdk': native.SDK,
                'aggregation_service_required': True, 'port_offset': 0, 'subnet': '172.30.188.0/24',
                'worker_sha256': '12'*32, 'el': {'id': 'sha256:'+'11'*32, 'source': '1'*40},
                'verifying_key': '0x'+'bc'*32,
                'cl': {'id': 'sha256:'+'22'*32, 'source': '2'*40},
                'dora': {'id': 'sha256:'+'33'*32, 'source': '3'*40},
                'wallets': [{'address': '0x'+'55'*20}]}

    def test_actual_wallet_address_primitive_and_role_binding(self):
        key = '0x'+'11'*32
        self.assertEqual(native.wallet_address('dependency', key), '0x8b4c2b9060fcd4208edffb1137bbd42d5832bee1')
        self.assertEqual(native.wallet_address('proof', key), '0x8909d13de449bd09ab705e781a22a8bc26380de2')
        for kind, public in [('unknown', key), ('dependency', '0x'+'00'*32),
                             ('proof', '0x'+'11'*31), ('proof', '0x'+'11'*33), ('proof', 'invalid')]:
            with self.assertRaises(ValueError):
                native.wallet_address(kind, public)

    def test_native_services_are_complete_and_secret_mounts_are_separated(self):
        value = self.value()
        config = native.specification(Path('/owned/native'), value)
        services = config['services']
        self.assertEqual(set(services), {'8288-aggregator', 'el-1', 'el-2', 'cl-1', 'cl-2', 'vc-1', 'vc-2', 'builder', 'dora'})
        self.assertIn('--worker-transport', services['8288-aggregator']['command'])
        self.assertIn('framed-v1', services['8288-aggregator']['command'])
        self.assertEqual(services['8288-aggregator']['volumes'], ['/owned/native/aggregator.token:/aggregator.token:ro'])
        for index in [1, 2]:
            el = services[f'el-{index}']
            self.assertIn('http://8288-aggregator:8390', el['command'])
            self.assertIn('--dependency8288.worker-transport', el['command'])
            self.assertIn('67108864', el['command'])
            self.assertFalse(any('--pq8288.' in arg for arg in el['command']))
            self.assertEqual(services[f'cl-{index}']['entrypoint'], ['/usr/local/bin/lighthouse'])
            signer = services[f'vc-{index}']
            self.assertEqual(signer['entrypoint'], ['/usr/local/bin/lighthouse'])
            self.assertIn('--pq022-material-dir', signer['command'])
            self.assertIn('--pq022-private-vrf-prefix', signer['command'])
            self.assertNotIn('--initialize-unused-pq-keys', signer['command'])
            self.assertNotIn('--init-slashing-protection', signer['command'])
            self.assertFalse(any('/builder' in mount or f'/vc-{3-index}' in mount for mount in signer['volumes']))
            self.assertFalse(any('master.seed' in mount for mount in signer['volumes']))
        self.assertEqual(services['builder']['entrypoint'], ['/usr/local/bin/lcli'])
        self.assertIn('pq022-builder', services['builder']['command'])
        self.assertFalse(any('/vc-' in mount for mount in services['builder']['volumes']))
        self.assertIn('/owned/native/builder-journal:/journal', services['builder']['volumes'])
        self.assertFalse(any('keys/' in mount or 'material/' in mount for mount in services['dora']['volumes']))

    def test_refuse_legacy_missing_aggregator_and_invalid_bounds(self):
        for key, wrong in [('profile', 'pq8288-87000095-sighash-v1'), ('sdk', 'old'),
                           ('aggregation_service_required', False), ('worker_sha256', 'bad'),
                           ('subnet', '8.8.8.0/24'), ('subnet', '172.30.0.0/16'),
                           ('port_offset', 1), ('port_offset', True), ('port_offset', 6000)]:
            with self.subTest(key=key, wrong=wrong):
                value = self.value()
                value[key] = wrong
                with self.assertRaises(ValueError):
                    native.specification(Path('/owned/native'), value)

    def test_builder_deposit_exact_native_prefix_and_eip8282_layout(self):
        key = '0x'+'73'*32
        credentials = '0xb0'+'00'*11+'55'*20
        amount = 4_000_000_000
        encoded = native.builder_deposit(key, credentials, amount)
        self.assertEqual(len(encoded), 184)
        self.assertEqual(encoded[:16], bytes(16))
        self.assertEqual(encoded[16:48], bytes.fromhex('73'*32))
        self.assertEqual(encoded[48:80], bytes.fromhex(credentials[2:]))
        self.assertEqual(encoded[80:88], amount.to_bytes(8, 'big'))
        self.assertEqual(encoded[88:], bytes(96))
        for change in [(key, '0x01'+'00'*31, amount), ('0x'+'73'*48, credentials, amount),
                       ('0x'+'00'*32, credentials, amount),
                       (key, credentials, 999999999), (key, credentials, 2**64), (key, credentials, True)]:
            with self.assertRaises(ValueError):
                native.builder_deposit(*change)

    def test_dora_configuration_has_no_token_value(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            native.write_dora(root, self.value())
            text = (root/'dora.yaml').read_text()
            self.assertIn('http://8288-aggregator:8390', text)
            self.assertIn('tokenFile: /aggregator.token', text)
            self.assertIn('12'*32, text)
            self.assertNotIn('Bearer', text)

    def test_metadata_checks_genesis_hashes_and_same_daemon(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            (root/'genesis').write_text('original')
            value = {**self.value(), 'root': str(root), 'project': native.project(root),
                     'docker_id': 'owned-daemon', 'chain_id': native.CHAIN_ID,
                     'public_file_hashes': {'genesis': native.sha(root/'genesis')}}
            native.write_json(root/'native-campaign.json', value, True)
            with patch.object(native, 'docker', return_value=json.dumps({'ID': 'owned-daemon'})):
                self.assertEqual(native.metadata(root), value)
            with patch.object(native, 'docker', return_value=json.dumps({'ID': 'other-daemon'})):
                with self.assertRaises(ValueError):
                    native.metadata(root)
            (root/'genesis').write_text('changed')
            with self.assertRaises(ValueError):
                native.metadata(root)

    def test_existing_campaign_cannot_be_initialized_again(self):
        with tempfile.TemporaryDirectory() as temp:
            with patch.object(native, 'docker') as docker:
                with self.assertRaises(FileExistsError):
                    native.create(Path(temp).resolve(), 'el', 'cl', 'dora')
                docker.assert_not_called()

    def test_incorrect_service_identity_is_not_reported_ready(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root/'aggregator.token').write_text('never-display-this-token')
            correct = {'version': 3, 'proofProtocol': 5, 'profile': native.EL_PROFILE, 'verifyingKey': [188]*32,
                       'leanVMRevision': native.SDK, 'workerSHA256': '12'*32, 'status': 'ready'}
            with patch.object(native.verify, 'request', return_value=correct):
                self.assertEqual(native.aggregator_status(root, self.value()), correct)
            for key in correct:
                wrong = copy.deepcopy(correct)
                wrong[key] = 'wrong'
                with patch.object(native.verify, 'request', return_value=wrong):
                    with self.assertRaises(ValueError):
                        native.aggregator_status(root, self.value())

    def test_status_preserves_chain_progress_when_aggregation_admission_is_unavailable(self):
        value = {**self.value(), 'phase': 'running'}
        error = urllib.error.HTTPError('http://aggregator/readyz', 503, 'Unavailable', {},
                                       io.BytesIO(b'private backend diagnostic'))
        with patch.object(native, 'metadata', return_value=value), \
             patch.object(native, 'aggregator_status', side_effect=error), \
             patch.object(native, 'rpc', side_effect=lambda value, peer, method, args: {'peer': peer, 'number': '0x7'}), \
             patch.object(native, 'rest', side_effect=lambda value, peer, path: {'peer': peer, 'path': path}):
            result = native.status(Path('/owned/native'))
        self.assertEqual([row['peer'] for row in result['execution_heads']], [1, 2])
        self.assertEqual([row['peer'] for row in result['consensus_heads']], [1, 2])
        self.assertEqual([row['peer'] for row in result['finality']], [1, 2])
        self.assertEqual(result['aggregator']['status'], 'unavailable')
        self.assertIs(result['aggregator']['ready'], False)
        self.assertIs(result['aggregator']['identity_verified'], False)
        self.assertEqual(result['aggregator']['http_status'], 503)
        self.assertNotIn('private backend diagnostic', json.dumps(result))

    def test_status_does_not_mask_authentication_or_identity_errors(self):
        value = {**self.value(), 'phase': 'running'}
        failures = [ValueError('SDK identity differs')]
        failures += [urllib.error.HTTPError('http://aggregator/readyz', code, 'failure', {}, None)
                     for code in [400, 401, 403, 500]]
        for failure in failures:
            with self.subTest(failure=failure), \
                 patch.object(native, 'metadata', return_value=value), \
                 patch.object(native, 'aggregator_status', side_effect=failure), \
                 patch.object(native, 'rpc') as rpc:
                with self.assertRaises(type(failure)):
                    native.status(Path('/owned/native'))
                rpc.assert_not_called()

    def test_receipt_requires_both_execution_peers_and_canonical_inclusion(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root/'captures').mkdir()
            signed = {'id': '0x'+'ab'*32, 'wrapper': 'opaque-public-wrapper'}
            receipt = {'transactionHash': signed['id'], 'status': '0x1', 'blockHash': '0x'+'cd'*32, 'blockNumber': '0x1'}
            canonical = {'hash': receipt['blockHash'], 'transactions': [signed['id']]}

            def reply(value, index, method, args):
                if method == 'eth_getTransactionReceipt':
                    return receipt
                if method == 'eth_getBlockByNumber':
                    return canonical
                raise AssertionError(method)
            with patch.object(native, 'rpc', side_effect=reply):
                self.assertEqual(native.submit_and_confirm(root, self.value(), signed), receipt)
            canonical['hash'] = '0x'+'ef'*32
            with patch.object(native, 'rpc', side_effect=reply), self.assertRaises(ValueError):
                native.submit_and_confirm(root, self.value(), signed)

    def test_builder_bootstrap_checks_preregistration_before_deposit_and_uses_real_index(self):
        # Controlled RPC/state outcomes test sequencing only; genuine XMSS and
        # fresh SPHINCS execution are qualified by the native Go/CL backends.
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root/'material/builder').mkdir(parents=True)
            (root/'bootstrap').mkdir()
            (root/'captures').mkdir()
            key = '0x'+'73'*32
            native.write_json(root/'material/builder/public.json', {'public_key': key}, True)
            value = {**self.value(), 'phase': 'running', 'genesis_validators_root': '0x'+'44'*32}
            credentials = '0xb0'+'00'*11+'55'*20
            events = []

            def tool(*args, **kwargs):
                self.assertEqual(args[args.index('--kind')+1], 'builder-preregistration')
                events.append('fenced-native-request')
                native.write_json(root/'bootstrap/builder-preregistration.json',
                                  {'public_key': key, 'genesis_validators_root': value['genesis_validators_root'],
                                   'sdk_revision': native.SDK, 'request_tag': 8, 'to': '0x'+'81'*20, 'calldata': '0x1234'}, True)

            def transaction(root, value, name, nonce, call):
                events.append(name)
                self.assertEqual(nonce, 1 if name == 'builder-preregistration' else 2)
                if name == 'builder-deposit':
                    self.assertTrue(value.get('builder_preregistration_observed'))
                    self.assertEqual(len(bytes.fromhex(call['data'][2:])), 184)
                return {'id': name}
            states = [{'slot': '3', 'builder_preregistrations': [{'pubkey': key, 'withdrawal_credentials': credentials}], 'builders': []},
                      {'slot': '3', 'builder_preregistrations': [{'pubkey': key, 'withdrawal_credentials': credentials}], 'builders': []},
                      {'slot': '5', 'builder_preregistrations': [],
                       'builders': [{'pubkey': 'different'}, {'pubkey': key, 'execution_address': '0x'+'55'*20,
                                                            'balance': '4000000000', 'deposit_epoch': '0'}]}]
            with patch.object(native, 'metadata', return_value=value), patch.object(native, 'tool', side_effect=tool), \
                 patch.object(native, 'owned_transaction', side_effect=transaction), \
                 patch.object(native, 'submit_and_confirm', side_effect=lambda root, value, signed: events.append('confirmed-'+signed['id'])), \
                 patch.object(native, 'state_reader', return_value=lambda: states.pop(0)), \
                 patch.object(native, 'compose') as compose:
                result = native.bootstrap_builder(root)
                self.assertEqual(result['builder_index'], 1)
                self.assertEqual(value['builder_index'], 1)
                compose.assert_called_once_with(root, 'up', '-d', '--no-deps', 'builder')
            self.assertEqual(events, ['fenced-native-request', 'builder-preregistration', 'confirmed-builder-preregistration',
                                      'builder-deposit', 'confirmed-builder-deposit'])

    def test_interrupted_owned_start_resumes_without_signer_initialization(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            value = self.value()
            value.update({'phase': 'starting', 'genesis_validators_root': '0x'+'34'*32})
            def rpc(value, index, method, params):
                return {'eth_chainId': hex(native.CHAIN_ID), 'admin_nodeInfo': {'enode': 'owned-enode'}, 'admin_addPeer': True}[method]
            def rest(value, index, path):
                return {'data': {'enr': 'owned-enr', 'genesis_validators_root': value['genesis_validators_root']}}
            with patch.object(native, 'metadata', return_value=value), patch.object(native, 'compose') as compose, \
                 patch.object(native, 'aggregator_status', return_value={'status': 'ready'}), \
                 patch.object(native, 'rpc', side_effect=rpc), patch.object(native, 'rest', side_effect=rest), \
                 patch.object(native, 'status', return_value={'resumed': True}), \
                 patch.object(native, 'wait_for', side_effect=lambda description, action: action()):
                self.assertEqual(native.start(root), {'resumed': True})
                self.assertEqual(value['phase'], 'running')
                self.assertFalse(any('init' in str(call) for call in compose.call_args_list))


class NativeUpgradeTests(unittest.TestCase):
    # Keep the upgrade cases separate from existing network creation fixtures.
    def prepare(self, root):
        import sqlite3
        for name in ['vc-1/slashing_protection.sqlite', 'vc-2/slashing_protection.sqlite',
                     'builder-history/history.sqlite']:
            path = root/name
            path.parent.mkdir(parents=True)
            with sqlite3.connect(path) as db:
                db.execute('CREATE TABLE retained_signing_history(leaf INTEGER)')
                db.execute('INSERT INTO retained_signing_history VALUES (19)')
        (root/'current.fence').write_bytes(b'used-leaf-19-do-not-reset')
        (root/'genesis.ssz').write_bytes(b'original-genesis')
        return {**NativeNetworkTests().value(), 'phase': 'stopped'}

    def test_stopped_upgrade_preserves_every_signer_byte_and_genesis(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            value = self.prepare(root)
            original = {p.relative_to(root): p.read_bytes() for p in root.rglob('*') if p.is_file()}
            replacement = {'id': 'sha256:'+'ab'*32, 'source': 'a'*40}
            def docker(*args, **kwargs):
                if args[0] == 'inspect':
                    return json.dumps([{'State': {'Running': False, 'ExitCode': 0, 'OOMKilled': False}}])
                if args[-1].endswith('/source-revision'):
                    return replacement['source']+'\n'
                if args[-1].endswith('/leanvm-revision-v022'):
                    return native.SDK+'\n'
                raise AssertionError(args)
            with patch.object(native, 'metadata', return_value=value), patch.object(native, 'compose', return_value='owned-id'), \
                 patch.object(native, 'image', return_value=replacement), patch.object(native, 'docker', side_effect=docker) as calls:
                result = native.upgrade_cl(root, 'local-new-cl')
            self.assertTrue(result['changed'])
            self.assertEqual(value['cl'], replacement)
            self.assertEqual(value['cl_upgrades'][0]['previous']['source'], '2'*40)
            for path, data in original.items():
                self.assertEqual((root/path).read_bytes(), data)
            self.assertFalse(any('init' in str(call) or 'keygen' in str(call) for call in calls.call_args_list))
            self.assertEqual(json.loads((root/'native-compose.json').read_text())['services']['vc-1']['image'], replacement['id'])

    def test_upgrade_rejects_live_dirty_unknown_or_incompatible_inputs(self):
        for phase, running, exit_code, oom, sdk, missing in [
                ('running', False, 0, False, native.SDK, False),
                ('stopped', True, 0, False, native.SDK, False),
                ('stopped', False, 137, False, native.SDK, False),
                ('stopped', False, 0, True, native.SDK, False),
                ('stopped', False, 0, False, 'wrong-sdk', False),
                ('stopped', False, 0, False, native.SDK, True)]:
            with self.subTest(phase=phase, running=running, exit=exit_code, oom=oom, sdk=sdk, missing=missing), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                value = self.prepare(root)
                value['phase'] = phase
                if missing:
                    (root/'builder-history/history.sqlite').unlink()
                original = copy.deepcopy(value)
                def docker(*args, **kwargs):
                    if args[0] == 'inspect':
                        return json.dumps([{'State': {'Running': running, 'ExitCode': exit_code, 'OOMKilled': oom}}])
                    return 'a'*40 if args[-1].endswith('/source-revision') else sdk
                with patch.object(native, 'metadata', return_value=value), patch.object(native, 'compose', return_value='owned-id'), \
                     patch.object(native, 'image', return_value={'id': 'new', 'source': 'a'*40}), patch.object(native, 'docker', side_effect=docker):
                    with self.assertRaises(ValueError):
                        native.upgrade_cl(root, 'new')
                self.assertEqual(value, original)
                self.assertFalse((root/'native-campaign.json').exists())
                if missing:
                    self.assertFalse((root/'builder-history/history.sqlite').exists())



class NativeDoraUpgradeTests(unittest.TestCase):
    def setup_root(self, temporary):
        import sqlite3
        root = Path(temporary)
        # A freshly provisioned native campaign has no previous backup directory.
        (root/'dora').mkdir()
        with sqlite3.connect(root/'dora/explorer.sqlite') as connection:
            connection.execute('CREATE TABLE retained (value TEXT)')
            connection.execute("INSERT INTO retained VALUES ('original')")
        (root/'dora/retained-body.bin').write_bytes(b'complete explorer body')
        return root

    def test_non_directory_backup_parent_preserves_identity(self):
        for symlink in [False, True]:
            with self.subTest(symlink=symlink), tempfile.TemporaryDirectory() as temporary:
                root = self.setup_root(temporary)
                if symlink:
                    (root/'backups').symlink_to(root/'dora', target_is_directory=True)
                else:
                    (root/'backups').write_bytes(b'preserve')
                value = NativeNetworkTests().value(); value['phase'] = 'stopped'
                original = copy.deepcopy(value)
                clean = json.dumps([{'State': {'Running': False, 'ExitCode': 0, 'OOMKilled': False}}])
                with patch.object(native, 'metadata', return_value=value), patch.object(native, 'image', return_value={'id':'sha256:'+'44'*32,'source':'4'*40}), patch.object(native, 'compose', return_value='owned-dora'), patch.object(native, 'docker', return_value=clean):
                    with self.assertRaisesRegex(ValueError, 'backup directory'):
                        native.upgrade_dora(root, 'replacement')
                self.assertEqual(value, original)
                self.assertFalse((root/'native-campaign.json').exists())

    def test_running_upgrade_only_stops_dora_and_backs_up_all_data(self):
        import tarfile
        with tempfile.TemporaryDirectory() as temporary:
            root = self.setup_root(temporary)
            value = NativeNetworkTests().value();value['phase']='running'
            old = copy.deepcopy(value)
            replacement = {'id':'sha256:'+'44'*32,'source':'4'*40}
            events=[]
            def compose(root,*args):
                events.append(args)
                return 'owned-dora' if args==('ps','-a','-q','dora') else ''
            states=[json.dumps([{'State':{'Running':True,'ExitCode':0,'OOMKilled':False}}]),
                    json.dumps([{'State':{'Running':False,'ExitCode':0,'OOMKilled':False}}])]
            with patch.object(native,'metadata',return_value=value),patch.object(native,'image',return_value=replacement),patch.object(native,'compose',side_effect=compose),patch.object(native,'docker',side_effect=states):
                result=native.upgrade_dora(root,'new-dora')
            self.assertEqual(events,[('ps','-a','-q','dora'),('stop','dora'),('up','-d','--no-deps','dora')])
            self.assertEqual(value['cl'],old['cl']);self.assertEqual(value['el'],old['el'])
            self.assertEqual(value['dora'],replacement)
            archive=root/result['report']['backup']
            self.assertEqual(native.sha(archive),result['report']['backup_sha256'])
            with tarfile.open(archive) as stream:
                self.assertEqual(stream.extractfile('dora/retained-body.bin').read(),b'complete explorer body')
                self.assertIn('dora/explorer.sqlite',stream.getnames())
            self.assertEqual(result['report']['database_sha256_before'],native.sha(root/'dora/explorer.sqlite'))

    def test_stopped_upgrade_never_starts_signers_or_explorer_and_errors_preserve_identity(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=self.setup_root(temporary)
            value=NativeNetworkTests().value();value['phase']='stopped'
            replacement={'id':'sha256:'+'44'*32,'source':'4'*40}
            clean=json.dumps([{'State':{'Running':False,'ExitCode':0,'OOMKilled':False}}])
            with patch.object(native,'metadata',return_value=value),patch.object(native,'image',return_value=replacement),patch.object(native,'compose',return_value='owned-dora') as compose,patch.object(native,'docker',return_value=clean):
                native.upgrade_dora(root,'new-dora')
                compose.assert_called_once_with(root,'ps','-a','-q','dora')
            for bad in [{'Running':False,'ExitCode':137,'OOMKilled':True},{'Running':True,'ExitCode':0,'OOMKilled':False}]:
                snapshot=copy.deepcopy(value)
                with patch.object(native,'metadata',return_value=value),patch.object(native,'image',return_value={'id':'different','source':'5'*40}),patch.object(native,'compose',return_value='owned-dora'),patch.object(native,'docker',return_value=json.dumps([{'State':bad}])):
                    with self.assertRaises(ValueError):native.upgrade_dora(root,'bad')
                self.assertEqual(value,snapshot)
            with patch.object(native,'metadata',return_value=value),patch.object(native,'image',return_value=value['dora']),patch.object(native,'compose') as compose:
                self.assertFalse(native.upgrade_dora(root,'same')['changed']);compose.assert_not_called()


if __name__ == '__main__':
    unittest.main()
