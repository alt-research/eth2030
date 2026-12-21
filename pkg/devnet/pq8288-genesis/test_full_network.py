"""Ownership and signer-lifecycle controls; actual acceptance runs real nodes."""
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import full_network as network


class LifecycleControls(unittest.TestCase):
    def manifest(self, root, phase='prepared'):
        value = {'root': str(root), 'project': 'eth2030-pq-' + hashlib.sha256(str(root).encode()).hexdigest()[:10],
                 'profile': network.PROFILE, 'phase': phase, 'transport': 'waggle', 'subnet': '172.30.188.0/24',
                 'el': {'id': 'sha256:' + 'a'*64}, 'cl': {'id': 'sha256:' + 'b'*64}, 'worker_sha256': 'c'*64}
        (root/'campaign.json').write_text(json.dumps(value))
        return value

    def test_campaign_cannot_stop_a_different_compose_project(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            value['project'] = 'another-project'
            (root/'campaign.json').write_text(json.dumps(value))
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                with self.assertRaises(ValueError):
                    network.restart(root, 'gossipsub')

    def test_existing_history_and_missing_recovery_history_fail_before_docker(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            self.manifest(root)
            (root/'slashing_protection.sqlite').write_bytes(b'pre-existing history')
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                with self.assertRaises(ValueError):
                    network.start(root)
            self.manifest(root, 'running')
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                with self.assertRaises(ValueError):
                    network.restart(root, 'announce-pull')

    def test_resumed_signers_never_get_first_use_flags_and_keep_their_owned_paths(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root, 'running')
            value['execution_timeout_multiplier'] = 3
            value['archive_states'] = True
            value['hardware_ref'] = 'deployment:owned:hardware.json'
            initial = network.specification(root, value, initial=True)
            resumed = network.specification(root, value)
            for name in ['vc-1', 'vc-2']:
                self.assertEqual(initial['services'][name]['volumes'], resumed['services'][name]['volumes'])
                args = resumed['services'][name]['command']
                self.assertNotIn('--init-slashing-protection', args)
                self.assertNotIn('--initialize-unused-pq-keys', args)
                self.assertNotIn('--allow-unbound-pq-devnet-leaf-indices', args)
                self.assertEqual(args[args.index('--pq-aggregate-transport')+1], 'waggle')
                self.assertEqual(resumed['services'][name]['environment']['PQ_MEASUREMENT_HARDWARE_REF'], value['hardware_ref'])
            for service in resumed['services'].values():
                self.assertTrue(all(port.startswith('127.0.0.1:') for port in service.get('ports', [])))
            for name in ['cl-1', 'cl-2', 'cl-3']:
                args = resumed['services'][name]['command']
                self.assertEqual(args[args.index('--execution-timeout-multiplier')+1], '3')
                self.assertIn('--archive', args)

    def observer_records(self, value):
        value['observer'] = True
        value['archive_states'] = True
        value['observer_execution_override'] = {'image': {'id': 'sha256:' + 'd'*64}}
        value['observer_consensus_override'] = {
            'image': {'id': 'sha256:' + 'e'*64},
            'trusted_checkpoint': {'root': '0x' + 'f'*64, 'epoch': '379'},
        }

    def test_explorer_shutdown_uses_supported_signal_and_retains_database(self):
        # Dora WaitForCtrlC handles SIGINT. Docker's SIGTERM default bypasses
        # StopService/MustCloseDB and reproduced an exit-2 maintenance failure.
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root, 'running')
            service = network.specification(root, value)['services']['dora']
            self.assertEqual(service.get('stop_signal'), 'SIGINT')
            self.assertEqual(service.get('stop_grace_period'), '60s')
            self.assertIn(f'{root / "dora"}:/data', service['volumes'])
            self.assertEqual(service['command'], ['-config', '/config.yaml'])

    def test_private_discovery_is_enabled_on_every_owned_beacon_node(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            spec = network.specification(root, self.manifest(root))
            for index in [1, 2, 3]:
                self.assertIn('--enable-private-discovery', spec['services'][f'cl-{index}']['command'])

    def test_complete_il_engine_capacity_is_explicit_on_producers_and_observer(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            for initial in [False, True]:
                spec = network.specification(root, value, initial=initial)
                for index in [1, 2, 3]:
                    args = spec['services'][f'el-{index}']['command']
                    self.assertEqual(args[args.index('--engine.max_request_size') + 1], '67108864')

    def test_compose_regeneration_preserves_cold_observer_images_and_trust(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root, 'running')
            self.observer_records(value)
            (root/'campaign.json').write_text(json.dumps(value))
            with patch.object(network, 'docker', return_value='retained') as docker:
                self.assertEqual(network.compose(root, 'config'), 'retained')
            config = json.loads((root/'compose.json').read_text())['services']
            self.assertEqual(config['el-3']['image'], value['observer_execution_override']['image']['id'])
            self.assertEqual(config['cl-3']['image'], value['observer_consensus_override']['image']['id'])
            for index in [1, 2]:
                self.assertEqual(config[f'el-{index}']['image'], value['el']['id'])
                self.assertEqual(config[f'cl-{index}']['image'], value['cl']['id'])
            args = config['cl-3']['command']
            self.assertEqual(args[args.index('--wss-checkpoint')+1], '0x' + 'f'*64 + ':379')
            self.assertEqual(args[args.index('--checkpoint-sync-url')+1], 'http://cl-1:5052')
            for flag in ['--genesis-backfill', '--archive', '--enable-private-discovery']:
                self.assertIn(flag, args)
            for flag in ['--allow-insecure-genesis-sync', '--ignore-ws-check']:
                self.assertNotIn(flag, args)
            self.assertEqual(docker.call_args.args.count('-f'), 1)

    def test_execution_only_observer_record_does_not_invent_checkpoint_trust(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root, 'running')
            self.observer_records(value)
            del value['observer_consensus_override']
            services = network.specification(root, value)['services']
            self.assertEqual(services['el-3']['image'], 'sha256:' + 'd'*64)
            self.assertEqual(services['cl-3']['image'], value['cl']['id'])
            self.assertNotIn('--wss-checkpoint', services['cl-3']['command'])

    def test_retained_observer_cannot_be_rendered_as_unused_keys_or_disabled_observer(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root, 'running')
            self.observer_records(value)
            with self.assertRaises(ValueError):
                network.specification(root, value, initial=True)
            value['observer'] = False
            with self.assertRaises(ValueError):
                network.specification(root, value)

    def test_malformed_retained_observer_images_and_checkpoints_fail_before_docker(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for record in [False, {}, {'image': {}}, {'image': {'id': 'latest'}},
                           {'image': {'id': 'sha256:' + 'z'*64}}]:
                value = self.manifest(root, 'running')
                self.observer_records(value)
                value['observer_execution_override'] = record
                with self.subTest(record=record), self.assertRaises(ValueError):
                    network.specification(root, value)
            for checkpoint in [None, {}, {'root': '0x' + '0'*64, 'epoch': '1'},
                               {'root': '0x' + 'g'*64, 'epoch': '1'},
                               *[{'root': '0x' + 'f'*64, 'epoch': epoch}
                                 for epoch in [True, -1, 2**64, '', '-1', '1:--ignore-ws-check']]]:
                value = self.manifest(root, 'running')
                self.observer_records(value)
                value['observer_consensus_override']['trusted_checkpoint'] = checkpoint
                with self.subTest(checkpoint=checkpoint), self.assertRaises(ValueError):
                    network.specification(root, value)

    def test_invalid_execution_budget_rejects_before_key_or_image_access(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                for multiplier in [0, 11, True]:
                    with self.assertRaises(ValueError):
                        network.prepare(root, 'el', 'cl', 144, wallets=3,
                                        dora_image='dora', execution_timeout_multiplier=multiplier)

    def test_concurrent_campaign_port_ranges_cannot_overlap(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            first = network.specification(root, value)
            value['port_offset'] = 1000
            second = network.specification(root, value)
            ports = lambda spec: {port.split(':')[1] for service in spec['services'].values() for port in service.get('ports', [])}
            self.assertTrue(ports(first).isdisjoint(ports(second)))
            value['port_offset'] = 1
            (root/'campaign.json').write_text(json.dumps(value))
            with self.assertRaises(ValueError):
                network.metadata(root)



class ColdRestartControls(unittest.TestCase):
    def processes(self, project):
        roles = ['el-1','el-2','cl-1','cl-2','vc-1','vc-2','dora','collector']
        return [{'Id': role, 'Image': 'pinned-image', 'Config': {'Labels': {'com.docker.compose.project': project, 'com.docker.compose.service': role}},
                 'State': {'Running': False, 'Status': 'exited', 'ExitCode': 0, 'OOMKilled': False,
                           'StartedAt': '2026-12-07T00:00:00Z', 'FinishedAt': '2026-12-07T01:00:00Z'}} for role in roles]

    def docker(self, processes):
        def call(*args):
            if args[0]=='ps':return ' '.join(row['Id'] for row in processes)
            return json.dumps([row for row in processes if row['Id'] in args[1:]])
        return call

    def test_full_clean_cold_restart_preserves_actual_histories_and_resumes_explorer_and_collector(self):
        import cold_snapshot
        from test_cold_snapshot import SnapshotControls
        with tempfile.TemporaryDirectory() as directory:
            root=SnapshotControls().source(Path(directory)/'cold ?# campaign')
            value=LifecycleControls().manifest(root,'running');value['observer']=False
            network.write_json(root/'campaign.json',value)
            (root/'captures').mkdir()
            before=[cold_snapshot.signing_history(root/f'keys/vc-{i}/slashing_protection.sqlite') for i in (1,2)]
            processes=self.processes(value['project']);commands=[]
            def compose(root,*args,**kwargs):
                self.assertFalse(kwargs.get('initial',False));commands.append(args)
                return args[-1] if args[0]=='ps' else ''
            with patch.object(network,'docker',side_effect=self.docker(processes)), \
                    patch.object(network,'compose',side_effect=compose), \
                    patch.object(network,'status',side_effect=AssertionError('cold RPC must not be queried')), \
                    patch.object(network,'wait_for',return_value={'enr':'retained-enr'}) as waited, \
                    patch.object(network,'peer_els'),patch.object(network,'start_prover'),patch.object(network.storage,'inspect'):
                network.restart(root,'announce-pull')
            for role in ('collector','dora'):
                self.assertIn(('up','-d','--no-deps',role),commands)
            self.assertEqual(sum(call.kwargs.get('timeout')==300 for call in waited.call_args_list),2)
            backups=list((root/'backups').glob('before-announce-pull-*'))
            self.assertEqual(len(backups),1)
            for i in (1,2):
                self.assertEqual(cold_snapshot.signing_history(root/f'keys/vc-{i}/slashing_protection.sqlite'),before[i-1])
                self.assertEqual(cold_snapshot.signing_history(backups[0]/f'vc-{i}/slashing_protection.sqlite'),before[i-1])
            self.assertEqual(network.metadata(root)['phase'],'running')

    def test_unclean_cold_missing_services_and_partial_live_failures_are_not_reclassified(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);value=LifecycleControls().manifest(root,'running')
            for fault in ('unclean','missing','partial'):
                processes=self.processes(value['project'])
                if fault=='unclean':processes[0]['State']['ExitCode']=137
                if fault=='missing':processes.pop()
                if fault=='partial':processes[0]['State']['Running']=True
                with self.subTest(fault=fault),patch.object(network,'docker',side_effect=self.docker(processes)), \
                        patch.object(network,'status',side_effect=OSError('live RPC unavailable')) as status:
                    with self.assertRaises((ValueError,OSError)):network.restart_baseline(root)
                    self.assertEqual(status.call_count,1 if fault=='partial' else 0)
            with patch.object(network,'docker',return_value=''),self.assertRaisesRegex(ValueError,'owned services are missing'):
                network.restart_baseline(root)


if __name__ == '__main__':
    unittest.main()
